package hub_test

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/hub"
	"github.com/aphelion-labs/aphelion/internal/tickets"
)

const (
	// wait bounds how long a test waits for something that should happen.
	wait = 5 * time.Second
	// quiet is how long a test waits to see that nothing happens.
	quiet = 200 * time.Millisecond
	// goldenDir holds the feed's golden fixtures (requirement "Sessions are
	// served as unchanged feed events").
	goldenDir = "../../testdata/feed/claude-code"
	// bigList is the size of one list in the slow-client test, and lists how
	// many are published while the client does not read: together several
	// times what the loopback socket's buffers held on Linux (about 45 such
	// lists). design.md, "Measurements", used lists of 100 KB.
	bigList = 100 << 10
	lists   = 200
)

func event(id, status string) feed.Event {
	return feed.Event{Schema: feed.Schema, Machine: "m", Type: feed.TypeUpdated, Agent: "test-agent", SessionID: id, Status: status}
}

func publish(t *testing.T, h *hub.Hub, evs ...feed.Event) {
	t.Helper()
	if err := h.Publish(evs); err != nil {
		t.Fatal(err)
	}
}

func serve(t *testing.T) (*hub.Hub, string) {
	t.Helper()
	h := hub.New(tickets.New(tickets.Options{}), nil, nil) // no database: these tests make no project or knowledge call
	srv := httptest.NewServer(h.Handler())
	t.Cleanup(srv.Close)
	return h, srv.URL
}

func get(t *testing.T, url string) []byte {
	t.Helper()
	resp, err := http.Get(url + "/sessions")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /sessions: %s", resp.Status)
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func decode(t *testing.T, b []byte) []feed.Event {
	t.Helper()
	var l hub.List
	if err := json.Unmarshal(b, &l); err != nil {
		t.Fatalf("%q: %v", b, err)
	}
	return l.Sessions
}

func ids(evs []feed.Event) []string {
	var out []string
	for _, ev := range evs {
		out = append(out, ev.SessionID+"="+ev.Status)
	}
	return out
}

// follow opens GET /sessions/watch and returns its lines as they arrive. The
// channel is unbuffered: while the test does not receive, the client stops
// reading from the connection.
func follow(t *testing.T, url string) <-chan []byte {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url+"/sessions/watch", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cancel()
		_ = resp.Body.Close()
	})
	lines := make(chan []byte)
	go func() {
		defer close(lines)
		r := bufio.NewReader(resp.Body)
		for {
			b, err := r.ReadBytes('\n')
			if err != nil {
				return
			}
			select {
			case lines <- b:
			case <-ctx.Done():
				return
			}
		}
	}()
	return lines
}

func recv(t *testing.T, lines <-chan []byte) []byte {
	t.Helper()
	select {
	case b, ok := <-lines:
		if !ok {
			t.Fatal("watch ended")
		}
		return b
	case <-time.After(wait):
		t.Fatalf("no line within %s", wait)
		return nil
	}
}

func line(t *testing.T, lines <-chan []byte) []feed.Event {
	t.Helper()
	return decode(t, recv(t, lines))
}

func noLine(t *testing.T, lines <-chan []byte) {
	t.Helper()
	select {
	case b := <-lines:
		t.Fatalf("a line without a change: %q", b)
	case <-time.After(quiet):
	}
}

// A fetch returns every session (requirement "Clients can fetch every
// session", scenario "Fetch").
func TestFetch(t *testing.T) {
	h, url := serve(t)
	publish(t, h, event("a", "idle"), event("b", "working"), event("c", "exited"))
	if got := ids(decode(t, get(t, url))); !reflect.DeepEqual(got, []string{"a=idle", "b=working", "c=exited"}) {
		t.Errorf("sessions %v", got)
	}
}

// With no sessions the answer is an empty list, not null (scenario "No
// sessions").
func TestFetchEmpty(t *testing.T) {
	h, url := serve(t)
	publish(t, h)
	if got := strings.TrimSpace(string(get(t, url))); got != `{"sessions":[]}` {
		t.Errorf("answer %s, want an empty list", got)
	}
}

// A fetch before the first list is answered once it is published (scenario
// "Before the first snapshot").
func TestFetchBeforeFirstList(t *testing.T) {
	h, url := serve(t)
	got := make(chan []byte, 1)
	go func() { got <- get(t, url) }()
	select {
	case b := <-got:
		t.Fatalf("answered before the first list: %q", b)
	case <-time.After(quiet):
	}
	publish(t, h, event("a", "idle"))
	select {
	case b := <-got:
		if s := ids(decode(t, b)); !reflect.DeepEqual(s, []string{"a=idle"}) {
			t.Errorf("sessions %v", s)
		}
	case <-time.After(wait):
		t.Fatalf("no answer within %s of the first list", wait)
	}
}

// A request that waits for the first list ends when the client goes away.
func TestFetchBeforeFirstListCancelled(t *testing.T) {
	h := hub.New(tickets.New(tickets.Options{}), nil, nil)
	ctx, cancel := context.WithCancel(context.Background())
	req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/sessions", nil)
	done := make(chan struct{})
	go func() {
		h.Handler().ServeHTTP(httptest.NewRecorder(), req)
		close(done)
	}()
	cancel()
	select {
	case <-done:
	case <-time.After(wait):
		t.Fatalf("handler still waiting %s after the client left", wait)
	}
}

