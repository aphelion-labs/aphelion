package tickets

import (
	"context"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// holdFirst holds the first request at the server until release is called
// or the request ends, then answers it as GitHub would.
func (g *fakeGitHub) holdFirst() (release func()) {
	gate := make(chan struct{})
	var held atomic.Bool
	g.setHook(func(_ http.ResponseWriter, r *http.Request) bool {
		if held.CompareAndSwap(false, true) {
			select {
			case <-gate:
			case <-r.Context().Done():
			}
		}
		return false
	})
	return func() { close(gate) }
}

func (h *harness) waiters() int {
	h.svc.mu.Lock()
	defer h.svc.mu.Unlock()
	return h.svc.waiters
}

func (h *harness) running() bool {
	h.svc.mu.Lock()
	defer h.svc.mu.Unlock()
	return h.svc.run != nil
}

// TestNoRequestWithoutClient: sessions alone send nothing and look nothing
// up (scenarios "Nobody has asked" and "Nobody asks for tickets").
func TestNoRequestWithoutClient(t *testing.T) {
	h := newHarness(t)
	h.octo("main", func(r *fakeRepo) { r.issues = []fakeIssue{{Number: 12}} })
	h.svc.SetSessions([]Session{session("/w/octo", "12-x"), session("/w/other", "main")})
	h.clk.Advance(10 * time.Minute)
	if n, l := h.sent(), h.lookedUp(); n != 0 || len(l) != 0 {
		t.Errorf("%d requests and lookups %v, want none", n, l)
	}
}

// TestTwoFetchesShareACheck: a second fetch during a check joins it
// (scenario "Two clients at once").
func TestTwoFetchesShareACheck(t *testing.T) {
	h := newHarness(t)
	h.octo("main", func(r *fakeRepo) { r.issues = []fakeIssue{{Number: 12}} })
	release := h.gh.holdFirst()
	answers := make(chan Answer, 2)
	for range 2 {
		go func() {
			a, err := h.svc.Fetch(t.Context())
			if err != nil {
				t.Error(err)
			}
			answers <- a
		}()
	}
	eventually(t, "both fetches to wait", func() bool { return h.waiters() == 2 && h.gh.count() == 1 })
	release()
	for range 2 {
		if a := <-answers; !slices.Equal(numbers(a), []int{12}) {
			t.Errorf("answer %s", mustJSON(t, a))
		}
	}
	if n := h.gh.count(); n != 2 {
		t.Errorf("%d requests, want the 2 of one check", n)
	}
}

// TestFetchAndFollowerShareACheck: a follower that starts during a fetch's
// check joins it and gets its result as its first line.
func TestFetchAndFollowerShareACheck(t *testing.T) {
	h := newHarness(t)
	h.octo("main", func(r *fakeRepo) { r.issues = []fakeIssue{{Number: 12}} })
	release := h.gh.holdFirst()
	fetched := make(chan Answer, 1)
	go func() {
		a, _ := h.svc.Fetch(t.Context())
		fetched <- a
	}()
	eventually(t, "the check to begin", func() bool { return h.gh.count() == 1 })
	ch := h.svc.Follow(t.Context())
	eventually(t, "the follower to join", func() bool {
		h.svc.mu.Lock()
		defer h.svc.mu.Unlock()
		return len(h.svc.followers) == 1
	})
	release()
	line := next(t, ch)
	if a := <-fetched; mustJSON(t, a) != mustJSON(t, line) {
		t.Errorf("fetch %s and follow %s differ", mustJSON(t, a), mustJSON(t, line))
	}
	if n := h.gh.count(); n != 2 {
		t.Errorf("%d requests, want the 2 of one check", n)
	}
}

// TestClientLeavesDuringFirstRequest: the rest of the check is not sent
// (scenario "The client leaves during a check").
func TestClientLeavesDuringFirstRequest(t *testing.T) {
	h := newHarness(t)
	h.octo("main", func(r *fakeRepo) {
		r.pulls = []fakePull{{Number: 19, Head: "x", SHA: "abc"}} // issues, pulls, check runs: 3 requests
	})
	h.gh.holdFirst()
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		_, err := h.svc.Fetch(ctx)
		done <- err
	}()
	eventually(t, "the first request", func() bool { return h.gh.count() == 1 })
	cancel()
	if err := <-done; err == nil {
		t.Error("Fetch returned no error after its context ended")
	}
	h.idle()
	if n := h.sent(); n != 1 {
		t.Errorf("%d requests, want 1", n)
	}
}

