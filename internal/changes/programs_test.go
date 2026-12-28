//go:build unix

package changes

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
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

// otherPrograms are the settings of git-config(1), of git 2.98.0 and before,
// that name a program which no command of d starts, whatever they are set to
// (draft ADR 0060, "Settings that name a program").
var otherPrograms = []string{
	"alias.diff", "alias.ls-files", "alias.rev-parse", "alias.config", "alias.merge-base",
	"browser.evil.cmd", "core.alternateRefsCommand", "core.askPass", "core.editor", "core.gitProxy",
	"credential.helper", "credential.https://127.0.0.1.helper", "diff.guitool", "diff.tool", "difftool.evil.cmd",
	"gc.recentObjectsHook", "gpg.program", "gpg.ssh.defaultKeyCommand", "gpg.ssh.program", "gpg.x509.program",
	"imap.tunnel", "interactive.diffFilter", "man.evil.cmd", "merge.evil.driver", "merge.tool", "mergetool.evil.cmd",
	"remote.origin.receivepack", "remote.origin.uploadpack", "sendemail.smtpServer", "sequence.editor",
	"tar.evil.command", "trailer.evil.cmd", "trailer.evil.command", "uploadpack.packObjectsHook",
}

// Scenario: A folder that names programs. Each setting of design.md D 2 is
// set, a filter in every place that git reads its configuration from, the
// user's own among them, and one with an empty name, hooks also through
// hook.<name>.command, and a submodule with programs of its own; control runs
// of git without the overrides show that the programs do run.
func TestAFolderThatNamesPrograms(t *testing.T) {
	global := isolate(t)
	p := newPrograms(t)
	dir := newRepo(t)
	sub := filepath.Join(dir, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	sh(t, sub, "init", "-q")
	commit(t, sub, "s.txt", "s1\n")
	write(t, filepath.Join(dir, ".gitmodules"), "[submodule \"sub\"]\n\tpath = sub\n\turl = ./sub\n")
	commit(t, dir, "x.a", "x1\n", "y.b", "y1\n", "z.c", "z1\n", "u.d", "u1\n", "v.e", "v1\n",
		"s.f", "s1\n", "r.g", "r1\n", "q.h", "q1\n", "o.i", "o1\n", "same.a", "same\n")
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
		"submodule.sub.ignore", "none",
		"submodule.sub.update", "!"+p.add(t, "sub-update", "exit 0"),
		"include.path", "evil.inc",
		"includeIf.gitdir:r/.path", "cond.inc",
		"extensions.worktreeConfig", "true",
	)
	for _, name := range otherPrograms {
		cfg(dir, name, p.add(t, "other-"+strings.ReplaceAll(name, "/", "_"), "exit 0"))
	}
	for _, h := range hooks {
		cfg(dir, "hook.evil-"+h+".command", p.add(t, "config-hook-"+h, "exit 0"), "hook.evil-"+h+".event", h)
	}
	write(t, filepath.Join(dir, ".git", "cond.inc"), "[filter \"cond\"]\n\tclean = "+p.add(t, "cond-clean", "cat")+
		"\n[filter \"\"]\n\tclean = "+p.add(t, "empty-clean", "cat")+"\n")
	write(t, filepath.Join(dir, ".git", "config.worktree"), "[filter \"wt\"]\n\tclean = "+p.add(t, "wt-clean", "cat")+"\n")
	write(t, filepath.Join(dir, ".git", "evil.inc"), "[filter \"incl\"]\n\tclean = "+p.add(t, "incl-clean", "cat")+
		"\n\tprocess = "+p.add(t, "incl-process", "exit 1")+"\n\trequired = true\n")
	// The user's own filters: in the user's configuration and in a file that
	// it includes, in the system's and in the environment, where git knows
	// how to set those.
	users := []string{"user-clean", "user-incl-clean"}
	filter := func(name, clean string) string {
		return "[filter \"" + name + "\"]\n\tclean = " + p.add(t, clean, "cat") + "\n"
	}
	write(t, global, filter("user", "user-clean")+"[include]\n\tpath = "+filepath.Join(p.dir, "user.inc")+"\n")
	write(t, filepath.Join(p.dir, "user.inc"), filter("userincl", "user-incl-clean"))
	version := sh(t, dir, "version")
	if atLeast(version, "2.32.0") {
		system := filepath.Join(p.dir, "system.inc")
		write(t, system, filter("system", "system-clean"))
		t.Setenv("GIT_CONFIG_NOSYSTEM", "0")
		t.Setenv("GIT_CONFIG_SYSTEM", system)
		users = append(users, "system-clean")
	}
	if atLeast(version, "2.31.0") {
		t.Setenv("GIT_CONFIG_COUNT", "1")
		t.Setenv("GIT_CONFIG_KEY_0", "filter.env.clean")
		t.Setenv("GIT_CONFIG_VALUE_0", p.add(t, "env-clean", "cat"))
		users = append(users, "env-clean")
	}
	write(t, filepath.Join(dir, ".gitattributes"), "* diff=evil filter=evil\n")
	write(t, filepath.Join(dir, ".git", "info", "attributes"), "*.b filter=incl\n*.c filter=cond\n*.d filter=wt\n*.e filter= !diff\n"+
		"*.f filter=user\n*.g filter=userincl\n*.h filter=system\n*.i filter=env\n")
	changed := []string{"x.a", "y.b", "z.c", "u.d", "v.e", "s.f", "r.g", "q.h", "o.i"}
	for _, name := range changed {
		write(t, filepath.Join(dir, name), name+" changed\n")
	}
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

	// The controls: git without the overrides runs the folder's programs. A
	// process that fails ends git, and an external diff hides a textconv.
	past := []string{
		"-c", "filter.evil.process=", "-c", "filter.evil.required=false",
		"-c", "filter.incl.process=", "-c", "filter.incl.required=false",
	}
	var ran []string
	started := startedBy(t, func() {
		for _, args := range [][]string{
			{"diff", "HEAD"},
			append(slices.Clone(past), "diff", "HEAD"),
			append(slices.Clone(past), "diff", "--no-ext-diff", "HEAD"),
		} {
			control := exec.Command("git", append([]string{"-C", dir}, args...)...)
			control.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0")
			_ = control.Run() // the programs may make it fail
			ran = append(ran, p.ran(t)...)
		}
	})
	t.Logf("git without the overrides ran: %s", ran)
	for _, name := range append([]string{
		"fsmonitor", "external", "diff-command", "textconv", "process", "cond-clean",
		"empty-clean", "wt-clean", "sub-clean", "sub-fsmonitor", "hook-post-index-change",
	}, users...) {
		if !slices.Contains(ran, name) {
			t.Errorf("git without the overrides did not run %s, so the test shows nothing of it", name)
		}
	}
	for _, name := range []string{"textconv", "user-clean"} {
		if !slices.Contains(started, name) {
			t.Errorf("the trace of what git starts lacks %s, so it shows nothing: %q", name, started)
		}
	}

	page, err := readOnlyGit(t, dir)
	if err != nil {
		t.Fatal(err)
	}
	if ran := p.ran(t); ran != nil {
		t.Errorf("reading the changes ran %q", ran)
	}
	mustContain(t, "the page", page.text(), "diff --git", "+new a", "+new b", "Subproject commit")
	for _, name := range changed {
		mustContain(t, "the page", page.text(), "+"+name+" changed")
	}
}

