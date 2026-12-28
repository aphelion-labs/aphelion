//go:build unix

package changes

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The tests of #153: the files that git tracks are one git diff, split by
// file without trusting the diff's text.

// gitCalls reads the changes in dir and returns the page and how many gits
// Read started, as git's own trace counts them (GIT_TRACE2_EVENT, from git
// 2.22 on): one "start" for each, and a git that a git started has a session
// id below its parent's.
func gitCalls(t *testing.T, dir string) (*Page, int) {
	t.Helper()
	events := filepath.Join(t.TempDir(), "events")
	t.Setenv("GIT_TRACE2_EVENT", events)
	p := read(t, dir)
	t.Setenv("GIT_TRACE2_EVENT", "")
	b, err := os.ReadFile(events)
	if err != nil {
		t.Fatalf("git wrote no trace: %v", err)
	}
	calls := 0
	for line := range strings.Lines(string(b)) {
		var e struct {
			Event string `json:"event"`
			SID   string `json:"sid"`
		}
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			t.Fatalf("git's trace %q: %v", line, err)
		}
		if e.Event == "start" && !strings.Contains(e.SID, "/") {
			calls++
		}
	}
	return p, calls
}

// changedFiles makes a repository with n committed files and changes a line
// of each.
func changedFiles(t *testing.T, n int) string {
	t.Helper()
	dir := newRepo(t)
	for i := range n {
		write(t, filepath.Join(dir, fmt.Sprintf("f%04d.txt", i)), "old\n")
	}
	commit(t, dir)
	for i := range n {
		write(t, filepath.Join(dir, fmt.Sprintf("f%04d.txt", i)), "new\n")
	}
	return dir
}

// The page of 1,000 changed files needs as many gits as that of one (#153,
// which measured 1.6 s for 1,000 files when each was a git diff of its own).
func TestGitCallsDoNotGrowWithTheFiles(t *testing.T) {
	isolate(t)
	const many = 1000 // the number of files of #153
	_, one := gitCalls(t, changedFiles(t, 1))
	p, calls := gitCalls(t, changedFiles(t, many))
	if calls != one {
		t.Errorf("the page of %d files started %d gits, that of one file %d", many, calls, one)
	}
	if got := len(p.files()); got != many {
		t.Errorf("the page has lines of %d files, want %d", got, many)
	}
	if got := strings.Count(p.text(), "\n+new\n"); got != many {
		t.Errorf("the page shows %d added lines, want %d", got, many)
	}
}

// A file that became a folder and a folder that became a file are each shown
// once, and each line points at its own file, not at the folder (#153: the
// diff of the name "a" held that of "a/b" too).
func TestAFileThatBecameAFolderAndBack(t *testing.T) {
	isolate(t)
	dir := newRepo(t)
	at := commit(t, dir, "a", "was a file\n", "d/b", "was in a folder\n")
	recordOrigin(t, dir, "git://127.0.0.1:1/r.git", at, true)
	sh(t, dir, "checkout", "-q", "-b", "work")
	// a becomes a folder in a commit, d a file in the index.
	sh(t, dir, "rm", "-q", "a")
	commit(t, dir, "a/b", "now in a folder\n")
	sh(t, dir, "rm", "-q", "-r", "d")
	write(t, filepath.Join(dir, "d"), "now a file\n")
	sh(t, dir, "add", "d")

	p := read(t, dir)
	want := map[string]string{
		"-was a file":            "a",
		"+now in a folder":       "a/b",
		"+now a file":            "d",
		"-was in a folder":       "d/b",
		"diff --git a/a b/a":     "a",
		"diff --git a/a/b b/a/b": "a/b",
		"diff --git a/d b/d":     "d",
		"diff --git a/d/b b/d/b": "d/b",
	}
	for _, l := range p.Lines {
		name, ok := want[l.Text]
		if !ok {
			continue
		}
		if l.File != filepath.Join(dir, name) {
			t.Errorf("%q points at %s, want %s", l.Text, l.File, filepath.Join(dir, name))
		}
		delete(want, l.Text)
	}
	for text := range want {
		t.Errorf("the page has no line %q, or has it twice:\n%s", text, p.text())
	}
	for _, line := range []string{"+now in a folder", "-was in a folder"} {
		if n := strings.Count(p.text(), line+"\n"); n != 1 {
			t.Errorf("the page shows %q %d times:\n%s", line, n, p.text())
		}
	}
}

