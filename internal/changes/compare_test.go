//go:build unix

package changes

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The tests of task 3.2: changes requirements "The page compares with where
// the branch left origin's default branch", "The page shows what git cannot
// compare with as it is" and "Reading the changes contacts no remote".

// Scenario: A branch of its own.
func TestABranchOfItsOwn(t *testing.T) {
	isolate(t)
	s := listen(t)
	dir := newRepo(t)
	left := commit(t, dir, "a.txt", "one\n", "b.txt", "one\n")
	recordOrigin(t, dir, "git://"+s.addr()+"/r.git", left, true)
	sh(t, dir, "checkout", "-q", "-b", "80-diff")
	commit(t, dir, "a.txt", "two\n")
	commit(t, dir, "c.txt", "new in a commit\n")
	// origin/main moves on; what it got since is not the branch's.
	sh(t, dir, "checkout", "-q", "main")
	later := commit(t, dir, "z.txt", "on main later\n")
	sh(t, dir, "update-ref", "refs/remotes/origin/main", later)
	sh(t, dir, "checkout", "-q", "80-diff")
	write(t, filepath.Join(dir, "b.txt"), "not committed\n")

	p := read(t, dir)
	short := sh(t, dir, "rev-parse", "--short", left)
	mustContain(t, "the first line", p.First, "origin/main", short, "80-diff")
	mustContain(t, "the page", p.text(), "+two", "+new in a commit", "+not committed")
	if strings.Contains(p.text(), "z.txt") {
		t.Errorf("the page shows z.txt, which only origin/main got:\n%s", p.text())
	}
	if p.Top != dir {
		t.Errorf("Top = %q, want %q", p.Top, dir)
	}
	if n := s.got(t); n != 0 {
		t.Errorf("the server got %d connections", n)
	}
}

// Scenario: On the default branch.
func TestOnTheDefaultBranch(t *testing.T) {
	isolate(t)
	dir := newRepo(t)
	pushed := commit(t, dir, "a.txt", "one\n", "b.txt", "one\n")
	recordOrigin(t, dir, "git://127.0.0.1:1/r.git", pushed, true)
	commit(t, dir, "a.txt", "not pushed\n")
	write(t, filepath.Join(dir, "b.txt"), "not committed\n")

	p := read(t, dir)
	mustContain(t, "the first line", p.First, "not pushed to origin/main yet", sh(t, dir, "rev-parse", "--short", pushed))
	mustContain(t, "the page", p.text(), "+not pushed", "+not committed")
}

// Scenario: No remote origin.
func TestNoRemoteOrigin(t *testing.T) {
	isolate(t)
	dir := newRepo(t)
	commit(t, dir, "a.txt", "one\n", "b.txt", "one\n")
	commit(t, dir, "a.txt", "committed\n")
	write(t, filepath.Join(dir, "b.txt"), "not committed\n")

	p := read(t, dir)
	mustContain(t, "the first line", p.First, "no remote origin", "not committed")
	mustContain(t, "the page", p.text(), "+not committed")
	if strings.Contains(p.text(), "+committed") {
		t.Errorf("the page shows the committed change of a.txt:\n%s", p.text())
	}
}

// Scenario: No network. Also when origin's default branch is not recorded,
// and when HEAD shares no commit with it, git asks no remote.
func TestNoNetwork(t *testing.T) {
	isolate(t)
	for _, c := range []struct {
		name    string
		def     bool
		related bool
	}{{"recorded", true, true}, {"not recorded", false, true}, {"unrelated", true, false}} {
		t.Run(c.name, func(t *testing.T) {
			s := listen(t)
			dir := newRepo(t)
			at := commit(t, dir, "a.txt", "one\n")
			if !c.related {
				sh(t, dir, "checkout", "-q", "--orphan", "other")
				at = commit(t, dir, "o.txt", "other root\n")
				sh(t, dir, "checkout", "-q", "main")
			}
			recordOrigin(t, dir, "git://"+s.addr()+"/r.git", at, c.def)
			sh(t, dir, "config", "remote.origin.pushurl", "git://"+s.addr()+"/push.git")
			write(t, filepath.Join(dir, "a.txt"), "two\n")
			read(t, dir)
			if n := s.got(t); n != 0 {
				t.Errorf("the server got %d connections", n)
			}
		})
	}
}

