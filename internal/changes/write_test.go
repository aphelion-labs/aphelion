//go:build unix

package changes

import (
	"crypto/sha256"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// The test of task 3.5: changes requirement "Reading the changes writes
// nothing". (`q` on the page is Neovim's, tested with the page.)

// state is what a file holds and when it was changed last; for a folder,
// only that time.
type state struct {
	sum   [sha256.Size]byte
	mtime time.Time
}

// snapshot returns the state of every file and folder below root.
func snapshot(t *testing.T, root string) map[string]state {
	t.Helper()
	all := map[string]state{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		s := state{mtime: info.ModTime()}
		if info.Mode().IsRegular() {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			s.sum = sha256.Sum256(data)
		}
		all[path] = s
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return all
}

// Scenario: Nothing written. The folder has tracked changes, a staged and a
// deleted file, new files, a file whose time changed but not its content,
// which git would otherwise refresh in the index, and the untracked cache.
func TestNothingWritten(t *testing.T) {
	isolate(t)
	home := os.Getenv("HOME")
	dir := newRepo(t)
	at := commit(t, dir, "a.txt", "one\n", "same.txt", "same\n", "gone.txt", "gone\n", ".gitignore", "*.log\n")
	recordOrigin(t, dir, "git://127.0.0.1:1/r.git", at, true)
	sh(t, dir, "checkout", "-q", "-b", "work")
	commit(t, dir, "a.txt", "two\n")
	sh(t, dir, "config", "core.untrackedCache", "true")
	write(t, filepath.Join(dir, "a.txt"), "three\n")
	write(t, filepath.Join(dir, "staged.txt"), "staged\n")
	sh(t, dir, "add", "staged.txt")
	if err := os.Remove(filepath.Join(dir, "gone.txt")); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "new.txt"), "new\n")
	write(t, filepath.Join(dir, "sub", "new.txt"), "new\n")
	write(t, filepath.Join(dir, "build.log"), "ignored\n")
	old := time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := os.Chtimes(filepath.Join(dir, "same.txt"), old, old); err != nil {
		t.Fatal(err)
	}

	before, beforeHome := snapshot(t, filepath.Dir(dir)), snapshot(t, home)
	p := read(t, dir)
	mustContain(t, "the page", p.text(), "+three", "+staged", "-gone", "+new")
	if p.files()[filepath.Join(dir, "same.txt")] {
		t.Errorf("the page shows same.txt, whose content did not change:\n%s", p.text())
	}
	for _, c := range []struct {
		what   string
		before map[string]state
		after  map[string]state
	}{{"the folder", before, snapshot(t, filepath.Dir(dir))}, {"HOME", beforeHome, snapshot(t, home)}} {
		for path, s := range c.after {
			if b, ok := c.before[path]; !ok {
				t.Errorf("reading the changes made %s in %s", path, c.what)
			} else if b != s {
				t.Errorf("reading the changes changed %s in %s", path, c.what)
			}
		}
		for path := range c.before {
			if _, ok := c.after[path]; !ok {
				t.Errorf("reading the changes removed %s in %s", path, c.what)
			}
		}
	}
}
