package kb

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aphelion-labs/aphelion/internal/hubdb"
	"github.com/aphelion-labs/aphelion/internal/project"
)

// TestMain keeps the user's and the system's git configuration out of the
// tests, and names the author of their commits. It does so once for all of
// them, because a test that sets a variable cannot run beside others, and
// under the race detector SQLite is slow enough that they have to.
func TestMain(m *testing.M) {
	code, err := hermetic(m.Run)
	if err != nil {
		panic(err)
	}
	os.Exit(code)
}

func hermetic(run func() int) (int, error) {
	home, err := os.MkdirTemp("", "aphelion-kb-home")
	if err != nil {
		return 0, err
	}
	defer func() { _ = os.RemoveAll(home) }()
	for k, v := range map[string]string{
		"HOME": home, "XDG_CONFIG_HOME": "", "GIT_CONFIG_GLOBAL": os.DevNull, "GIT_CONFIG_NOSYSTEM": "1",
		"GIT_AUTHOR_NAME": "Ana", "GIT_AUTHOR_EMAIL": "ana@example.com",
		"GIT_COMMITTER_NAME": "Ana", "GIT_COMMITTER_EMAIL": "ana@example.com",
	} {
		if err := os.Setenv(k, v); err != nil {
			return 0, err
		}
	}
	for _, k := range []string{"GIT_DIR", "GIT_WORK_TREE"} {
		if err := os.Unsetenv(k); err != nil {
			return 0, err
		}
	}
	return run(), nil
}

// gitIn runs git in dir and returns what it prints, and fails the test if
// it fails.
func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir, "-c", "init.defaultBranch=main"}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %q in %s: %v\n%s", args, dir, err, out)
	}
	return strings.TrimSpace(string(out))
}

// newRepo makes a git repository with one commit at dir and returns its
// place with symbolic links resolved.
func newRepo(t *testing.T, dir string) string {
	t.Helper()
	mkdir(t, dir)
	gitIn(t, dir, "init", "-q")
	gitIn(t, dir, "commit", "-q", "--allow-empty", "-m", "start")
	return realPath(t, dir)
}

func mkdir(t *testing.T, dir string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return realPath(t, dir)
}

func realPath(t *testing.T, path string) string {
	t.Helper()
	p, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func symlink(t *testing.T, target, link string) {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
}

// clock is the hub's clock in a test: it stands still until it is set.
type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *clock) set(t *testing.T, s string) {
	t.Helper()
	v, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatal(err)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = v
}

// machine is the machine name of the knowledge base in the tests.
const machine = "ana-laptop"

// shop is a shop with a frontend, shop-web, and a backend, shop-api, each a
// git repository or a plain folder, and the hub's database.
type shop struct {
	root, web, api string
	hub            *hubdb.DB
	db             *sql.DB
	kb             *KB
	clock          *clock
	refusal        map[string]string // the answer to the last call over HTTP that was refused
}

func newShop(t *testing.T, withGit bool) *shop {
	t.Helper()
	root := realPath(t, t.TempDir())
	hub := hubdb.Open(filepath.Join(root, "data", "hub.db"))
	db, err := hub.SQL()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = hub.Close() })
	// The files are gone after the test, so nothing waits for the disk.
	if _, err := db.Exec("PRAGMA synchronous = OFF"); err != nil {
		t.Fatal(err)
	}
	c := &clock{}
	c.set(t, "2026-10-01T09:00:00Z")
	s := &shop{root: root, hub: hub, db: db, kb: New(hub, machine, c.now), clock: c}
	if withGit {
		s.web, s.api = newRepo(t, filepath.Join(root, "shop-web")), newRepo(t, filepath.Join(root, "shop-api"))
	} else {
		s.web, s.api = mkdir(t, filepath.Join(root, "shop-web")), mkdir(t, filepath.Join(root, "shop-api"))
	}
	return s
}

// join runs aphelion project join for folder through the project calls.
func (s *shop) join(t *testing.T, folder, name, as string) {
	t.Helper()
	body, err := json.Marshal(project.Request{Folder: folder, Project: name, As: as})
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	project.HandleJoin(s.hub, Moved).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/projects/join", strings.NewReader(string(body))))
	if rec.Code != http.StatusOK {
		t.Fatalf("join %s %s: %d %s", folder, name, rec.Code, rec.Body)
	}
}

// leave runs aphelion project leave for folder.
func (s *shop) leave(t *testing.T, folder string) {
	t.Helper()
	body, err := json.Marshal(project.Request{Folder: folder})
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	project.HandleLeave(s.hub, Moved).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/projects/leave", strings.NewReader(string(body))))
	if rec.Code != http.StatusOK {
		t.Fatalf("leave %s: %d %s", folder, rec.Code, rec.Body)
	}
}

// claude and codex are two agents.
var (
	claude = Caller{Agent: "claude", Session: "s-claude", Source: "agent"}
	codex  = Caller{Agent: "codex", Session: "s-codex", Source: "agent"}
)

// write writes req and fails the test if it is refused.
func (s *shop) write(t *testing.T, req WriteRequest) WriteResult {
	t.Helper()
	if req.Caller == (Caller{}) {
		req.Caller = claude
	}
	res, err := s.kb.Write(context.Background(), req)
	if err != nil {
		t.Fatalf("write %q from %s: %v", req.Title, req.Folder, err)
	}
	return res
}

// note writes a note with title from folder and returns its id.
func (s *shop) note(t *testing.T, folder, title string) string {
	t.Helper()
	return s.write(t, WriteRequest{Folder: folder, Title: title, Body: "body of " + title}).Node.ID
}

func (s *shop) get(t *testing.T, folder, id string) GetResult {
	t.Helper()
	res, err := s.kb.Get(context.Background(), NodeRequest{Folder: folder, ID: id})
	if err != nil {
		t.Fatalf("get %s from %s: %v", id, folder, err)
	}
	return res
}

// refused fails the test unless err is a refusal with status whose message
// holds each of want.
func refused(t *testing.T, err error, status int, want ...string) {
	t.Helper()
	var e *Error
	if !errors.As(err, &e) {
		t.Fatalf("got %v, want a refusal with status %d", err, status)
	}
	if e.Status != status {
		t.Errorf("status %d (%s), want %d", e.Status, e.Msg, status)
	}
	for _, w := range want {
		if !strings.Contains(e.Msg, w) {
			t.Errorf("message %q does not say %q", e.Msg, w)
		}
	}
}

// dump returns every row of the knowledge tables as text, table by table, so
// that a test can see that nothing changed.
func (s *shop) dump(t *testing.T) map[string][]string {
	t.Helper()
	out := map[string][]string{}
	for _, table := range []string{"repositories", "nodes", "links", "tags", "retractions", "words"} {
		rows, err := s.db.Query("SELECT * FROM " + table + " ORDER BY 1, 2")
		if err != nil {
			t.Fatal(err)
		}
		cols, err := rows.Columns()
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			vals := make([]any, len(cols))
			ptrs := make([]any, len(cols))
			for i := range vals {
				ptrs[i] = &vals[i]
			}
			if err := rows.Scan(ptrs...); err != nil {
				t.Fatal(err)
			}
			b, err := json.Marshal(vals)
			if err != nil {
				t.Fatal(err)
			}
			out[table] = append(out[table], string(b))
		}
		if err := rows.Close(); err != nil {
			t.Fatal(err)
		}
	}
	return out
}

// count returns how many rows the query q finds.
func (s *shop) count(t *testing.T, q string, args ...any) int {
	t.Helper()
	var n int
	if err := s.db.QueryRow("SELECT count(*) FROM "+q, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