// Scenario: origin without a recorded default branch.
func TestOriginWithoutARecordedDefaultBranch(t *testing.T) {
	isolate(t)
	dir := newRepo(t)
	at := commit(t, dir, "a.txt", "one\n")
	recordOrigin(t, dir, "git://127.0.0.1:1/r.git", at, false)
	commit(t, dir, "a.txt", "committed\n")
	write(t, filepath.Join(dir, "b.txt"), "new\n")
	sh(t, dir, "add", "b.txt")

	p := read(t, dir)
	mustContain(t, "the first line", p.First, "default branch of origin is not known here",
		"git remote set-head origin --auto", "not committed")
	mustContain(t, "the page", p.text(), "+new")
	if strings.Contains(p.text(), "+committed") {
		t.Errorf("the page shows a committed change:\n%s", p.text())
	}
}

// Scenario: origin renamed its default branch. After git fetch --prune,
// refs/remotes/origin/HEAD still names the branch that is gone.
func TestOriginRenamedItsDefaultBranch(t *testing.T) {
	isolate(t)
	dir := newRepo(t)
	at := commit(t, dir, "a.txt", "one\n")
	recordOrigin(t, dir, "git://127.0.0.1:1/r.git", at, true)
	sh(t, dir, "update-ref", "refs/remotes/origin/trunk", at)
	sh(t, dir, "update-ref", "-d", "refs/remotes/origin/main")
	commit(t, dir, "a.txt", "committed\n")
	write(t, filepath.Join(dir, "b.txt"), "new\n")

	p := read(t, dir)
	mustContain(t, "the first line", p.First, "default branch of origin is not known here",
		"git remote set-head origin --auto", "not committed")
	mustContain(t, "the page", p.text(), "+new")
	if strings.Contains(p.text(), "+committed") {
		t.Errorf("the page shows a committed change:\n%s", p.text())
	}
}

// Scenario: No commit shared with origin.
func TestNoCommitSharedWithOrigin(t *testing.T) {
	isolate(t)
	dir := newRepo(t)
	sh(t, dir, "checkout", "-q", "--orphan", "other")
	other := commit(t, dir, "o.txt", "other root\n")
	sh(t, dir, "checkout", "-q", "--orphan", "main")
	sh(t, dir, "rm", "-q", "-r", "--cached", ".")
	if err := os.Remove(filepath.Join(dir, "o.txt")); err != nil {
		t.Fatal(err)
	}
	commit(t, dir, "a.txt", "one\n")
	recordOrigin(t, dir, "git://127.0.0.1:1/r.git", other, true)
	write(t, filepath.Join(dir, "a.txt"), "two\n")

	p := read(t, dir)
	mustContain(t, "the first line", p.First, "HEAD shares no commit with origin/main", "not committed")
	mustContain(t, "the page", p.text(), "+two")
	if strings.Contains(p.text(), "o.txt") {
		t.Errorf("the page compares with origin/main:\n%s", p.text())
	}
}

// Scenario: No commit yet, with and without origin.
func TestNoCommitYet(t *testing.T) {
	isolate(t)
	for _, origin := range []bool{false, true} {
		dir := newRepo(t)
		if origin {
			sh(t, dir, "remote", "add", "origin", "git://127.0.0.1:1/r.git")
		}
		write(t, filepath.Join(dir, "staged.txt"), "staged\n")
		sh(t, dir, "add", "staged.txt")
		write(t, filepath.Join(dir, "new.txt"), "not tracked\n")

		p := read(t, dir)
		mustContain(t, "the first line", p.First, "no commit yet", "every file is new")
		mustContain(t, "the page", p.text(), "new file mode", "+staged", "+not tracked")
		if strings.Count(p.text(), "new file mode") != 2 {
			t.Errorf("want both files new:\n%s", p.text())
		}
	}
}
