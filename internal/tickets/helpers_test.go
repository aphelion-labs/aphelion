package tickets

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// wait bounds how long a test waits in real time for something that should
// happen at once; it only turns a hang into a failure.
const wait = 5 * time.Second

// testBase is GitHub's address in tests. The fake transport sends every host
// to the fake server, so go-gh treats api.github.com as GitHub and adds the
// token.
const testBase = "http://api.github.com"

const testToken = "gho_testtoken0123456789"

var start = time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)

// fakeClock is a Clock that moves only when Advance is called.
type fakeClock struct {
	mu     sync.Mutex
	now    time.Time
	timers []*fakeTimer
}

type fakeTimer struct {
	c    *fakeClock
	at   time.Time
	f    func()
	done bool
}

func newFakeClock() *fakeClock { return &fakeClock{now: start} }

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) AfterFunc(d time.Duration, f func()) Timer {
	c.mu.Lock()
	defer c.mu.Unlock()
	t := &fakeTimer{c: c, at: c.now.Add(d), f: f}
	if d <= 0 {
		t.done = true
		go f()
		return t
	}
	c.timers = append(c.timers, t)
	return t
}

func (t *fakeTimer) Stop() bool {
	t.c.mu.Lock()
	defer t.c.mu.Unlock()
	was := !t.done
	t.done = true
	return was
}

// Advance moves the clock and calls, in order, the timers that fall due.
func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	c.now = c.now.Add(d)
	var due []*fakeTimer
	var rest []*fakeTimer
	for _, t := range c.timers {
		switch {
		case t.done:
		case !t.at.After(c.now):
			t.done = true
			due = append(due, t)
		default:
			rest = append(rest, t)
		}
	}
	c.timers = rest
	c.mu.Unlock()
	slices.SortFunc(due, func(a, b *fakeTimer) int { return a.at.Compare(b.at) })
	for _, t := range due {
		t.f()
	}
}

// fakeIssue and fakePull describe GitHub's state for the fake server.
type fakeIssue struct {
	Number int
	Title  string
	Labels []string
}

type fakePull struct {
	Number   int
	Title    string
	Head     string // head branch
	SHA      string // head commit
	HeadRepo string // "" for the same repository, "-" for a deleted fork, else a fork's full name
	Base     string // target branch; "" for the default branch, main
	Body     string // the text-only form of the body
	HTMLBody string // the body with hidden comments, as GitHub's raw form holds it
	Draft    bool
}

type fakeRun struct {
	Name, Status string
	Conclusion   *string
}

type fakeRepo struct {
	full     string // owner/name as GitHub spells it
	issues   []fakeIssue
	pulls    []fakePull
	runs     map[string][]fakeRun // by commit
	pageSize int                  // entries per page; 0 for one page
}

type fakeReq struct {
	Method, Host, URI, IfNoneMatch, Accept, Auth string
}

// fakeGitHub is a test server that answers like GitHub's REST API for the
// repositories it holds, with ETags, 304s and Link headers.
type fakeGitHub struct {
	t   *testing.T
	srv *httptest.Server

	mu      sync.Mutex
	repos   map[string]*fakeRepo // by lower-case owner/name
	reqs    []fakeReq
	open    int
	maxOpen int
	// hook, when set, sees each request first; it returns true when it has
	// answered it.
	hook func(w http.ResponseWriter, r *http.Request) bool
}

func newFakeGitHub(t *testing.T) *fakeGitHub {
	t.Helper()
	g := &fakeGitHub{t: t, repos: map[string]*fakeRepo{}}
	g.srv = httptest.NewServer(http.HandlerFunc(g.serve))
	t.Cleanup(g.srv.Close)
	return g
}

// transport sends a request for any host to the fake server.
func (g *fakeGitHub) transport() http.RoundTripper {
	addr := g.srv.Listener.Addr().String()
	tr := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, "tcp", addr)
	}}
	g.t.Cleanup(tr.CloseIdleConnections)
	return tr
}

// set changes repository full on GitHub, adding it if new, under the
// server's lock.
func (g *fakeGitHub) set(full string, f func(r *fakeRepo)) {
	g.mu.Lock()
	defer g.mu.Unlock()
	key := strings.ToLower(full)
	if g.repos[key] == nil {
		g.repos[key] = &fakeRepo{full: full, runs: map[string][]fakeRun{}}
	}
	f(g.repos[key])
}

func (g *fakeGitHub) setHook(h func(w http.ResponseWriter, r *http.Request) bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.hook = h
}

func (g *fakeGitHub) requests() []fakeReq {
	g.mu.Lock()
	defer g.mu.Unlock()
	return slices.Clone(g.reqs)
}

func (g *fakeGitHub) count() int { return len(g.requests()) }

