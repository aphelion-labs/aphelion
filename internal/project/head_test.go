//go:build unix

package project

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// revParse returns what git rev-parse says in dir, or fails the test.
func revParse(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, ok := askGit(t, dir, append([]string{"rev-parse"}, args...)...)
	if !ok {
		t.Fatalf("git rev-parse %q in %s failed", args, dir)
	}
	return out
}

// Branch and commit are read from the folder's own git directory, as git
// reports them, and stay empty where there is none or it cannot be read so
// (design.md of change 3, D10; draft ADR 0034).
func TestHead(t *testing.T) {
	hermetic(t)
	root := realPath(t, t.TempDir())
	web := newRepo(t, filepath.Join(root, "shop-web"))
	commit := revParse(t, web, "HEAD")

	fresh := mkdir(t, filepath.Join(root, "fresh"))
	gitIn(t, fresh, "init", "-q")

	detached := newRepo(t, filepath.Join(root, "detached"))
	gitIn(t, detached, "checkout", "-q", "--detach")

	packed := newRepo(t, filepath.Join(root, "packed"))
	gitIn(t, packed, "pack-refs", "--all")
	if _, err := os.Lstat(filepath.Join(packed, ".git", "refs", "heads", "main")); err == nil {
		t.Fatal("the branch is not packed")
	}

	gitIn(t, web, "worktree", "add", "-q", "-b", "fix", filepath.Join(root, "shop-web-fix"))
	wt := realPath(t, filepath.Join(root, "shop-web-fix"))
	gitIn(t, wt, "commit", "-q", "--allow-empty", "-m", "fix")

	lib := newRepo(t, filepath.Join(root, "lib"))
	gitIn(t, web, "-c", "protocol.file.allow=always", "submodule", "add", "-q", lib, "lib")
	sub := realPath(t, filepath.Join(web, "lib"))
	gitIn(t, sub, "worktree", "add", "-q", "-b", "lib-fix", filepath.Join(root, "lib-fix"))
	subWt := realPath(t, filepath.Join(root, "lib-fix"))

	sep := mkdir(t, filepath.Join(root, "sep"))
	gitIn(t, sep, "init", "-q", "--separate-git-dir", filepath.Join(root, "sep.git"))
	gitIn(t, sep, "commit", "-q", "--allow-empty", "-m", "start")

	reftable := mkdir(t, filepath.Join(root, "reftable"))
	gitIn(t, reftable, "init", "-q", "--ref-format=reftable")
	gitIn(t, reftable, "commit", "-q", "--allow-empty", "-m", "start")

	sha256 := mkdir(t, filepath.Join(root, "sha256"))
	gitIn(t, sha256, "init", "-q", "--object-format=sha256")
	gitIn(t, sha256, "commit", "-q", "--allow-empty", "-m", "start")

	gitIn(t, root, "clone", "-q", "--bare", web, filepath.Join(root, "bare.git"))
	notes := mkdir(t, filepath.Join(root, "notes"))

	for _, tc := range []struct {
		name, stop, branch, commit string
	}{
		{"branch", web, "main", commit},
		{"new branch without a commit", fresh, "main", ""},
		{"detached HEAD", detached, "", revParse(t, detached, "HEAD")},
		{"packed branch", packed, "main", revParse(t, packed, "HEAD")},
		{"worktree", wt, "fix", revParse(t, wt, "HEAD")},
		{"submodule", sub, revParse(t, sub, "--abbrev-ref", "HEAD"), revParse(t, sub, "HEAD")},
		{"worktree of a submodule", subWt, "lib-fix", revParse(t, subWt, "HEAD")},
		{"bare repository", filepath.Join(root, "bare.git"), "main", commit},
		{"SHA-256", sha256, "main", revParse(t, sha256, "HEAD")},
		{"separate git directory", sep, "", ""},
		{"reftable", reftable, "", ""},
		{"folder without git", notes, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if branch, commit := Head(tc.stop); branch != tc.branch || commit != tc.commit {
				t.Errorf("Head(%s) = %q, %q, want %q, %q", tc.stop, branch, commit, tc.branch, tc.commit)
			}
		})
	}
	if got := revParse(t, sha256, "HEAD"); len(got) != sha256Name {
		t.Errorf("a SHA-256 commit has %d digits, want %d", len(got), sha256Name)
	}
}

// Head needs no git program, so nothing that a folder configures can run.
func TestHeadWithoutGit(t *testing.T) {
	hermetic(t)
	web := newRepo(t, filepath.Join(realPath(t, t.TempDir()), "shop-web"))
	commit := revParse(t, web, "HEAD")
	t.Setenv("PATH", t.TempDir())
	if _, err := exec.LookPath("git"); err == nil {
		t.Fatal("git is still on PATH")
	}
	if branch, got := Head(web); branch != "main" || got != commit {
		t.Errorf("Head(%s) = %q, %q, want main, %q", web, branch, got, commit)
	}
}

