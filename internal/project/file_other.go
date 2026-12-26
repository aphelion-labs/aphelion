//go:build !unix

package project

import (
	"io/fs"
	"os"
)

// ownFile knows no owner outside Unix, so there every file counts.
func ownFile(fs.FileInfo) bool { return true }

// openFile opens file for reading if it is a regular file and no link.
func openFile(file string) (*os.File, error) {
	info, err := os.Lstat(file)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fs.ErrInvalid
	}
	return os.Open(file)
}
