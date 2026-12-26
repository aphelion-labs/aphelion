package project

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// hermetic keeps the user's and the system's git configuration out of the
// tests, and names the author of their commits.
func hermetic(t *testing.T) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	for _, k := range []string{"GIT_AUTHOR_NAME", "GIT_COMMITTER_NAME"} {
		t.Setenv(k, "Ana")
	}
	for _, k := range []string{"GIT_AUTHOR_EMAIL", "GIT_COMMITTER_EMAIL"} {
		t.Setenv(k, "ana@example.com")
	}
	unset(t, "GIT_DIR")
	unset(t, "GIT_WORK_TREE")
}

// unset removes the variable k until the test ends.
func unset(t *testing.T, k string) {
	t.Helper()
	t.Setenv(k, "") // restores it after the test; git reads an empty one as a path
	if err := os.Unsetenv(k); err != nil {
		t.Fatal(err)
	}
}

// gitIn runs git in dir and fails the test if it fails.
func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "init.defaultBranch=main"}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %q in %s: %v\n%s", args, dir, err, out)
	}
}

// newRepo makes a git repository with one commit at dir and returns its
// place with symbolic links resolved.
func newRepo(t *testing.T, dir string) string {
	t.Helper()
	mkdir(t, dir)
	gitIn(t, dir, "init", "-q")
	gitIn(t, dir, "commit", "-q", "--allow-empty", "-m", "start")
	return realPath(t, dir)
}

func mkdir(t *testing.T, dir string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return realPath(t, dir)
}

