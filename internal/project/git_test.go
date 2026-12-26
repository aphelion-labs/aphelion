//go:build unix

package project

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// askGit runs git in dir with a time limit and returns what it prints, and
// whether it succeeded.
func askGit(t *testing.T, dir string, args ...string) (string, bool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...).Output()
	if ctx.Err() != nil {
		t.Errorf("git %q in %q did not end", args, dir)
	}
	return strings.TrimSuffix(string(out), "\n"), err == nil
}

// gitSays returns the folder that git takes for the repository of folder:
// the first of its worktrees, or the top when that is no worktree, as in a
// submodule. It is "" when git sees no working folder.
func gitSays(t *testing.T, folder string) string {
	t.Helper()
	top, ok := askGit(t, folder, "rev-parse", "--show-toplevel")
	if !ok {
		return ""
	}
	list, ok := askGit(t, folder, "worktree", "list", "--porcelain")
	if !ok {
		return top
	}
	var trees []string
	for line := range strings.SplitSeq(list, "\n") {
		if tree, ok := strings.CutPrefix(line, "worktree "); ok {
			trees = append(trees, tree)
		}
	}
	if !slices.Contains(trees, top) {
		return top
	}
	return trees[0]
}

// firstGit returns the first folder from folder upwards that holds anything
// called .git or is a git directory, or "".
func firstGit(folder string) string {
	has := func(dir, name string) bool {
		_, err := os.Lstat(filepath.Join(dir, name))
		return err == nil
	}
	for dir := folder; ; dir = filepath.Dir(dir) {
		if has(dir, ".git") || (has(dir, "HEAD") && (has(dir, "commondir") || (has(dir, "objects") && has(dir, "refs")))) {
			return dir
		}
		if dir == filepath.Dir(dir) {
			return ""
		}
	}
}

