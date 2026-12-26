package tickets

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"slices"
	"strings"

	"github.com/cli/go-gh/v2/pkg/repository"
)

// gitOrigin returns the address of the git remote origin of dir. It runs git
// with an argument list and no shell; git reads only configuration for it
// (design.md D2, step 3). When git itself says no, because there is no
// repository, no origin or no such folder, the address is "". A git that
// could not start or was killed, as when ctx ends, says nothing about the
// folder and is an error.
func gitOrigin(ctx context.Context, dir string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", "-C", dir, "remote", "get-url", "origin")
	cmd.Env = folderEnv(os.Environ())
	out, err := cmd.Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.Exited() {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// folderEnv leaves out the variables that point git at a repository other
// than the one of the folder, such as the GIT_DIR that git sets for its
// hooks; with them every folder would have the same origin.
func folderEnv(env []string) []string {
	return slices.DeleteFunc(env, func(kv string) bool {
		name, _, _ := strings.Cut(kv, "=")
		return name == "GIT_DIR" || name == "GIT_WORK_TREE" || name == "GIT_COMMON_DIR"
	})
}

// repoOf returns the repository that the remote address addr names, as
// "owner/name" in lower case, because GitHub compares those names without
// regard to case (requirement "The repositories are those of the sessions").
// It returns "" for an address on a host other than github.com, and for one
// that is not a URL or git@host:path, such as a local path, which go-gh would
// otherwise read as OWNER/REPO on its default host.
func repoOf(addr string) string {
	if !strings.Contains(addr, "://") && !strings.HasPrefix(addr, "git@") {
		return ""
	}
	r, err := repository.Parse(addr)
	if err != nil || !strings.EqualFold(r.Host, githubHost) {
		return ""
	}
	return strings.ToLower(r.Owner + "/" + r.Name)
}
