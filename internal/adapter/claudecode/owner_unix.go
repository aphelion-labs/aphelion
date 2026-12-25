//go:build unix

package claudecode

import (
	"io/fs"
	"syscall"
)

// fileOwner returns the id of the user who owns the file fi describes, and
// whether it is known (requirement "Hook log directory is private to the
// user").
func fileOwner(fi fs.FileInfo) (int, bool) {
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, false
	}
	return int(st.Uid), true
}