// With each variable that changes how git reads a pathspec, the page is the
// same (#153: GIT_LITERAL_PATHSPECS hid every tracked change).
func TestPathspecVariables(t *testing.T) {
	isolate(t)
	dir := newRepo(t)
	commit(t, dir, "*.txt", "1\n", ":x", "1\n", "A.txt", "1\n", "a.txt", "1\n", "new.txt", "")
	write(t, filepath.Join(dir, "*.txt"), "2\n")
	write(t, filepath.Join(dir, ":x"), "2\n")
	write(t, filepath.Join(dir, "A.txt"), "2\n")
	write(t, filepath.Join(dir, "[ab].txt"), "new\n")
	want := read(t, dir)
	if len(want.files()) != 4 {
		t.Fatalf("the page without the variables:\n%s", want.text())
	}
	for _, v := range []string{"GIT_LITERAL_PATHSPECS", "GIT_GLOB_PATHSPECS", "GIT_ICASE_PATHSPECS", "GIT_NOGLOB_PATHSPECS"} {
		t.Run(v, func(t *testing.T) {
			t.Setenv(v, "1")
			if p := read(t, dir); !slices.Equal(p.Lines, want.Lines) {
				t.Errorf("with %s=1 the page is\n%s\nwant\n%s", v, p.text(), want.text())
			}
		})
	}
}

// File names and lines that look like the line that begins a file's diff, or
// like a hunk's header, do not move a line to another file (#153). The
// folder's settings change the prefixes and how names are quoted, which d
// sets back or reads either way.
func TestNamesAndLinesThatLookLikeHeadings(t *testing.T) {
	isolate(t)
	dir := newRepo(t)
	odd := []string{
		"b",
		"b b/b",                 // its line begins as b's does
		"x\ndiff --git a/b b/b", // a newline, then b's line
		"x\n@@ -1 +1 @@",        // a newline, then a hunk header
		"q\"\\\t\x01\x7fé ü",    // every kind of character git quotes
		"diff --git a/b b/b",    // b's line as a name
	}
	lines := "diff --git a/b b/b\n@@ -1,9 +1,9 @@\n--- a/b\n+++ b/b\n"
	var files []string
	for i, name := range odd {
		files = append(files, name, fmt.Sprintf("old %d\n", i))
	}
	commit(t, dir, files...)
	for i, name := range odd {
		write(t, filepath.Join(dir, name), fmt.Sprintf("new %d\n%s", i, lines))
	}
	for _, setting := range [][]string{{"diff.noprefix", "true"}, {"diff.mnemonicPrefix", "true"}, {"core.quotePath", "false"}} {
		t.Run(setting[0], func(t *testing.T) {
			sh(t, dir, "config", setting[0], setting[1])
			defer sh(t, dir, "config", "--unset", setting[0])
			p := read(t, dir)
			for i, name := range odd {
				file := filepath.Join(dir, name)
				var own []string // the lines that point at the file, in order
				for _, l := range p.Lines {
					if l.File == file {
						own = append(own, l.Text)
					}
				}
				// Its header of four lines, a hunk header, and the change,
				// whose added lines look like a diff's.
				want := []string{
					"@@ -1 +1,5 @@", fmt.Sprintf("-old %d", i), fmt.Sprintf("+new %d", i),
					"+diff --git a/b b/b", "+@@ -1,9 +1,9 @@", "+--- a/b", "++++ b/b",
				}
				if len(own) != 4+len(want) || !slices.Equal(own[4:], want) {
					t.Errorf("the lines of %q are %q, want a header and %q", name, own, want)
				}
			}
		})
	}
}
