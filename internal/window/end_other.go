//go:build !unix

package window

import "os"

// awaitEnd cannot wait on a process outside Unix, where the window does not
// start (fileOwner).
func awaitEnd(*os.Process) bool { return false }

// hasEnded cannot tell outside Unix either.
func hasEnded(int) bool { return false }
