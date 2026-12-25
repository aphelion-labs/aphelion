package tickets

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestOpenIssueFields: an open issue with its title, state, labels, address
// and update time (scenario "An open issue").
func TestOpenIssueFields(t *testing.T) {
	h := newHarness(t)
	h.octo("main", func(r *fakeRepo) {
		r.issues = []fakeIssue{{Number: 12, Title: "Login times out", Labels: []string{"bug", "help wanted"}}}
	})
	tk := ticket(t, h.fetch(), octo, 12)
	want := Ticket{
		Repo: octo, Kind: KindIssue, Number: 12, Title: "Login times out", State: "open",
		Labels: []string{"bug", "help wanted"}, URL: "https://github.com/octo-org/octo-repo/issues/12",
		UpdatedAt: start.Add(-12 * time.Minute), Sessions: []Session{},
	}
	if got := mustJSON(t, tk); got != mustJSON(t, want) {
		t.Errorf("issue\n got %s\nwant %s", got, mustJSON(t, want))
	}
}

// TestPullRequestInIssueList: a pull request that the issue list also
// returns is served once, as a pull request (scenario "A pull request is not
// also an issue").
func TestPullRequestInIssueList(t *testing.T) {
	h := newHarness(t)
	h.octo("main", func(r *fakeRepo) {
		r.issues = []fakeIssue{{Number: 12}}
		r.pulls = []fakePull{{Number: 19, Head: "login-timeout", SHA: "abc", Draft: true}}
	})
	a := h.fetch()
	if got := numbers(a); !slices.Equal(got, []int{12, 19}) {
		t.Fatalf("numbers %v, want [12 19]", got)
	}
	pr := ticket(t, a, octo, 19)
	if pr.Kind != KindPull || pr.Pull == nil || pr.HeadBranch != "login-timeout" || !pr.Draft {
		t.Errorf("pull request %s", mustJSON(t, pr))
	}
}

// TestTwoPages: every page is read, following Link (scenario "More than one
// page"), one request at a time (scenario "Serial requests").
func TestTwoPages(t *testing.T) {
	h := newHarness(t)
	h.octo("main", func(r *fakeRepo) {
		r.pageSize = 2
		r.issues = []fakeIssue{{Number: 1}, {Number: 2}, {Number: 3}}
		r.pulls = []fakePull{{Number: 4, Head: "a", SHA: "a"}, {Number: 5, Head: "b", SHA: "b"}, {Number: 6, Head: "c", SHA: "c"}}
	})
	a := h.fetch()
	if got := numbers(a); !slices.Equal(got, []int{1, 2, 3, 4, 5, 6}) {
		t.Errorf("numbers %v, want 1 to 6", got)
	}
	h.gh.mu.Lock()
	maxOpen := h.gh.maxOpen
	h.gh.mu.Unlock()
	if maxOpen != 1 {
		t.Errorf("%d requests open at once, want 1", maxOpen)
	}
	var issuePages int
	for _, r := range h.gh.requests() {
		if strings.Contains(r.URI, "/issues?") {
			issuePages++
			if !strings.Contains(r.URI, "state=open") || !strings.Contains(r.URI, "per_page=100") {
				t.Errorf("request %s, want state=open and per_page=100", r.URI)
			}
		}
	}
	if issuePages != 3 { // 6 entries in the issue list, 2 a page
		t.Errorf("%d pages of issues, want 3", issuePages)
	}
}

// TestCheckRuns: each check run with its status and conclusion, none
// treated differently (AC4, requirement "Pull requests carry their check
// runs").
func TestCheckRuns(t *testing.T) {
	h := newHarness(t)
	h.octo("main", func(r *fakeRepo) {
		r.pulls = []fakePull{{Number: 19, Head: "login-timeout", SHA: "abc"}}
		r.runs["abc"] = []fakeRun{
			{Name: "build", Status: "completed", Conclusion: strp("failure")},
			{Name: "aphelion-review", Status: "in_progress"},
		}
	})
	pr := ticket(t, h.fetch(), octo, 19)
	want := `[{"name":"build","status":"completed","conclusion":"failure"},{"name":"aphelion-review","status":"in_progress","conclusion":null}]`
	if got := mustJSON(t, pr.CheckRuns); got != want {
		t.Errorf("check runs %s, want %s", got, want)
	}

	// A new head commit: only its check runs (scenario "A new head commit").
	h.octoSet(func(r *fakeRepo) {
		r.pulls[0].SHA = "def"
		r.runs["def"] = []fakeRun{{Name: "build", Status: "queued"}}
	})
	pr = ticket(t, h.fetch(), octo, 19)
	if got := mustJSON(t, pr.CheckRuns); got != `[{"name":"build","status":"queued","conclusion":null}]` {
		t.Errorf("check runs after a push %s", got)
	}
	h.svc.mu.Lock()
	defer h.svc.mu.Unlock()
	for addr := range h.svc.repos["octo-org/octo-repo"].pages {
		if strings.Contains(addr, "/abc/") {
			t.Errorf("the page of the old head commit is still kept: %s", addr)
		}
	}
}

