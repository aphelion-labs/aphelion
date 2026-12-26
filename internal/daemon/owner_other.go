//go:build !unix

package daemon

import "io/fs"

// fileOwner knows no owner outside Unix, so the hub's folder cannot be shown
// to be private there and the hook command sends nothing (requirement "The
// hook command sends only into the user's own folder").
func fileOwner(fs.FileInfo) (int, bool) { return 0, false }