func write(t *testing.T, file, text string) {
	t.Helper()
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func realPath(t *testing.T, path string) string {
	t.Helper()
	p, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// recognise returns what folder stands for.
func recognise(t *testing.T, folder string) string {
	t.Helper()
	got, _ := recogniseStop(t, folder)
	return got
}

// recogniseStop returns what folder stands for and where the search stopped.
func recogniseStop(t *testing.T, folder string) (stands, stop string) {
	t.Helper()
	stands, stop, err := Recognise(folder)
	if err != nil {
		t.Fatalf("Recognise(%s): %v", folder, err)
	}
	return stands, stop
}

// Each folder stands for the main working folder of its repository, or for
// itself (ADR 0029; requirements "Every folder belongs to one project", "A
// repository is known by where it is" and "A folder cannot claim to belong
// to another repository").
func TestRecognise(t *testing.T) {
	hermetic(t)
	root := realPath(t, t.TempDir())
	web := newRepo(t, filepath.Join(root, "shop-web")) // no remote
	api := newRepo(t, filepath.Join(root, "shop-api"))
	src := mkdir(t, filepath.Join(web, "src", "cart"))

	gitIn(t, web, "worktree", "add", "-q", filepath.Join(root, "shop-web-fix"))
	wt := realPath(t, filepath.Join(root, "shop-web-fix"))
	wtSub := mkdir(t, filepath.Join(wt, "src"))

	link := filepath.Join(root, "cart-link")
	if err := os.Symlink(src, link); err != nil {
		t.Fatal(err)
	}

	gitIn(t, root, "clone", "-q", web, filepath.Join(root, "shop-web-2"))
	clone := realPath(t, filepath.Join(root, "shop-web-2"))

	lib := newRepo(t, filepath.Join(root, "lib"))
	gitIn(t, web, "-c", "protocol.file.allow=always", "submodule", "add", "-q", lib, "lib")
	sub := realPath(t, filepath.Join(web, "lib"))
	subDir := mkdir(t, filepath.Join(sub, "docs"))

	gitIn(t, sub, "worktree", "add", "-q", filepath.Join(root, "lib-fix"))
	subWt := realPath(t, filepath.Join(root, "lib-fix"))

	gitIn(t, web, "worktree", "add", "-q", filepath.Join(web, ".worktrees", "inside"))
	inside := realPath(t, filepath.Join(web, ".worktrees", "inside"))
	gitIn(t, web, "worktree", "add", "-q", "-b", "lines", filepath.Join(root, "two\nlines"))
	lines := realPath(t, filepath.Join(root, "two\nlines"))
	// The two links as git writes them with worktree.useRelativePaths.
	gitIn(t, web, "worktree", "add", "-q", filepath.Join(root, "relative"))
	relative := realPath(t, filepath.Join(root, "relative"))
	write(t, filepath.Join(relative, ".git"), "gitdir: ../shop-web/.git/worktrees/relative\n")
	write(t, filepath.Join(web, ".git", "worktrees", "relative", "gitdir"), "../../../../relative/.git\n")
	gitIn(t, web, "worktree", "add", "-q", filepath.Join(root, "before"))
	moved := filepath.Join(root, "after")
	if err := os.Rename(filepath.Join(root, "before"), moved); err != nil {
		t.Fatal(err)
	}

	// Git directories that are not called .git.
	sep := mkdir(t, filepath.Join(root, "sep"))
	gitIn(t, sep, "init", "-q", "--separate-git-dir", filepath.Join(root, "sep.git"))
	gitIn(t, sep, "commit", "-q", "--allow-empty", "-m", "start")
	gitIn(t, sep, "worktree", "add", "-q", filepath.Join(root, "sep-fix"))
	gitIn(t, root, "clone", "-q", "--bare", web, filepath.Join(root, "bare.git"))
	gitIn(t, filepath.Join(root, "bare.git"), "worktree", "add", "-q", filepath.Join(root, "bare-fix"))
	hidden := mkdir(t, filepath.Join(root, "hidden"))
	gitIn(t, root, "clone", "-q", "--bare", web, filepath.Join(hidden, ".bare"))
	write(t, filepath.Join(hidden, ".git"), "gitdir: ./.bare\n")
	gitIn(t, hidden, "worktree", "add", "-q", filepath.Join(hidden, "fix"))

	notes := mkdir(t, filepath.Join(root, "notes"))
	below := mkdir(t, filepath.Join(notes, "2026"))

	// stop is where the search for a .git stopped, from which the names of
	// files are counted (design.md of change 3, D3).
	for _, tc := range []struct {
		name, folder, want, stop string
	}{
		{"repository without a remote", web, web, web},
		{"subfolder", src, web, web},
		{"worktree", wt, web, wt},
		{"subfolder of a worktree", wtSub, web, wt},
		{"symbolic link", link, web, web},
		{"second clone", clone, clone, clone},
		{"other repository", api, api, api},
		{"submodule", sub, sub, sub},
		{"subfolder of a submodule", subDir, sub, sub},
		{"folder without git", notes, notes, notes},
		{"below a folder without git", below, below, below},
		{"worktree of a submodule", subWt, sub, subWt},
		{"worktree below its repository", inside, web, inside},
		{"worktree with a newline in its name", lines, web, lines},
		{"worktree with relative links", relative, web, relative},
		{"worktree moved by hand", moved, moved, moved}, // the repository lists the old place
		{"in the git directory", filepath.Join(web, ".git", "hooks"), web, filepath.Join(web, ".git")},
		// The entry of a worktree looks like a git directory without objects.
		{"in the entry of a worktree", filepath.Join(web, ".git", "worktrees", "relative"), filepath.Join(web, ".git", "worktrees", "relative"), filepath.Join(web, ".git", "worktrees", "relative")},
		{"in the git directory of a submodule", filepath.Join(web, ".git", "modules", "lib", "hooks"), sub, filepath.Join(web, ".git", "modules", "lib")},
		{"in a bare repository", filepath.Join(root, "bare.git", "hooks"), filepath.Join(root, "bare.git"), filepath.Join(root, "bare.git")},
		{"separate git directory", sep, sep, sep},
		// git records nowhere which folder has a separate git directory.
		{"worktree of a separate git directory", filepath.Join(root, "sep-fix"), filepath.Join(root, "sep.git"), filepath.Join(root, "sep-fix")},
		{"worktree of a bare repository", filepath.Join(root, "bare-fix"), filepath.Join(root, "bare.git"), filepath.Join(root, "bare-fix")},
		{"git directory in the folder under another name", hidden, hidden, hidden},
		{"worktree of such a folder", filepath.Join(hidden, "fix"), hidden, filepath.Join(hidden, "fix")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got, stop := recogniseStop(t, tc.folder); got != tc.want || stop != tc.stop {
				t.Errorf("Recognise(%s) = %s, %s, want %s, %s", tc.folder, got, stop, tc.want, tc.stop)
			}
		})
	}
}

// A file's repository is found from the nearest folder of its path that
// exists, with the links of that folder followed; the file does not have to
// exist (requirement "A file's repository is found like a folder's";
// design.md of change 3, D3).
func TestRecogniseFile(t *testing.T) {
	hermetic(t)
	root := realPath(t, t.TempDir())
	web := newRepo(t, filepath.Join(root, "shop-web"))
	api := newRepo(t, filepath.Join(root, "shop-api"))
	mkdir(t, filepath.Join(web, "src"))
	mkdir(t, filepath.Join(api, "src"))
	gitIn(t, web, "worktree", "add", "-q", filepath.Join(root, "shop-web-fix"))
	fix := realPath(t, filepath.Join(root, "shop-web-fix"))
	if err := os.Symlink(api, filepath.Join(web, "api")); err != nil {
		t.Fatal(err)
	}
	lib := newRepo(t, filepath.Join(web, "vendor", "lib"))
	notes := mkdir(t, filepath.Join(root, "notes"))
	write(t, filepath.Join(notes, "plan.txt"), "")

	for _, tc := range []struct {
		name, path, file, stands, stop string
	}{
		{"file that exists", filepath.Join(web, "README.md"), filepath.Join(web, "README.md"), web, web},
		{"file that does not exist", filepath.Join(web, "src", "login.ts"), filepath.Join(web, "src", "login.ts"), web, web},
		{"folders that do not exist", filepath.Join(web, "src", "a", "b", "c.ts"), filepath.Join(web, "src", "a", "b", "c.ts"), web, web},
		{"more folders than any disk has", web + strings.Repeat("/ab", 1<<20), web + strings.Repeat("/ab", 1<<20), web, web},
		{"not cleaned", web + "/./src//x/../login.ts", filepath.Join(web, "src", "login.ts"), web, web},
		{"in a worktree", filepath.Join(fix, "src", "login.ts"), filepath.Join(fix, "src", "login.ts"), web, fix},
		{"through a link into another repository", filepath.Join(web, "api", "src", "main.ts"), filepath.Join(api, "src", "main.ts"), api, api},
		{"in a repository inside another one", filepath.Join(lib, "main.ts"), filepath.Join(lib, "main.ts"), lib, lib},
		{"below a folder without git", filepath.Join(notes, "plan.txt", "x"), filepath.Join(notes, "plan.txt", "x"), notes, notes},
		{"outside every repository", "/etc/nginx/nginx.conf", "", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file, stands, stop, err := RecogniseFile(tc.path)
			if err != nil {
				t.Fatalf("RecogniseFile(%s): %v", tc.path, err)
			}
			if tc.file == "" { // what it is depends on the machine; it is no repository of the test
				if within(file, root) || within(stands, root) || within(stop, root) {
					t.Errorf("RecogniseFile(%s) = %s, %s, %s, want nothing of %s", tc.path, file, stands, stop, root)
				}
				return
			}
			if file != tc.file || stands != tc.stands || stop != tc.stop {
				t.Errorf("RecogniseFile(%s) = %s, %s, %s, want %s, %s, %s", tc.path, file, stands, stop, tc.file, tc.stands, tc.stop)
			}
		})
	}
	for _, path := range []string{"src/login.ts", "", filepath.Join(web, "caf\xe9.ts"), filepath.Join(web, "caf\uFFFD.ts")} {
		if file, _, _, err := RecogniseFile(path); err == nil {
			t.Errorf("RecogniseFile(%q) = %s, want an error", path, file)
		}
	}
}