// TestEveryRequestAnswers304: the second check sends each ETag; after 304s
// only checked_at changes (AC2, scenario "Nothing changed on GitHub").
func TestEveryRequestAnswers304(t *testing.T) {
	h := newHarness(t)
	h.octo("main", func(r *fakeRepo) {
		r.issues = []fakeIssue{{Number: 12, Labels: []string{"bug"}}}
		r.pulls = []fakePull{{Number: 19, Head: "x", SHA: "abc"}}
		r.runs["abc"] = []fakeRun{{Name: "build", Status: "completed", Conclusion: strp("success")}}
	})
	first := h.fetch()
	firstReqs := h.gh.requests()
	h.clk.Advance(time.Minute)
	second := h.fetch()
	reqs := h.gh.requests()[len(firstReqs):]
	if len(reqs) != len(firstReqs) {
		t.Fatalf("second check sent %d requests, want %d", len(reqs), len(firstReqs))
	}
	for i, r := range reqs {
		if r.IfNoneMatch == "" {
			t.Errorf("request %s carried no ETag", r.URI)
		}
		if r.URI != firstReqs[i].URI {
			t.Errorf("request %s, want %s", r.URI, firstReqs[i].URI)
		}
	}
	if mustJSON(t, first.Tickets) != mustJSON(t, second.Tickets) {
		t.Errorf("tickets changed after 304s:\n%s\n%s", mustJSON(t, first.Tickets), mustJSON(t, second.Tickets))
	}
	if !second.Repos[0].CheckedAt.Equal(start.Add(time.Minute)) {
		t.Errorf("checked_at %v, want the time of the second check", second.Repos[0].CheckedAt)
	}
}

// TestOnePageChanged: a new first page with the kept second page, and the
// new ETag next time (scenario "One page changed").
func TestOnePageChanged(t *testing.T) {
	h := newHarness(t)
	h.octo("main", func(r *fakeRepo) {
		r.pageSize = 1
		r.issues = []fakeIssue{{Number: 2, Title: "two"}, {Number: 1, Title: "one"}}
	})
	h.fetch() // the issue list is ordered newest first: 2 on page 1, 1 on page 2
	h.octoSet(func(r *fakeRepo) { r.issues[0].Labels = []string{"bug"} })
	n := h.gh.count()
	a := h.fetch()
	if got := ticket(t, a, octo, 2).Labels; !slices.Equal(got, []string{"bug"}) {
		t.Errorf("labels of 2: %v, want [bug]", got)
	}
	ticket(t, a, octo, 1)
	h.fetch()
	reqs := h.gh.requests()
	// The third check sends the ETag the second check got for page 1.
	if reqs[len(reqs)-3].IfNoneMatch == reqs[n].IfNoneMatch {
		t.Errorf("the third check sent the old ETag %s for page 1", reqs[n].IfNoneMatch)
	}
}

// TestIssueClosedBetweenChecks: a closed issue is gone after the next check
// (scenario "An entry closed between two checks").
func TestIssueClosedBetweenChecks(t *testing.T) {
	h := newHarness(t)
	h.octo("main", func(r *fakeRepo) { r.issues = []fakeIssue{{Number: 12}, {Number: 13}} })
	h.fetch()
	h.octoSet(func(r *fakeRepo) { r.issues = r.issues[1:] })
	if got := numbers(h.fetch()); !slices.Equal(got, []int{13}) {
		t.Errorf("numbers %v, want [13]", got)
	}
}

