package project

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

// maxGitFile is the most that is read of a file that a folder brings along:
// 1 MiB, which is git's own limit for a .git file (ADR 0029).
const maxGitFile = 1 << 20

// mine reports whether the file that info describes belongs to the account
// that runs aphelion. It can be replaced in tests.
var mine = ownFile

// Recognise returns the folder that stands for folder: the main working
// folder of its git repository, or the folder itself when it is in none
// (ADR 0029; requirements "A repository is known by where it is" and "A
// folder cannot claim to belong to another repository"). It also returns
// stop, the folder where its search for a .git stopped, from which the names
// of files are counted, the same in every worktree (design.md of change 3,
// D3; draft ADR 0034). folder must be the absolute path of a directory, and
// all paths valid UTF-8.
//
// It reads the folders and does not ask git, because git believes the
// configuration that a downloaded folder brings along.
func Recognise(folder string) (stands, stop string, err error) {
	_, stands, stop, err = recogniseDir(folder)
	return stands, stop, err
}

// RecogniseFile recognises the nearest folder of the file path that exists,
// as Recognise recognises a call's folder (requirement "A file's repository
// is found like a folder's"; design.md of change 3, D3). path must be
// absolute; it is cleaned, and the file does not have to exist. file is path
// with the symbolic links of that folder followed.
func RecogniseFile(path string) (file, stands, stop string, err error) {
	if err := checkText(path); err != nil {
		return "", "", "", err
	}
	if !filepath.IsAbs(path) {
		return "", "", "", fmt.Errorf("%q is not an absolute path", path)
	}
	path = filepath.Clean(path)
	// From the top down, because a path that names very many folders ends
	// at the first that does not exist.
	dir := string(filepath.Separator)
	for i := 1; i < len(path); i++ {
		if path[i] != filepath.Separator {
			continue
		}
		if info, err := os.Stat(path[:i]); err != nil || !info.IsDir() {
			break
		}
		dir = path[:i]
	}
	resolved, stands, stop, err := recogniseDir(dir)
	if err != nil {
		return "", "", "", err
	}
	rest, err := filepath.Rel(dir, path)
	if err != nil {
		return "", "", "", err
	}
	file = filepath.Join(resolved, rest)
	return file, stands, stop, checkText(file)
}

// recogniseDir is Recognise, and also returns folder with its links
// followed.
func recogniseDir(folder string) (resolved, stands, stop string, err error) {
	if err := checkText(folder); err != nil {
		return "", "", "", err
	}
	if !filepath.IsAbs(folder) {
		return "", "", "", fmt.Errorf("%q is not an absolute path", folder)
	}
	folder, err = filepath.EvalSymlinks(folder)
	if err != nil {
		return "", "", "", err
	}
	info, err := os.Stat(folder)
	if err != nil {
		return "", "", "", err
	}
	if !info.IsDir() {
		return "", "", "", fmt.Errorf("%s is not a folder", folder)
	}
	stands, stop = find(folder)
	if err := checkText(stands); err != nil {
		return "", "", "", err
	}
	return folder, stands, stop, checkText(stop)
}

// checkText refuses a name that is not valid UTF-8 or holds U+FFFD. JSON
// puts U+FFFD in place of each bad byte, so such a name could arrive as the
// name of another folder, which a download can provide (ADR 0029).
func checkText(name string) error {
	if strings.ContainsRune(name, unicode.ReplacementChar) { // also finds bad bytes
		return fmt.Errorf("%q is not valid UTF-8, so it could be mistaken for another name: rename it first", name)
	}
	return nil
}

// find looks from folder upwards for the first folder that holds anything
// called .git, or that is a git directory itself, such as a bare repository.
// It never looks above that one, whatever state it is in: otherwise a
// download with a .git that git reads and aphelion does not would get into
// the repository around it. It returns what folder stands for, and the
// folder where the search stopped; that is folder when it stands for itself.
func find(folder string) (string, string) {
	for dir := folder; ; dir = filepath.Dir(dir) {
		stands := workingFolder
		info, err := os.Lstat(filepath.Join(dir, ".git"))
		if errors.Is(err, fs.ErrNotExist) && isGitDir(dir) {
			stands = mainFolder
			info, err = os.Lstat(filepath.Join(dir, "HEAD"))
		}
		switch {
		case err == nil && !mine(info):
			// In a shared folder such as /tmp anybody can put a .git, which
			// must not claim everybody's folders. git refuses it too.
			return folder, folder
		case !errors.Is(err, fs.ErrNotExist):
			return stands(dir), dir
		case dir == filepath.Dir(dir):
			// Not in a repository: the folder stands for itself, and not
			// for the folders below it.
			return folder, folder
		}
	}
}

// workingFolder returns what dir, which holds a .git, stands for. That is
// dir, unless it is a worktree that a repository lists: its .git then names
// an entry worktrees/<name> in the repository's git directory, and the file
// gitdir in that entry names dir. An entry inside dir proves nothing,
// because dir brings it along.
func workingFolder(dir string) string {
	entry := gitDir(dir)
	common := commonDir(entry)
	if common == "" || within(entry, dir) ||
		resolve(filepath.Dir(readPath(filepath.Join(entry, "gitdir"), ""))) != dir {
		return dir
	}
	return mainFolder(common)
}

// mainFolder returns the main working folder of the repository with the git
// directory g: the folder that holds g, or the one that a submodule's
// configuration names. Either has to name g too, because the configuration
// may be a download's. Otherwise g stands for itself: it is bare, or git
// does not record where the main folder is.
func mainFolder(g string) string {
	for _, main := range []string{filepath.Dir(g), resolve(configured(g))} {
		if main != "" && gitDir(main) == g {
			return main
		}
	}
	return g
}

// gitDir returns what .git in dir is, links to or names, with symbolic
// links resolved, or "" when that does not exist.
func gitDir(dir string) string {
	dotGit := filepath.Join(dir, ".git")
	if named := readPath(dotGit, "gitdir: "); named != "" {
		return resolve(named)
	}
	return resolve(dotGit)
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

// isGitDir reports whether dir holds what git requires of a git directory:
// HEAD, and objects and refs or a file commondir that says where they are.
func isGitDir(dir string) bool {
	has := func(name string) bool {
		_, err := os.Lstat(filepath.Join(dir, name))
		return err == nil
	}
	return has("HEAD") && (has("commondir") || (has("objects") && has("refs")))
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

// read returns what file holds, or "" if it is not a regular file of at most
// maxGitFile. A download may bring a pipe, on which a read would wait for
// ever, or a link to any file of the user: one without an end, or the hub's
// own database, whose locks are lost when the hub closes it a second time.
func read(file string) string {
	f, err := openFile(file)
	if err != nil {
		return ""
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return ""
	}
	b, err := io.ReadAll(io.LimitReader(f, maxGitFile+1))
	if err != nil || len(b) > maxGitFile {
		return ""
	}
	return string(b)
}

// resolve follows the symbolic links of path, so that folders compare by
// their place. It returns "" when path does not exist, or is not absolute: the
// folder in which the daemon was started decides nothing.
func resolve(path string) string {
	if !filepath.IsAbs(path) {
		return ""
	}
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
