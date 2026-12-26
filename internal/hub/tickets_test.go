package hub_test

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/hub"
	"github.com/aphelion-labs/aphelion/internal/tickets"
)

// t0 is the time of the tickets tests' clock until a test moves it.
var t0 = time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)

// setClock tells the time a test sets, and runs real timers.
type setClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *setClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *setClock) set(now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = now
}

func (c *setClock) AfterFunc(d time.Duration, f func()) tickets.Timer { return time.AfterFunc(d, f) }

// fakeGitHub answers like GitHub's REST API, with ETags and 304s, for
// octo-org/octo-repo, which has open issues 12 and 13 and open pull requests
// 19 and 21, and for octo-org/third, which has nothing open. Every other
// repository is 404.
type fakeGitHub struct {
	mu     sync.Mutex
	labels []string // of issue 12
	title  string   // of pull request 19
	reqs   int
}

func (g *fakeGitHub) setLabels(ls ...string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.labels = ls
}

func (g *fakeGitHub) count() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.reqs
}

func (g *fakeGitHub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	g.mu.Lock()
	g.reqs++
	body := g.body(r.URL.Path)
	g.mu.Unlock()
	if body == nil {
		w.WriteHeader(http.StatusNotFound)
		_, _ = io.WriteString(w, `{"message":"Not Found"}`)
		return
	}
	sum := sha256.Sum256(body)
	etag := `"` + hex.EncodeToString(sum[:8]) + `"`
	w.Header().Set("ETag", etag)
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	_, _ = w.Write(body)
}

// body is GitHub's answer for path, nil for 404; the caller holds g.mu.
func (g *fakeGitHub) body(path string) []byte {
	const octoAPI = "/repos/octo-org/octo-repo"
	repo := map[string]any{"full_name": "octo-org/octo-repo", "default_branch": "main"}
	issue := func(n int, title, kind string, labels []string) map[string]any {
		ls := []any{}
		for _, l := range labels {
			ls = append(ls, map[string]any{"name": l})
		}
		return map[string]any{
			"number": n, "title": title, "state": "open", "labels": ls,
			"html_url":   "https://github.com/octo-org/octo-repo/" + kind + "/" + jsonText(n),
			"updated_at": t0.Add(-time.Hour).Format(time.RFC3339),
		}
	}
	pull := func(n int, title, head, sha, text string) map[string]any {
		p := issue(n, title, "pull", nil)
		p["draft"] = n == 21
		p["body_text"] = text
		p["head"] = map[string]any{"ref": head, "sha": sha, "repo": repo}
		p["base"] = map[string]any{"ref": "main", "repo": repo}
		return p
	}
	var v any
	switch path {
	case octoAPI + "/issues":
		pr := issue(19, g.title, "pull", nil)
		pr["pull_request"] = map[string]any{}
		v = []any{issue(12, "Login times out", "issues", g.labels), issue(13, "Docs", "issues", nil), pr}
	case octoAPI + "/pulls":
		v = []any{pull(19, g.title, "login-timeout", "abc", "fixes #12"), pull(21, "Spike", "spike", "def", "")}
	case octoAPI + "/commits/abc/check-runs":
		v = map[string]any{"check_runs": []any{map[string]any{"name": "build", "status": "completed", "conclusion": "failure"}}}
	case octoAPI + "/commits/def/check-runs":
		v = map[string]any{"check_runs": []any{}}
	case "/repos/octo-org/third/issues", "/repos/octo-org/third/pulls":
		v = []any{}
	default:
		return nil
	}
	b, _ := json.Marshal(v)
	return b
}

