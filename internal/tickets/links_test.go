package tickets

import (
	"slices"
	"strings"
	"testing"
)

// TestBranchIssue (requirement "A branch names an issue by its leading
// number").
func TestBranchIssue(t *testing.T) {
	cases := []struct {
		branch string
		want   int // 0 for none
	}{
		{"12-show-blocked-reason", 12},
		{"12", 12},
		{"feat/12-blocked-reason", 0},
		{"v2-cleanup", 0},
		{"12abc", 0},
		{"012-x", 0}, // 12 is not written with a leading zero
		{"99999999999999999999999-x", 0},
		{"", 0},
		{"-12", 0},
	}
	for _, c := range cases {
		n, ok := branchIssue(c.branch)
		if (c.want != 0) != ok || n != c.want {
			t.Errorf("branchIssue(%q) = %d, %v; want %d", c.branch, n, ok, c.want)
		}
	}
}

// TestTextIssues (requirement "The text of a pull request names issues by
// closing keywords").
func TestTextIssues(t *testing.T) {
	cases := []struct {
		text string
		want []int
	}{
		{"close #1 closes #2 closed #3 fix #4 fixes #5 fixed #6 resolve #7 resolves #8 resolved #9", []int{1, 2, 3, 4, 5, 6, 7, 8, 9}},
		{"Closes #10, CLOSES: #11 and Resolves #12, resolves #13", []int{10, 11, 12, 13}},
		{"see #10, prefixes #11, fixes 12 and Fixes #13, #14", []int{13}},
		{"fixes octo-org/other#12", nil},
		{"fixes #12abc", nil},
		{"fixes #12 and fixes #12 again", []int{12}},
		{"Fixes:\n#7", []int{7}},
		{"fixes #99999999999999999999999", nil},
		{"", nil},
	}
	for _, c := range cases {
		if got := textIssues(c.text); !slices.Equal(got, c.want) {
			t.Errorf("textIssues(%q) = %v, want %v", c.text, got, c.want)
		}
	}
}