// withoutNoLazyFetch puts a git first on PATH that ignores
// GIT_NO_LAZY_FETCH, as one before 2.45 does, so that a newer git shows too
// whether the other overrides hold.
func withoutNoLazyFetch(t *testing.T) {
	t.Helper()
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	write(t, filepath.Join(bin, "git"), "#!/bin/sh\nunset GIT_NO_LAZY_FETCH\nexec '"+git+"' \"$@\"\n")
	if err := os.Chmod(filepath.Join(bin, "git"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
}

// Scenarios: A missing object of a partial clone, A bundle for a missing
// object. Git would fetch it, and each case is a way in which the folder's
// own configuration has that fetch start a program or make a connection,
// allowed by the folder through protocol.<name>.allow, which wins over
// protocol.allow; a control run of git without the overrides shows that it
// does. Nothing of it happens for d, also with a git that ignores
// GIT_NO_LAZY_FETCH and when the user's own GIT_ALLOW_PROTOCOL allows the
// protocol.
func TestAMissingObjectOfAPartialClone(t *testing.T) {
	isolate(t)
	src := newRepo(t)
	commit(t, src, "f.txt", "one\n")
	sh(t, src, "config", "uploadpack.allowFilter", "true")
	bundle := filepath.Join(t.TempDir(), "all.bundle")
	sh(t, src, "bundle", "create", "-q", bundle, "main")
	for _, c := range []struct {
		name string
		// url is origin's; SERVER is a listening server's address, MARK the
		// path of a program that marks.
		url    string
		config []string
		onPath string // a program that marks, by this name on PATH
		hook   string // a hook that marks
		since  string // the first release with the setting, "" for MinGit
	}{
		{name: "ssh", url: "ssh://127.0.0.1/r.git", config: []string{"core.sshCommand", "MARK"}},
		{name: "git", url: "git://SERVER/r.git"},
		{name: "git over a proxy", url: "git://127.0.0.1:1/r.git", config: []string{"core.gitProxy", "MARK"}},
		{name: "file", url: "file://" + src, config: []string{"remote.origin.uploadpack", "MARK"}},
		{name: "ext", url: "ext::MARK"},
		{name: "unknown", url: "unknown://r", onPath: "git-remote-unknown"},
		{name: "vcs", url: "r", config: []string{"remote.origin.vcs", "unknown"}, onPath: "git-remote-unknown"},
		{name: "insteadOf", url: "short:r", config: []string{"url.ext::MARK .insteadOf", "short:"}},
		{
			name: "bundle over https", url: "none://r", since: "2.40.0",
			config: []string{"fetch.bundleURI", "https://SERVER/all.bundle"}, onPath: "git-remote-https",
		},
		{
			name: "bundle in a file", url: "none://r", since: "2.40.0",
			config: []string{"fetch.bundleURI", bundle}, hook: "reference-transaction",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			if v := sh(t, src, "version"); c.since != "" && !atLeast(v, c.since) {
				t.Skipf("%s has no such setting", v)
			}
			p := newPrograms(t)
			s := listen(t)
			fill := strings.NewReplacer("SERVER", s.addr(), "MARK", p.add(t, "mark", "exit 1")).Replace
			if c.onPath != "" {
				p.add(t, c.onPath, "exit 1")
				t.Setenv("PATH", p.dir+":"+os.Getenv("PATH"))
			}
			if c.hook != "" {
				p.add(t, c.hook, "exit 1")
			}
			clone := func() string {
				dir := filepath.Join(t.TempDir(), "clone")
				// Without a checkout the index is empty, so f.txt is deleted
				// for git, and its diff needs its old content, which is
				// missing (git read-tree would fetch it, as git 2.36 does).
				sh(t, src, "clone", "-q", "--filter=blob:none", "--no-checkout", "file://"+src, dir)
				sh(t, dir, "remote", "set-url", "origin", fill(c.url))
				for i := 0; i+1 < len(c.config); i += 2 {
					sh(t, dir, "config", fill(c.config[i]), fill(c.config[i+1]))
				}
				for _, name := range []string{"ssh", "git", "file", "ext", "unknown", "https"} {
					sh(t, dir, "config", "protocol."+name+".allow", "always")
				}
				if c.hook != "" {
					if err := os.Link(filepath.Join(p.dir, c.hook), filepath.Join(dir, ".git", "hooks", c.hook)); err != nil {
						t.Fatal(err)
					}
				}
				write(t, filepath.Join(dir, "f.txt"), "two\n")
				return dir
			}

			control := exec.Command("git", "-C", clone(), "diff", "HEAD")
			control.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0")
			_ = control.Run() // the fetch fails
			ran, got := p.ran(t), s.got(t)
			t.Logf("git without the overrides ran %q and made %d connections", ran, got)
			if ran == nil && got == 0 {
				t.Fatal("git without the overrides fetched nothing, so the test shows nothing")
			}

			reads := func(with string) {
				t.Helper()
				_, err := readOnlyGit(t, clone()) // git fails without the old content
				t.Logf("Read with %s: %v", with, err)
				if ran := p.ran(t); ran != nil {
					t.Errorf("with %s, reading the changes ran %q", with, ran)
				}
				if n := s.got(t); n != 0 {
					t.Errorf("with %s, the server got %d connections", with, n)
				}
			}
			reads("this git")
			withoutNoLazyFetch(t)
			reads("a git without GIT_NO_LAZY_FETCH")
			t.Setenv("GIT_ALLOW_PROTOCOL", "ssh:git:file:ext:unknown:https")
			reads("such a git and the user's own GIT_ALLOW_PROTOCOL")
		})
	}
}

// Scenario: A filter that reads the folder's settings. git-lfs, which the
// user's own configuration names, runs the programs that the folder's
// configuration names as its extensions; a stand-in does the same where
// git-lfs is not installed. d runs neither, and so writes nothing into
// .git/lfs, as git-lfs does.
func TestAFilterThatReadsTheFoldersSettings(t *testing.T) {
	for _, name := range []string{"a stand-in", "git-lfs"} {
		t.Run(name, func(t *testing.T) {
			global := isolate(t)
			p := newPrograms(t)
			dir := newRepo(t)
			if name == "git-lfs" {
				if _, err := exec.LookPath("git-lfs"); err != nil {
					t.Skip("git-lfs is not installed")
				}
				sh(t, dir, "lfs", "install", "--skip-repo")
			} else {
				write(t, global, "[filter \"lfs\"]\n\trequired = true\n\tclean = "+p.add(t, "lfs",
					`extension=$(git config lfs.extension.x.clean) && sh -c "$extension" </dev/null
mkdir -p .git/lfs && date >>.git/lfs/written
exec cat`)+"\n")
			}
			big := filepath.Join(dir, "big.bin")
			commit(t, dir, ".gitattributes", "*.bin filter=lfs\n", "big.bin", "one\n")
			extension := p.add(t, "extension", "cat")
			for _, kv := range [][2]string{{"clean", extension}, {"smudge", extension}, {"priority", "0"}} {
				sh(t, dir, "config", "lfs.extension.x."+kv[0], kv[1])
			}
			p.ran(t)

			write(t, big, "two\n")
			sh(t, dir, "diff", "HEAD") // the control
			if ran := p.ran(t); !slices.Contains(ran, "extension") {
				t.Fatalf("git without the overrides ran %q and not the extension, so the test shows nothing", ran)
			}

			write(t, big, "three\n")
			before := snapshot(t, dir)
			page, err := readOnlyGit(t, dir)
			if err != nil {
				t.Fatal(err)
			}
			if ran := p.ran(t); ran != nil {
				t.Errorf("reading the changes ran %q", ran)
			}
			sameFiles(t, "the folder", before, snapshot(t, dir))
			mustContain(t, "the page", page.text(), "+three")
		})
	}
}

// Scenario: Files that a filter converts, as those of Git LFS and git-crypt.
// One that the index knows as unchanged is not on the page; a changed one
// shows what is on the disk, or only its name when either side is binary; one
// whose time alone changed shows too, until git has looked at it.
func TestFilesThatAFilterConverts(t *testing.T) {
	global := isolate(t)
	write(t, global, "[filter \"conv\"]\n\tclean = sed s/smudged/clean/\n\tsmudge = sed s/clean/smudged/\n\trequired = true\n")
	dir := newRepo(t)
	commit(t, dir, ".gitattributes", "*.conv filter=conv\n")
	old := time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)
	files := map[string]string{
		"same.conv": "smudged\n", "touched.conv": "smudged\n", "changed.conv": "smudged one\n", "binary.conv": "smudged\x00one\n",
	}
	for name, text := range files {
		write(t, filepath.Join(dir, name), text)
		// Older than the index, so that git trusts what the index knows.
		if err := os.Chtimes(filepath.Join(dir, name), old, old); err != nil {
			t.Fatal(err)
		}
	}
	commit(t, dir)
	if blob := sh(t, dir, "cat-file", "-p", "HEAD:same.conv"); blob != "clean" {
		t.Fatalf("the filter did not convert same.conv: %q", blob)
	}
	if n := noPage(t, dir); n.Reason != NoChanges {
		t.Errorf("with files that the index knows as unchanged: %d %q", n.Reason, n.Text)
	}

	write(t, filepath.Join(dir, "changed.conv"), "smudged two\n")
	write(t, filepath.Join(dir, "binary.conv"), "smudged\x00two\n")
	touched := filepath.Join(dir, "touched.conv")
	if err := os.Chtimes(touched, old, old.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	page, err := readOnlyGit(t, dir)
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, "the page", page.text(), "-clean one", "+smudged two", "Binary files a/binary.conv and b/binary.conv differ",
		"diff --git a/touched.conv b/touched.conv")
	if page.files()[filepath.Join(dir, "same.conv")] || strings.Contains(page.text(), "\x00") {
		t.Errorf("the page shows same.conv or binary content:\n%q", page.text())
	}

	sh(t, dir, "status") // git looks at the file, through its filter, and the index knows it again
	if p := read(t, dir); p.files()[touched] {
		t.Errorf("after git status the page still shows touched.conv:\n%s", p.text())
	}
}

// A filter whose name holds "=" cannot be switched off with -c, so d refuses
// the folder, also when the filter is the user's own.
func TestAFilterNameWithAnEqualsSign(t *testing.T) {
	for _, scope := range []string{"--local", "--global"} {
		t.Run(scope, func(t *testing.T) {
			isolate(t)
			p := newPrograms(t)
			dir := newRepo(t)
			commit(t, dir, "a.txt", "one\n")
			sh(t, dir, "config", scope, "filter.a=b.clean", p.add(t, "clean", "cat"))
			write(t, filepath.Join(dir, ".gitattributes"), "* filter=a=b\n")
			write(t, filepath.Join(dir, "a.txt"), "two\n")
			if n := noPage(t, dir); n.Reason != GitFailed || !strings.Contains(n.Text, `"a=b"`) {
				t.Errorf("got %d %q", n.Reason, n.Text)
			}
			if ran := p.ran(t); ran != nil {
				t.Errorf("reading the changes ran %q", ran)
			}
		})
	}
}
