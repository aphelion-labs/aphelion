//go:build unix

package changes

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

// The tests of task 3.3: changes requirement "The page shows committed,
// uncommitted and new files", and where each line of the page points.

// Scenario: Committed, uncommitted and new. Scenario: Ignored files.
func TestCommittedUncommittedAndNew(t *testing.T) {
	isolate(t)
	dir := newRepo(t)
	at := commit(t, dir, "a.go", "a1\n", "b.go", "b1\n", "e.go", "e1\n", ".gitignore", "*.log\n")
	recordOrigin(t, dir, "git://127.0.0.1:1/r.git", at, true)
	sh(t, dir, "checkout", "-q", "-b", "work")
	commit(t, dir, "a.go", "a2\n")
	write(t, filepath.Join(dir, "b.go"), "b2\n")
	write(t, filepath.Join(dir, "c.go"), "c1\n")
	sh(t, dir, "add", "c.go")
	write(t, filepath.Join(dir, "d.go"), "d1\n")
	if err := os.Remove(filepath.Join(dir, "e.go")); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "build.log"), "ignored\n")
	if err := os.Symlink("a.go", filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}

	p := read(t, dir)
	mustContain(t, "the page", p.text(), "+a2", "+b2", "+c1", "+d1", "-e1", "deleted file mode", "+a.go")
	for _, name := range []string{"a.go", "b.go", "c.go", "d.go", "e.go", "link"} {
		if !p.files()[filepath.Join(dir, name)] {
			t.Errorf("no line stands for %s", name)
		}
	}
	if strings.Contains(p.text(), "build.log") || p.files()[filepath.Join(dir, "build.log")] {
		t.Errorf("the page shows the ignored build.log:\n%s", p.text())
	}
}

// Scenario: A new pipe.
func TestANewPipe(t *testing.T) {
	isolate(t)
	dir := newRepo(t)
	commit(t, dir, "a.txt", "one\n")
	if err := syscall.Mkfifo(filepath.Join(dir, "fifo"), 0o644); err != nil {
		t.Fatal(err)
	}
	if n := noPage(t, dir); n.Reason != NoChanges {
		t.Errorf("with only a new pipe: %d %q", n.Reason, n.Text)
	}
	write(t, filepath.Join(dir, "b.txt"), "new\n")
	p := read(t, dir) // would wait for ever if git read the pipe
	mustContain(t, "the page", p.text(), "+new")
	if strings.Contains(p.text(), "fifo") {
		t.Errorf("the page names the pipe, which git does not list:\n%s", p.text())
	}
}

// Scenario: A repository inside the folder.
func TestARepositoryInsideTheFolder(t *testing.T) {
	isolate(t)
	dir := newRepo(t)
	commit(t, dir, "a.txt", "one\n")
	inner := filepath.Join(dir, "inner")
	if err := os.Mkdir(inner, 0o755); err != nil {
		t.Fatal(err)
	}
	sh(t, inner, "init", "-q")
	commit(t, inner, "secret.txt", "of the other repository\n")
	p := read(t, dir)
	mustContain(t, "the page", p.text(), "b/inner", "a git repository of its own")
	if !p.files()[inner] {
		t.Errorf("no line stands for %s", inner)
	}
	if strings.Contains(p.text(), "secret") || strings.Contains(p.text(), "of the other") {
		t.Errorf("the page shows what is inside the other repository:\n%s", p.text())
	}
}

// Every line points at its file and line: an added or unchanged line at its
// line, a removed one where it was removed, a header at the first change.
func TestLinesPointAtTheirFileAndLine(t *testing.T) {
	isolate(t)
	dir := newRepo(t)
	commit(t, dir, "f.txt", "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n", "gone.txt", "x\n")
	write(t, filepath.Join(dir, "f.txt"), "1\n2\n3\n4\n5\n6\nseven\n8\n10\n")
	if err := os.Remove(filepath.Join(dir, "gone.txt")); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "new.txt"), "n1\nn2\n")

	p := read(t, dir)
	f, gone, added := filepath.Join(dir, "f.txt"), filepath.Join(dir, "gone.txt"), filepath.Join(dir, "new.txt")
	want := map[string]Line{
		"diff --git a/f.txt b/f.txt":     {File: f, Line: 4}, // the hunk starts at 4, with three lines before the change
		"-7":                             {File: f, Line: 7},
		"+seven":                         {File: f, Line: 7},
		" 8":                             {File: f, Line: 8},
		"-9":                             {File: f, Line: 9}, // where 10 is now
		" 10":                            {File: f, Line: 9},
		"-x":                             {File: gone, Line: 1},
		"+n2":                            {File: added, Line: 2},
		"diff --git a/new.txt b/new.txt": {File: added, Line: 1},
	}
	for _, l := range p.Lines {
		if w, ok := want[l.Text]; ok {
			if l.File != w.File || l.Line != w.Line {
				t.Errorf("%q points at %s:%d, want %s:%d", l.Text, l.File, l.Line, w.File, w.Line)
			}
			delete(want, l.Text)
		}
		if l.File == "" || l.Line < 1 {
			t.Errorf("%q points at %q:%d", l.Text, l.File, l.Line)
		}
	}
	for text := range want {
		t.Errorf("the page has no line %q:\n%s", text, p.text())
	}
}

