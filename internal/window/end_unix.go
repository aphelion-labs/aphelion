//go:build unix

package window

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

// noTimeout lets poll wait until something happens (man 2 poll).
const noTimeout = -1

// awaitEnd returns once the process p has ended, and says true; no clock and
// no other program takes part. It says false at once where the system gives
// no handle to wait on, as macOS and Linux before 5.4 (os.Process.WithHandle).
// The handle is a pidfd, which poll finds readable once the process has
// ended, also before its parent has read its status (man 2 pidfd_open).
func awaitEnd(p *os.Process) bool {
	ended := false
	_ = p.WithHandle(func(handle uintptr) {
		fds := []unix.PollFd{{Fd: int32(handle), Events: unix.POLLIN}}
		_, err := unix.Poll(fds, noTimeout)
		for errors.Is(err, unix.EINTR) {
			_, err = unix.Poll(fds, noTimeout)
		}
		ended = err == nil
	})
	return ended
}
