//go:build unix

package changes

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
)

// The tests of a folder that an agent changes while d reads it, between two
// gits of d and while one git reads, and of a git that fails (review of #154).

// standIn puts a git first on PATH that runs the shell text do in dir, with
// n the number of this git of d, from 1, and git the real one, and then the
// real git, unless do ends it. It returns how many gits ran since the last
// time it was asked.
func standIn(t *testing.T, dir, do string) (calls func() int) {
	t.Helper()
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	count := filepath.Join(bin, "count")
	write(t, count, "0\n")
	write(t, filepath.Join(bin, "git"), "#!/bin/sh\nread n <'"+count+"'; n=$((n + 1)); echo $n >'"+count+"'\n"+
		"git='"+git+"'; state='"+bin+"'; at=$PWD; cd '"+dir+"' || exit 1\n"+do+"\ncd \"$at\" || exit 1\nexec \"$git\" \"$@\"\n")
	if err := os.Chmod(filepath.Join(bin, "git"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	return func() int {
		b, err := os.ReadFile(count)
		if err != nil {
			t.Fatal(err)
		}
		n, err := strconv.Atoi(strings.TrimSpace(string(b)))
		if err != nil {
			t.Fatal(err)
		}
		write(t, count, "0\n")
		return n
	}
}

// changedSession makes a repository on a branch of its own that left
// origin's main, whose a.txt is changed, with many lines so that its diff
// does not fit into a pipe, m.txt and z.txt are changed, still.txt is not,
// and new.txt is new.
func changedSession(t *testing.T) string {
	t.Helper()
	dir := newRepo(t)
	at := commit(t, dir, "a.txt", "old\n", "m.txt", "m1\n", "still.txt", "still\n", "z.txt", "z1\n")
	recordOrigin(t, dir, "git://127.0.0.1:1/r.git", at, true)
	sh(t, dir, "checkout", "-q", "-b", "work")
	const lines = 40000 // of 6 bytes or more, where Linux's pipe holds 64 KiB (pipe(7))
	var b strings.Builder
	for i := range lines {
		fmt.Fprintf(&b, "a%d\n", i)
	}
	write(t, filepath.Join(dir, "a.txt"), b.String())
	write(t, filepath.Join(dir, "m.txt"), "m2\n")
	write(t, filepath.Join(dir, "z.txt"), "z2\n")
	write(t, filepath.Join(dir, "new.txt"), "new\n")
	return dir
}

// of are the page's lines that stand for the file called name in dir.
func (p *Page) of(dir, name string) []string {
	var lines []string
	for _, l := range p.Lines {
		if l.File == filepath.Join(dir, name) {
			lines = append(lines, l.Text)
		}
	}
	return lines
}

// Whatever changes in the folder before any one of the gits of d, there is a
// page, with a.txt, which nobody touched, whole and once.
func TestTheFolderChangesBetweenTwoGits(t *testing.T) {
	isolate(t)
	for _, c := range []struct {
		name, do string
		noOrigin bool
		check    func(t *testing.T, dir string, p *Page)
	}{
		{name: "a file is edited", do: "echo edited >still.txt"},
		{name: "a file goes", do: "rm still.txt z.txt"},
		{name: "a file becomes a folder", do: "rm z.txt; mkdir z.txt; echo in >z.txt/in"},
		{name: "everything is committed", do: `"$git" add -A; "$git" commit -q -m c`},
		{name: "a new file is added to the index", do: `"$git" add new.txt`, check: func(t *testing.T, _ string, p *Page) {
			if n := strings.Count(p.text(), "\n+new\n"); n != 1 {
				t.Errorf("the page shows new.txt %d times", n)
			}
		}},
		{name: "a new file goes", do: "rm new.txt"},
		{name: "a new file becomes a folder", do: "rm new.txt; mkdir new.txt; echo in >new.txt/in", check: func(t *testing.T, dir string, p *Page) {
			if strings.Contains(p.text(), "a git repository of its own") {
				t.Errorf("the page calls new.txt a repository: %q", p.of(dir, "new.txt"))
			}
		}},
		{name: "origin's branch goes", do: `"$git" update-ref -d refs/remotes/origin/main`},
		{name: "the branch loses its commits", do: `"$git" update-ref -d HEAD`},
		{name: "the branch loses its commits, no origin", do: `"$git" update-ref -d HEAD`, noOrigin: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			for k := 1; ; k++ {
				dir := changedSession(t)
				if c.noOrigin {
					sh(t, dir, "remote", "remove", "origin")
				}
				path := os.Getenv("PATH")
				calls := standIn(t, dir, fmt.Sprintf("[ $n != %d ] || { %s; }", k, c.do))
				p, err := Read(t.Context(), dir)
				t.Setenv("PATH", path)
				if calls() < k {
					break // every git of d had its turn
				}
				if err != nil {
					// The page can be empty only when all was committed first.
					var n *NoPage
					if errors.As(err, &n) && n.Reason == NoChanges && c.noOrigin {
						continue
					}
					t.Errorf("before git %d: no page: %v", k, err)
					continue
				}
				if n := strings.Count(p.text(), "\n+a7\n"); n != 1 {
					t.Errorf("before git %d: the page shows a.txt %d times", k, n)
				}
				if c.check != nil {
					c.check(t, dir, p)
				}
			}
		})
	}
}

// held is what a standIn does to run the text while in the middle of the git
// that compares what git tracks: git has listed the files and waits, as the
// diff of a.txt does not fit into the pipe that nobody reads yet.
func held(while string) string {
	return `case "$*" in *--no-index*) ;; *" diff "*)
	echo x >>"$state/diffs"; read first <"$state/first" || first=yes
	{ "$git" "$@"; echo $? >"$state/status"; } | { dd bs=1 count=1 2>"$state/dd"; ` + while + `
	echo no >"$state/first"; cat; }
	read status <"$state/status"; exit $status ;;
esac`
}

// A file that goes while git reads ends git. The second run finds it gone, so
// the page shows everything, for one git more.
func TestGitFailsOnce(t *testing.T) {
	isolate(t)
	dir := changedSession(t)
	calls := standIn(t, dir, held(`[ $first = no ] || rm m.txt`))
	p := read(t, dir)
	failed := calls()
	mustContain(t, "m.txt", strings.Join(p.of(dir, "m.txt"), "\n"), "deleted file mode", "-m1")
	mustContain(t, "the page", p.text(), "+a7\n", "+z2\n", "+new\n")
	again := read(t, dir) // m.txt is gone already
	if n := calls(); failed != n+1 {
		t.Errorf("d started %d gits when one failed, and %d when none did", failed, n)
	}
	if !slices.Equal(p.Lines, again.Lines) {
		t.Error("the page after a git that failed is another than without")
	}
}

// When git fails each time, there is no page but git's own message, in a
// folder that changes and in one that stands still (changes requirement "No
// page shows changes that are gone").
func TestGitFailsEachTime(t *testing.T) {
	isolate(t)
	path := os.Getenv("PATH")
	for _, c := range []struct {
		name string
		// set changes the folder or puts a standIn on PATH, and returns what
		// git's message holds.
		set func(t *testing.T, dir string) []string
	}{
		{"a file goes in each run", func(t *testing.T, dir string) []string {
			standIn(t, dir, `echo m2 >m.txt; `+held(`rm m.txt`))
			return []string{"fatal: ", "stat 'm.txt'"}
		}},
		{"a pipe in place of a file", func(t *testing.T, dir string) []string {
			if err := os.Remove(filepath.Join(dir, "m.txt")); err != nil {
				t.Fatal(err)
			}
			if err := syscall.Mkfifo(filepath.Join(dir, "m.txt"), 0o644); err != nil {
				t.Fatal(err)
			}
			return []string{"fatal: ", "cannot hash m.txt"}
		}},
		{"a missing blob in a sparse checkout", func(t *testing.T, dir string) []string {
			// sub/s.txt came in a commit and is not in the folder, and its
			// content is missing.
			commit(t, dir, "sub/s.txt", "sparse\n")
			blob := sh(t, dir, "rev-parse", "HEAD:sub/s.txt")
			sh(t, dir, "config", "core.sparseCheckout", "true")
			write(t, filepath.Join(dir, ".git", "info", "sparse-checkout"), "/*\n!/sub/\n")
			sh(t, dir, "read-tree", "-m", "-u", "HEAD")
			if _, err := os.Stat(filepath.Join(dir, "sub", "s.txt")); !errors.Is(err, fs.ErrNotExist) {
				t.Fatalf("sub/s.txt is in the folder: %v", err)
			}
			if err := os.Remove(filepath.Join(dir, ".git", "objects", blob[:2], blob[2:])); err != nil {
				t.Fatal(err)
			}
			return []string{"fatal: ", blob}
		}},
		{"a signal", func(t *testing.T, dir string) []string {
			standIn(t, dir, `case "$*" in *--patch-with-raw*) kill -KILL $$ ;; esac`)
			return []string{"git was ended by a signal: killed"}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("PATH", path) // set back after the case, which may change it
			dir := changedSession(t)
			want := c.set(t, dir)
			n := noPage(t, dir)
			if n.Reason != GitFailed {
				t.Errorf("the reason is %d", n.Reason)
			}
			mustContain(t, "the message", n.Text, want...)
		})
	}
}

// An agent writes, cuts short, replaces, moves and deletes files, tracked
// and new, without a pause, while d is pressed many times: each time there is
// a page, which shows still.txt, that nobody writes, whole, or git's message.
func TestAnAgentKeepsWriting(t *testing.T) {
	isolate(t)
	dir := newRepo(t)
	const files = 40 // enough that git reads some while others change
	var all []string
	for i := range files {
		all = append(all, fmt.Sprintf("f%02d.txt", i), "old\n")
	}
	commit(t, dir, append(all, "still.txt", "still 1\n")...)
	write(t, filepath.Join(dir, "still.txt"), "still 2\n")

	// A git that a signal ends leaves no core and no crash report: with a limit
	// of 1 byte the kernel starts no program for one either (do_coredump in
	// Linux's fs/coredump.c).
	var core syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_CORE, &core); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Setrlimit(syscall.RLIMIT_CORE, &syscall.Rlimit{Cur: min(1, core.Max), Max: core.Max}); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = syscall.Setrlimit(syscall.RLIMIT_CORE, &core) }()

	ctx, stop := context.WithCancel(t.Context())
	var agents sync.WaitGroup
	defer agents.Wait()
	defer stop()
	// Two at once. Each error is one of the other's having been faster.
	for agent := range 2 {
		agents.Go(func() {
			long := []byte(strings.Repeat("a line of the agent's\n", 1000)) // some pages of memory
			for i := agent; ctx.Err() == nil; i++ {
				file := filepath.Join(dir, fmt.Sprintf("f%02d.txt", i%files))
				fresh := filepath.Join(dir, fmt.Sprintf("new%d", i%files))
				switch i / files % 5 {
				case 0:
					_ = os.WriteFile(file, long, 0o644) // cuts it short first
				case 1:
					_ = os.WriteFile(fresh, long, 0o644)
				case 2:
					_ = os.Rename(fresh, file)
				case 3:
					_ = os.Remove(file)
				case 4:
					_ = os.WriteFile(file, []byte("short\n"), 0o644)
					_ = os.Remove(fresh)
				}
			}
		})
	}
	const presses = 60 // some seconds
	failed := 0
	for i := range presses {
		p, err := Read(t.Context(), dir)
		var n *NoPage
		if errors.As(err, &n) && n.Reason == GitFailed && n.Text != "" {
			failed++
			continue
		}
		if err != nil {
			t.Fatalf("d %d: %#v", i, err)
		}
		if got := p.of(dir, "still.txt"); len(got) == 0 || !slices.Equal(got[len(got)-2:], []string{"-still 1", "+still 2"}) {
			t.Fatalf("d %d: the lines of still.txt are %q", i, got)
		}
	}
	t.Logf("%d of %d times git failed twice", failed, presses)
}

// A line that begins a diff but names no file of git's list begins one that
// belongs to no file, rather than to the file before it.
func TestADiffThatIsNotListed(t *testing.T) {
	text := "* Unmerged path u\ndiff --git a/a b/a\n@@ -1 +1 @@\n-1\n+2\ndiff --cc b\n@@@ -1,2 -1,2 +1,2 @@@\n++3\n" +
		"diff --git a/c b/c\nold mode 100644\n"
	var got []string
	for _, l := range appendDiff(nil, "/r", []string{"a", "c"}, text) {
		got = append(got, fmt.Sprintf("%s:%d", strings.TrimPrefix(l.File, "/r/"), l.Line))
	}
	want := []string{":0", "a:1", "a:1", "a:1", "a:1", ":0", ":0", ":0", "c:1", "c:1"}
	if !slices.Equal(got, want) {
		t.Errorf("the lines point at %q, want %q", got, want)
	}
}