// TestFollowerChecksAtOnceAndEvery60Seconds (scenarios "At once" and "Every
// 60 seconds").
func TestFollowerChecksAtOnceAndEvery60Seconds(t *testing.T) {
	h := newHarness(t)
	h.octo("main", func(r *fakeRepo) { r.issues = []fakeIssue{{Number: 12}} })
	h.fetch()
	h.clk.Advance(30 * time.Second)
	n := h.sent()
	ch := h.svc.Follow(t.Context())
	first := next(t, ch)
	if h.sent() == n || !first.Repos[0].CheckedAt.Equal(start.Add(30*time.Second)) {
		t.Fatalf("first line %s, want a check at once", mustJSON(t, first))
	}
	n = h.sent()
	h.clk.Advance(59 * time.Second)
	if h.running() || h.sent() != n {
		t.Fatal("checked before 60 seconds")
	}
	none(t, ch)
	h.clk.Advance(time.Second)
	second := next(t, ch)
	if h.sent() == n || !second.Repos[0].CheckedAt.Equal(start.Add(90*time.Second)) {
		t.Errorf("second line %s, want the check 60 seconds later", mustJSON(t, second))
	}
	if mustJSON(t, first.Tickets) != mustJSON(t, second.Tickets) {
		t.Error("the second line differs in more than checked_at")
	}
}

// TestFetchMovesTheFollowersCheck: a fetch in between starts the 60 seconds
// anew.
func TestFetchMovesTheFollowersCheck(t *testing.T) {
	h := newHarness(t)
	h.octo("main", func(*fakeRepo) {})
	ch := h.svc.Follow(t.Context())
	next(t, ch)
	h.clk.Advance(30 * time.Second)
	h.fetch()
	next(t, ch) // checked_at moved
	n := h.sent()
	h.clk.Advance(30 * time.Second)
	if h.running() || h.sent() != n {
		t.Fatal("checked 60 seconds after the follower's check, not after the fetch")
	}
	h.clk.Advance(30 * time.Second)
	if a := next(t, ch); !a.Repos[0].CheckedAt.Equal(start.Add(90 * time.Second)) {
		t.Errorf("line %s, want the check 60 seconds after the fetch", mustJSON(t, a))
	}
}

// TestNoRequestAfterLastFollowerLeft (scenario "Nobody follows any more").
func TestNoRequestAfterLastFollowerLeft(t *testing.T) {
	h := newHarness(t)
	h.octo("main", func(*fakeRepo) {})
	ctx, cancel := context.WithCancel(t.Context())
	ch := h.svc.Follow(ctx)
	next(t, ch)
	cancel()
	eventually(t, "the follow to end", func() bool {
		select {
		case _, ok := <-ch:
			return !ok
		default:
			return false
		}
	})
	n := h.sent()
	for range 10 {
		h.clk.Advance(time.Minute)
	}
	if h.running() || h.sent() != n {
		t.Errorf("%d requests after the follower left", h.sent()-n)
	}
}

