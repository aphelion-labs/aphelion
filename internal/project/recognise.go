package project

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// maxGitFile is the most that is read of a file that a folder brings along:
// 1 MiB, which is git's own limit for a .git file (ADR 0029).
const maxGitFile = 1 << 20

// Recognise returns the folder that stands for folder: the main working
// folder of its git repository, or the folder itself when it is in none
// (ADR 0029; requirements "A repository is known by where it is" and "A
// folder cannot claim to belong to another repository"). folder must be the
// absolute path of a directory.
//
// It reads the folders and does not ask git, because git believes the
// configuration that a downloaded folder brings along.
func Recognise(folder string) (string, error) {
	if !filepath.IsAbs(folder) {
		return "", fmt.Errorf("%q is not an absolute path", folder)
	}
	folder, err := filepath.EvalSymlinks(folder)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(folder)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("%s is not a folder", folder)
	}
	for dir := folder; ; dir = filepath.Dir(dir) {
		if g := gitDir(dir); g != "" {
			return mainFolder(dir, g), nil
		}
		if dir == filepath.Dir(dir) {
			// Not in a repository: the folder stands for itself, and not
			// for the folders below it.
			return folder, nil
		}
	}
}

// mainFolder returns the main working folder of the repository that dir is a
// working folder of. g is the git directory that dir names. dir stands for
// another folder only as a worktree that the repository lists: g is then an
// entry worktrees/<name> in the repository's git directory, and the file
// gitdir in it names dir. An entry inside dir proves nothing, because dir
// brings it along.
func mainFolder(dir, g string) string {
	common := commonDir(g)
	listed := readPath(filepath.Join(g, "gitdir"), "")
	if common == "" || within(g, dir) || resolve(filepath.Dir(listed)) != dir {
		return dir
	}
	// The main working folder holds the git directory, or is the one that a
	// submodule's configuration names. Either has to name the git directory
	// too, because the configuration may be a download's.
	for _, main := range []string{filepath.Dir(common), resolve(configured(common))} {
		if main != "" && gitDir(main) == common {
			return main
		}
	}
	return common // bare, or git does not record where the main folder is
}

// gitDir returns the git directory that .git in dir is, links to or names,
// with symbolic links resolved, or "" when there is none. As for git, a .git
// of another account does not count: in a shared folder such as /tmp it
// would claim everybody's folders.
func gitDir(dir string) string {
	dotGit := filepath.Join(dir, ".git")
	if !mine(dotGit) {
		return ""
	}
	g := resolve(dotGit)
	if named := readPath(dotGit, "gitdir: "); named != "" {
		g = resolve(named)
	}
	if isGitDir(g) || commonDir(g) != "" {
		return g
	}
	return ""
}

// commonDir returns the git directory of the repository in which g is the
// entry of a worktree, or "" when g is no such entry.
func commonDir(g string) string {
	list := filepath.Dir(g)
	if filepath.Base(list) != "worktrees" || !isGitDir(filepath.Dir(list)) {
		return ""
	}
	return filepath.Dir(list)
}

// isGitDir reports whether dir holds what git requires of a git directory.
func isGitDir(dir string) bool {
	if dir == "" {
		return false
	}
	for _, name := range []string{"HEAD", "objects", "refs"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			return false
		}
	}
	return true
}

// configured returns the folder that core.worktree names in the
// configuration of the git directory g, in the form in which git writes it
// for a submodule, or "". It is only a hint, which the caller checks.
func configured(g string) string {
	for line := range strings.Lines(read(filepath.Join(g, "config"))) {
		if key, value, ok := strings.Cut(line, "="); ok && strings.TrimSpace(key) == "worktree" {
			return from(g, strings.TrimSpace(value))
		}
	}
	return ""
}

// readPath returns the path that file holds after prefix, or "".
func readPath(file, prefix string) string {
	path, ok := strings.CutPrefix(read(file), prefix)
	path = strings.TrimRight(path, "\r\n")
	if !ok || path == "" {
		return ""
	}
	return from(filepath.Dir(file), path)
}

// from returns path as seen from the folder dir.
func from(dir, path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(dir, path)
}

// read returns what a regular file of at most maxGitFile holds, or "". A
// download may bring a pipe, on which a read would wait for ever, or a link
// to a file without an end.
func read(file string) string {
	info, err := os.Stat(file)
	if err != nil || !info.Mode().IsRegular() {
		return ""
	}
	f, err := os.Open(file)
	if err != nil {
		return ""
	}
	defer func() { _ = f.Close() }()
	b, err := io.ReadAll(io.LimitReader(f, maxGitFile+1))
	if err != nil || len(b) > maxGitFile {
		return ""
	}
	return string(b)
}

// resolve follows the symbolic links of path, so that folders compare by
// their place. It returns "" when path does not exist.
func resolve(path string) string {
	p, err := filepath.EvalSymlinks(path)
	if err != nil {
		return ""
	}
	return p
}

// within reports whether path is dir or below it.
func within(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
