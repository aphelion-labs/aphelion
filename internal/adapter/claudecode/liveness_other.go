//go:build !linux

package claudecode

import "io/fs"

// ProcFS returns nil: liveness is implemented for Linux only (owner decision
// 13, requirement "Liveness is checked against the recorded process start").
func ProcFS() fs.FS { return nil }

// processLive reports no entry as live outside Linux (owner decision 13,
// requirement "Liveness is checked against the recorded process start").
func processLive(fs.FS, int, string) (bool, error) { return false, nil }