// git gives a second opinion on many layouts, each a kind of folder in a
// place. On an honest layout aphelion and git agree. On a strange one
// aphelion may only be stricter: it names a folder outside the first one
// with a .git only if git does, and never one above it (ADR 0029).
func TestRecogniseAgainstGit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed, so there is no second opinion")
	}
	hermetic(t)
	vars, ok := askGit(t, t.TempDir(), "rev-parse", "--local-env-vars")
	if !ok {
		t.Fatal("git does not list its variables")
	}
	for _, k := range strings.Fields(vars) {
		unset(t, k)
	}

	root := realPath(t, t.TempDir())
	outer := newRepo(t, filepath.Join(root, "outer"))
	inner := newRepo(t, filepath.Join(outer, "inner"))
	other := newRepo(t, filepath.Join(root, "other"))
	mkdir(t, filepath.Join(other, "sub"))
	tree := filepath.Join(root, "tree") // a worktree of other
	gitIn(t, other, "worktree", "add", "-q", "--detach", tree)
	entry := filepath.Join(other, ".git", "worktrees", "tree")
	places := []struct{ name, dir string }{
		{"beside a repository", root},
		{"in a repository", outer},
		{"in a subfolder of a repository", filepath.Join(outer, "a", "b")},
		{"in a repository in a repository", inner},
	}

	// Each kind makes the folder x. x and x/sub are then compared.
	type kind struct {
		name string
		fill func(t *testing.T, x string)
		// want replaces git's answer for x/sub, for the reason in why.
		want, why string
	}
	const listsGitDir = "git lists the git directory, aphelion finds the working folder that uses it"
	honest := []kind{
		{name: "folder without git", fill: func(t *testing.T, x string) { mkdir(t, x) }},
		{name: "repository", fill: func(t *testing.T, x string) { newRepo(t, x) }},
		{name: "link to a repository", fill: func(t *testing.T, x string) { symlink(t, other, x) }},
		{name: "link to a worktree", fill: func(t *testing.T, x string) { symlink(t, tree, x) }},
		{name: "worktree of the repository around it", fill: func(t *testing.T, x string) {
			gitIn(t, outer, "worktree", "add", "-q", "--detach", x)
		}},
		{name: "worktree of another repository", fill: func(t *testing.T, x string) {
			gitIn(t, other, "worktree", "add", "-q", "--detach", x)
		}},
		{name: "repository in a repository", fill: func(t *testing.T, x string) { newRepo(t, x); newRepo(t, filepath.Join(x, "sub")) }},
		{name: "repository with a worktree in it", fill: func(t *testing.T, x string) {
			newRepo(t, x)
			gitIn(t, x, "worktree", "add", "-q", "--detach", "sub")
		}},
		{name: "repository with a submodule", fill: func(t *testing.T, x string) {
			newRepo(t, x)
			gitIn(t, x, "-c", "protocol.file.allow=always", "submodule", "add", "-q", other, "sub")
		}},
		{name: "worktree of a submodule", fill: func(t *testing.T, x string) {
			newRepo(t, x)
			gitIn(t, x, "-c", "protocol.file.allow=always", "submodule", "add", "-q", other, "lib")
			gitIn(t, filepath.Join(x, "lib"), "worktree", "add", "-q", "--detach", filepath.Join(x, "sub"))
		}, want: "lib", why: listsGitDir},
		// A worktree of a separate git directory stands for that git
		// directory, because git does not record the main folder. git lists
		// the same, so this is no exception here.
		{name: "separate git directory with a worktree", fill: func(t *testing.T, x string) {
			mkdir(t, x)
			gitIn(t, x, "init", "-q", "--separate-git-dir", x+".separate")
			gitIn(t, x, "commit", "-q", "--allow-empty", "-m", "start")
			gitIn(t, x, "worktree", "add", "-q", "--detach", "sub")
		}},
		{name: "git directory under another name with a worktree", fill: func(t *testing.T, x string) {
			mkdir(t, x)
			gitIn(t, x, "clone", "-q", "--bare", other, ".bare")
			write(t, filepath.Join(x, ".git"), "gitdir: ./.bare\n")
			gitIn(t, x, "worktree", "add", "-q", "--detach", "sub")
		}, want: ".", why: listsGitDir},
	}

	// dotGit makes a strange kind: x with the .git that put writes.
	dotGit := func(name string, put func(t *testing.T, file string)) kind {
		return kind{name: name, fill: func(t *testing.T, x string) { mkdir(t, x); put(t, filepath.Join(x, ".git")) }}
	}
	// conf makes a strange kind: a repository with text in its configuration.
	conf := func(name, text string) kind {
		return kind{name: name, fill: func(t *testing.T, x string) { config(t, x, text) }}
	}
	strange := []kind{
		dotGit("empty folder", func(t *testing.T, f string) { mkdir(t, f) }),
		dotGit("folder with HEAD only", func(t *testing.T, f string) {
			mkdir(t, f)
			write(t, filepath.Join(f, "HEAD"), "ref: refs/heads/main\n")
		}),
		dotGit("pipe", func(t *testing.T, f string) { fifo(t, f) }),
		dotGit("folder that cannot be read", func(t *testing.T, f string) {
			gitIn(t, filepath.Dir(f), "init", "-q")
			if err := os.Chmod(f, 0); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(f, 0o700) })
		}),
		dotGit("folder with HEAD as a link", func(t *testing.T, f string) {
			gitIn(t, filepath.Dir(f), "init", "-q")
			symlink(t, "refs/heads/main", filepath.Join(f, "HEAD"))
		}),
		dotGit("folder with a commondir", func(t *testing.T, f string) {
			mkdir(t, f)
			write(t, filepath.Join(f, "HEAD"), "ref: refs/heads/main\n")
			write(t, filepath.Join(f, "commondir"), filepath.Join(other, ".git")+"\n")
		}),
		conf("core.worktree above", "[core]\n\tworktree = ../..\n"),
		conf("core.worktree of another repository", "[core]\n\tworktree = "+other+"\n"),
		conf("core.worktree of the repository around it", "[core]\n\tworktree = "+outer+"\n"),
		conf("core.bare", "[core]\n\tbare = true\n"),
		{name: "bare repository", fill: func(t *testing.T, x string) { mkdir(t, x); gitIn(t, x, "init", "-q", "--bare") }},
		{name: "bare repository with a commondir", fill: func(t *testing.T, x string) {
			mkdir(t, x)
			write(t, filepath.Join(x, "HEAD"), "ref: refs/heads/main\n")
			write(t, filepath.Join(x, "commondir"), filepath.Join(other, ".git")+"\n")
		}},
		{name: "bare repository with core.worktree", fill: func(t *testing.T, x string) {
			mkdir(t, x)
			gitIn(t, x, "init", "-q", "--bare")
			write(t, filepath.Join(x, "config"), "[core]\n\tbare = false\n\tworktree = "+outer+"\n")
		}},
		dotGit("folder of another account", func(t *testing.T, f string) {
			gitIn(t, filepath.Dir(f), "init", "-q")
			foreign(t, f)
			t.Setenv("GIT_TEST_ASSUME_DIFFERENT_OWNER", "1") // the same for git, in its own tests
		}),
		{name: "worktree moved by hand", fill: func(t *testing.T, x string) {
			gitIn(t, other, "worktree", "add", "-q", "--detach", x+".before")
			if err := os.Rename(x+".before", x); err != nil {
				t.Fatal(err)
			}
		}},
	}
	for _, file := range []struct{ name, text string }{
		{"empty", ""},
		{"without sense", "x"},
		{"that names nothing", "gitdir: /nowhere/x\n"},
		{"that names the folder above", "gitdir: ../..\n"},
		{"that names a repository", "gitdir: " + filepath.Join(other, ".git") + "\n"},
		{"that names the entry of a worktree", "gitdir: " + entry + "\n"},
		{"with a NUL", "gitdir: " + entry + "\x00\n"},
		{"above the limit", "gitdir: " + entry + strings.Repeat("\n", maxGitFile)},
	} {
		strange = append(strange, dotGit("file "+file.name, func(t *testing.T, f string) { write(t, f, file.text) }))
	}
	for _, link := range []struct{ name, target string }{
		{"nothing", "/nowhere/x"},
		{"itself", ".git"},
		{"a repository", filepath.Join(other, ".git")},
		{"the entry of a worktree", entry},
		{"the file of a worktree", filepath.Join(tree, ".git")},
	} {
		strange = append(strange, dotGit("link to "+link.name, func(t *testing.T, f string) { symlink(t, link.target, f) }))
	}

	n := 0
	compare := func(t *testing.T, k kind, place string, check func(folder, got, git string)) {
		n++
		x := filepath.Join(mkdir(t, place), "x"+strconv.Itoa(n))
		k.fill(t, x)
		mkdir(t, filepath.Join(x, "sub"))
		for _, folder := range []string{x, filepath.Join(x, "sub")} {
			git := gitSays(t, folder)
			if k.why != "" && folder != x {
				git = filepath.Join(x, k.want)
			}
			check(realPath(t, folder), recognise(t, folder), git)
		}
	}
	for _, place := range places {
		for _, k := range honest {
			t.Run("honest/"+k.name+"/"+place.name, func(t *testing.T) {
				compare(t, k, place.dir, func(folder, got, git string) {
					if git == "" {
						git = folder // in no repository, so it stands for itself
					}
					if got != git {
						t.Errorf("Recognise(%s) = %s, want %s as git says", folder, got, git)
					}
				})
			})
		}
		for _, k := range strange {
			t.Run("strange/"+k.name+"/"+place.name, func(t *testing.T) {
				compare(t, k, place.dir, func(folder, got, git string) {
					first := firstGit(folder)
					if got == folder || got == first {
						return // no other repository
					}
					if got != git || within(first, got) {
						t.Errorf("Recognise(%s) = %s; git says %q, and the first .git is in %s", folder, got, git, first)
					}
				})
			})
		}
	}
}