// A downloaded folder gets neither the branch or commit of another
// repository nor a line of any other file of the user, whatever its .git
// names (scenario "Folder that points at another repository"; design.md of
// change 3, D10).
func TestHeadOfDownload(t *testing.T) {
	hermetic(t)
	root := realPath(t, t.TempDir())
	api := newRepo(t, filepath.Join(root, "shop-api"))
	gitIn(t, api, "worktree", "add", "-q", filepath.Join(root, "shop-api-fix"))
	entry := filepath.Join(api, ".git", "worktrees", "shop-api-fix")
	secret := filepath.Join(root, "secret")
	key := strings.Repeat("ab", sha1Name/2) // a line that looks like a commit
	write(t, secret, key+"\n")
	theirs := []string{revParse(t, api, "HEAD"), key}

	for _, tc := range []struct {
		name   string
		fill   func(t *testing.T, x string)
		branch string // the download's own text, if any
	}{
		{name: ".git file names a git directory", fill: func(t *testing.T, x string) {
			write(t, filepath.Join(x, ".git"), "gitdir: "+filepath.Join(api, ".git")+"\n")
		}},
		{name: ".git file names the entry of a worktree", fill: func(t *testing.T, x string) {
			write(t, filepath.Join(x, ".git"), "gitdir: "+entry+"\n")
		}},
		{name: ".git links to a git directory", fill: func(t *testing.T, x string) {
			symlink(t, filepath.Join(api, ".git"), filepath.Join(x, ".git"))
		}},
		{name: ".git links to the entry of a worktree", fill: func(t *testing.T, x string) {
			symlink(t, entry, filepath.Join(x, ".git"))
		}},
		{name: "core.worktree names the download", fill: func(t *testing.T, x string) {
			// The download's own git directory names it back, but holds
			// links to another repository's HEAD and refs.
			meta := mkdir(t, filepath.Join(x, "meta"))
			gitIn(t, meta, "init", "-q", "--bare")
			write(t, filepath.Join(meta, "config"), "[core]\n\tworktree = "+x+"\n")
			symlink(t, filepath.Join(api, ".git", "HEAD"), filepath.Join(meta, "HEAD"))
			write(t, filepath.Join(x, ".git"), "gitdir: meta\n")
		}},
		{name: "HEAD names a path outside", branch: "", fill: func(t *testing.T, x string) {
			config(t, x, "")
			rel, err := filepath.Rel(filepath.Join(x, ".git"), filepath.Join(api, ".git", "refs", "heads", "main"))
			if err != nil {
				t.Fatal(err)
			}
			write(t, filepath.Join(x, ".git", "HEAD"), "ref: refs/heads/../../"+rel+"\n")
		}},
		{name: "HEAD names a file outside", fill: func(t *testing.T, x string) {
			config(t, x, "")
			write(t, filepath.Join(x, ".git", "HEAD"), "ref: "+secret+"\n")
		}},
		{name: "HEAD links to another HEAD", fill: func(t *testing.T, x string) {
			config(t, x, "")
			symlink(t, filepath.Join(api, ".git", "HEAD"), filepath.Join(x, ".git", "HEAD"))
		}},
		{name: "linked refs folder", branch: "main", fill: func(t *testing.T, x string) {
			config(t, x, "")
			symlink(t, filepath.Join(api, ".git", "refs"), filepath.Join(x, ".git", "refs"))
		}},
		{name: "linked folder of branches", branch: "main", fill: func(t *testing.T, x string) {
			config(t, x, "")
			symlink(t, filepath.Join(api, ".git", "refs", "heads"), filepath.Join(x, ".git", "refs", "heads"))
		}},
		{name: "branch links to a file", branch: "main", fill: func(t *testing.T, x string) {
			config(t, x, "")
			symlink(t, secret, filepath.Join(x, ".git", "refs", "heads", "main"))
		}},
		{name: "packed-refs links to a file", branch: "main", fill: func(t *testing.T, x string) {
			config(t, x, "")
			write(t, secret, key+" refs/heads/main\n")
			t.Cleanup(func() { write(t, secret, key+"\n") })
			symlink(t, secret, filepath.Join(x, ".git", "packed-refs"))
		}},
		{name: "pipes", branch: "main", fill: func(t *testing.T, x string) {
			config(t, x, "")
			fifo(t, filepath.Join(x, ".git", "refs", "heads", "main"))
			fifo(t, filepath.Join(x, ".git", "packed-refs"))
		}},
		{name: "HEAD is a pipe", fill: func(t *testing.T, x string) {
			config(t, x, "")
			fifo(t, filepath.Join(x, ".git", "HEAD"))
		}},
		{name: ".git of another account", fill: func(t *testing.T, x string) {
			config(t, x, "")
			write(t, filepath.Join(x, ".git", "refs", "heads", "main"), key+"\n")
			foreign(t, filepath.Join(x, ".git"))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := mkdir(t, filepath.Join(t.TempDir(), "download"))
			tc.fill(t, x)
			stands, stop := recogniseStop(t, x)
			if stands != x || stop != x {
				t.Fatalf("Recognise(%s) = %s, %s, want the download itself", x, stands, stop)
			}
			branch, commit := Head(stop)
			if branch != tc.branch || commit != "" {
				t.Errorf("Head(%s) = %q, %q, want %q and no commit; another repository's are %q", x, branch, commit, tc.branch, theirs)
			}
		})
	}
}
