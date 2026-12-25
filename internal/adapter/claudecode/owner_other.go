//go:build !unix

package claudecode

import "io/fs"

// fileOwner knows no owner outside Unix, so the hook log directory cannot be
// shown to be private there and the daemon refuses to use it (requirement
// "Hook log directory is private to the user").
func fileOwner(fs.FileInfo) (int, bool) { return 0, false }