// The added and removed lines of a hunk, and git's "\ No newline at end of
// file" after one, are changes; headers and unchanged lines are not, also
// those that start with - or + (changes requirement "The page's keys").
func TestChangeLines(t *testing.T) {
	isolate(t)
	dir := newRepo(t)
	commit(t, dir, "f.txt", "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n-11\n+12", "g.txt", "x\n")
	write(t, filepath.Join(dir, "f.txt"), "uno\n2\n3\n4\n5\n6\n7\n8\n9\n10\n-11\n+12\n")
	write(t, filepath.Join(dir, "g.txt"), "y\n")

	var changes, kinds []string
	for _, l := range read(t, dir).Lines {
		if l.Change {
			changes = append(changes, l.Text)
		}
		kinds = append(kinds, string(l.Kind))
	}
	want := []string{"-1", "+uno", "-+12", `\ No newline at end of file`, "++12", "-x", "+y"}
	if !slices.Equal(changes, want) {
		t.Errorf("the changes are %q, want %q", changes, want)
	}
	// What each line is, for its colour (changes requirement "The page tells
	// its lines apart by the user's colours"): f.txt with two places, whose
	// last line lacked its newline, then g.txt.
	wantKinds := []string{
		"file", "file", "file", "file",
		"place", "removed", "added", "", "", "",
		"place", "", "", "", "removed", "", "added",
		"file", "file", "file", "file", "place", "removed", "added",
	}
	if !slices.Equal(kinds, wantKinds) {
		t.Errorf("the lines are %q, want %q", kinds, wantKinds)
	}
}

// Scenario: A file name with a newline (changes requirement "File names and
// contents are only text to Neovim"): no line of the page holds a newline,
// and the file's line names the file as it is called.
func TestANameWithANewline(t *testing.T) {
	isolate(t)
	dir := newRepo(t)
	commit(t, dir, "a.txt", "one\n")
	write(t, filepath.Join(dir, "a.txt"), "two\n")
	odd := filepath.Join(dir, "x\ny")
	write(t, odd, "odd\n")
	inner := filepath.Join(dir, "p\nq") // named by this package, not in git's diff
	if err := os.Mkdir(inner, 0o755); err != nil {
		t.Fatal(err)
	}
	sh(t, inner, "init", "-q")

	p := read(t, dir)
	for _, l := range append(p.Lines, Line{Text: p.First}) {
		if strings.ContainsAny(l.Text, "\n") {
			t.Errorf("a line holds a newline: %q", l.Text)
		}
	}
	if !p.files()[odd] || !p.files()[inner] {
		t.Errorf("no line stands for the names with a newline:\n%s", p.text())
	}
	mustContain(t, "the page", p.text(), "+two", "+odd")
}

// d says why it shows no page (changes requirement "d says why it shows no
// page"); the TUI shows these.
func TestWhyThereIsNoPage(t *testing.T) {
	isolate(t)
	t.Run("not a git folder", func(t *testing.T) {
		dir := t.TempDir()
		if n := noPage(t, dir); n.Reason != NotGit || !strings.Contains(n.Text, "has no git") {
			t.Errorf("got %d %q", n.Reason, n.Text)
		}
	})
	t.Run("a git directory", func(t *testing.T) {
		dir := newRepo(t)
		if n := noPage(t, filepath.Join(dir, ".git")); n.Reason != NotGit {
			t.Errorf("got %d %q", n.Reason, n.Text)
		}
	})
	t.Run("folder gone", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "gone")
		if n := noPage(t, dir); n.Reason != FolderGone || !strings.Contains(n.Text, dir) {
			t.Errorf("got %d %q", n.Reason, n.Text)
		}
	})
	t.Run("nothing changed", func(t *testing.T) {
		dir := newRepo(t)
		at := commit(t, dir, "a.txt", "one\n")
		recordOrigin(t, dir, "git://127.0.0.1:1/r.git", at, true)
		n := noPage(t, dir)
		if n.Reason != NoChanges {
			t.Errorf("got %d %q", n.Reason, n.Text)
		}
		mustContain(t, "the reason", n.Text, "Nothing changed", "origin/main", sh(t, dir, "rev-parse", "--short", at))
	})
	t.Run("git refuses", func(t *testing.T) {
		// git's own message, as it is: the TUI cleans it.
		dir := newRepo(t)
		commit(t, dir, "a.txt", "one\n")
		write(t, filepath.Join(dir, ".git", "config"), "\x1b[31m\n")
		if n := noPage(t, dir); n.Reason != GitFailed || !strings.Contains(n.Text, "config") {
			t.Errorf("got %d %q", n.Reason, n.Text)
		}
	})
	t.Run("no git on PATH", func(t *testing.T) {
		t.Setenv("PATH", t.TempDir())
		if n := noPage(t, t.TempDir()); n.Reason != NoGit || !strings.Contains(n.Text, "needs git") {
			t.Errorf("got %d %q", n.Reason, n.Text)
		}
	})
	t.Run("an old git", func(t *testing.T) {
		bin := t.TempDir()
		write(t, filepath.Join(bin, "git"), "#!/bin/sh\necho 'git version 2.25.5'\n")
		if err := os.Chmod(filepath.Join(bin, "git"), 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", bin)
		n := noPage(t, t.TempDir())
		if n.Reason != OldGit {
			t.Errorf("got %d %q", n.Reason, n.Text)
		}
		mustContain(t, "the reason", n.Text, MinGit, "2.25.5")
	})
}

