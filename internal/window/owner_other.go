//go:build !unix

package window

import "io/fs"

// fileOwner knows no owner outside Unix, so the folder cannot be shown to
// be private there and the window does not start (requirement "The sockets
// are in a folder only the user can read").
func fileOwner(fs.FileInfo) (int, bool) { return 0, false }