// TestCheckFailsHalfWay: a check that fails after its first page leaves the
// entries and checked_at as they were (design.md D2, step 6).
func TestCheckFailsHalfWay(t *testing.T) {
	h := newHarness(t)
	h.octo("main", func(r *fakeRepo) { r.issues = []fakeIssue{{Number: 12}} })
	before := h.fetch()
	h.octoSet(func(r *fakeRepo) { r.issues = []fakeIssue{{Number: 13}} })
	h.gh.setHook(func(w http.ResponseWriter, r *http.Request) bool {
		if strings.Contains(r.URL.Path, "/pulls") {
			w.WriteHeader(http.StatusInternalServerError)
			return true
		}
		return false
	})
	h.clk.Advance(time.Minute)
	after := h.fetch()
	if mustJSON(t, before.Tickets) != mustJSON(t, after.Tickets) || !after.Repos[0].CheckedAt.Equal(*before.Repos[0].CheckedAt) {
		t.Errorf("after a failed check\n got %s\nwant %s", mustJSON(t, after), mustJSON(t, before))
	}
}

// TestCheckedAtIsWhenTheCheckBegan: the clock moves during the check
// (requirement "Every answer says when it was checked").
func TestCheckedAtIsWhenTheCheckBegan(t *testing.T) {
	h := newHarness(t)
	h.octo("main", func(r *fakeRepo) { r.issues = []fakeIssue{{Number: 12}} })
	h.gh.setHook(func(http.ResponseWriter, *http.Request) bool {
		h.clk.Advance(5 * time.Second)
		return false
	})
	a := h.fetch()
	if got := a.Repos[0].CheckedAt; got == nil || !got.Equal(start) || a.Repos[0].Problem != nil {
		t.Errorf("repo %s, want checked_at %v and no problem", mustJSON(t, a.Repos[0]), start)
	}
}

// TestLastSessionOfARepositoryLeaves: the next answer holds nothing of it
// and no request is sent for it (scenario "The last session of a repository
// leaves").
func TestLastSessionOfARepositoryLeaves(t *testing.T) {
	h := newHarness(t)
	h.setOrigin("/w/a", "git@github.com:octo-org/octo-repo.git")
	h.setOrigin("/w/b", "git@github.com:octo-org/other.git")
	h.svc.SetSessions([]Session{session("/w/a", "main"), session("/w/b", "main")})
	h.octoSet(func(r *fakeRepo) { r.issues = []fakeIssue{{Number: 12}} })
	h.gh.set("octo-org/other", func(r *fakeRepo) { r.issues = []fakeIssue{{Number: 7}} })
	h.fetch()
	h.svc.SetSessions([]Session{session("/w/a", "main")})
	n := h.gh.count()
	a := h.fetch()
	if len(a.Repos) != 1 || a.Repos[0].Repo != octo || !slices.Equal(numbers(a), []int{12}) {
		t.Errorf("answer %s, want only octo-repo", mustJSON(t, a))
	}
	for _, r := range h.gh.requests()[n:] {
		if strings.Contains(r.URI, "/other/") {
			t.Errorf("request for the repository that was left: %s", r.URI)
		}
	}
	h.svc.mu.Lock()
	defer h.svc.mu.Unlock()
	if h.svc.repos["octo-org/other"] != nil {
		t.Error("the entries and pages of octo-org/other are still held")
	}
}

// TestAnswerJSON: lists are never null; an issue has no pull request fields
// (requirement "An answer holds the repositories and their tickets").
func TestAnswerJSON(t *testing.T) {
	if got := mustJSON(t, join(nil, nil, nil)); got != `{"repos":[],"tickets":[]}` {
		t.Errorf("empty answer %s", got)
	}
	h := newHarness(t)
	h.octo("main", func(r *fakeRepo) {
		r.issues = []fakeIssue{{Number: 12}}
		r.pulls = []fakePull{{Number: 19, Head: "x", SHA: "abc"}}
	})
	a := h.fetch()
	is := mustJSON(t, ticket(t, a, octo, 12))
	for _, f := range []string{`"draft"`, `"head_branch"`, `"issues"`, `"check_runs"`} {
		if strings.Contains(is, f) {
			t.Errorf("issue %s has %s", is, f)
		}
	}
	pr := mustJSON(t, ticket(t, a, octo, 19))
	for _, f := range []string{`"labels":[]`, `"issues":[]`, `"check_runs":[]`, `"sessions":[]`, `"draft":false`, `"head_branch":"x"`} {
		if !strings.Contains(pr, f) {
			t.Errorf("pull request %s lacks %s", pr, f)
		}
	}
	if got := mustJSON(t, a.Repos[0]); got != `{"repo":"github.com/octo-org/octo-repo","checked_at":"2026-12-25T10:00:00Z","problem":null}` {
		t.Errorf("repo %s", got)
	}
}
