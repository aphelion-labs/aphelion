package project

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// Recognise returns the folder that stands for folder: the main working
// folder of its git repository, or the folder itself when git does not vouch
// for it (design.md of change 98, D2; requirements "A repository is known by
// where it is" and "A folder cannot claim to belong to another repository").
// folder must be the absolute path of a directory.
//
// git believes what a folder says, so its answer is checked twice: the
// folder must be the top that git reports or below it, and the repository
// must list that top among its own working folders.
func Recognise(ctx context.Context, folder string) (string, error) {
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
	out, err := git(ctx, folder, "rev-parse", "--show-toplevel")
	if err != nil {
		// No git program, or not in a repository: the folder stands for
		// itself, and not for the folders below it.
		return folder, nil
	}
	top := resolve(strings.TrimSuffix(out, "\n"))
	if !within(folder, top) {
		return folder, nil
	}
	out, err = git(ctx, folder, "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return top, nil
	}
	var listed []string
	for field := range strings.SplitSeq(out, "\x00") {
		if p, ok := strings.CutPrefix(field, "worktree "); ok {
			listed = append(listed, resolve(p))
		}
	}
	if !slices.Contains(listed, top) {
		return top, nil
	}
	return listed[0], nil // the main working folder comes first
}

// git runs git in dir as an argument list without a shell, with GIT_DIR and
// GIT_WORK_TREE removed so that only the folder decides (D2), and returns
// its standard output.
func git(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...)
	cmd.Env = slices.DeleteFunc(os.Environ(), func(kv string) bool {
		return strings.HasPrefix(kv, "GIT_DIR=") || strings.HasPrefix(kv, "GIT_WORK_TREE=")
	})
	out, err := cmd.Output()
	return string(out), err
}

// resolve follows the symbolic links of path, or cleans it if it does not
// exist, so that folders compare by their place.
func resolve(path string) string {
	if p, err := filepath.EvalSymlinks(path); err == nil {
		return p
	}
	return filepath.Clean(path)
}

// within reports whether folder is top or below it.
func within(folder, top string) bool {
	rel, err := filepath.Rel(top, folder)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