// TestLinkedIssues: only open issues, and keywords only towards the default
// branch (requirements "Closing keywords count where GitHub counts them" and
// "Pull requests link the issues they name").
func TestLinkedIssues(t *testing.T) {
	open := map[int]bool{12: true, 15: true}
	pull := func(head, base, text string) ghPull {
		var p ghPull
		p.Head.Ref = head
		p.Base.Ref = base
		p.Base.Repo = &ghRepo{FullName: "octo-org/octo-repo", DefaultBranch: "main"}
		p.BodyText = text
		return p
	}
	cases := []struct {
		name string
		p    ghPull
		want []int
	}{
		{"by the branch", pull("12-show-blocked-reason", "main", ""), []int{12}},
		{"by the text", pull("login-timeout", "main", "fixes #12"), []int{12}},
		{"by both", pull("12-login-timeout", "main", "closes #12, closes #15"), []int{12, 15}},
		{"not linked", pull("login-timeout", "main", "about #12"), []int{}},
		{"not an open issue", pull("login-timeout", "main", "fixes #13"), []int{}},
		{"another target branch", pull("login-timeout", "release", "fixes #12"), []int{}},
		{"another target branch, number in the branch", pull("12-x", "release", "fixes #15"), []int{12}},
		{"without text", pull("login-timeout", "main", ""), []int{}},
	}
	for _, c := range cases {
		if got := linkedIssues(c.p, open); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

// TestPullRequestsLinkOpenIssues: through a check, a number that is a closed
// issue, a pull request or nothing links nothing; a hidden comment counts
// for nothing; and the list is asked for in its text-only form (scenarios of
// "Pull requests link the issues they name" and "A hidden comment").
func TestPullRequestsLinkOpenIssues(t *testing.T) {
	h := newHarness(t)
	h.octo("main", func(r *fakeRepo) {
		r.issues = []fakeIssue{{Number: 12}, {Number: 15}}
		r.pulls = []fakePull{
			{Number: 19, Head: "login-timeout", SHA: "a", Body: "fixes #12"},
			{Number: 20, Head: "12-login-timeout", SHA: "b", Body: "closes #12, closes #15"},
			{Number: 21, Head: "x", SHA: "c", Body: "fixes #13, fixes #19, fixes #99"}, // closed, a pull request, nothing
			{Number: 22, Head: "y", SHA: "d", Body: "", HTMLBody: "<!-- for example: closes #12 -->"},
			{Number: 23, Head: "z", SHA: "e", Body: "fixes #12", Base: "release"},
		}
	})
	a := h.fetch()
	want := map[int][]int{19: {12}, 20: {12, 15}, 21: {}, 22: {}, 23: {}}
	for n, w := range want {
		if got := ticket(t, a, octo, n).Issues; !slices.Equal(got, w) {
			t.Errorf("pull request %d links %v, want %v", n, got, w)
		}
	}
	for _, r := range h.gh.requests() {
		if strings.Contains(r.URI, "/pulls?") && r.Accept != textAccept {
			t.Errorf("pull request list asked with Accept %q, want %q", r.Accept, textAccept)
		}
	}
}

// joined fetches with sessions ss in octo-org/octo-repo, whose state f sets.
func joined(t *testing.T, ss []Session, f func(r *fakeRepo)) Answer {
	t.Helper()
	h := newHarness(t)
	for _, s := range ss {
		h.setOrigin(s.CWD, "git@github.com:octo-org/octo-repo.git")
	}
	h.svc.SetSessions(ss)
	h.octoSet(f)
	return h.fetch()
}

// TestSessionsWorkPullRequests (requirement "Sessions work the pull request
// of their branch").
func TestSessionsWorkPullRequests(t *testing.T) {
	a := joined(t, []Session{session("/w/a", "login-timeout"), session("/w/b", "main"), session("/w/c", "gone")},
		func(r *fakeRepo) {
			r.pulls = []fakePull{
				{Number: 19, Head: "login-timeout", SHA: "a"},
				{Number: 20, Head: "main", SHA: "b", HeadRepo: "someone/octo-repo"}, // a fork's main
				{Number: 21, Head: "gone", SHA: "c", HeadRepo: "-"},                 // a deleted fork
			}
		})
	if got := sessionIDs(ticket(t, a, octo, 19)); !slices.Equal(got, []string{"/w/a@login-timeout"}) {
		t.Errorf("sessions of 19: %v", got)
	}
	s := ticket(t, a, octo, 19).Sessions[0]
	if s != session("/w/a", "login-timeout") {
		t.Errorf("session %+v, want every field as the hub serves it", s)
	}
	for _, n := range []int{20, 21} {
		if got := ticket(t, a, octo, n).Sessions; len(got) != 0 {
			t.Errorf("pull request %d from a fork has sessions %v", n, got)
		}
	}
}

// TestSessionsWorkIssues (requirement "Sessions work the issue of their
// branch or pull request").
func TestSessionsWorkIssues(t *testing.T) {
	a := joined(t, []Session{
		session("/w/a", "12-show-blocked-reason"),
		session("/w/b", "12-other-attempt"),
		session("/w/c", ""),
		session("/w/d", "login-timeout"),
		session("/w/12-show-blocked-reason", "main"),
		session("/w/e", "solo"),
	}, func(r *fakeRepo) {
		r.issues = []fakeIssue{{Number: 12}, {Number: 15}}
		r.pulls = []fakePull{{Number: 19, Head: "login-timeout", SHA: "a", Body: "fixes #15"}}
	})
	// Two sessions on one issue, by the leading number.
	if got := sessionIDs(ticket(t, a, octo, 12)); !slices.Equal(got, []string{"/w/a@12-show-blocked-reason", "/w/b@12-other-attempt"}) {
		t.Errorf("sessions of 12: %v", got)
	}
	// A branch without a number, through its pull request's text.
	if got := sessionIDs(ticket(t, a, octo, 15)); !slices.Equal(got, []string{"/w/d@login-timeout"}) {
		t.Errorf("sessions of 15: %v", got)
	}
	if got := sessionIDs(ticket(t, a, octo, 19)); !slices.Equal(got, []string{"/w/d@login-timeout"}) {
		t.Errorf("sessions of 19: %v", got)
	}
	// No branch, a folder name, and a branch with no pull request: nothing.
	for _, tk := range a.Tickets {
		for _, s := range tk.Sessions {
			if s.CWD == "/w/c" || s.CWD == "/w/12-show-blocked-reason" || s.CWD == "/w/e" {
				t.Errorf("%d has session %s", tk.Number, s.SessionID)
			}
		}
	}
}

// TestSameNumberInAnotherRepository (scenario "The same number in another
// repository").
func TestSameNumberInAnotherRepository(t *testing.T) {
	h := newHarness(t)
	h.setOrigin("/w/a", "git@github.com:octo-org/octo-repo.git")
	h.setOrigin("/w/b", "git@github.com:octo-org/other.git")
	h.svc.SetSessions([]Session{session("/w/a", "12-login"), session("/w/b", "main")})
	h.octoSet(func(r *fakeRepo) { r.issues = []fakeIssue{{Number: 12}} })
	h.gh.set("octo-org/other", func(r *fakeRepo) { r.issues = []fakeIssue{{Number: 12}} })
	a := h.fetch()
	if got := sessionIDs(ticket(t, a, octo, 12)); !slices.Equal(got, []string{"/w/a@12-login"}) {
		t.Errorf("sessions of octo-repo#12: %v", got)
	}
	if got := ticket(t, a, "github.com/octo-org/other", 12).Sessions; len(got) != 0 {
		t.Errorf("sessions of other#12: %v, want none", got)
	}
}
