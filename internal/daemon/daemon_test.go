package daemon

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/session"
)

// Test timings, short so the tests run fast; wait bounds how long a test
// waits for something that should happen.
const (
	testCoalesce = 100 * time.Millisecond
	testRescan   = 300 * time.Millisecond
	testLong     = time.Hour
	wait         = 5 * time.Second
)

// fakeSource lists the sessions a test sets and watches the paths it sets.
type fakeSource struct {
	mu       sync.Mutex
	sessions []session.Session
	paths    []string
}

func (f *fakeSource) Snapshot(time.Time) ([]session.Session, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.sessions), nil
}

func (f *fakeSource) WatchPaths() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.paths)
}

func (f *fakeSource) set(ss ...session.Session) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sessions = ss
}

func runWatcher(t *testing.T, src session.Source, coalesce, rescan time.Duration) <-chan []session.Session {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	snaps := make(chan []session.Session, 100)
	w := watcher{sources: []session.Source{src}, coalesce: coalesce, rescan: rescan, now: time.Now, logf: t.Logf}
	done := make(chan error, 1)
	go func() {
		done <- w.run(ctx, func(ss []session.Session, _ time.Time) error {
			snaps <- ss
			return nil
		})
	}()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Errorf("run: %v", err)
		}
	})
	return snaps
}

func receive[T any](t *testing.T, c <-chan T, what string) T {
	t.Helper()
	select {
	case v := <-c:
		return v
	case <-time.After(wait):
		t.Fatalf("no %s within %s", what, wait)
		var zero T
		return zero
	}
}

// A burst of writes within one coalescing window gives one snapshot
// (requirement "Changes are noticed from file events and a rescan").
func TestBurstGivesOneSnapshot(t *testing.T) {
	dir := t.TempDir()
	snaps := runWatcher(t, &fakeSource{paths: []string{dir}}, testCoalesce, testLong)
	receive(t, snaps, "first snapshot")

	f, err := os.Create(filepath.Join(dir, "transcript.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	for range 5 {
		if _, err := f.WriteString("{}\n"); err != nil {
			t.Fatal(err)
		}
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	receive(t, snaps, "snapshot after the burst")
	select {
	case <-snaps:
		t.Fatal("a second snapshot for one burst")
	case <-time.After(3 * testCoalesce):
	}
}

// The rescan takes snapshots without any file event.
func TestRescanWithoutFileEvents(t *testing.T) {
	snaps := runWatcher(t, &fakeSource{}, testLong, testRescan)
	receive(t, snaps, "first snapshot")
	receive(t, snaps, "rescan snapshot")
}

// A watch path that does not exist yet is watched once it exists, and a path
// the source no longer lists is no longer watched.
func TestSyncWatches(t *testing.T) {
	fsw, err := fsnotify.NewWatcher()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = fsw.Close() }()
	root := t.TempDir()
	later := filepath.Join(root, "later")

	syncWatches(fsw, []string{root, later})
	if got := fsw.WatchList(); !slices.Equal(got, []string{root}) {
		t.Fatalf("watching %v, want only %s", got, root)
	}
	if err := os.Mkdir(later, 0o700); err != nil {
		t.Fatal(err)
	}
	syncWatches(fsw, []string{root, later})
	if got := fsw.WatchList(); !slices.Contains(got, later) {
		t.Fatalf("watching %v, want %s too", got, later)
	}
	syncWatches(fsw, []string{later})
	if got := fsw.WatchList(); !slices.Equal(got, []string{later}) {
		t.Fatalf("watching %v, want only %s", got, later)
	}
}

// runDaemon runs Run over src on a free port, with each of set applied to
// its Config, and returns the feed lines.
func runDaemon(t *testing.T, src session.Source, set ...func(*Config)) (<-chan feed.Event, context.CancelFunc) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	pr, pw := io.Pipe()
	c := Config{
		Sources: []session.Source{src}, Out: pw, Machine: "test", Now: time.Now, Logf: t.Logf,
		HookAddr: "127.0.0.1:0", Coalesce: testCoalesce, Rescan: testRescan,
	}
	for _, f := range set {
		f(&c)
	}
	done := make(chan error, 1)
	go func() {
		done <- Run(ctx, c)
		_ = pw.Close()
	}()
	events := make(chan feed.Event, 100)
	go func() {
		sc := bufio.NewScanner(pr)
		for sc.Scan() {
			var ev feed.Event
			if err := json.Unmarshal(sc.Bytes(), &ev); err != nil {
				t.Errorf("line %q: %v", sc.Text(), err)
			}
			events <- ev
		}
	}()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Errorf("Run: %v", err)
		}
	})
	return events, cancel
}

// A process killed with its registry file left behind causes no file event;
// the rescan notices it and the daemon writes ended within one rescan
// interval (requirement "Changes are noticed from file events and a rescan").
func TestKilledProcessEndsWithinOneRescan(t *testing.T) {
	live := session.Session{ID: "s1", Agent: "fake", Status: session.StatusWorking, StatusFacts: []session.Fact{{Text: "Busy (registry)"}}, Live: true}
	src := &fakeSource{paths: []string{t.TempDir()}}
	src.set(live)
	events, _ := runDaemon(t, src)
	if ev := receive(t, events, "snapshot line"); ev.Type != feed.TypeSnapshot || ev.SessionID != "s1" {
		t.Fatalf("first line %+v, want the snapshot of s1", ev)
	}

	dead := live
	dead.Status, dead.StatusFacts, dead.Live = session.StatusExited, []session.Fact{{Text: "Process 1 is not live (registry)"}}, false
	killed := time.Now()
	src.set(dead)
	ev := receive(t, events, "ended line")
	took := time.Since(killed)
	if ev.Type != feed.TypeEnded || ev.Status != session.StatusExited {
		t.Fatalf("line after the kill %+v, want ended with status exited", ev)
	}
	// Half an interval of slack for scheduling under -race.
	if limit := testRescan + testRescan/2; took > limit {
		t.Errorf("ended after %s, want within one rescan interval (%s)", took, testRescan)
	}
}