// The oldest git: the version just below MinGit is refused, MinGit and
// newer releases are not (as ADR 0025 checks tmux and Neovim).
func TestAtLeast(t *testing.T) {
	for found, ok := range map[string]bool{
		"git version 2.25.5": false, "git version " + MinGit: true, "git version 2.53.0": true,
		"git version 2.39.3 (Apple Git-146)": true, "git version 2.43.0.windows.1": true,
		"git version 3.0": true, "git version 1.99.9": false,
	} {
		if got := atLeast(found, MinGit); got != ok {
			t.Errorf("atLeast(%q, %s) = %v", found, MinGit, got)
		}
	}
}

// Ending the context ends git (design.md D 1, OD 6).
func TestEndingTheContextEndsGit(t *testing.T) {
	isolate(t)
	bin := t.TempDir()
	started := filepath.Join(bin, "started")
	if err := syscall.Mkfifo(started, 0o600); err != nil {
		t.Fatal(err)
	}
	// A stand-in git that answers its version, says through the pipe that
	// it runs, and then never ends.
	write(t, filepath.Join(bin, "git"), "#!/bin/sh\n[ \"$1\" = version ] && { echo 'git version 9.0.0'; exit 0; }\n"+
		"echo started >'"+started+"'\nexec sleep infinity\n")
	if err := os.Chmod(filepath.Join(bin, "git"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error)
	go func() {
		_, err := Read(ctx, t.TempDir())
		done <- err
	}()
	if _, err := os.ReadFile(started); err != nil { // returns once git runs
		t.Fatal(err)
	}
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Errorf("Read = %v, want context.Canceled", err)
	}
}

// Ending the context ends the programs that git started too, which else keep
// its output open, so that Read would wait for them, also when git itself
// has ended (review of #141).
func TestEndingTheContextEndsGitsChildren(t *testing.T) {
	isolate(t)
	for name, last := range map[string]string{"git still runs": "wait", "git has ended": "exit 1"} {
		t.Run(name, func(t *testing.T) {
			bin := t.TempDir()
			started := filepath.Join(bin, "started")
			if err := syscall.Mkfifo(started, 0o600); err != nil {
				t.Fatal(err)
			}
			// A stand-in git whose child, which says its process id and
			// git's through the pipe, never ends.
			write(t, filepath.Join(bin, "git"), "#!/bin/sh\n[ \"$1\" = version ] && { echo 'git version 9.0.0'; exit 0; }\n"+
				"sleep infinity &\necho $! $$ >'"+started+"'\n"+last+"\n")
			if err := os.Chmod(filepath.Join(bin, "git"), 0o755); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
			ctx, cancel := context.WithCancel(context.Background())
			done := make(chan error)
			go func() {
				_, err := Read(ctx, t.TempDir())
				done <- err
			}()
			out, err := os.ReadFile(started) // returns once the child runs
			if err != nil {
				t.Fatal(err)
			}
			var child, git int
			if _, err := fmt.Sscan(string(out), &child, &git); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = syscall.Kill(child, syscall.SIGKILL) })
			for last != "wait" && syscall.Kill(git, 0) == nil {
				time.Sleep(time.Millisecond) // until Read has seen the end of git
			}
			time.Sleep(10 * time.Millisecond) // so that Read now waits for git's output; too short, the test only shows less
			cancel()
			// Read returns only once the child has ended, as it holds git's
			// output.
			if err := <-done; !errors.Is(err, context.Canceled) {
				t.Errorf("Read = %v, want context.Canceled", err)
			}
		})
	}
}
