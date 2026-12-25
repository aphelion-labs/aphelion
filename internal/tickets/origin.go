package tickets

import (
	"context"
	"os/exec"
	"strings"

	"github.com/cli/go-gh/v2/pkg/repository"
)

// gitOrigin returns the address of the git remote origin of dir. It runs git
// with an argument list and no shell; git reads only configuration for it
// (design.md D2, step 3). Any failure, such as no git, no repository, no
// origin or a folder that is gone, is an error.
func gitOrigin(ctx context.Context, dir string) (string, error) {
	out, err := exec.CommandContext(ctx, "git", "-C", dir, "remote", "get-url", "origin").Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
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
