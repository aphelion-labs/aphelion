//go:build unix

package changes

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The tests of task 3.4: changes requirement "git starts no program that the
// folder names", with every setting of design.md D 2's table.

// programs makes, in a folder of their own, a shell script for each name that
// writes a file of that name into marks when it runs, then runs the rest of
// its line, and returns the scripts' folder.
type programs struct {
	dir, marks string
}

func newPrograms(t *testing.T) programs {
	t.Helper()
	root := t.TempDir()
	p := programs{dir: filepath.Join(root, "programs"), marks: filepath.Join(root, "marks")}
	for _, d := range []string{p.dir, p.marks} {
		if err := os.Mkdir(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return p
}

// add makes the script name, which marks then runs rest, and returns its path.
func (p programs) add(t *testing.T, name, rest string) string {
	t.Helper()
	path := filepath.Join(p.dir, name)
	write(t, path, "#!/bin/sh\ntouch '"+filepath.Join(p.marks, name)+"'\n"+rest+"\n")
	if err := os.Chmod(path, 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

// ran returns the names of the scripts that ran, and forgets them.
func (p programs) ran(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(p.marks)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
		if err := os.Remove(filepath.Join(p.marks, e.Name())); err != nil {
			t.Fatal(err)
		}
	}
	return names
}

// hooks are the names of every hook of githooks(5), git 2.53.
var hooks = []string{
	"applypatch-msg", "pre-applypatch", "post-applypatch", "pre-commit", "pre-merge-commit",
	"prepare-commit-msg", "commit-msg", "post-commit", "pre-rebase", "post-checkout", "post-merge",
	"pre-push", "pre-receive", "update", "proc-receive", "post-receive", "post-update",
	"reference-transaction", "push-to-checkout", "pre-auto-gc", "post-rewrite", "sendemail-validate",
	"fsmonitor-watchman", "p4-changelist", "p4-prepare-changelist", "p4-post-changelist",
	"p4-pre-submit", "post-index-change",
}

// Scenario: A folder that names programs. Each setting of design.md D 2 is
// set, the filters also through include.path and .git/info/attributes, and
// a submodule with programs of its own; a control run of git without the
// overrides shows that the folder's programs do run.
func TestAFolderThatNamesPrograms(t *testing.T) {
	isolate(t)
	p := newPrograms(t)
	dir := newRepo(t)
	sub := filepath.Join(dir, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	sh(t, sub, "init", "-q")
	commit(t, sub, "s.txt", "s1\n")
	commit(t, dir, "x.a", "x1\n", "y.b", "y1\n", "same.a", "same\n")
	// A new commit of the submodule, so that diff.submodule=diff would run
	// git diff in it, and a file of it that only its filter can compare.
	commit(t, sub, "s2.txt", "s2\n")
	cfg := func(dir string, kv ...string) {
		for i := 0; i+1 < len(kv); i += 2 {
			sh(t, dir, "config", kv[i], kv[i+1])
		}
	}
	cfg(sub, "core.fsmonitor", p.add(t, "sub-fsmonitor", "exit 1"),
		"filter.subf.clean", p.add(t, "sub-clean", "cat"), "filter.subf.required", "true")
	write(t, filepath.Join(sub, ".gitattributes"), "* filter=subf\n")
	old := time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := os.Chtimes(filepath.Join(sub, "s.txt"), old, old); err != nil {
		t.Fatal(err)
	}

	hooksDir := filepath.Join(p.dir, "hooks")
	for _, h := range hooks {
		hook := p.add(t, "hook-"+h, "exit 0")
		for _, d := range []string{hooksDir, filepath.Join(dir, ".git", "hooks")} {
			if err := os.MkdirAll(d, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Link(hook, filepath.Join(d, h)); err != nil && !os.IsExist(err) {
				t.Fatal(err)
			}
		}
	}
	cfg(dir,
		"core.fsmonitor", p.add(t, "fsmonitor", "exit 1"),
		"core.hooksPath", hooksDir,
		"diff.external", p.add(t, "external", "exit 0"),
		"core.pager", p.add(t, "pager", "cat"),
		"pager.diff", p.add(t, "pager-diff", "cat"),
		"core.sshCommand", p.add(t, "ssh", "exit 1"),
		"diff.evil.command", p.add(t, "diff-command", "exit 0"),
		"diff.evil.textconv", p.add(t, "textconv", `cat "$1"`),
		"filter.evil.clean", p.add(t, "clean", "cat"),
		"filter.evil.smudge", p.add(t, "smudge", "cat"),
		"filter.evil.process", p.add(t, "process", "exit 1"),
		"filter.evil.required", "true",
		"diff.submodule", "diff",
		"submodule.recurse", "true",
		"include.path", "evil.inc",
	)
	write(t, filepath.Join(dir, ".git", "evil.inc"), "[filter \"incl\"]\n\tclean = "+p.add(t, "incl-clean", "cat")+
		"\n\tprocess = "+p.add(t, "incl-process", "exit 1")+"\n\trequired = true\n")
	write(t, filepath.Join(dir, ".gitattributes"), "* diff=evil filter=evil\n")
	write(t, filepath.Join(dir, ".git", "info", "attributes"), "*.b filter=incl\n")
	write(t, filepath.Join(dir, "x.a"), "x2 changed\n")
	write(t, filepath.Join(dir, "y.b"), "y2 changed\n")
	write(t, filepath.Join(dir, "new.a"), "new a\n")
	write(t, filepath.Join(dir, "new.b"), "new b\n")
	if err := os.Chtimes(filepath.Join(dir, "same.a"), old, old); err != nil {
		t.Fatal(err)
	}
	// core.fsmonitor=false must not start a program called false either,
	// which a git that reads the value as a hook's path does.
	trap := filepath.Join(p.dir, "trap")
	if err := os.Mkdir(trap, 0o755); err != nil {
		t.Fatal(err)
	}
	programs{dir: trap, marks: p.marks}.add(t, "false", "exit 1")
	t.Setenv("PATH", trap+":"+os.Getenv("PATH"))

	// The control: git without the overrides runs the folder's programs.
	control := exec.Command("git", "-C", dir, "diff", "HEAD")
	control.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0")
	_ = control.Run() // the folder's programs may make it fail
	ran := strings.Join(p.ran(t), " ")
	t.Logf("git without the overrides ran: %s", ran)
	mustContain(t, "the programs that git ran without the overrides", ran, "fsmonitor")

	page := read(t, dir)
	if ran := p.ran(t); ran != nil {
		t.Errorf("reading the changes ran %q", ran)
	}
	mustContain(t, "the page", page.text(), "diff --git", "+x2 changed", "+y2 changed", "+new a", "+new b",
		"Subproject commit")
}

// Scenario: A missing object of a partial clone, with origin over ssh,
// whose core.sshCommand marks, and over git's own protocol, to a listening
// server. A control run of git without the overrides fetches.
func TestAMissingObjectOfAPartialClone(t *testing.T) {
	isolate(t)
	src := newRepo(t)
	commit(t, src, "f.txt", "one\n")
	sh(t, src, "config", "uploadpack.allowFilter", "true")
	for _, c := range []struct{ name, url string }{{"ssh", "ssh://127.0.0.1/r.git"}, {"git", ""}} {
		t.Run(c.name, func(t *testing.T) {
			p := newPrograms(t)
			s := listen(t)
			url := c.url
			if url == "" {
				url = "git://" + s.addr() + "/r.git"
			}
			dir := filepath.Join(t.TempDir(), "clone")
			// Without a checkout the index is empty, so f.txt is deleted
			// for git, and its diff needs its old content, which is missing
			// (git read-tree would fetch it, as git 2.36 does).
			sh(t, src, "clone", "-q", "--filter=blob:none", "--no-checkout", "file://"+src, dir)
			sh(t, dir, "remote", "set-url", "origin", url)
			sh(t, dir, "config", "core.sshCommand", p.add(t, "ssh", "exit 1"))
			write(t, filepath.Join(dir, "f.txt"), "two\n")

			control := exec.Command("git", "-C", dir, "diff", "HEAD")
			control.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0")
			_ = control.Run() // the fetch fails
			if ran, got := p.ran(t), s.got(t); ran == nil && got == 0 {
				t.Fatal("git without the overrides fetched nothing, so the test shows nothing")
			}

			_, err := Read(t.Context(), dir) // git fails without the old content
			t.Logf("Read: %v", err)
			if ran := p.ran(t); ran != nil {
				t.Errorf("reading the changes ran %q", ran)
			}
			if n := s.got(t); n != 0 {
				t.Errorf("the server got %d connections", n)
			}
		})
	}
}

// Scenario: The user's own filter. Without it, big.bin would show as changed;
// with the user's filter, it does not.
func TestTheUsersOwnFilter(t *testing.T) {
	global := isolate(t)
	user := "[filter \"lfs\"]\n\tclean = sed s/smudged/clean/\n\tsmudge = sed s/clean/smudged/\n\trequired = true\n"
	write(t, global, user)
	dir := newRepo(t)
	commit(t, dir, ".gitattributes", "*.bin filter=lfs\n", "big.bin", "smudged\n", "other.txt", "one\n")
	if blob := sh(t, dir, "cat-file", "-p", "HEAD:big.bin"); blob != "clean" {
		t.Fatalf("the user's filter did not clean big.bin: %q", blob)
	}
	old := time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := os.Chtimes(filepath.Join(dir, "big.bin"), old, old); err != nil {
		t.Fatal(err) // so git must read it again, through the filter
	}
	write(t, filepath.Join(dir, "other.txt"), "two\n")

	if p := read(t, dir); p.files()[filepath.Join(dir, "big.bin")] {
		t.Errorf("the page shows big.bin:\n%s", p.text())
	}
	write(t, global, "") // the control: without the user's filter big.bin changed
	if p := read(t, dir); !p.files()[filepath.Join(dir, "big.bin")] {
		t.Errorf("without the user's filter the page does not show big.bin:\n%s", p.text())
	}
}

// A folder's filter whose name holds "=" cannot be switched off with -c, so
// d refuses the folder.
func TestAFilterNameWithAnEqualsSign(t *testing.T) {
	isolate(t)
	p := newPrograms(t)
	dir := newRepo(t)
	commit(t, dir, "a.txt", "one\n")
	sh(t, dir, "config", "filter.a=b.clean", p.add(t, "clean", "cat"))
	write(t, filepath.Join(dir, ".gitattributes"), "* filter=a=b\n")
	write(t, filepath.Join(dir, "a.txt"), "two\n")
	if n := noPage(t, dir); n.Reason != GitFailed || !strings.Contains(n.Text, `"a=b"`) {
		t.Errorf("got %d %q", n.Reason, n.Text)
	}
	if ran := p.ran(t); ran != nil {
		t.Errorf("reading the changes ran %q", ran)
	}
}
