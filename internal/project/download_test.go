//go:build unix

package project

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"syscall"
	"testing"
)

// world is what is on the machine around a download: shop-api with a
// worktree, and the folder that holds everything, which has no git. All are
// in projects.
type world struct {
	shop
	fix   string // the worktree of shop-api
	entry string // what shop-api keeps for that worktree
	above string // the folder in a project that the download lies in
}

// config makes x a repository whose git configuration ends with text.
func config(t *testing.T, x, text string) {
	t.Helper()
	mkdir(t, x)
	gitIn(t, x, "init", "-q")
	file := filepath.Join(x, ".git", "config")
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	write(t, file, string(b)+text)
}

// bare makes a bare repository at dir that lists the folder of the .git
// file back as its worktree w, and returns the entry of that worktree.
func bare(t *testing.T, dir, back string) string {
	t.Helper()
	mkdir(t, dir)
	gitIn(t, dir, "init", "-q", "--bare")
	entry := mkdir(t, filepath.Join(dir, "worktrees", "w"))
	write(t, filepath.Join(entry, "HEAD"), "ref: refs/heads/main\n")
	write(t, filepath.Join(entry, "commondir"), "../..\n")
	write(t, filepath.Join(entry, "gitdir"), back+"\n")
	return entry
}

func symlink(t *testing.T, target, link string) {
	t.Helper()
	if err := os.RemoveAll(link); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
}

func fifo(t *testing.T, path string) {
	t.Helper()
	if err := os.RemoveAll(path); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(path, 0o644); err != nil {
		t.Fatal(err)
	}
}

// A .git that belongs to another account claims nothing, as in git: in a
// shared folder such as /tmp anybody could put one above the user's folders
// (ADR 0029).
func TestRecogniseIgnoresOtherAccounts(t *testing.T) {
	hermetic(t)
	web := newRepo(t, filepath.Join(t.TempDir(), "shop-web"))
	src := mkdir(t, filepath.Join(web, "src"))
	if got := recognise(t, src); got != web {
		t.Fatalf("Recognise(%s) = %s, want %s", src, got, web)
	}
	t.Cleanup(func() { geteuid = os.Geteuid })
	geteuid = func() int { return os.Geteuid() + 1 }
	if got := recognise(t, src); got != src {
		t.Errorf("Recognise(%s) = %s for another account, want the folder itself", src, got)
	}
}

