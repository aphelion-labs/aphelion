package tickets

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

const other = "github.com/octo-org/other"

// twoRepos sets up octo with pull request 19 on the branch login-timeout, and
// the folders /w/new, in the same repository, and /w/other, in octo-org/other
// with issue 7, in which no session runs yet.
func (h *harness) twoRepos() {
	h.octo("main", func(r *fakeRepo) {
		r.pulls = []fakePull{{Number: 19, Head: "login-timeout", SHA: "abc"}}
	})
	h.setOrigin("/w/new", "git@github.com:octo-org/octo-repo.git")
	h.setOrigin("/w/other", "git@github.com:octo-org/other.git")
	h.gh.set("octo-org/other", func(r *fakeRepo) { r.issues = []fakeIssue{{Number: 7}} })
}

// startTwo adds the sessions in /w/new and /w/other.
func (h *harness) startTwo() {
	h.svc.SetSessions([]Session{session("/w/octo", "main"), session("/w/new", "login-timeout"), session("/w/other", "main")})
}

// wantTwo fails unless a holds both repositories, in octo-org/other the
// problem reason ("" for none), and the session in /w/new on 19 when octo's
// entries are held.
func wantTwo(t *testing.T, a Answer, reason string, entries bool) {
	t.Helper()
	if len(a.Repos) != 2 || a.Repos[0].Repo != octo || a.Repos[1].Repo != other {
		t.Fatalf("repos %s, want octo-repo and other", mustJSON(t, a.Repos))
	}
	if p := a.Repos[1].Problem; (p == nil) != (reason == "") || p != nil && p.Reason != reason {
		t.Fatalf("problem of other %s, want %q", mustJSON(t, p), reason)
	}
	if !entries {
		return
	}
	if got := sessionIDs(ticket(t, a, octo, 19)); !slices.Equal(got, []string{"/w/new@login-timeout"}) {
		t.Errorf("sessions of 19: %v, want the one in /w/new", got)
	}
}

// TestClientLeavesDuringLookup: a check that ends while git runs forgets
// nothing (requirement "A failed check still answers").
func TestClientLeavesDuringLookup(t *testing.T) {
	for _, c := range []struct{ name, dir string }{
		{"in the same folder", "/w/octo"},
		{"in a new folder of the repository", "/w/new"},
	} {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(t)
			h.twoRepos()
			h.fetch()
			h.svc.SetSessions([]Session{session(c.dir, "login-timeout")})
			n := len(h.lookedUp())
			h.setOnLookup(func(ctx context.Context, _ string) error {
				<-ctx.Done()
				return ctx.Err()
			})
			ctx, cancel := context.WithCancel(t.Context())
			done := make(chan error, 1)
			go func() {
				_, err := h.svc.Fetch(ctx)
				done <- err
			}()
			eventually(t, "the lookup", func() bool { return len(h.lookedUp()) > n })
			cancel()
			if err := <-done; err == nil {
				t.Error("Fetch returned no error after its context ended")
			}
			h.idle()

			h.setOnLookup(nil)
			h.clk.Advance(time.Minute)
			h.gh.srv.Close()
			a := h.fetch()
			if len(a.Repos) != 1 || a.Repos[0].CheckedAt == nil || !a.Repos[0].CheckedAt.Equal(start) || !slices.Equal(numbers(a), []int{19}) {
				t.Errorf("answer %s, want the entries of the first check", mustJSON(t, a))
			}
		})
	}
}

// TestLookupFailsForAMoment: a git that could not run says nothing about the
// folder, so its repository is still checked and served.
func TestLookupFailsForAMoment(t *testing.T) {
	h := newHarness(t)
	h.octo("12-x", func(r *fakeRepo) { r.issues = []fakeIssue{{Number: 12}} })
	h.fetch()
	h.setOnLookup(func(context.Context, string) error { return errors.New("fork/exec: resource temporarily unavailable") })
	h.clk.Advance(time.Minute)
	a := h.fetch()
	if len(a.Repos) != 1 || !a.Repos[0].CheckedAt.Equal(start.Add(time.Minute)) {
		t.Fatalf("repos %s, want octo-repo checked again", mustJSON(t, a.Repos))
	}
	if got := sessionIDs(ticket(t, a, octo, 12)); len(got) != 1 {
		t.Errorf("sessions of 12: %v, want the one in /w/octo", got)
	}
}

