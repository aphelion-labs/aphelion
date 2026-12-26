//go:build unix

package project

import (
	"os"
	"syscall"
)

// geteuid can be replaced in tests.
var geteuid = os.Geteuid

// mine reports whether path itself, not what it links to, belongs to the
// account that runs aphelion (ADR 0029).
func mine(path string) bool {
	info, err := os.Lstat(path)
	if err != nil {
		return false
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	return ok && int(st.Uid) == geteuid()
}