func jsonText(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// origins are the git remotes of the tickets tests' session folders;
// /w/plain has none.
var origins = map[string]string{
	"/w/octo":  "git@github.com:octo-org/octo-repo.git",
	"/w/other": "https://github.com/octo-org/other",
	"/w/third": "https://github.com/Octo-Org/third.git",
}

// ticketsHub is a hub on a Unix socket whose tickets come from a fake GitHub.
type ticketsHub struct {
	*hub.Hub
	gh     *fakeGitHub
	clk    *setClock
	client *http.Client
}

func serveTickets(t *testing.T) *ticketsHub {
	t.Helper()
	gh := &fakeGitHub{labels: []string{"bug"}, title: "Raise the login timeout"}
	ghSrv := httptest.NewServer(gh)
	t.Cleanup(ghSrv.Close)
	clk := &setClock{now: t0}
	svc := tickets.New(tickets.Options{
		BaseURL:   "http://api.github.com", // go-gh sends the token only to github.com
		Transport: dialer(t, "tcp", ghSrv.Listener.Addr().String()),
		Token:     func() string { return "gho_test" },
		Origin: func(_ context.Context, dir string) (string, error) {
			if a, ok := origins[dir]; ok {
				return a, nil
			}
			return "", errors.New("no origin")
		},
		Clock: clk,
	})
	h := hub.New(svc)
	sock := filepath.Join(t.TempDir(), "hub.sock")
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: h.Handler()}
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(func() { _ = srv.Close() })
	return &ticketsHub{Hub: h, gh: gh, clk: clk, client: &http.Client{Transport: dialer(t, "unix", sock)}}
}

// dialer is a transport that sends every request to addr.
func dialer(t *testing.T, network, addr string) *http.Transport {
	t.Helper()
	tr := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, network, addr)
	}}
	t.Cleanup(tr.CloseIdleConnections)
	return tr
}

func sess(id, dir, branch string) feed.Event {
	ev := event(id, "working")
	ev.Agent, ev.CWD, ev.Branch = "claude-code", dir, branch
	return ev
}

