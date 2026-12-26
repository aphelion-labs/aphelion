package project

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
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
	// t.Setenv restores them after the test; git reads an empty one as a path.
	for _, k := range []string{"GIT_DIR", "GIT_WORK_TREE"} {
		t.Setenv(k, "")
		if err := os.Unsetenv(k); err != nil {
			t.Fatal(err)
		}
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

func realPath(t *testing.T, path string) string {
	t.Helper()
	p, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func recognise(t *testing.T, folder string) string {
	t.Helper()
	got, err := Recognise(context.Background(), folder)
	if err != nil {
		t.Fatalf("Recognise(%s): %v", folder, err)
	}
	return got
}

// Each folder stands for the main working folder of its repository, or for
// itself (design.md of change 98, D2; requirements "Every folder belongs to
// one project", "A repository is known by where it is" and "A folder cannot
// claim to belong to another repository").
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

	notes := mkdir(t, filepath.Join(root, "notes"))
	below := mkdir(t, filepath.Join(notes, "2026"))

	// A downloaded folder whose .git file points at shop-api's git directory.
	fakeFile := mkdir(t, filepath.Join(root, "download-1"))
	if err := os.WriteFile(filepath.Join(fakeFile, ".git"), []byte("gitdir: "+filepath.Join(api, ".git")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// A downloaded repository whose configuration names shop-api's folder.
	fakeConf := mkdir(t, filepath.Join(root, "download-2"))
	gitIn(t, fakeConf, "init", "-q")
	gitIn(t, fakeConf, "config", "core.worktree", api)

	for _, tc := range []struct {
		name, folder, want string
	}{
		{"repository without a remote", web, web},
		{"subfolder", src, web},
		{"worktree", wt, web},
		{"subfolder of a worktree", wtSub, web},
		{"symbolic link", link, web},
		{"second clone", clone, clone},
		{"other repository", api, api},
		{"submodule", sub, sub},
		{"subfolder of a submodule", subDir, sub},
		{"folder without git", notes, notes},
		{"below a folder without git", below, below},
		{".git file that points at another repository", fakeFile, fakeFile},
		{"core.worktree that names another repository", fakeConf, fakeConf},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := recognise(t, tc.folder); got != tc.want {
				t.Errorf("Recognise(%s) = %s, want %s", tc.folder, got, tc.want)
			}
		})
	}
}

// Without a git program every folder stands for itself, even in a
// repository (D2, step 1).
func TestRecogniseWithoutGit(t *testing.T) {
	hermetic(t)
	web := newRepo(t, filepath.Join(t.TempDir(), "shop-web"))
	src := mkdir(t, filepath.Join(web, "src"))
	t.Setenv("PATH", t.TempDir())
	if _, err := exec.LookPath("git"); err == nil {
		t.Fatal("git is still on PATH")
	}
	for _, folder := range []string{web, src} {
		if got := recognise(t, folder); got != folder {
			t.Errorf("Recognise(%s) = %s, want the folder itself", folder, got)
		}
	}
}

// GIT_DIR and GIT_WORK_TREE of the hub's own environment do not decide
// (D2).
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
		if got, err := Recognise(context.Background(), folder); err == nil {
			t.Errorf("Recognise(%q) = %s, want an error", folder, got)
		}
	}
}
