//go:build linux

package claudecode

import (
	"errors"
	"io/fs"
	"os"
	"strconv"
	"strings"
	"syscall"
)

// Fields of /proc/<pid>/stat, numbered from 1 as proc(5) numbers them. These
// are format facts, not choices (requirement "Liveness is checked against the
// recorded process start").
const (
	// statStateField is the first field after the parenthesised command name,
	// which may itself contain spaces and parentheses.
	statStateField = 3
	// statStartTimeField is starttime, which the registry records as procStart.
	statStartTimeField = 22
)

// States of field 3 that mean the process no longer runs, though its stat is
// still there: zombie and dead (proc(5), requirement "Liveness is checked
// against the recorded process start").
const (
	stateZombie = "Z"
	stateDead   = "X"
)

// procRoot is where Linux exposes /proc (requirement "Liveness is checked
// against the recorded process start").
const procRoot = "/proc"

// ProcFS returns the /proc file system that processLive reads.
func ProcFS() fs.FS { return os.DirFS(procRoot) }

// processLive reports whether a registry entry's process is running and is
// still the process that wrote the entry: proc/<pid>/stat exists, its state is
// not zombie or dead and, when procStart is recorded, its starttime field
// equals procStart (requirement "Liveness is checked against the recorded
// process start"). A crash can leave a stale entry, a killed process can wait
// to be reaped, and PIDs get reused. A stat line that cannot be parsed cannot
// confirm procStart, so the entry is not live. A stat file that is there but
// cannot be read says nothing, so that is an error.
func processLive(proc fs.FS, pid int, procStart string) (bool, error) {
	if pid <= 0 {
		return false, nil
	}
	b, err := fs.ReadFile(proc, strconv.Itoa(pid)+"/stat")
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ESRCH) {
		return false, nil // ESRCH: it ended between open and read
	}
	if err != nil {
		return false, err
	}
	s := string(b)
	var fields []string // from statStateField on
	if i := strings.LastIndexByte(s, ')'); i >= 0 {
		fields = strings.Fields(s[i+1:])
	}
	if len(fields) > 0 && (fields[0] == stateZombie || fields[0] == stateDead) {
		return false, nil
	}
	if procStart == "" {
		return true, nil
	}
	idx := statStartTimeField - statStateField
	return idx < len(fields) && fields[idx] == procStart, nil
}
