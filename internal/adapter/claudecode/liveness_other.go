//go:build !linux

package claudecode

import "io/fs"

// procFS returns nil: liveness is implemented for Linux only (owner decision
// 13, requirement "Liveness is checked against the recorded process start").
func procFS() fs.FS { return nil }

// processLive reports no entry as live outside Linux (owner decision 13,
// requirement "Liveness is checked against the recorded process start").
func processLive(fs.FS, int, string) bool { return false }
