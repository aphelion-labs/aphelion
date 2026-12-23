package claudecode

import (
	"io/fs"
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

// testClaudeDir is the recorded Claude Code directory (testdata/README.md).
const testClaudeDir = "testdata/claude"

// loadMapFS copies the files under dir into a MapFS, so a test can change
// them without touching testdata.
func loadMapFS(t *testing.T, dir string) fstest.MapFS {
	t.Helper()
	m := fstest.MapFS{}
	err := fs.WalkDir(os.DirFS(dir), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(os.DirFS(dir), p)
		if err != nil {
			return err
		}
		m[p] = &fstest.MapFile{Data: b}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// failFS fails every Open of the path broken, or of every path when broken is
// "*", with err. It implements only Open, so every fs helper falls back to it.
type failFS struct {
	fs.FS
	broken string
	err    error
}

func (f *failFS) Open(name string) (fs.File, error) {
	if f.broken == "*" || f.broken == name {
		return nil, &fs.PathError{Op: "open", Path: name, Err: f.err}
	}
	return f.FS.Open(name)
}

// keyGuardFS fails the test if anything opens, reads or stats a *.key file,
// including through fs.Stat, fs.ReadFile or DirEntry.Info on a directory
// listing (requirement "Registry secret files are never opened"). It
// implements only Open, so every fs helper falls back to it.
type keyGuardFS struct {
	fail   func(format string, args ...any) // t.Errorf
	fs     fs.FS
	opened []string
}

func (g *keyGuardFS) check(op, name string) {
	if strings.HasSuffix(name, ".key") {
		g.fail("%s %s: *.key files must never be touched (AC7)", op, name)
	}
}

func (g *keyGuardFS) Open(name string) (fs.File, error) {
	g.check("open", name)
	g.opened = append(g.opened, name)
	f, err := g.fs.Open(name)
	if err != nil {
		return nil, err
	}
	if d, ok := f.(fs.ReadDirFile); ok {
		return &keyGuardDir{ReadDirFile: d, g: g, dir: name}, nil
	}
	return f, nil
}

// keyGuardDir wraps directory entries so that Info on a *.key entry fails.
type keyGuardDir struct {
	fs.ReadDirFile
	g   *keyGuardFS
	dir string
}

func (d *keyGuardDir) ReadDir(n int) ([]fs.DirEntry, error) {
	es, err := d.ReadDirFile.ReadDir(n)
	for i, e := range es {
		es[i] = keyGuardEntry{DirEntry: e, g: d.g, path: d.dir + "/" + e.Name()}
	}
	return es, err
}

type keyGuardEntry struct {
	fs.DirEntry
	g    *keyGuardFS
	path string
}

func (e keyGuardEntry) Info() (fs.FileInfo, error) {
	e.g.check("stat", e.path)
	return e.DirEntry.Info()
}