func (h *ticketsHub) getTickets(t *testing.T) []byte {
	t.Helper()
	resp, err := h.client.Get("http://hub/tickets")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "application/json" {
		t.Fatalf("GET /tickets: %s, %s", resp.Status, resp.Header.Get("Content-Type"))
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// followTickets opens GET /tickets/watch and returns its lines as they
// arrive; while the test does not receive, the client stops reading.
func (h *ticketsHub) followTickets(t *testing.T) <-chan []byte {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://hub/tickets/watch", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := h.client.Do(req)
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

// sameJSON fails unless got and want hold the same JSON value, so every
// field counts and null differs from an empty list.
func sameJSON(t *testing.T, got []byte, want string) {
	t.Helper()
	var g, w any
	if err := json.Unmarshal(got, &g); err != nil {
		t.Fatalf("%q: %v", got, err)
	}
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatalf("want %q: %v", want, err)
	}
	if !reflect.DeepEqual(g, w) {
		t.Errorf("served\n%s\nwant\n%s", got, want)
	}
}

func answer(t *testing.T, b []byte) tickets.Answer {
	t.Helper()
	var a tickets.Answer
	if err := json.Unmarshal(b, &a); err != nil {
		t.Fatalf("%q: %v", b, err)
	}
	return a
}

func pull19Sessions(t *testing.T, a tickets.Answer) []string {
	t.Helper()
	for _, tk := range a.Tickets {
		if tk.Number == 19 {
			var ids []string
			for _, s := range tk.Sessions {
				ids = append(ids, s.SessionID)
			}
			return ids
		}
	}
	t.Fatalf("no pull request 19 in %+v", a)
	return nil
}

const s1JSON = `{"session_id":"s1","agent":"claude-code","machine":"m","cwd":"/w/octo","branch":"login-timeout"}`

// A fetch before the first snapshot is answered after it and a check, with
// every field of a repository, a problem, an issue and a pull request, and
// lists that are empty, not null (requirements "Clients can fetch the
// tickets" and "An answer holds the repositories and their tickets").
func TestTicketsFetch(t *testing.T) {
	h := serveTickets(t)
	got := make(chan []byte, 1)
	go func() { got <- h.getTickets(t) }()
	select {
	case b := <-got:
		t.Fatalf("answered before the first snapshot: %q", b)
	case <-time.After(quiet):
	}
	publish(t, h.Hub, sess("s1", "/w/octo", "login-timeout"), sess("s2", "/w/other", "main"), sess("s3", "/w/plain", "12-x"))
	var b []byte
	select {
	case b = <-got:
	case <-time.After(wait):
		t.Fatalf("no answer within %s of the first snapshot", wait)
	}
	sameJSON(t, b, `{
	  "repos": [
	    {"repo": "github.com/octo-org/octo-repo", "checked_at": "2026-12-25T10:00:00Z", "problem": null},
	    {"repo": "github.com/octo-org/other", "checked_at": null,
	     "problem": {"reason": "error", "text": "GitHub answered 404 Not Found", "retry_at": null}}
	  ],
	  "tickets": [
	    {"repo": "github.com/octo-org/octo-repo", "kind": "issue", "number": 12, "title": "Login times out",
	     "state": "open", "labels": ["bug"], "url": "https://github.com/octo-org/octo-repo/issues/12",
	     "updated_at": "2026-12-25T09:00:00Z", "sessions": [`+s1JSON+`]},
	    {"repo": "github.com/octo-org/octo-repo", "kind": "issue", "number": 13, "title": "Docs",
	     "state": "open", "labels": [], "url": "https://github.com/octo-org/octo-repo/issues/13",
	     "updated_at": "2026-12-25T09:00:00Z", "sessions": []},
	    {"repo": "github.com/octo-org/octo-repo", "kind": "pull", "number": 19, "title": "Raise the login timeout",
	     "state": "open", "labels": [], "url": "https://github.com/octo-org/octo-repo/pull/19",
	     "updated_at": "2026-12-25T09:00:00Z", "draft": false, "head_branch": "login-timeout", "issues": [12],
	     "check_runs": [{"name": "build", "status": "completed", "conclusion": "failure"}],
	     "sessions": [`+s1JSON+`]},
	    {"repo": "github.com/octo-org/octo-repo", "kind": "pull", "number": 21, "title": "Spike",
	     "state": "open", "labels": [], "url": "https://github.com/octo-org/octo-repo/pull/21",
	     "updated_at": "2026-12-25T09:00:00Z", "draft": true, "head_branch": "spike", "issues": [],
	     "check_runs": [], "sessions": []}
	  ]
	}`)
}

// With sessions only in folders without a repository on GitHub the answer is
// two empty lists, and nothing is sent to GitHub (scenario "A folder without
// git").
func TestTicketsFetchNothingToCheck(t *testing.T) {
	h := serveTickets(t)
	publish(t, h.Hub, sess("s1", "/w/plain", "main"))
	if got := strings.TrimSpace(string(h.getTickets(t))); got != `{"repos":[],"tickets":[]}` {
		t.Errorf("answer %s, want two empty lists", got)
	}
	if n := h.gh.count(); n != 0 {
		t.Errorf("%d requests to GitHub, want none", n)
	}
}

// A follower gets a line after every change of the answer and none while
// nothing changes (requirements "Clients can follow the tickets" and "Checks
// repeat while a client follows").
func TestTicketsWatch(t *testing.T) {
	h := serveTickets(t)
	publish(t, h.Hub, sess("s1", "/w/octo", "main"))
	lines := h.followTickets(t)
	first := answer(t, recv(t, lines))
	if len(first.Repos) != 1 || !first.Repos[0].CheckedAt.Equal(t0) {
		t.Fatalf("first line %+v, want octo-repo checked at %s", first.Repos, t0)
	}
	noLine(t, lines)

	// A check that changes only checked_at.
	t1 := t0.Add(time.Minute)
	h.clk.set(t1)
	h.getTickets(t)
	want := first
	want.Repos = []tickets.Repo{{Repo: first.Repos[0].Repo, CheckedAt: &t1}}
	sameJSON(t, recv(t, lines), jsonText(want))

	// A label changes on GitHub.
	h.gh.setLabels("bug", "help wanted")
	h.getTickets(t)
	if a := answer(t, recv(t, lines)); !reflect.DeepEqual(a.Tickets[0].Labels, []string{"bug", "help wanted"}) {
		t.Errorf("labels of issue 12 after the change %v", a.Tickets[0].Labels)
	}

	// A session starts on the branch of pull request 19: a line without a
	// request, with the old checked_at.
	sent := h.gh.count()
	publish(t, h.Hub, sess("s1", "/w/octo", "main"), sess("s2", "/w/octo", "login-timeout"))
	a := answer(t, recv(t, lines))
	if ids := pull19Sessions(t, a); !reflect.DeepEqual(ids, []string{"s2"}) || !a.Repos[0].CheckedAt.Equal(t1) {
		t.Errorf("pull request 19 sessions %v, checked_at %v; want [s2] and %s", ids, a.Repos[0].CheckedAt, t1)
	}
	if n := h.gh.count(); n != sent {
		t.Errorf("%d requests for a session change, want none", n-sent)
	}

	// A session in another repository starts a check at once.
	publish(t, h.Hub, sess("s1", "/w/octo", "main"), sess("s2", "/w/octo", "login-timeout"), sess("s3", "/w/third", "main"))
	a = answer(t, recv(t, lines))
	if len(a.Repos) != 2 || a.Repos[1].Repo != "github.com/octo-org/third" || a.Repos[1].Problem != nil {
		t.Errorf("repos after a session in third %+v", a.Repos)
	}
	if h.gh.count() == sent {
		t.Error("no request for the new repository")
	}
	noLine(t, lines)
}

// A follower that stops reading delays neither a session change nor
// another follower, and reads the newest answer next (requirement "A slow
// client gets the newest tickets").
func TestTicketsSlowFollower(t *testing.T) {
	h := serveTickets(t)
	h.gh.mu.Lock()
	h.gh.title = strings.Repeat("x", bigList) // every line is that large
	h.gh.mu.Unlock()
	worker := func(n int) feed.Event { return sess("s-"+jsonText(n), "/w/octo", "login-timeout") }
	number := func(b []byte) int {
		ids := pull19Sessions(t, answer(t, b))
		if len(ids) != 1 {
			return -1
		}
		var n int
		if err := json.Unmarshal([]byte(strings.TrimPrefix(ids[0], "s-")), &n); err != nil {
			return -1
		}
		return n
	}
	publish(t, h.Hub, worker(0))
	slow, other := h.followTickets(t), h.followTickets(t)
	if n := number(recv(t, slow)); n != 0 {
		t.Fatalf("slow client's first answer names worker %d", n)
	}
	if n := number(recv(t, other)); n != 0 {
		t.Fatalf("other client's first answer names worker %d", n)
	}
	sent := h.gh.count()
	otherGotNewest := make(chan struct{})
	go func() {
		for b := range other {
			var a tickets.Answer
			if json.Unmarshal(b, &a) == nil && len(a.Tickets) == 4 && len(a.Tickets[2].Sessions) == 1 &&
				a.Tickets[2].Sessions[0].SessionID == "s-"+jsonText(lists) {
				close(otherGotNewest)
				return
			}
		}
	}()

	published := make(chan struct{})
	go func() {
		defer close(published)
		for n := 1; n <= lists; n++ {
			if err := h.Publish([]feed.Event{worker(n)}); err != nil {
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
		t.Fatalf("the other client did not get worker %d within %s", lists, wait)
	}

	read := 0
	for last := 0; last != lists; read++ {
		last = number(recv(t, slow))
	}
	if read >= lists {
		t.Errorf("slow client read %d answers, want fewer than %d", read, lists)
	}
	noLine(t, slow)
	if n := h.gh.count(); n != sent {
		t.Errorf("%d requests to GitHub for session changes, want none", n-sent)
	}
}
