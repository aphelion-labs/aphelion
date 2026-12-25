package tickets

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// gitRepo makes a git repository in a new temporary folder, with origin at
// addr unless addr is "".
func gitRepo(t *testing.T, addr string) string {
	t.Helper()
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		cmd.Env = folderEnv(os.Environ())
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-q")
	if addr != "" {
		run("remote", "add", "origin", addr)
	}
	return dir
}

// folderRepo looks up the repository of dir as a check does.
func folderRepo(t *testing.T, dir string) string {
	t.Helper()
	addr, err := gitOrigin(t.Context(), dir)
	if err != nil {
		return ""
	}
	return repoOf(addr)
}

// TestRepositoryOfAFolder runs git in real folders (requirements "Tickets
// are an extra" and "The repositories are those of the sessions").
func TestRepositoryOfAFolder(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git on the path")
	}
	cases := []struct {
		name string
		dir  string
		want string
	}{
		{"without git", t.TempDir(), ""},
		{"without origin", gitRepo(t, ""), ""},
		{"origin on another host", gitRepo(t, "https://gitlab.com/octo-org/octo-repo.git"), ""},
		{"origin is a local path", gitRepo(t, "octo-org/octo-repo"), ""},
		{"ssh address", gitRepo(t, "git@github.com:octo-org/octo-repo.git"), "octo-org/octo-repo"},
		{"https address in other case", gitRepo(t, "https://github.com/Octo-Org/octo-repo"), "octo-org/octo-repo"},
		{"folder that no longer exists", filepath.Join(t.TempDir(), "gone"), ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := folderRepo(t, c.dir); got != c.want {
				t.Errorf("repository %q, want %q", got, c.want)
			}
		})
	}
}

// TestNoGitOnThePath: without git a folder has no repository and nothing
// fails.
func TestNoGitOnThePath(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git on the path")
	}
	dir := gitRepo(t, "git@github.com:octo-org/octo-repo.git")
	t.Setenv("PATH", t.TempDir())
	if got := folderRepo(t, dir); got != "" {
		t.Errorf("repository %q, want none", got)
	}
}

// TestGitDirIsIgnored: a GIT_DIR in the daemon's environment, as git sets
// for its hooks, does not give every folder its repository.
func TestGitDirIsIgnored(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git on the path")
	}
	dir := gitRepo(t, "git@github.com:octo-org/octo-repo.git")
	other := gitRepo(t, "git@github.com:octo-org/other.git")
	t.Setenv("GIT_DIR", filepath.Join(other, ".git"))
	if got := folderRepo(t, dir); got != "octo-org/octo-repo" {
		t.Errorf("repository %q, want octo-org/octo-repo", got)
	}
}

// TestFolderWithoutGitIsNoProblem: a session in a folder without a
// repository on GitHub gives empty lists, no problem and no request
// (scenarios "A folder without git" and "A repository that is not on
// GitHub").
func TestFolderWithoutGitIsNoProblem(t *testing.T) {
	h := newHarness(t)
	h.setOrigin("/w/lab", "https://gitlab.com/octo-org/octo-repo.git")
	h.svc.SetSessions([]Session{session("/w/plain", "main"), session("/w/lab", "main"), session("", "")})
	a := h.fetch()
	if got := mustJSON(t, a); got != `{"repos":[],"tickets":[]}` {
		t.Errorf("answer %s, want empty lists", got)
	}
	if n := h.gh.count(); n != 0 {
		t.Errorf("%d requests, want none", n)
	}
	for _, d := range h.lookedUp() {
		if d == "" {
			t.Error("looked up the folder \"\", which would be the daemon's own")
		}
	}
}

// TestTwoFoldersOfOneRepository: two clones of one repository with
// addresses in different case are checked once and each entry is served
// once (scenario "Two folders of one repository").
func TestTwoFoldersOfOneRepository(t *testing.T) {
	h := newHarness(t)
	h.setOrigin("/w/a", "git@github.com:octo-org/octo-repo.git")
	h.setOrigin("/w/b", "https://github.com/Octo-Org/octo-repo")
	h.svc.SetSessions([]Session{session("/w/a", "main"), session("/w/b", "main")})
	h.octoSet(func(r *fakeRepo) { r.issues = []fakeIssue{{Number: 12}} })
	a := h.fetch()
	if len(a.Repos) != 1 || len(a.Tickets) != 1 {
		t.Errorf("answer %s, want one repository and one ticket", mustJSON(t, a))
	}
	if n := h.gh.count(); n != 2 {
		t.Errorf("%d requests, want 2 (issues, pulls)", n)
	}
}

// TestTwoRepositories: the entries of both, each with its own repo
// (scenario "Two repositories").
func TestTwoRepositories(t *testing.T) {
	h := newHarness(t)
	h.setOrigin("/w/a", "git@github.com:octo-org/octo-repo.git")
	h.setOrigin("/w/b", "git@github.com:octo-org/other.git")
	h.svc.SetSessions([]Session{session("/w/a", "main"), session("/w/b", "main")})
	h.octoSet(func(r *fakeRepo) { r.issues = []fakeIssue{{Number: 12}} })
	h.gh.set("octo-org/other", func(r *fakeRepo) { r.issues = []fakeIssue{{Number: 12}} })
	a := h.fetch()
	ticket(t, a, octo, 12)
	ticket(t, a, "github.com/octo-org/other", 12)
	if len(a.Repos) != 2 || a.Repos[0].Repo != octo || a.Repos[1].Repo != "github.com/octo-org/other" {
		t.Errorf("repos %s", mustJSON(t, a.Repos))
	}
}