func (g *fakeGitHub) serve(w http.ResponseWriter, r *http.Request) {
	g.mu.Lock()
	g.reqs = append(g.reqs, fakeReq{
		Method: r.Method, Host: r.Host, URI: r.URL.RequestURI(),
		IfNoneMatch: r.Header.Get("If-None-Match"), Accept: r.Header.Get("Accept"), Auth: r.Header.Get("Authorization"),
	})
	g.open++
	g.maxOpen = max(g.maxOpen, g.open)
	hook := g.hook
	g.mu.Unlock()
	defer func() {
		g.mu.Lock()
		g.open--
		g.mu.Unlock()
	}()
	if hook != nil && hook(w, r) {
		return
	}
	g.mu.Lock()
	status, header, body := g.answer(r)
	g.mu.Unlock()
	for k, v := range header {
		w.Header()[k] = v
	}
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

// answer builds GitHub's answer to r; the caller holds g.mu.
func (g *fakeGitHub) answer(r *http.Request) (int, http.Header, []byte) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	h := http.Header{}
	if len(parts) < 4 || parts[0] != "repos" {
		return http.StatusNotFound, h, []byte(`{"message":"Not Found"}`)
	}
	repo := g.repos[strings.ToLower(parts[1]+"/"+parts[2])]
	if repo == nil {
		return http.StatusNotFound, h, []byte(`{"message":"Not Found"}`)
	}
	var items []any
	wrap := false
	switch {
	case len(parts) == 4 && parts[3] == "issues":
		items = repo.issueList()
	case len(parts) == 4 && parts[3] == "pulls":
		items = repo.pullList()
	case len(parts) == 6 && parts[3] == "commits" && parts[5] == "check-runs":
		for _, run := range repo.runs[parts[4]] {
			items = append(items, map[string]any{"name": run.Name, "status": run.Status, "conclusion": run.Conclusion})
		}
		wrap = true
	default:
		return http.StatusNotFound, h, []byte(`{"message":"Not Found"}`)
	}
	pageNo := 1
	if p := r.URL.Query().Get("page"); p != "" {
		pageNo, _ = strconv.Atoi(p)
	}
	if repo.pageSize > 0 {
		from := min((pageNo-1)*repo.pageSize, len(items))
		to := min(from+repo.pageSize, len(items))
		if to < len(items) {
			q := r.URL.Query()
			q.Set("page", strconv.Itoa(pageNo+1))
			next := "http://" + r.Host + r.URL.Path + "?" + q.Encode()
			h.Set("Link", fmt.Sprintf(`<%s>; rel="next", <%s>; rel="last"`, next, next))
		}
		items = items[from:to]
	}
	if items == nil {
		items = []any{}
	}
	var v any = items
	if wrap {
		v = map[string]any{"total_count": len(items), "check_runs": items}
	}
	body, err := json.Marshal(v)
	if err != nil {
		g.t.Errorf("fake GitHub: %v", err)
	}
	sum := sha256.Sum256(append([]byte(r.Header.Get("Accept")), body...))
	etag := `"` + hex.EncodeToString(sum[:8]) + `"`
	h.Set("ETag", etag)
	h.Set("Content-Type", "application/json; charset=utf-8")
	if r.Header.Get("If-None-Match") == etag {
		return http.StatusNotModified, h, nil
	}
	return http.StatusOK, h, body
}

func (r *fakeRepo) issueList() []any {
	var items []any
	for _, is := range r.issues {
		items = append(items, r.issueJSON(is.Number, is.Title, is.Labels, "issues"))
	}
	for _, p := range r.pulls {
		m := r.issueJSON(p.Number, p.Title, nil, "pull")
		m["pull_request"] = map[string]any{"url": "https://api.github.com/repos/" + r.full + "/pulls/" + strconv.Itoa(p.Number)}
		items = append(items, m)
	}
	slices.SortFunc(items, func(a, b any) int {
		return b.(map[string]any)["number"].(int) - a.(map[string]any)["number"].(int)
	})
	return items
}

func (r *fakeRepo) issueJSON(n int, title string, labels []string, kind string) map[string]any {
	ls := []any{}
	for _, l := range labels {
		ls = append(ls, map[string]any{"name": l})
	}
	return map[string]any{
		"number": n, "title": title, "state": "open", "labels": ls,
		"html_url":   "https://github.com/" + r.full + "/" + kind + "/" + strconv.Itoa(n),
		"updated_at": start.Add(-time.Duration(n) * time.Minute).Format(time.RFC3339),
	}
}

