package window

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A missing folder is created with mode 0700, and one that exists with mode
// 0700 is used as it is (requirement "The sockets are in a folder only the
// user can read").
func TestPrepareDirCreatesMissing(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "aphelion")
	for range 2 { // creates it, then finds it
		if err := PrepareDir(dir); err != nil {
			t.Fatal(err)
		}
		fi, err := os.Stat(dir)
		if err != nil {
			t.Fatal(err)
		}
		if got := fi.Mode().Perm(); got != dirPerm {
			t.Fatalf("folder has mode %v, want %v", got, dirPerm)
		}
	}
}

// mkdir0755 creates the folder path with mode 0755, whatever the umask.
func mkdir0755(path string) error {
	if err := os.Mkdir(path, 0o755); err != nil {
		return err
	}
	return os.Chmod(path, 0o755)
}

// A folder other accounts can use, a symbolic link and a file are refused,
// each with the folder named (scenario "Folder open to others").
func TestPrepareDirRefuses(t *testing.T) {
	for _, c := range []struct {
		name string
		make func(path string) error
		want string
	}{
		{"mode 0755", mkdir0755, "other accounts can read, write or enter"},
		{"symbolic link", func(p string) error { return os.Symlink(t.TempDir(), p) }, "is a symbolic link"},
		{"file", func(p string) error { return os.WriteFile(p, nil, 0o600) }, "is not a folder"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "aphelion")
			if err := c.make(dir); err != nil {
				t.Fatal(err)
			}
			err := PrepareDir(dir)
			if err == nil {
				t.Fatal("folder accepted, want an error")
			}
			if !strings.Contains(err.Error(), dir) || !strings.Contains(err.Error(), c.want) {
				t.Errorf("error %q does not name %s and say %q", err, dir, c.want)
			}
		})
	}
}
