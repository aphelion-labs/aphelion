package hub_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/hub"
	"github.com/aphelion-labs/aphelion/internal/hubdb"
	"github.com/aphelion-labs/aphelion/internal/kb"
	"github.com/aphelion-labs/aphelion/internal/tickets"
)

// projectHub serves a hub with its database under root on a Unix socket and
// returns the hub and a client for it.
func projectHub(t *testing.T, root string) (*hub.Hub, *http.Client) {
	t.Helper()
	db := hubdb.Open(hubdb.Path(root, ""))
	t.Cleanup(func() { _ = db.Close() })
	h := hub.New(tickets.New(tickets.Options{}), db, kb.New(db, testMachine, time.Now))
	return h, serveOn(t, h.Handler())
}

// workingIn is a working session id with cwd as its folder.
func workingIn(id, cwd string) feed.Event {
	ev := event(id, "working")
	ev.CWD = cwd
	return ev
}

// sessionsOf fetches GET /sessions, with folder unless it is nil, and
// returns the status and the body.
func sessionsOf(t *testing.T, c *http.Client, folder *string) (int, []byte) {
	t.Helper()
	path := "http://hub/sessions"
	if folder != nil {
		path += "?folder=" + url.QueryEscape(*folder)
	}
	resp, err := c.Get(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, b
}

// projectSessions fetches the sessions of folder's project and returns
// their ids and statuses, and fails the test unless the answer is 200.
func projectSessions(t *testing.T, c *http.Client, folder string) []string {
	t.Helper()
	status, b := sessionsOf(t, c, &folder)
	if status != http.StatusOK {
		t.Fatalf("GET /sessions?folder=%s: %d %s", folder, status, b)
	}
	return ids(decode(t, b))
}

// git runs git in dir without the user's or the system's configuration, and
// without the variables of a git that runs the tests, such as a hook's
// GIT_DIR.
func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{
		"-C", dir, "-c", "init.defaultBranch=main",
		"-c", "user.name=Ana", "-c", "user.email=ana@example.com",
	}, args...)...)
	cmd.Env = []string{"GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_CONFIG_NOSYSTEM=1"}
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GIT_") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %q in %s: %v\n%s", args, dir, err, out)
	}
}

// gitRepo makes a git repository with one commit at dir and returns its
// place with symbolic links resolved.
func gitRepo(t *testing.T, dir string) string {
	t.Helper()
	dir = realDir(t, dir)
	git(t, dir, "init", "-q")
	git(t, dir, "commit", "-q", "--allow-empty", "-m", "start")
	return dir
}

// Requirement "Clients can fetch the sessions of one project", scenario "Two
// repositories of one project".
func TestSessionsOfTwoRepositories(t *testing.T) {
	root := realDir(t, t.TempDir())
	web, api := realDir(t, filepath.Join(root, "shop-web")), realDir(t, filepath.Join(root, "shop-api"))
	notes := realDir(t, filepath.Join(root, "notes"))
	h, c := projectHub(t, root)
	for _, f := range []string{web, api} {
		if status, v := post(t, c, "/projects/join", body(t, map[string]string{"folder": f, "project": "shop"})); status != http.StatusOK {
			t.Fatalf("join %s: %d %v", f, status, v)
		}
	}
	publish(t, h, workingIn("s-web", web), workingIn("s-notes", notes), workingIn("s-api", api))
	if got := projectSessions(t, c, web); !reflect.DeepEqual(got, []string{"s-web=working", "s-api=working"}) {
		t.Errorf("sessions %v, want the two of shop", got)
	}
}

// Same requirement, scenario "Subfolder and worktree".
func TestSessionsOfSubfolderAndWorktree(t *testing.T) {
	root := realDir(t, t.TempDir())
	api := gitRepo(t, filepath.Join(root, "shop-api"))
	fix := filepath.Join(root, "shop-api-fix")
	git(t, api, "worktree", "add", "-q", fix)
	fix = realDir(t, fix)
	sub := realDir(t, filepath.Join(api, "src", "payments"))
	notes := realDir(t, filepath.Join(root, "notes"))
	h, c := projectHub(t, root)
	publish(t, h, workingIn("s-fix", fix), workingIn("s-notes", notes))
	if got := projectSessions(t, c, sub); !reflect.DeepEqual(got, []string{"s-fix=working"}) {
		t.Errorf("sessions %v, want the one in the worktree", got)
	}
}

