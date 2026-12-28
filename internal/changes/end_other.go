//go:build !unix

package changes

import "os/exec"

// ownSession changes nothing outside Unix, where the window does not start.
func ownSession(*exec.Cmd) {}

// endSession ends cmd alone.
func endSession(cmd *exec.Cmd) { _ = cmd.Process.Kill() }
