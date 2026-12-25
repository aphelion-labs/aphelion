package window

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// dirPerm is the mode of the hub's folder, which also holds the window's
// sockets: only the user's own account may use it (hub requirement "Only
// the user's own account can reach the hub", ADR 0017).
const dirPerm fs.FileMode = 0o700

// PrepareDir creates dir, the hub's folder, with mode 0700 when it is
// missing, and refuses it when it is not a folder of this user's that only
// this user can read, write or enter. The error names the folder
// (requirement "The sockets are in a folder only the user can read").
func PrepareDir(dir string) error {
	if err := os.Mkdir(dir, dirPerm); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}
	fi, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	owner, known := fileOwner(fi)
	switch {
	case fi.Mode()&fs.ModeSymlink != 0:
		return fmt.Errorf("%s is a symbolic link; the window keeps its sockets only in a folder of your own", dir)
	case !fi.IsDir():
		return fmt.Errorf("%s is not a folder; the window keeps its sockets there", dir)
	case !known:
		return fmt.Errorf("cannot tell who owns %s, so the window does not start", dir)
	case owner != os.Getuid():
		return fmt.Errorf("%s belongs to another account (user %d), so the window does not start", dir, owner)
	case fi.Mode().Perm()&^dirPerm != 0:
		return fmt.Errorf("other accounts can read, write or enter %s (mode %v), so the window does not start; chmod 700 %s closes it",
			dir, fi.Mode().Perm(), dir)
	}
	return nil
}
