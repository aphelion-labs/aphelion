//go:build unix

package changes

import (
	"os/exec"
	"syscall"
)

// ownSession gives cmd, not started yet, a session of its own (man 2 setsid),
// so that endSession ends it with the programs it started, such as a filter
// of the user's. Without the list's terminal, none of them can write over
// the list or wait for a key there.
func ownSession(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }

// endSession ends every process of cmd's session that is still in its
// process group, also when cmd itself has ended.
func endSession(cmd *exec.Cmd) { _ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