// Recognising needs no git program, so its version does not matter (git
// before 2.36 has no "worktree list -z") and nothing that a folder
// configures can run (ADR 0029).
func TestRecogniseWithoutGit(t *testing.T) {
	hermetic(t)
	root := realPath(t, t.TempDir())
	web := newRepo(t, filepath.Join(root, "shop-web"))
	src := mkdir(t, filepath.Join(web, "src"))
	gitIn(t, web, "worktree", "add", "-q", filepath.Join(root, "shop-web-fix"))
	t.Setenv("PATH", t.TempDir())
	if _, err := exec.LookPath("git"); err == nil {
		t.Fatal("git is still on PATH")
	}
	for _, folder := range []string{web, src, filepath.Join(root, "shop-web-fix")} {
		if got := recognise(t, folder); got != web {
			t.Errorf("Recognise(%s) = %s, want %s", folder, got, web)
		}
	}
}

// The folder in which the daemon was started does not decide, also when its
// .git names the git directory that a call is about (ADR 0029).
func TestRecogniseIgnoresWorkingDirectory(t *testing.T) {
	hermetic(t)
	root := realPath(t, t.TempDir())
	user := mkdir(t, filepath.Join(root, "user")) // the folder that uses git
	git := filepath.Join(root, "store.git")
	gitIn(t, user, "init", "-q", "--separate-git-dir", git)
	gitIn(t, user, "commit", "-q", "--allow-empty", "-m", "start")
	gitIn(t, user, "worktree", "add", "-q", filepath.Join(root, "fix"))
	for _, dir := range []string{root, user, git, filepath.Join(root, "fix")} {
		t.Chdir(dir)
		for folder, want := range map[string]string{
			filepath.Join(root, "fix"): git, git: git, user: user, root: root,
		} {
			if got := recognise(t, folder); got != want {
				t.Errorf("in %s: Recognise(%s) = %s, want %s", dir, folder, got, want)
			}
		}
	}
}

// A path that is not absolute has no place, so none is made up from the
// working directory.
func TestResolveNeedsAnAbsolutePath(t *testing.T) {
	for _, path := range []string{"", ".", ".."} {
		if got := resolve(path); got != "" {
			t.Errorf("resolve(%q) = %q, want none", path, got)
		}
	}
}

// GIT_DIR and GIT_WORK_TREE of the hub's own environment do not decide
// (ADR 0029).
func TestRecogniseIgnoresGitEnvironment(t *testing.T) {
	hermetic(t)
	root := realPath(t, t.TempDir())
	web := newRepo(t, filepath.Join(root, "shop-web"))
	notes := mkdir(t, filepath.Join(root, "notes"))
	t.Setenv("GIT_DIR", filepath.Join(web, ".git"))
	t.Setenv("GIT_WORK_TREE", root)
	if got := recognise(t, notes); got != notes {
		t.Errorf("Recognise(%s) = %s, want the folder itself", notes, got)
	}
}

// A relative path, a missing folder and a file are refused.
func TestRecogniseRefuses(t *testing.T) {
	file := filepath.Join(t.TempDir(), "notes.txt")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, folder := range []string{"shop-web", filepath.Join(t.TempDir(), "missing"), file} {
		if got, _, err := Recognise(folder); err == nil {
			t.Errorf("Recognise(%q) = %s, want an error", folder, got)
		}
	}
}
