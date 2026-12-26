//go:build unix

package project

import (
	"io/fs"
	"os"
	"syscall"
)

// ownFile reports whether the file that info describes belongs to the
// account that runs aphelion (ADR 0029).
func ownFile(info fs.FileInfo) bool {
	st, ok := info.Sys().(*syscall.Stat_t)
	return ok && int(st.Uid) == os.Geteuid()
}

// openFile opens file for reading. It follows no link, and does not wait for
// the other end of a pipe (ADR 0029).
func openFile(file string) (*os.File, error) {
	return os.OpenFile(file, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
}