// Same requirement, scenario "Downloaded folder".
func TestSessionsOfDownloadedFolder(t *testing.T) {
	root := realDir(t, t.TempDir())
	api := gitRepo(t, filepath.Join(root, "shop-api"))
	download := realDir(t, filepath.Join(root, "Downloads", "shop-api-main"))
	if err := os.WriteFile(filepath.Join(download, ".git"), []byte("gitdir: "+filepath.Join(api, ".git")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	h, c := projectHub(t, root)
	publish(t, h, workingIn("s-api", api), workingIn("s-download", download))
	if got := projectSessions(t, c, download); !reflect.DeepEqual(got, []string{"s-download=working"}) {
		t.Errorf("sessions %v, want only the one in the download", got)
	}
}

// Same requirement, scenario "Folder without git".
func TestSessionsOfFolderWithoutGit(t *testing.T) {
	root := realDir(t, t.TempDir())
	notes := realDir(t, filepath.Join(root, "notes"))
	web := realDir(t, filepath.Join(root, "shop-web"))
	h, c := projectHub(t, root)
	publish(t, h, workingIn("s-notes", notes), workingIn("s-web", web))
	if got := projectSessions(t, c, notes); !reflect.DeepEqual(got, []string{"s-notes=working"}) {
		t.Errorf("sessions %v, want the one in notes", got)
	}
}

// Same requirement, scenario "Session in a deleted folder".
func TestSessionsOfProjectWithDeletedFolder(t *testing.T) {
	root := realDir(t, t.TempDir())
	api := realDir(t, filepath.Join(root, "shop-api"))
	gone := realDir(t, filepath.Join(root, "shop-api-old"))
	if err := os.Remove(gone); err != nil {
		t.Fatal(err)
	}
	ended := event("s-gone", "exited")
	ended.Type, ended.CWD = feed.TypeEnded, gone
	h, c := projectHub(t, root)
	publish(t, h, workingIn("s-api", api), ended)
	if got := projectSessions(t, c, api); !reflect.DeepEqual(got, []string{"s-api=working"}) {
		t.Errorf("sessions %v, want only the one in shop-api", got)
	}
}

// Same requirement, scenario "Folder that cannot be used", with a relative
// path and also with an empty and a missing folder.
func TestSessionsOfFolderThatCannotBeUsed(t *testing.T) {
	root := realDir(t, t.TempDir())
	h, c := projectHub(t, root)
	publish(t, h, workingIn("s-web", realDir(t, filepath.Join(root, "shop-web"))))
	for _, tc := range []struct{ name, folder, want string }{
		{"relative", "shop-web", `"shop-web" is not an absolute path`},
		{"empty", "", "folder is missing"},
		{"missing", filepath.Join(root, "missing"), "folder cannot be used"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			status, b := sessionsOf(t, c, &tc.folder)
			var v map[string]string
			if err := json.Unmarshal(b, &v); err != nil {
				t.Fatalf("%s: %v", b, err)
			}
			if status != http.StatusBadRequest || !strings.Contains(v["error"], tc.want) {
				t.Errorf("answer %d %s, want 400 with an error that says %q", status, b, tc.want)
			}
		})
	}
}

// Same requirement, scenario "Without folder": every session, also with a
// database and sessions in several projects.
func TestSessionsWithoutFolder(t *testing.T) {
	root := realDir(t, t.TempDir())
	h, c := projectHub(t, root)
	publish(t, h, workingIn("s-web", realDir(t, filepath.Join(root, "shop-web"))),
		workingIn("s-notes", realDir(t, filepath.Join(root, "notes"))), workingIn("s-none", ""))
	status, b := sessionsOf(t, c, nil)
	if got := ids(decode(t, b)); status != http.StatusOK || !reflect.DeepEqual(got, []string{"s-web=working", "s-notes=working", "s-none=working"}) {
		t.Errorf("answer %d with sessions %v, want every session", status, got)
	}
}
