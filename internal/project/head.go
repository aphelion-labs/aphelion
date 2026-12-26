package project

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// The lengths of git's full object names in hexadecimal digits: SHA-1 and
// SHA-256 (gitrepository-layout, extensions.objectFormat; design.md of
// change 3, "Numbers").
const (
	sha1Name   = 40
	sha256Name = 64
)

// Head returns the branch and the commit of stop, the folder where the
// search of Recognise stopped (design.md of change 3, D10; draft ADR 0034).
// It reads them only from a git directory that is the folder's own, and
// starts no git, because git believes a .git file that names another
// repository. Each is "" where there is none or it cannot be read so: in a
// folder without git, with a separate git directory, and in git's reftable
// format, whose HEAD holds only a placeholder.
func Head(stop string) (branch, commit string) {
	g := ownGitDir(resolve(stop))
	if g == "" {
		return "", ""
	}
	common := commonDir(g) // where the refs of a worktree are
	if common == "" {
		common = g
	}
	if exists(filepath.Join(common, "reftable")) {
		return "", ""
	}
	head, ok := oneLine(read(filepath.Join(g, "HEAD")))
	if !ok {
		return "", ""
	}
	ref, symbolic := strings.CutPrefix(head, "ref: ")
	if !symbolic {
		return "", objectName(head) // a detached HEAD
	}
	// A ref that git writes is clean, so one with .. cannot name a file
	// outside refs/heads.
	branch, ok = strings.CutPrefix(ref, "refs/heads/")
	if !ok || branch == "" || path.Clean(ref) != ref {
		return "", ""
	}
	return branch, refCommit(common, ref)
}

// ownGitDir returns the git directory that is dir's own, or "": the folder
// .git in dir, dir itself when it is a git directory such as a bare
// repository, or the git directory that a .git file or link names when it
// names dir back, as those of a worktree and a submodule do. Like Recognise,
// it takes none that belongs to another account.
func ownGitDir(dir string) string {
	if dir == "" {
		return ""
	}
	dotGit := filepath.Join(dir, ".git")
	info, err := os.Lstat(dotGit)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		if isGitDir(dir) && owned(filepath.Join(dir, "HEAD")) {
			return dir
		}
		return ""
	case err != nil || !mine(info):
		return ""
	case info.IsDir():
		return dotGit
	}
	g := gitDir(dir)
	if g == "" || !owned(g) {
		return ""
	}
	if resolve(filepath.Dir(readPath(filepath.Join(g, "gitdir"), ""))) == dir || resolve(configured(g)) == dir {
		return g
	}
	return ""
}

// refCommit returns the commit that ref names in the git directory common:
// from the ref's own file, or else from packed-refs. A file counts only if
// it lies in common after links are followed, and a value only if it is a
// full object name; otherwise a download could have the hub store a line of
// any file of the user.
func refCommit(common, ref string) string {
	file := filepath.Join(common, ref)
	if dir := resolve(filepath.Dir(file)); dir != "" && within(dir, common) {
		if v, ok := oneLine(read(filepath.Join(dir, filepath.Base(file)))); ok {
			return objectName(v)
		}
	}
	for line := range strings.Lines(read(filepath.Join(common, "packed-refs"))) {
		if v, name, ok := strings.Cut(strings.TrimSuffix(line, "\n"), " "); ok && name == ref {
			return objectName(v)
		}
	}
	return ""
}

// oneLine returns text without its final newline, if that leaves one line
// that is not empty.
func oneLine(text string) (string, bool) {
	text = strings.TrimSuffix(text, "\n")
	return text, text != "" && !strings.ContainsAny(text, "\r\n")
}

// objectName returns v if it is a full object name of git, else "".
func objectName(v string) string {
	if len(v) != sha1Name && len(v) != sha256Name {
		return ""
	}
	for _, c := range v {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return ""
		}
	}
	return v
}

// owned reports whether path exists and belongs to the user's account.
func owned(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && mine(info)
}

// exists reports whether anything is at path.
func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}