func (r *fakeRepo) pullList() []any {
	var items []any
	for _, p := range r.pulls {
		m := r.issueJSON(p.Number, p.Title, nil, "pull")
		base := map[string]any{"full_name": r.full, "default_branch": "main"}
		var head any = base
		switch p.HeadRepo {
		case "":
		case "-":
			head = nil
		default:
			head = map[string]any{"full_name": p.HeadRepo, "default_branch": "main"}
		}
		m["draft"] = p.Draft
		m["body_text"] = p.Body
		m["body"] = p.HTMLBody
		m["head"] = map[string]any{"ref": p.Head, "sha": p.SHA, "repo": head}
		m["base"] = map[string]any{"ref": cmpOr(p.Base, "main"), "repo": base}
		items = append(items, m)
	}
	return items
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// harness is a Service with a fake GitHub, a fake clock, a fake token and
// fake origins.
type harness struct {
	t   *testing.T
	gh  *fakeGitHub
	clk *fakeClock
	svc *Service

	mu      sync.Mutex
	token   string
	origins map[string]string // folder → origin address
	lookups []string          // folders looked up
	tries   int               // requests handed to the transport, answered or not
	// onLookup, when set, is called for each folder looked up, without a
	// lock; its error is the lookup's error.
	onLookup func(ctx context.Context, dir string) error
}

// countingTransport counts the requests it is handed.
type countingTransport struct {
	h    *harness
	next http.RoundTripper
}

func (c countingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	c.h.mu.Lock()
	c.h.tries++
	c.h.mu.Unlock()
	return c.next.RoundTrip(req)
}

func (h *harness) sent() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.tries
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	h := &harness{t: t, gh: newFakeGitHub(t), clk: newFakeClock(), token: testToken, origins: map[string]string{}}
	h.svc = New(Options{
		BaseURL:   testBase,
		Transport: countingTransport{h: h, next: h.gh.transport()},
		Token: func() string {
			h.mu.Lock()
			defer h.mu.Unlock()
			return h.token
		},
		Origin: func(ctx context.Context, dir string) (string, error) {
			h.mu.Lock()
			h.lookups = append(h.lookups, dir)
			addr, hook := h.origins[dir], h.onLookup
			h.mu.Unlock()
			if hook != nil {
				if err := hook(ctx, dir); err != nil {
					return "", err
				}
			}
			return addr, nil
		},
		Clock: h.clk,
	})
	return h
}

func (h *harness) setToken(tok string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.token = tok
}

func (h *harness) setOrigin(dir, addr string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.origins[dir] = addr
}

func (h *harness) setOnLookup(f func(ctx context.Context, dir string) error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.onLookup = f
}

func (h *harness) lookedUp() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return slices.Clone(h.lookups)
}

// session returns a session in dir on branch, with an id made of both.
func session(dir, branch string) Session {
	return Session{SessionID: dir + "@" + branch, Agent: "claude-code", Machine: "m1", CWD: dir, Branch: branch}
}

// fetch fetches and fails the test on an error.
func (h *harness) fetch() Answer {
	h.t.Helper()
	ctx, cancel := context.WithTimeout(h.t.Context(), wait)
	defer cancel()
	a, err := h.svc.Fetch(ctx)
	if err != nil {
		h.t.Fatalf("Fetch: %v", err)
	}
	return a
}

// next receives the next answer from a follow, failing after wait.
func next(t *testing.T, ch <-chan Answer) Answer {
	t.Helper()
	select {
	case a, ok := <-ch:
		if !ok {
			t.Fatal("the follow ended")
		}
		return a
	case <-time.After(wait):
		t.Fatal("no answer")
	}
	return Answer{}
}

// none fails if ch holds an answer now.
func none(t *testing.T, ch <-chan Answer) {
	t.Helper()
	select {
	case a := <-ch:
		t.Fatalf("unexpected answer %s", mustJSON(t, a))
	default:
	}
}

// eventually waits until cond holds.
func eventually(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(wait)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(time.Millisecond)
	}
}

// idle waits until no check runs and no rejoin is in progress.
func (h *harness) idle() {
	h.t.Helper()
	eventually(h.t, "the service to be idle", func() bool {
		h.svc.mu.Lock()
		defer h.svc.mu.Unlock()
		return h.svc.run == nil && !h.svc.rejoining
	})
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// ticket returns the ticket numbered n of repo, failing if it is not there.
func ticket(t *testing.T, a Answer, repo string, n int) Ticket {
	t.Helper()
	for _, tk := range a.Tickets {
		if tk.Repo == repo && tk.Number == n {
			return tk
		}
	}
	t.Fatalf("no ticket %s#%d in %s", repo, n, mustJSON(t, a))
	return Ticket{}
}

func numbers(a Answer) []int {
	var ns []int
	for _, tk := range a.Tickets {
		ns = append(ns, tk.Number)
	}
	return ns
}

func sessionIDs(tk Ticket) []string {
	var ids []string
	for _, s := range tk.Sessions {
		ids = append(ids, s.SessionID)
	}
	return ids
}

func strp(s string) *string { return &s }

const octo = "github.com/octo-org/octo-repo"

// octo sets up one session in /w/octo on branch in octo-org/octo-repo, and
// GitHub's state of that repository with f.
func (h *harness) octo(branch string, f func(r *fakeRepo)) {
	h.setOrigin("/w/octo", "git@github.com:octo-org/octo-repo.git")
	h.svc.SetSessions([]Session{session("/w/octo", branch)})
	h.gh.set("octo-org/octo-repo", f)
}

// octoSet changes GitHub's state of octo-org/octo-repo.
func (h *harness) octoSet(f func(r *fakeRepo)) { h.gh.set("octo-org/octo-repo", f) }