// A cancelled context stops the daemon cleanly.
func TestRunStopsOnCancel(t *testing.T) {
	src := &fakeSource{}
	src.set(session.Session{ID: "s1", Status: session.StatusIdle, StatusFacts: []session.Fact{{Text: "Idle (registry)"}}})
	events, cancel := runDaemon(t, src)
	receive(t, events, "snapshot line")
	cancel() // the cleanup checks that Run returned nil
}

// The daemon fails at once with a clear error when the hook address is taken.
func TestRunFailsWhenHookAddrInUse(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	err = Run(context.Background(), Config{
		Sources: []session.Source{&fakeSource{}}, Out: io.Discard, Now: time.Now, Logf: t.Logf,
		HookAddr: ln.Addr().String(), Coalesce: testCoalesce, Rescan: testRescan,
	})
	if err == nil || !strings.Contains(err.Error(), "hook listener") {
		t.Fatalf("Run on a taken address: %v, want a hook listener error", err)
	}
}

// receiverSource is a source that receives hooks for agent.
type receiverSource struct {
	fakeSource
	agent string
	got   chan string
}

func (r *receiverSource) Agent() string { return r.agent }

func (r *receiverSource) HookHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		b, _ := io.ReadAll(req.Body)
		r.got <- string(b)
		w.WriteHeader(http.StatusOK)
	})
}

// hookServer serves the hook routes of sources on a test listener, checking
// Host against the address it listens on, as Run does.
func hookServer(t *testing.T, sources ...session.Source) *httptest.Server {
	t.Helper()
	srv := httptest.NewUnstartedServer(nil)
	srv.Config.Handler = hookMux(srv.Listener.Addr().String(), sources)
	srv.Start()
	t.Cleanup(srv.Close)
	return srv
}

// Only a hook addressed to the listener's own address reaches its handler;
// any other Host gets a client error and nothing is recorded, even with a
// matching Origin (requirement "Hooks are accepted only at the receiver's own
// address", scenarios "DNS rebinding", "Host names localhost" and "Own
// address").
func TestHookHostMustBeListenerAddr(t *testing.T) {
	src := &receiverSource{agent: "claude-code", got: make(chan string, 1)}
	srv := hookServer(t, src)
	own := srv.Listener.Addr().String()
	_, port, err := net.SplitHostPort(own)
	if err != nil {
		t.Fatal(err)
	}
	const body = `{"session_id":"s1","hook_event_name":"Stop"}`
	for _, c := range []struct {
		host, origin string
		accepted     bool
	}{
		{"attacker.example:" + port, "http://attacker.example:" + port, false},
		{"localhost:" + port, "", false},
		{own, "", true},
	} {
		req, err := http.NewRequest(http.MethodPost, srv.URL+"/hooks/claude-code", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Host = c.host
		req.Header.Set("Content-Type", "application/json")
		if c.origin != "" {
			req.Header.Set("Origin", c.origin)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if c.accepted {
			if resp.StatusCode/100 != 2 {
				t.Errorf("Host %s: %d, want a 2xx", c.host, resp.StatusCode)
			}
			if got := receive(t, src.got, "hook body"); got != body {
				t.Errorf("Host %s: handler got %q, want %q", c.host, got, body)
			}
			continue
		}
		if resp.StatusCode/100 != 4 {
			t.Errorf("Host %s: %d, want a client error", c.host, resp.StatusCode)
		}
		// The handler records before it answers, so it would have sent by now.
		select {
		case got := <-src.got:
			t.Errorf("Host %s: handler got %q, want nothing", c.host, got)
		default:
		}
	}
}

// Each hook receiver is mounted at POST /hooks/<agent> (ADR 0014), and the
// answer is an empty 2xx (requirement "Hook receiver never makes a decision").
func TestHookRoute(t *testing.T) {
	src := &receiverSource{agent: "claude-code", got: make(chan string, 1)}
	srv := hookServer(t, src, &fakeSource{})

	body := `{"session_id":"s1","hook_event_name":"Stop"}`
	resp, err := http.Post(srv.URL+"/hooks/claude-code", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode/100 != 2 || len(b) != 0 {
		t.Errorf("POST /hooks/claude-code: %d %q, want an empty 2xx", resp.StatusCode, b)
	}
	if got := receive(t, src.got, "hook body"); got != body {
		t.Errorf("handler got %q, want %q", got, body)
	}

	for _, c := range []struct{ method, path string }{
		{http.MethodGet, "/hooks/claude-code"},
		{http.MethodPost, "/hooks/other"},
	} {
		req, _ := http.NewRequest(c.method, srv.URL+c.path, nil)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode/100 == 2 {
			t.Errorf("%s %s: %d, want an error", c.method, c.path, resp.StatusCode)
		}
	}
}
