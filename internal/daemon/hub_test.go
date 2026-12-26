package daemon

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/hub"
	"github.com/aphelion-labs/aphelion/internal/hubdb"
	"github.com/aphelion-labs/aphelion/internal/session"
)

// hubURL is any http URL; the unix client below ignores its host.
const hubURL = "http://hub"

// withHub sets the hub's socket, and its database in a temporary directory.
func withHub(t *testing.T, socket string) func(*Config) {
	db := hubdb.Path(t.TempDir(), "")
	return func(c *Config) { c.HubSocket, c.HubDB = socket, db }
}

// unixClient is an HTTP client that connects to the Unix socket at path.
func unixClient(t *testing.T, path string) *http.Client {
	t.Helper()
	tr := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, "unix", path)
	}}
	t.Cleanup(tr.CloseIdleConnections)
	return &http.Client{Transport: tr}
}

// fetch gets the hub's session list over the socket at path.
func fetch(t *testing.T, path string) []feed.Event {
	t.Helper()
	resp, err := unixClient(t, path).Get(hubURL + "/sessions")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	var l hub.List
	if err := json.NewDecoder(resp.Body).Decode(&l); err != nil {
		t.Fatal(err)
	}
	return l.Sessions
}

// watchHub follows the hub over the socket at path and returns its lines.
func watchHub(t *testing.T, path string) <-chan []feed.Event {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, hubURL+"/sessions/watch", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := unixClient(t, path).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cancel()
		_ = resp.Body.Close()
	})
	lines := make(chan []feed.Event, 100)
	go func() {
		sc := bufio.NewScanner(resp.Body)
		for sc.Scan() {
			var l hub.List
			if err := json.Unmarshal(sc.Bytes(), &l); err != nil {
				t.Errorf("line %q: %v", sc.Text(), err)
				return
			}
			lines <- l.Sessions
		}
	}()
	return lines
}

func statuses(evs []feed.Event) string {
	var b strings.Builder
	for _, ev := range evs {
		fmt.Fprintf(&b, "%s=%s ", ev.SessionID, ev.Status)
	}
	return strings.TrimSpace(b.String())
}

func working(id string) session.Session {
	return session.Session{ID: id, Agent: "fake", Status: session.StatusWorking, StatusFacts: []session.Fact{{Text: "Busy (registry)"}}, Live: true}
}

// The hub's socket has mode 0600 in a directory with mode 0700, also when the
// directory was there with a wider mode (requirement "Only the user's own
// account can reach the hub", scenario "Private socket").
func TestHubSocketModes(t *testing.T) {
	runtime := t.TempDir()
	sock := HubSocket(runtime)
	if err := os.Mkdir(filepath.Dir(sock), 0o755); err != nil {
		t.Fatal(err)
	}
	src := &fakeSource{}
	src.set(working("s1"))
	events, _ := runDaemon(t, src, withHub(t, sock))
	receive(t, events, "snapshot line")

	info, err := os.Lstat(sock)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Type() != fs.ModeSocket || info.Mode().Perm() != hubSocketPerm {
		t.Errorf("socket mode %s, want a socket with %s", info.Mode(), hubSocketPerm)
	}
	dir, err := os.Stat(filepath.Dir(sock))
	if err != nil {
		t.Fatal(err)
	}
	if dir.Mode().Perm() != hubDirPerm {
		t.Errorf("directory mode %s, want %s", dir.Mode().Perm(), hubDirPerm)
	}
	if got := statuses(fetch(t, sock)); got != "s1=working" {
		t.Errorf("hub serves %q", got)
	}
}

// A socket file left by a killed daemon is replaced (scenario "Socket file
// left behind").
func TestHubReplacesLeftoverSocket(t *testing.T) {
	sock := HubSocket(t.TempDir())
	if err := os.MkdirAll(filepath.Dir(sock), hubDirPerm); err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	ln.(*net.UnixListener).SetUnlinkOnClose(false) // as a killed process leaves it
	if err := ln.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(sock); err != nil {
		t.Fatalf("no leftover socket file: %v", err)
	}

	src := &fakeSource{}
	src.set(working("s1"))
	events, _ := runDaemon(t, src, withHub(t, sock))
	receive(t, events, "snapshot line")
	if got := statuses(fetch(t, sock)); got != "s1=working" {
		t.Errorf("hub serves %q", got)
	}
}