// TestGitThatDoesNotAnswer: git that says no is an answer; git that was
// killed or not started is an error.
func TestGitThatDoesNotAnswer(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git on the path")
	}
	dir := gitRepo(t, "")
	if addr, err := gitOrigin(t.Context(), dir); addr != "" || err != nil {
		t.Errorf("without origin: %q, %v, want no address and no error", addr, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := gitOrigin(ctx, dir); err == nil {
		t.Error("no error after the context ended")
	}
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte("#!/bin/sh\nkill -9 $$\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	if _, err := gitOrigin(t.Context(), dir); err == nil {
		t.Error("no error from a git that was killed")
	}
}

// TestSessionsThatStartDuringAPause: sessions in folders not looked up
// before are served at once, without a request (requirements "A pause still
// answers" and "Sessions work the pull request of their branch").
func TestSessionsThatStartDuringAPause(t *testing.T) {
	paused := func(t *testing.T) *harness {
		h := newHarness(t)
		h.twoRepos()
		h.fetch()
		h.rateLimit(http.StatusTooManyRequests, map[string]string{"Retry-After": "600"}, "")
		h.fetch()
		return h
	}
	check := func(t *testing.T, h *harness, a Answer, sent int) {
		t.Helper()
		wantTwo(t, a, ReasonRateLimited, true)
		if r := a.Repos[1]; r.CheckedAt != nil || !r.Problem.RetryAt.Equal(start.Add(10*time.Minute)) {
			t.Errorf("repo %s, want no check and the end of the pause", mustJSON(t, r))
		}
		if h.sent() != sent {
			t.Error("a request during the pause")
		}
	}
	t.Run("fetch", func(t *testing.T) {
		h := paused(t)
		n := h.sent()
		h.startTwo()
		check(t, h, h.fetch(), n)
	})
	t.Run("follow", func(t *testing.T) {
		h := paused(t)
		n := h.sent()
		h.startTwo()
		check(t, h, next(t, h.svc.Follow(t.Context())), n)
	})
	t.Run("while a client follows", func(t *testing.T) {
		h := paused(t)
		n := h.sent()
		ch := h.svc.Follow(t.Context())
		next(t, ch)
		h.startTwo()
		check(t, h, next(t, ch), n)
	})
}

// TestSessionsThatStartDuringACheck: sessions that start after the check
// looked up the folders are in its answer, however the check ends
// (requirement "An answer holds the repositories and their tickets").
func TestSessionsThatStartDuringACheck(t *testing.T) {
	for _, c := range []struct {
		name    string
		prepare func(h *harness)
		reason  string // the problem of the new repository
		entries bool   // whether the check reads octo's entries
	}{
		{"complete", func(*harness) {}, "", true},
		{"no credential", func(h *harness) { h.setToken("") }, ReasonNoCredential, false},
		{"unreachable", func(h *harness) { h.gh.srv.Close() }, ReasonUnreachable, false},
		{"rate limited", func(h *harness) {
			h.rateLimit(http.StatusTooManyRequests, map[string]string{"Retry-After": "600"}, "")
		}, ReasonRateLimited, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(t)
			h.twoRepos()
			c.prepare(h)
			h.setOnLookup(func(_ context.Context, dir string) error {
				if dir == "/w/octo" {
					h.startTwo()
				}
				return nil
			})
			wantTwo(t, h.fetch(), c.reason, c.entries)
		})
	}
}

// TestFollowerJoinsACheckThatMissedASession: a session that started during a
// fetch's check, before the follower joined it, is in the follower's first
// line, and its repository is checked at once (requirement "Checks repeat
// while a client follows").
func TestFollowerJoinsACheckThatMissedASession(t *testing.T) {
	h := newHarness(t)
	h.twoRepos()
	release := h.gh.holdFirst()
	fetched := make(chan Answer, 1)
	go func() {
		a, _ := h.svc.Fetch(t.Context())
		fetched <- a
	}()
	eventually(t, "the check to begin", func() bool { return h.gh.count() == 1 })
	h.startTwo()
	ch := h.svc.Follow(t.Context())
	eventually(t, "the follower to join", func() bool {
		h.svc.mu.Lock()
		defer h.svc.mu.Unlock()
		return len(h.svc.followers) == 1
	})
	release()
	wantTwo(t, <-fetched, "", true)
	a := next(t, ch)
	wantTwo(t, a, "", true)
	ticket(t, a, other, 7)
}

// TestSessionStartsDuringAFollowersCheck: its repository is checked as soon
// as the running check has ended, before the follower's first line.
func TestSessionStartsDuringAFollowersCheck(t *testing.T) {
	h := newHarness(t)
	h.twoRepos()
	release := h.gh.holdFirst()
	ch := h.svc.Follow(t.Context())
	eventually(t, "the check to begin", func() bool { return h.gh.count() == 1 })
	h.startTwo()
	eventually(t, "the rejoin to end", func() bool {
		h.svc.mu.Lock()
		defer h.svc.mu.Unlock()
		return !h.svc.rejoining
	})
	release()
	a := next(t, ch)
	wantTwo(t, a, "", true)
	ticket(t, a, other, 7)
}
