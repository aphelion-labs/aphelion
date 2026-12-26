//go:build unix

package window

import (
	"errors"
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

// How long pollEnd waits for a process to end (man 2 poll): until it has, or
// not at all, to ask how it stands now.
const (
	noTimeout = -1
	atOnce    = 0
)

// awaitEnd returns once the process p has ended, and says true; no clock and
// no other program takes part. It says false at once where the system gives
// no handle to wait on, as macOS and Linux before 5.4 (os.Process.WithHandle).
func awaitEnd(p *os.Process) bool { return pollEnd(p, noTimeout) }

// hasEnded says whether the process pid has ended, also while its parent has
// not read its status. Where the system gives no handle, it knows only of
// one whose status was read.
func hasEnded(pid int) bool {
	p, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	defer func() { _ = p.Release() }()
	return errors.Is(p.Signal(syscall.Signal(0)), os.ErrProcessDone) || pollEnd(p, atOnce)
}

// pollEnd waits for the process p to end, as long as timeout says, and says
// whether it has. The handle is a pidfd, which poll finds readable once the
// process has ended, also before its parent has read its status (man 2
// pidfd_open).
func pollEnd(p *os.Process, timeout int) bool {
	ended := false
	_ = p.WithHandle(func(handle uintptr) {
		fds := []unix.PollFd{{Fd: int32(handle), Events: unix.POLLIN}}
		n, err := unix.Poll(fds, timeout)
		for errors.Is(err, unix.EINTR) {
			n, err = unix.Poll(fds, timeout)
		}
		ended = err == nil && n > 0
	})
	return ended
}