// logBuffer collects log lines for a test to read while the daemon runs.
type logBuffer struct {
	mu sync.Mutex
	b  strings.Builder
}

func (l *logBuffer) logf(format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	fmt.Fprintf(&l.b, format+"\n", args...)
}

func (l *logBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

// Without XDG_RUNTIME_DIR the hub is off, the daemon says so and still writes
// the feed (scenario "No runtime directory").
func TestHubOffWithoutRuntimeDir(t *testing.T) {
	if got := HubSocket(""); got != "" {
		t.Fatalf("HubSocket(\"\") = %q, want no socket", got)
	}
	var logs logBuffer
	src := &fakeSource{}
	src.set(working("s1"))
	events, _ := runDaemon(t, src, withHub(t, ""), func(c *Config) { c.Logf = logs.logf })
	if ev := receive(t, events, "snapshot line"); ev.SessionID != "s1" {
		t.Errorf("first line %+v, want the snapshot of s1", ev)
	}
	if !strings.Contains(logs.String(), "hub is off") {
		t.Errorf("log %q does not say that the hub is off", logs.String())
	}
}

// The hub gets a list after a snapshot that wrote an event or dropped a
// session, and none after a rescan without changes (requirement "Clients can
// follow changes").
func TestHubPublishesOnlyOnChange(t *testing.T) {
	sock := HubSocket(t.TempDir())
	src := &fakeSource{}
	src.set(working("s1"), working("s2"))
	events, _ := runDaemon(t, src, withHub(t, sock))
	receive(t, events, "snapshot line")
	lines := watchHub(t, sock)
	if got := statuses(receive(t, lines, "first list")); got != "s1=working s2=working" {
		t.Fatalf("first list %q", got)
	}
	select {
	case l := <-lines:
		t.Fatalf("a list without a change: %q", statuses(l))
	case <-time.After(3 * testRescan):
	}

	idle := working("s2")
	idle.Status, idle.StatusFacts = session.StatusIdle, []session.Fact{{Text: "Idle (registry)"}}
	src.set(working("s1"), idle)
	if got := statuses(receive(t, lines, "list after the change")); got != "s1=working s2=idle" {
		t.Errorf("list after the change %q", got)
	}
	gone := idle
	gone.Status, gone.StatusFacts, gone.Live = session.StatusExited, []session.Fact{{Text: "Process 1 is not live (registry)"}}, false
	src.set(working("s1"), gone)
	if got := statuses(receive(t, lines, "list after the exit")); got != "s1=working s2=exited" {
		t.Errorf("list after the exit %q", got)
	}
	src.set(working("s1")) // the retention window passed: no event, but s2 leaves
	if got := statuses(receive(t, lines, "list after s2 left")); got != "s1=working" {
		t.Errorf("list after s2 left %q", got)
	}
}

// The hub is updated before the feed is written, so a reader of stdout that
// has stalled does not hold it back.
func TestHubUpdatedWhileStdoutStalls(t *testing.T) {
	sock, db := HubSocket(t.TempDir()), hubdb.Path(t.TempDir(), "")
	src := &fakeSource{}
	src.set(working("s1"))
	_, stdout := io.Pipe() // never read
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- Run(ctx, Config{
			Sources: []session.Source{src}, Out: stdout, Machine: "test", Now: time.Now, Logf: t.Logf,
			HookAddr: "127.0.0.1:0", HubSocket: sock, HubDB: db, Coalesce: testCoalesce, Rescan: testRescan,
		})
	}()
	// The socket exists once Run listens; until then a fetch is refused.
	for deadline := time.Now().Add(wait); ; time.Sleep(testCoalesce) {
		if _, err := os.Lstat(sock); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("no hub socket within %s", wait)
		}
	}
	if got := statuses(fetch(t, sock)); got != "s1=working" {
		t.Errorf("hub serves %q while stdout stalls", got)
	}
	cancel()
	if err := receive(t, done, "Run's result"); err != nil {
		t.Errorf("Run: %v", err)
	}
}