// A follower gets the list at once, a line per change, and nothing while
// nothing changes; a session that leaves is gone from the next line
// (requirement "Clients can follow changes").
func TestWatchLinePerChange(t *testing.T) {
	h, url := serve(t)
	lines := follow(t, url)
	noLine(t, lines) // nothing before the first list
	publish(t, h, event("a", "working"), event("b", "exited"))
	if got := ids(line(t, lines)); !reflect.DeepEqual(got, []string{"a=working", "b=exited"}) {
		t.Fatalf("first line %v", got)
	}
	noLine(t, lines)
	publish(t, h, event("a", "waiting: question"), event("b", "exited"))
	if got := ids(line(t, lines)); !reflect.DeepEqual(got, []string{"a=waiting: question", "b=exited"}) {
		t.Fatalf("line after the change %v", got)
	}
	publish(t, h, event("a", "waiting: question"))
	if got := ids(line(t, lines)); !reflect.DeepEqual(got, []string{"a=waiting: question"}) {
		t.Fatalf("line after b left %v", got)
	}
	noLine(t, lines)
}

// A follower that connects after the first list gets the current list at
// once.
func TestWatchStartsWithCurrentList(t *testing.T) {
	h, url := serve(t)
	publish(t, h, event("a", "idle"))
	if got := ids(line(t, follow(t, url))); !reflect.DeepEqual(got, []string{"a=idle"}) {
		t.Errorf("first line %v", got)
	}
}

// numbered is list n of the slow-client test, padded to bigList bytes.
func numbered(n int) feed.Event {
	ev := event("a", "working")
	ev.Raw = map[string]any{"n": n, "pad": strings.Repeat("x", bigList)}
	return ev
}

// number is the n of a numbered list, or -1 if b is not one.
func number(b []byte) int {
	var l hub.List
	if json.Unmarshal(b, &l) != nil || len(l.Sessions) != 1 {
		return -1
	}
	n, ok := l.Sessions[0].Raw["n"].(float64)
	if !ok {
		return -1
	}
	return int(n)
}

// A client that stops reading delays neither publishing nor another client,
// and reads the newest list next (requirement "A slow client gets the newest
// list").
func TestSlowClientGetsNewestList(t *testing.T) {
	h, url := serve(t)
	publish(t, h, numbered(0))
	slow, other := follow(t, url), follow(t, url)
	// The slow client reads its first line and then stops reading until
	// every list is published.
	if n := number(recv(t, slow)); n != 0 {
		t.Fatalf("slow client's first list %d", n)
	}
	// The other client reads all the time.
	otherGotNewest := make(chan struct{})
	go func() {
		for b := range other {
			if number(b) == lists {
				close(otherGotNewest)
				return
			}
		}
	}()

	published := make(chan struct{})
	go func() {
		defer close(published)
		for n := 1; n <= lists; n++ {
			if err := h.Publish([]feed.Event{numbered(n)}); err != nil {
				t.Error(err)
				return
			}
		}
	}()
	select {
	case <-published:
	case <-time.After(wait):
		t.Fatalf("publishing %d lists took over %s: it waited for a client", lists, wait)
	}
	select {
	case <-otherGotNewest:
	case <-time.After(wait):
		t.Fatalf("the other client did not get list %d within %s", lists, wait)
	}

	// The slow client reads again and ends on the newest list, having
	// skipped some of the ones in between.
	read := 0
	for last := 0; last != lists; read++ {
		last = number(recv(t, slow))
	}
	if read >= lists {
		t.Errorf("slow client read %d lists, want fewer than %d", read, lists)
	}
	noLine(t, slow)
}

// Every golden fixture is served with the same fields and values (requirement
// "Sessions are served as unchanged feed events", scenario "Golden fixtures").
func TestGoldenFixturesUnchanged(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(goldenDir, "*.ndjson"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no golden fixtures in %s: %v", goldenDir, err)
	}
	for _, f := range files {
		t.Run(filepath.Base(f), func(t *testing.T) {
			data, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			var evs []feed.Event
			var want []any
			for l := range strings.SplitSeq(strings.TrimSpace(string(data)), "\n") {
				var ev feed.Event
				var m any
				if err := json.Unmarshal([]byte(l), &ev); err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal([]byte(l), &m); err != nil {
					t.Fatal(err)
				}
				evs, want = append(evs, ev), append(want, m)
			}
			h, url := serve(t)
			publish(t, h, evs...)
			assertSessions(t, get(t, url), want)
		})
	}
}

// Keys and nesting under raw that the hub has never seen are served as they
// are (scenario "Unknown raw content").
func TestUnknownRawUnchanged(t *testing.T) {
	const raw = `{"never_seen":{"deep":[1,"two",{"three":null,"four":[true,false]}],"empty":{}},"unicode":"süß ✓","big":12345678901234}`
	ev := event("a", "idle")
	if err := json.Unmarshal([]byte(raw), &ev.Raw); err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(ev)
	if err != nil {
		t.Fatal(err)
	}
	var want any
	if err := json.Unmarshal(b, &want); err != nil {
		t.Fatal(err)
	}
	h, url := serve(t)
	publish(t, h, ev)
	assertSessions(t, get(t, url), []any{want})
}

// assertSessions compares the answer's sessions with want as generic JSON,
// so every field and value counts, including ones feed.Event does not name.
func assertSessions(t *testing.T, body []byte, want []any) {
	t.Helper()
	var got struct {
		Sessions []any `json:"sessions"`
	}
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Sessions, want) {
		t.Errorf("served\n%v\nwant\n%v", got.Sessions, want)
	}
}