// Whatever a downloaded folder contains, it stands for nothing outside, and
// join and leave run in it change no other repository (requirement "A folder
// cannot claim to belong to another repository"; ADR 0029). Its author
// controls every file in it and nothing outside it.
func TestDownloadStandsForItself(t *testing.T) {
	hermetic(t)
	for _, tc := range []struct {
		name string
		fill func(t *testing.T, x string, w world)
		from string // the folder of the call, below the download
		want string // what it stands for, if not from
		// noGit says that the download has no valid git directory. In a
		// repository it is then a subfolder like any other, so it is only
		// tried in a folder without git.
		noGit bool
	}{
		{name: "core.worktree names a repository", fill: func(t *testing.T, x string, w world) {
			config(t, x, "[core]\n\tworktree = "+w.api+"\n")
		}},
		{name: "core.worktree names a worktree", fill: func(t *testing.T, x string, w world) {
			config(t, x, "[core]\n\tworktree = "+w.fix+"\n")
		}},
		{name: "core.worktree names the folder above", fill: func(t *testing.T, x string, w world) {
			config(t, x, "[core]\n\tworktree = "+w.above+"\n")
		}},
		{name: "core.worktree names the folder above, relative", fill: func(t *testing.T, x string, _ world) {
			config(t, x, "[core]\n\tworktree = ../../..\n")
		}},
		{name: "core.worktree names the folder above, called from below", from: "src", want: ".", fill: func(t *testing.T, x string, _ world) {
			config(t, x, "[core]\n\tworktree = ../../..\n")
			mkdir(t, filepath.Join(x, "src"))
		}},
		{name: "core.worktree names the home folder", fill: func(t *testing.T, x string, w world) {
			config(t, x, "[core]\n\tworktree = "+w.root+"\n")
		}},
		{name: "core.worktree in an included file", fill: func(t *testing.T, x string, _ world) {
			config(t, x, "[include]\n\tpath = more\n")
			write(t, filepath.Join(x, ".git", "more"), "[core]\n\tworktree = ../../..\n")
		}},
		{name: "core.worktree in config.worktree", fill: func(t *testing.T, x string, _ world) {
			config(t, x, "[core]\n\trepositoryformatversion = 1\n[extensions]\n\tworktreeConfig = true\n")
			write(t, filepath.Join(x, ".git", "config.worktree"), "[core]\n\tworktree = ../../..\n")
		}},
		{name: "core.bare", fill: func(t *testing.T, x string, _ world) {
			config(t, x, "[core]\n\tbare = true\n")
		}},
		{name: "core.bare and core.worktree", fill: func(t *testing.T, x string, _ world) {
			config(t, x, "[core]\n\tbare = true\n\tworktree = ../../..\n")
		}},
		{name: "commondir names the git directory of a repository", fill: func(t *testing.T, x string, w world) {
			config(t, x, "")
			write(t, filepath.Join(x, ".git", "commondir"), filepath.Join(w.api, ".git")+"\n")
		}},
		{name: "links in the git directory to that of a repository", fill: func(t *testing.T, x string, w world) {
			config(t, x, "")
			for _, name := range []string{"HEAD", "config", "objects", "refs", "worktrees"} {
				symlink(t, filepath.Join(w.api, ".git", name), filepath.Join(x, ".git", name))
			}
		}},
		{name: "list of worktrees that names a repository and its worktree", fill: func(t *testing.T, x string, w world) {
			config(t, x, "")
			for name, folder := range map[string]string{"a": w.api, "b": w.fix, "c": w.root} {
				entry := mkdir(t, filepath.Join(x, ".git", "worktrees", name))
				write(t, filepath.Join(entry, "HEAD"), "ref: refs/heads/main\n")
				write(t, filepath.Join(entry, "commondir"), "../..\n")
				write(t, filepath.Join(entry, "gitdir"), filepath.Join(folder, ".git")+"\n")
			}
		}},
		{name: ".git file names a git directory", fill: func(t *testing.T, x string, w world) {
			write(t, filepath.Join(x, ".git"), "gitdir: "+filepath.Join(w.api, ".git")+"\n")
		}},
		{name: ".git file names a git directory, called from below", from: "src", want: ".", fill: func(t *testing.T, x string, w world) {
			mkdir(t, filepath.Join(x, "src"))
			write(t, filepath.Join(x, ".git"), "gitdir: "+filepath.Join(w.api, ".git")+"\n")
		}},
		{name: ".git file names the entry of a worktree", fill: func(t *testing.T, x string, w world) {
			write(t, filepath.Join(x, ".git"), "gitdir: "+w.entry+"\n")
		}},
		{name: ".git file names the entry of a worktree, relative", fill: func(t *testing.T, x string, w world) {
			rel, err := filepath.Rel(x, w.entry)
			if err != nil {
				t.Fatal(err)
			}
			write(t, filepath.Join(x, ".git"), "gitdir: "+rel+"\r\n\n")
		}},
		{name: ".git links to a git directory", fill: func(t *testing.T, x string, w world) {
			symlink(t, filepath.Join(w.api, ".git"), filepath.Join(x, ".git"))
		}},
		{name: ".git links to the entry of a worktree", fill: func(t *testing.T, x string, w world) {
			symlink(t, w.entry, filepath.Join(x, ".git"))
		}},
		{name: ".git links to the .git file of a worktree", fill: func(t *testing.T, x string, w world) {
			symlink(t, filepath.Join(w.fix, ".git"), filepath.Join(x, ".git"))
		}},
		{name: ".git is a hard link to the .git file of a worktree", fill: func(t *testing.T, x string, w world) {
			if err := os.Link(filepath.Join(w.fix, ".git"), filepath.Join(x, ".git")); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "worktree of a git directory it brings along, which names a repository", fill: func(t *testing.T, x string, w world) {
			entry := bare(t, filepath.Join(x, "meta"), filepath.Join(x, ".git"))
			write(t, filepath.Join(entry, "commondir"), filepath.Join(w.api, ".git")+"\n")
			write(t, filepath.Join(x, "meta", "config"), "[core]\n\tworktree = "+w.api+"\n")
			write(t, filepath.Join(x, ".git"), "gitdir: meta/worktrees/w\n")
		}},
		{name: "worktree below of such a git directory", from: "src", want: "meta", fill: func(t *testing.T, x string, w world) {
			src := mkdir(t, filepath.Join(x, "src"))
			entry := bare(t, filepath.Join(x, "meta"), filepath.Join(src, ".git"))
			write(t, filepath.Join(entry, "commondir"), filepath.Join(w.api, ".git")+"\n")
			write(t, filepath.Join(x, "meta", "config"), "[core]\n\tworktree = "+w.api+"\n")
			write(t, filepath.Join(src, ".git"), "gitdir: ../meta/worktrees/w\n")
		}},
		{name: "worktree below, whose git directory names the folder above", from: "src", want: "meta", fill: func(t *testing.T, x string, w world) {
			src := mkdir(t, filepath.Join(x, "src"))
			entry := bare(t, filepath.Join(x, "meta"), filepath.Join(src, ".git"))
			write(t, filepath.Join(x, "meta", "config"), "[core]\n\tworktree = "+w.above+"\n")
			write(t, filepath.Join(src, ".git"), "gitdir: "+entry+"\n")
		}},
		{name: "link to the list of worktrees of a repository", from: "src", fill: func(t *testing.T, x string, w world) {
			config(t, x, "")
			symlink(t, filepath.Dir(w.entry), filepath.Join(x, ".git", "worktrees"))
			src := mkdir(t, filepath.Join(x, "src"))
			write(t, filepath.Join(src, ".git"), "gitdir: ../.git/worktrees/"+filepath.Base(w.entry)+"\n")
		}},
		{name: "the download itself as the entry of a worktree", from: "src", fill: func(t *testing.T, x string, _ world) {
			// The download lies in a folder called worktrees, as an entry does.
			src := mkdir(t, filepath.Join(x, "src"))
			write(t, filepath.Join(x, "HEAD"), "ref: refs/heads/main\n")
			write(t, filepath.Join(x, "commondir"), "../..\n")
			write(t, filepath.Join(x, "gitdir"), filepath.Join(src, ".git")+"\n")
			write(t, filepath.Join(src, ".git"), "gitdir: ..\n")
		}, noGit: true},
		{name: "the download itself as an entry and a git directory", from: "src", fill: func(t *testing.T, x string, _ world) {
			src := mkdir(t, filepath.Join(x, "src"))
			gitIn(t, x, "init", "-q", "--bare")
			write(t, filepath.Join(x, "gitdir"), filepath.Join(src, ".git")+"\n")
			write(t, filepath.Join(src, ".git"), "gitdir: ..\n")
		}},
		{name: "nested repository", from: "inner", fill: func(t *testing.T, x string, _ world) {
			config(t, x, "")
			config(t, filepath.Join(x, "inner"), "[core]\n\tworktree = ../../../..\n")
		}},
		{name: "submodule whose .git file names a repository", from: "lib", fill: func(t *testing.T, x string, w world) {
			config(t, x, "")
			lib := mkdir(t, filepath.Join(x, "lib"))
			write(t, filepath.Join(x, ".gitmodules"), "[submodule \"lib\"]\n\tpath = lib\n\turl = "+w.api+"\n")
			write(t, filepath.Join(lib, ".git"), "gitdir: "+filepath.Join(w.api, ".git")+"\n")
		}},
		{name: "newlines in names", from: "a\nworktree b\n", fill: func(t *testing.T, x string, _ world) {
			config(t, filepath.Join(x, "a\nworktree b\n"), "[core]\n\tworktree = ../../../..\n")
		}},
		{name: "a gitdir file that never ends", from: "src", fill: func(t *testing.T, x string, _ world) {
			src := mkdir(t, filepath.Join(x, "src"))
			fifo(t, filepath.Join(bare(t, filepath.Join(x, "meta"), ""), "gitdir"))
			write(t, filepath.Join(src, ".git"), "gitdir: ../meta/worktrees/w\n")
		}},
		{name: ".git is a pipe", fill: func(t *testing.T, x string, _ world) {
			fifo(t, filepath.Join(x, ".git"))
		}, noGit: true},
		{name: ".git links to a file without an end", fill: func(t *testing.T, x string, _ world) {
			// A regular file of size 0 that holds hundreds of gigabytes.
			symlink(t, "/proc/self/pagemap", filepath.Join(x, ".git"))
		}, noGit: true},
		{name: ".git links to itself", fill: func(t *testing.T, x string, _ world) {
			symlink(t, ".git", filepath.Join(x, ".git"))
		}, noGit: true},
		{name: ".git file without sense", fill: func(t *testing.T, x string, _ world) {
			write(t, filepath.Join(x, ".git"), "gitdir: \x00\n")
		}, noGit: true},
		{name: ".git file names the folder above", fill: func(t *testing.T, x string, _ world) {
			write(t, filepath.Join(x, ".git"), "gitdir: ../..\n")
		}, noGit: true},
	} {
		for _, place := range []string{"in a repository", "in a folder without git"} {
			if tc.noGit && place == "in a repository" {
				continue
			}
			t.Run(tc.name+"/"+place, func(t *testing.T) {
				w := world{shop: newShop(t)}
				newRepo(t, w.api)
				w.fix = filepath.Join(w.root, "shop-api-fix")
				gitIn(t, w.api, "worktree", "add", "-q", w.fix)
				w.entry = filepath.Join(w.api, ".git", "worktrees", "shop-api-fix")
				w.join(t, w.api, "shop", "")
				w.join(t, w.root, "home", "")
				w.above = w.root
				if place == "in a repository" {
					w.above = w.api
				}
				x := mkdir(t, filepath.Join(w.above, "worktrees", "evil"))
				before := rows(t, w.db)
				tc.fill(t, x, w)

				from, want := filepath.Join(x, tc.from), filepath.Join(x, tc.want)
				if tc.want == "" {
					want = from
				}
				if got := recognise(t, from); got != want {
					t.Errorf("Recognise(%q) = %q, want %q", from, got, want)
				}
				others := func() []string {
					return slices.DeleteFunc(rows(t, w.db), func(row string) bool { return strings.HasPrefix(row, x) })
				}
				if _, err := join(context.Background(), w.db, from, "evil", ""); err != nil {
					t.Fatal(err)
				}
				if after := others(); !reflect.DeepEqual(after, before) {
					t.Errorf("join changed other repositories: %q, want %q", after, before)
				}
				if _, err := leave(context.Background(), w.db, from); err != nil {
					t.Fatal(err)
				}
				if after := others(); !reflect.DeepEqual(after, before) {
					t.Errorf("leave changed other repositories: %q, want %q", after, before)
				}
				for folder, want := range map[string]string{w.api: w.api, w.fix: w.api, w.root: w.root} {
					if got := recognise(t, folder); got != want {
						t.Errorf("Recognise(%s) = %s with the download on the machine, want %s", folder, got, want)
					}
				}
			})
		}
	}
}