// rateLimit answers every request with status and headers until cleared.
func (h *harness) rateLimit(status int, header map[string]string, msg string) {
	h.gh.setHook(func(w http.ResponseWriter, _ *http.Request) bool {
		for k, v := range header {
			w.Header().Set(k, v)
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"message":"` + msg + `"}`))
		return true
	})
}

func unix(t time.Time) string { return strconv.FormatInt(t.Unix(), 10) }

// TestRateLimits: the pause lasts as long as GitHub's headers say, and no
// request is sent before its end (AC6, requirement "Checks pause on a rate
// limit").
func TestRateLimits(t *testing.T) {
	cases := []struct {
		name   string
		status int
		header map[string]string
		msg    string
		pause  time.Duration
	}{
		{"primary", http.StatusForbidden, map[string]string{
			"X-Ratelimit-Remaining": "0", "X-Ratelimit-Reset": unix(start.Add(10 * time.Minute)),
		}, "API rate limit exceeded", 10 * time.Minute},
		{"secondary with retry-after", http.StatusTooManyRequests, map[string]string{"Retry-After": "90"}, "", 90 * time.Second},
		{"both, reset later", http.StatusForbidden, map[string]string{
			"Retry-After": "30", "X-Ratelimit-Remaining": "0", "X-Ratelimit-Reset": unix(start.Add(2 * time.Minute)),
		}, "", 2 * time.Minute},
		{"both, retry-after later", http.StatusTooManyRequests, map[string]string{
			"Retry-After": "300", "X-Ratelimit-Remaining": "0", "X-Ratelimit-Reset": unix(start.Add(2 * time.Minute)),
		}, "", 5 * time.Minute},
		{
			"secondary without a time", http.StatusForbidden, nil,
			"You have exceeded a secondary rate limit. Please wait a few minutes before you try again.", time.Minute,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(t)
			h.octo("main", func(r *fakeRepo) { r.issues = []fakeIssue{{Number: 12}} })
			h.rateLimit(c.status, c.header, c.msg)
			a := h.fetch()
			want := start.Add(c.pause)
			if p := a.Repos[0].Problem; p == nil || p.Reason != ReasonRateLimited || p.RetryAt == nil || !p.RetryAt.Equal(want) {
				t.Fatalf("problem %s, want rate_limited until %v", mustJSON(t, p), want)
			}
			h.gh.setHook(nil)
			h.clk.Advance(c.pause - time.Second)
			n := h.sent()
			if a := h.fetch(); h.sent() != n || a.Repos[0].Problem == nil {
				t.Errorf("a fetch during the pause sent a request or lost the problem: %s", mustJSON(t, a))
			}
			h.clk.Advance(time.Second)
			if a := h.fetch(); h.sent() == n || a.Repos[0].Problem != nil {
				t.Errorf("after the pause: %s, want a check without a problem", mustJSON(t, a))
			}
		})
	}
}

// roundTrip is a transport made of a function.
type roundTrip func(req *http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

// endOfBody is an empty body whose end is what the function returns.
type endOfBody func() error

func (f endOfBody) Read([]byte) (int, error) { return 0, f() }
func (endOfBody) Close() error               { return nil }

// limitOnce answers the next request with a rate limit of status and header,
// after calling arrive; end ends its body. Later requests reach the fake
// server. Call it while no check runs.
func (h *harness) limitOnce(status int, header map[string]string, arrive func(), end func(ctx context.Context) error) {
	var limited atomic.Bool
	next := h.gh.transport()
	h.svc.transport = countingTransport{h: h, next: roundTrip(func(req *http.Request) (*http.Response, error) {
		if !limited.CompareAndSwap(false, true) {
			return next.RoundTrip(req)
		}
		arrive()
		resp := &http.Response{
			StatusCode: status, Status: http.StatusText(status), Header: http.Header{}, Request: req,
			Body: endOfBody(func() error { return end(req.Context()) }),
		}
		for k, v := range header {
			resp.Header.Set(k, v)
		}
		return resp, nil
	})}
}

// wantPause fails unless a fetch now sends no request and says rate_limited
// until until.
func (h *harness) wantPause(until time.Time) {
	h.t.Helper()
	n := h.sent()
	a := h.fetch()
	if h.sent() != n {
		h.t.Error("a request during the pause")
	}
	if p := a.Repos[0].Problem; p == nil || p.Reason != ReasonRateLimited || p.RetryAt == nil || !p.RetryAt.Equal(until) {
		h.t.Errorf("problem %s, want rate_limited until %v", mustJSON(h.t, p), until)
	}
}

// TestRateLimitAsTheClientLeaves: the pause starts although nobody waits for
// the check any more, also when only the head of the answer arrived
// (requirement "Checks pause on a rate limit").
func TestRateLimitAsTheClientLeaves(t *testing.T) {
	until := start.Add(10 * time.Minute)
	for _, c := range []struct {
		name   string
		status int
		header map[string]string
	}{
		{"403", http.StatusForbidden, map[string]string{"X-Ratelimit-Remaining": "0", "X-Ratelimit-Reset": unix(until)}},
		{"429", http.StatusTooManyRequests, map[string]string{"Retry-After": "600"}},
	} {
		for _, end := range []error{io.EOF, context.Canceled} {
			t.Run(c.name+" "+end.Error(), func(t *testing.T) {
				h := newHarness(t)
				h.octo("main", func(r *fakeRepo) { r.issues = []fakeIssue{{Number: 12}} })
				ctx, leave := context.WithCancel(t.Context())
				h.limitOnce(c.status, c.header, func() {}, func(reqCtx context.Context) error {
					leave()
					<-reqCtx.Done()
					return end
				})
				if _, err := h.svc.Fetch(ctx); err == nil {
					t.Error("Fetch returned no error after its context ended")
				}
				h.idle()
				h.wantPause(until)
			})
		}
	}
}

// TestRateLimitAsTheRequestTimesOut: a rate limit that arrives when the 10
// seconds have just passed starts the pause too.
func TestRateLimitAsTheRequestTimesOut(t *testing.T) {
	h := newHarness(t)
	h.octo("main", func(*fakeRepo) {})
	h.limitOnce(http.StatusTooManyRequests, map[string]string{"Retry-After": "600"},
		func() { h.clk.Advance(noAnswerTimeout) }, func(context.Context) error { return io.EOF })
	h.fetch()
	h.wantPause(start.Add(noAnswerTimeout + 10*time.Minute))
}

// TestFollowerJoinsACheckThatEndsInAPause: a follower that comes after the
// last client left, but before the check has ended in a rate limit, gets the
// sessions that started meanwhile in its first line.
func TestFollowerJoinsACheckThatEndsInAPause(t *testing.T) {
	h := newHarness(t)
	h.twoRepos()
	h.fetch()
	ctx, leave := context.WithCancel(t.Context())
	left, release := make(chan struct{}), make(chan struct{})
	h.limitOnce(http.StatusTooManyRequests, map[string]string{"Retry-After": "600"}, func() {}, func(reqCtx context.Context) error {
		leave()
		<-reqCtx.Done()
		close(left)
		<-release
		return io.EOF
	})
	go func() { _, _ = h.svc.Fetch(ctx) }()
	<-left
	h.startTwo()
	ch := h.svc.Follow(t.Context())
	eventually(t, "the follower to join", func() bool {
		h.svc.mu.Lock()
		defer h.svc.mu.Unlock()
		return len(h.svc.followers) == 1
	})
	n := h.sent()
	close(release)
	wantTwo(t, next(t, ch), ReasonRateLimited, true)
	if h.sent() != n {
		t.Error("a request during the pause")
	}
}

// TestForbiddenWithoutRateLimit: any other 403 is an error and pauses
// nothing (design.md D3).
func TestForbiddenWithoutRateLimit(t *testing.T) {
	h := newHarness(t)
	h.octo("main", func(*fakeRepo) {})
	h.rateLimit(http.StatusForbidden, nil, "Resource not accessible by integration")
	a := h.fetch()
	if p := a.Repos[0].Problem; p == nil || p.Reason != ReasonError || !strings.Contains(p.Text, "403") || p.RetryAt != nil {
		t.Errorf("problem %s, want error 403", mustJSON(t, p))
	}
	n := h.sent()
	h.fetch()
	if h.sent() == n {
		t.Error("the next fetch sent no request")
	}
}

// TestFetchDuringPause: the entries and checked_at of the last complete
// check, with rate_limited and the end of the pause, and no request
// (scenario "A fetch during the pause").
func TestFetchDuringPause(t *testing.T) {
	h := newHarness(t)
	h.octo("main", func(r *fakeRepo) { r.issues = []fakeIssue{{Number: 12}} })
	h.fetch()
	h.clk.Advance(time.Minute)
	h.rateLimit(http.StatusTooManyRequests, map[string]string{"Retry-After": "600"}, "")
	h.fetch()
	h.clk.Advance(time.Minute)
	n := h.sent()
	a := h.fetch()
	if h.sent() != n {
		t.Error("a request during the pause")
	}
	r := a.Repos[0]
	if !r.CheckedAt.Equal(start) || r.Problem == nil || r.Problem.Reason != ReasonRateLimited ||
		!r.Problem.RetryAt.Equal(start.Add(11*time.Minute)) || !slices.Equal(numbers(a), []int{12}) {
		t.Errorf("answer %s", mustJSON(t, a))
	}
}

// TestFollowerChecksAtTheEndOfThePause (scenario "The pause ends while a
// client follows").
func TestFollowerChecksAtTheEndOfThePause(t *testing.T) {
	h := newHarness(t)
	h.octo("main", func(r *fakeRepo) { r.issues = []fakeIssue{{Number: 12}} })
	h.rateLimit(http.StatusTooManyRequests, map[string]string{"Retry-After": "90"}, "")
	ch := h.svc.Follow(t.Context())
	if a := next(t, ch); a.Repos[0].Problem == nil {
		t.Fatalf("first line %s, want rate_limited", mustJSON(t, a))
	}
	h.gh.setHook(nil)
	n := h.sent()
	h.clk.Advance(60 * time.Second)
	if h.running() || h.sent() != n {
		t.Fatal("checked during the pause")
	}
	h.clk.Advance(30 * time.Second)
	if a := next(t, ch); a.Repos[0].Problem != nil || !a.Repos[0].CheckedAt.Equal(start.Add(90*time.Second)) {
		t.Errorf("line %s, want a check at the end of the pause", mustJSON(t, a))
	}

	// A follower that begins during a pause gets the held answer at once
	// and a check at its end.
	h.rateLimit(http.StatusTooManyRequests, map[string]string{"Retry-After": "300"}, "")
	h.fetch() // pauses until start+390s
	h.gh.setHook(nil)
	ch2 := h.svc.Follow(t.Context())
	if a := next(t, ch2); a.Repos[0].Problem == nil {
		t.Fatalf("first line during the pause %s, want rate_limited", mustJSON(t, a))
	}
	h.clk.Advance(300 * time.Second)
	if a := next(t, ch2); a.Repos[0].Problem != nil {
		t.Errorf("line %s, want no problem after the pause", mustJSON(t, a))
	}
}

// TestUnreachable: a refused connection with and without earlier entries
// (scenarios "Unreachable, with earlier entries" and "Unreachable, without
// earlier entries").
func TestUnreachable(t *testing.T) {
	t.Run("without earlier entries", func(t *testing.T) {
		h := newHarness(t)
		h.octo("main", func(*fakeRepo) {})
		h.gh.srv.Close()
		a := h.fetch()
		r := a.Repos[0]
		if r.CheckedAt != nil || r.Problem == nil || r.Problem.Reason != ReasonUnreachable || len(a.Tickets) != 0 {
			t.Errorf("answer %s", mustJSON(t, a))
		}
	})
	t.Run("with earlier entries", func(t *testing.T) {
		h := newHarness(t)
		h.octo("main", func(r *fakeRepo) { r.issues = []fakeIssue{{Number: 12}} })
		h.fetch()
		h.clk.Advance(5 * time.Minute)
		h.gh.srv.Close()
		n := h.sent()
		a := h.fetch()
		r := a.Repos[0]
		if !r.CheckedAt.Equal(start) || r.Problem == nil || r.Problem.Reason != ReasonUnreachable || !slices.Equal(numbers(a), []int{12}) {
			t.Errorf("answer %s", mustJSON(t, a))
		}
		if tried := h.sent() - n; tried != 1 {
			t.Errorf("tried %d requests, want 1", tried)
		}
	})
}

// TestNoAnswerFor10Seconds: the request ends after 10 seconds on the clock,
// and the second repository is not tried (scenarios "GitHub does not
// answer" and "The rest of the check is not tried").
func TestNoAnswerFor10Seconds(t *testing.T) {
	h := newHarness(t)
	h.setOrigin("/w/a", "git@github.com:octo-org/octo-repo.git")
	h.setOrigin("/w/b", "git@github.com:octo-org/other.git")
	h.svc.SetSessions([]Session{session("/w/a", "main"), session("/w/b", "main")})
	h.gh.holdFirst()
	answered := make(chan Answer, 1)
	go func() {
		a, _ := h.svc.Fetch(t.Context())
		answered <- a
	}()
	eventually(t, "the first request", func() bool { return h.gh.count() == 1 })
	h.clk.Advance(9 * time.Second)
	select {
	case <-answered:
		t.Fatal("answered before 10 seconds")
	case <-time.After(10 * time.Millisecond):
	}
	h.clk.Advance(time.Second)
	a := <-answered
	for _, r := range a.Repos {
		if r.Problem == nil || r.Problem.Reason != ReasonUnreachable {
			t.Errorf("repo %s, want unreachable", mustJSON(t, r))
		}
	}
	if n := h.sent(); n != 1 {
		t.Errorf("%d requests, want 1", n)
	}
}

// TestSlowPageIsAccepted: a page whose answer began in time is read to its
// end, however long that takes (design.md D3).
func TestSlowPageIsAccepted(t *testing.T) {
	h := newHarness(t)
	h.octo("main", func(*fakeRepo) {})
	flushed := make(chan struct{})
	finish := make(chan struct{})
	var first atomic.Bool
	h.gh.setHook(func(w http.ResponseWriter, _ *http.Request) bool {
		if !first.CompareAndSwap(false, true) {
			return false
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("["))
		w.(http.Flusher).Flush()
		close(flushed)
		<-finish
		_, _ = w.Write([]byte("]"))
		return true
	})
	answered := make(chan Answer, 1)
	go func() {
		a, _ := h.svc.Fetch(t.Context())
		answered <- a
	}()
	<-flushed
	eventually(t, "the answer to begin", func() bool {
		h.clk.mu.Lock()
		defer h.clk.mu.Unlock()
		for _, tm := range h.clk.timers {
			if !tm.done {
				return false
			}
		}
		return true
	})
	h.clk.Advance(time.Minute)
	close(finish)
	if a := <-answered; a.Repos[0].Problem != nil {
		t.Errorf("answer %s, want no problem", mustJSON(t, a))
	}
}

// TestErrorStatuses: 404 for one of two repositories, 500, and a later
// check that succeeds (scenarios "One of two repositories fails" and
// "GitHub is back").
func TestErrorStatuses(t *testing.T) {
	h := newHarness(t)
	h.setOrigin("/w/a", "git@github.com:octo-org/octo-repo.git")
	h.setOrigin("/w/b", "git@github.com:octo-org/gone.git") // GitHub answers 404
	h.svc.SetSessions([]Session{session("/w/a", "main"), session("/w/b", "main")})
	h.octoSet(func(r *fakeRepo) { r.issues = []fakeIssue{{Number: 12}} })
	a := h.fetch()
	gone, ok := a.Repos[0], a.Repos[1]
	if gone.Problem == nil || gone.Problem.Reason != ReasonError || !strings.Contains(gone.Problem.Text, "404") {
		t.Errorf("repo %s, want error 404", mustJSON(t, gone))
	}
	if ok.Problem != nil || !ok.CheckedAt.Equal(start) || !slices.Equal(numbers(a), []int{12}) {
		t.Errorf("repo %s, want its entries", mustJSON(t, ok))
	}

	h.gh.set("octo-org/gone", func(*fakeRepo) {})
	h.rateLimit(http.StatusInternalServerError, nil, "")
	h.clk.Advance(time.Minute)
	a = h.fetch()
	for _, r := range a.Repos {
		if r.Problem == nil || !strings.Contains(r.Problem.Text, "500") {
			t.Errorf("repo %s, want error 500", mustJSON(t, r))
		}
	}
	h.gh.setHook(nil)
	h.clk.Advance(time.Minute)
	a = h.fetch()
	for _, r := range a.Repos {
		if r.Problem != nil || !r.CheckedAt.Equal(start.Add(2*time.Minute)) {
			t.Errorf("repo %s, want a new checked_at and no problem", mustJSON(t, r))
		}
	}
}

// TestSameFailureSendsNoLine: a check that fails as the one before changes
// nothing, so a follower gets no line (design.md D5).
func TestSameFailureSendsNoLine(t *testing.T) {
	h := newHarness(t)
	h.octo("main", func(*fakeRepo) {})
	h.rateLimit(http.StatusInternalServerError, nil, "")
	ch := h.svc.Follow(t.Context())
	next(t, ch)
	n := h.sent()
	h.clk.Advance(followInterval)
	eventually(t, "the second check", func() bool { return h.sent() > n })
	h.idle()
	none(t, ch)
}

// TestSessionChangesWhileFollowing: a follower gets a new line when a
// session starts on a pull request's branch, without a request, and when
// it leaves; nothing when nothing changes (scenarios "A session starts on a
// pull request's branch", "The session leaves", "Nothing changes", "A
// session changes between two checks").
func TestSessionChangesWhileFollowing(t *testing.T) {
	h := newHarness(t)
	h.octo("main", func(r *fakeRepo) {
		r.issues = []fakeIssue{{Number: 12}}
		r.pulls = []fakePull{{Number: 19, Head: "login-timeout", SHA: "abc", Body: "fixes #12"}}
	})
	ch := h.svc.Follow(t.Context())
	first := next(t, ch)
	n := h.sent()

	h.clk.Advance(30 * time.Second)
	h.svc.SetSessions([]Session{session("/w/octo", "main"), session("/w/octo", "login-timeout")})
	a := next(t, ch)
	if got := sessionIDs(ticket(t, a, octo, 19)); !slices.Equal(got, []string{"/w/octo@login-timeout"}) {
		t.Errorf("sessions of 19: %v", got)
	}
	if got := sessionIDs(ticket(t, a, octo, 12)); !slices.Equal(got, []string{"/w/octo@login-timeout"}) {
		t.Errorf("sessions of 12: %v", got)
	}
	if !a.Repos[0].CheckedAt.Equal(*first.Repos[0].CheckedAt) || h.sent() != n {
		t.Error("a session change sent a request or moved checked_at")
	}

	h.svc.SetSessions([]Session{session("/w/octo", "main"), session("/w/octo", "login-timeout")})
	h.idle()
	none(t, ch)

	h.svc.SetSessions([]Session{session("/w/octo", "main")})
	a = next(t, ch)
	if s := ticket(t, a, octo, 12).Sessions; len(s) != 0 {
		t.Errorf("issue 12 still has %v", s)
	}
}

// TestSessionInANewRepositoryChecksAtOnce (scenario "A session starts in
// another repository").
func TestSessionInANewRepositoryChecksAtOnce(t *testing.T) {
	h := newHarness(t)
	h.octo("main", func(*fakeRepo) {})
	h.setOrigin("/w/other", "https://github.com/octo-org/other.git")
	h.gh.set("octo-org/other", func(r *fakeRepo) { r.issues = []fakeIssue{{Number: 7}} })
	ch := h.svc.Follow(t.Context())
	next(t, ch)
	h.svc.SetSessions([]Session{session("/w/octo", "main"), session("/w/other", "main")})
	a := next(t, ch)
	ticket(t, a, "github.com/octo-org/other", 7)
	// The session change looked up only the new folder; the check it
	// started looked up both.
	if got := h.lookedUp(); len(got) < 2 || !slices.Equal(got[:2], []string{"/w/octo", "/w/other"}) {
		t.Errorf("looked up %v, want /w/octo by the first check, then only /w/other", got)
	}
}

// TestSlowFollowerGetsTheNewest (requirement "A slow client gets the newest
// tickets").
func TestSlowFollowerGetsTheNewest(t *testing.T) {
	h := newHarness(t)
	// Pull request i has the head branch "bi"; each session change moves the
	// session to the next one, so each answer differs.
	h.octo("main", func(r *fakeRepo) {
		for i := range 10 {
			b := "b" + strconv.Itoa(i)
			r.pulls = append(r.pulls, fakePull{Number: i + 1, Head: b, SHA: b})
		}
	})
	slow := h.svc.Follow(t.Context())
	fast := h.svc.Follow(t.Context())
	next(t, fast)
	for i := range 10 {
		h.svc.SetSessions([]Session{session("/w/octo", "b"+strconv.Itoa(i))})
		next(t, fast)
	}
	// The answer reaches the followers one after the other, so fast can have
	// the newest while slow is still to be sent it; idle waits until that
	// is done.
	h.idle()
	if a := next(t, slow); len(ticket(t, a, octo, 10).Sessions) != 1 {
		t.Errorf("slow follower read %s, want the newest", mustJSON(t, a))
	}
	none(t, slow)
}
