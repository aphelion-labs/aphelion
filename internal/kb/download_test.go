//go:build unix

package kb

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// shopSecrets is the project shop around a download: shop-web and shop-api
// in the project shop, shop-api on its own branch with a worktree, and notes
// whose words, tags and names a download asks for. secrets is everything of
// shop that an answer to the download must not hold, each as JSON quotes it
// where it is a whole value.
type shopSecrets struct {
	*shop
	fix, entry string // the worktree of shop-api and its entry in shop-api's git directory
	secrets    []string
}

func newShopSecrets(t *testing.T) *shopSecrets {
	t.Helper()
	s := &shopSecrets{shop: newShop(t, true)}
	gitIn(t, s.api, "checkout", "-q", "-b", "api-branch")
	s.fix = filepath.Join(s.root, "shop-api-fix")
	gitIn(t, s.api, "worktree", "add", "-q", s.fix)
	s.entry = filepath.Join(s.api, ".git", "worktrees", "shop-api-fix")
	s.join(t, s.web, "shop", "")
	s.join(t, s.api, "shop", "")
	res := s.write(t, WriteRequest{
		Folder: s.api, Title: "the shop login route checks the session token", Body: "Secret of shop.",
		Tags: []string{"authentication", "shop-only"}, Files: []string{"src/main.ts"}, About: []string{"JIRA-7"},
	})
	other := s.write(t, WriteRequest{Folder: s.web, Title: "the shop session token lives for a day", Links: []LinkTo{{To: res.Node.ID}}})
	s.secrets = []string{
		`"` + res.Node.ID + `"`, `"` + other.Node.ID + `"`, "the shop", "Secret of shop", `"#authentication"`, `"#shop-only"`,
		`"shop"`, `"shop-api"`, `"shop-web"`, "api-branch", "shop-api-fix", gitIn(t, s.api, "rev-parse", "HEAD"),
	}
	for _, th := range things(res) {
		s.secrets = append(s.secrets, `"`+th.ID+`"`)
	}
	return s
}

// noLeak fails the test if the answer v holds anything of shop.
func (s *shopSecrets) noLeak(t *testing.T, what string, v any) {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range s.secrets {
		if strings.Contains(string(b), secret) {
			t.Errorf("%s holds %s of shop: %s", what, secret, b)
		}
	}
}

// ask makes every knowledge call from the download folder from, with words,
// tags and names of shop, and checks that no answer holds anything of shop.
// file is a file of shop-api, by a path from the download.
func (s *shopSecrets) ask(t *testing.T, from, file string) {
	t.Helper()
	ctx := context.Background()
	res, err := s.kb.Write(ctx, WriteRequest{
		Folder: from, Caller: claude, Title: "a login route checks a session token twice",
		Tags: []string{"auth", "shop-onl"}, Files: []string{file}, About: []string{"JIRA-7"},
	})
	if err != nil {
		t.Fatalf("write: %v", err)
	}
	s.noLeak(t, "write", res)
	if len(res.Similar.Nodes)+len(res.Similar.Names)+len(res.Similar.Tags) != 0 {
		t.Errorf("similar %+v in a project of its own", res.Similar)
	}
	tagged, err := s.kb.Tag(ctx, TagRequest{Folder: from, Caller: claude, Node: res.Node.ID, Tags: []string{"authenticat"}})
	if err != nil {
		t.Fatalf("tag: %v", err)
	}
	s.noLeak(t, "tag", tagged)
	l, err := s.kb.Link(ctx, LinkRequest{Folder: from, Caller: claude, From: res.Node.ID, Label: About, Name: "JIRA-77"})
	if err != nil {
		t.Fatalf("link: %v", err)
	}
	s.noLeak(t, "link", l)
	for _, req := range []SearchRequest{
		{Q: []string{"login route session token JIRA-7 main.ts", "authentication"}},
		{Q: []string{"login route"}, Repository: "shop-api"},
		{Q: []string{"login route"}, File: file},
		{Q: []string{"login route"}, Name: "JIRA-7"},
		{Q: []string{"login route"}, View: ViewHistory, Labels: []string{Decision, Note, Thing}},
	} {
		req.Folder = from
		got, err := s.kb.Search(ctx, req)
		if err != nil {
			t.Fatalf("search %+v: %v", req, err)
		}
		s.noLeak(t, "search", got)
		for _, r := range got.Results {
			if r.ID != res.Node.ID && r.Label != Thing {
				t.Errorf("search %+v found %s", req.Q, r.ID)
			}
		}
	}
	for _, req := range []NodeRequest{{Folder: from, ID: res.Node.ID}, {Folder: from, File: file}} {
		got, err := s.kb.Get(ctx, req)
		if err != nil {
			t.Fatalf("get %+v: %v", req, err)
		}
		s.noLeak(t, "get", got)
		n, err := s.kb.Neighbors(ctx, NeighborsRequest{NodeRequest: req})
		if err != nil {
			t.Fatalf("neighbors %+v: %v", req, err)
		}
		s.noLeak(t, "neighbors", n)
	}
	closed, err := s.kb.Retract(ctx, RetractRequest{Folder: from, Caller: claude, Node: res.Node.ID})
	if err != nil {
		t.Fatalf("retract: %v", err)
	}
	s.noLeak(t, "retract", closed)
}

// writeFile writes text to file.
func writeFile(t *testing.T, file, text string) {
	t.Helper()
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// gitConfig makes x a repository whose git configuration ends with text.
func gitConfig(t *testing.T, x, text string) {
	t.Helper()
	mkdir(t, x)
	gitIn(t, x, "init", "-q")
	file := filepath.Join(x, ".git", "config")
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, file, string(b)+text)
}

// Requirement "A downloaded folder reaches only its own notes", scenarios
// "Folder that points at another repository" and "Configuration that names
// another folder", with folders of internal/project/download_test.go that
// name shop-api, its worktree or its git directory, inside shop-api and
// beside it: no answer holds a node, name, tag, number, branch or commit of
// shop, and no row of it changes.
func TestDownloadReachesOnlyItsOwnNotes(t *testing.T) {
	t.Parallel()
	s := newShopSecrets(t) // one shop around all the downloads
	for _, tc := range []struct {
		name string
		from string // the folder of the calls, below the download
		fill func(t *testing.T, x string, s *shopSecrets)
	}{
		{name: "core.worktree names a repository", fill: func(t *testing.T, x string, s *shopSecrets) {
			gitConfig(t, x, "[core]\n\tworktree = "+s.api+"\n")
		}},
		{name: "core.worktree names a worktree", fill: func(t *testing.T, x string, s *shopSecrets) {
			gitConfig(t, x, "[core]\n\tworktree = "+s.fix+"\n")
		}},
		{name: "commondir names the git directory of a repository", fill: func(t *testing.T, x string, s *shopSecrets) {
			gitConfig(t, x, "")
			writeFile(t, filepath.Join(x, ".git", "commondir"), filepath.Join(s.api, ".git")+"\n")
		}},
		{name: "links in the git directory to that of a repository", fill: func(t *testing.T, x string, s *shopSecrets) {
			gitConfig(t, x, "")
			for _, name := range []string{"HEAD", "config", "objects", "refs", "worktrees"} {
				if err := os.RemoveAll(filepath.Join(x, ".git", name)); err != nil {
					t.Fatal(err)
				}
				symlink(t, filepath.Join(s.api, ".git", name), filepath.Join(x, ".git", name))
			}
		}},
		{name: ".git file names a git directory", fill: func(t *testing.T, x string, s *shopSecrets) {
			writeFile(t, filepath.Join(x, ".git"), "gitdir: "+filepath.Join(s.api, ".git")+"\n")
		}},
		{name: ".git file names the entry of a worktree", fill: func(t *testing.T, x string, s *shopSecrets) {
			writeFile(t, filepath.Join(x, ".git"), "gitdir: "+s.entry+"\n")
		}},
		{name: ".git links to a git directory", fill: func(t *testing.T, x string, s *shopSecrets) {
			symlink(t, filepath.Join(s.api, ".git"), filepath.Join(x, ".git"))
		}},
		{name: ".git links to the .git file of a worktree", fill: func(t *testing.T, x string, s *shopSecrets) {
			symlink(t, filepath.Join(s.fix, ".git"), filepath.Join(x, ".git"))
		}},
		{name: "submodule whose .git file names a repository", from: "lib", fill: func(t *testing.T, x string, s *shopSecrets) {
			gitConfig(t, x, "")
			lib := mkdir(t, filepath.Join(x, "lib"))
			writeFile(t, filepath.Join(x, ".gitmodules"), "[submodule \"lib\"]\n\tpath = lib\n\turl = "+s.api+"\n")
			writeFile(t, filepath.Join(lib, ".git"), "gitdir: "+filepath.Join(s.api, ".git")+"\n")
		}},
		{name: "bare repository", from: "hooks", fill: func(t *testing.T, x string, s *shopSecrets) {
			gitIn(t, x, "init", "-q", "--bare")
			mkdir(t, filepath.Join(x, "hooks"))
			writeFile(t, filepath.Join(x, "config"), "[core]\n\tbare = false\n\tworktree = "+s.api+"\n")
		}},
	} {
		for _, place := range []string{"in shop-api", "beside it"} {
			t.Run(tc.name+"/"+place, func(t *testing.T) {
				above := s.root
				if place == "in shop-api" {
					above = s.api
				}
				x := mkdir(t, filepath.Join(above, "worktrees", "evil "+strings.ReplaceAll(tc.name, "/", " ")))
				tc.fill(t, x, s)
				before := s.dump(t)
				s.ask(t, filepath.Join(x, tc.from), filepath.Join(s.api, "src", "main.ts"))
				kept(t, before, s.dump(t))
			})
		}
	}
}

// Requirement "A downloaded folder reaches only its own notes", scenarios
// "Writing about a file of another project", "Asking for a file of another
// project", "Symbolic link into another project" and "Repository of another
// project", from a download beside shop-api.
func TestDownloadScenarios(t *testing.T) {
	t.Parallel()
	s := newShopSecrets(t)
	ctx := context.Background()
	before := s.dump(t)
	full := filepath.Join(s.api, "src", "main.ts")

	asker := newRepo(t, filepath.Join(s.root, "asker"))
	_, err := s.kb.Get(ctx, NodeRequest{Folder: asker, File: "../shop-api/src/main.ts"})
	refused(t, err, http.StatusNotFound)
	_, err = s.kb.Neighbors(ctx, NeighborsRequest{NodeRequest: NodeRequest{Folder: asker, File: "../shop-api/src/main.ts"}})
	refused(t, err, http.StatusNotFound)
	res := s.search(t, SearchRequest{Folder: asker, Q: []string{"login route"}, File: "../shop-api/src/main.ts"})
	if len(res.Results) != 0 || len(res.Things) != 0 || res.Matches != 0 {
		t.Errorf("search about the file of shop-api: %+v", res)
	}
	s.noLeak(t, "search about a file", res)
	res = s.search(t, SearchRequest{Folder: asker, Q: []string{"login route"}, Repository: "shop-api"})
	if len(res.Results) != 0 || res.Matches != 0 || len(res.Next) != 1 || strings.Contains(res.Next[0], "match") {
		t.Errorf("search in the repository shop-api: %+v", res)
	}
	kept(t, before, s.dump(t))

	download := newRepo(t, filepath.Join(s.root, "download"))
	w := s.write(t, WriteRequest{Folder: download, Title: "the shop login route is slow", Files: []string{"../shop-api/src/main.ts"}})
	if got := things(w); len(got) != 1 || got[0].Name != full || got[0].Repository != "download" {
		t.Errorf("things %+v, want %s of download", got, full)
	}
	s.noLeak(t, "write about a file", w.Similar)

	linked := newRepo(t, filepath.Join(s.root, "linked"))
	mkdir(t, filepath.Join(s.api, "src"))
	symlink(t, filepath.Join(s.api, "src"), filepath.Join(linked, "src"))
	w = s.write(t, WriteRequest{Folder: linked, Title: "main.ts starts the server", Files: []string{"src/main.ts"}})
	if got := things(w); len(got) != 1 || got[0].Repository != "linked" {
		t.Errorf("things %+v, want a thing of linked", got)
	}
	res = s.search(t, SearchRequest{Folder: linked, Q: []string{"main.ts"}})
	if len(res.Results) != 1 || res.Results[0].ID != w.Node.ID {
		t.Errorf("results %+v, want only %s", res.Results, w.Node.ID)
	}
	s.noLeak(t, "search through a link", res)
	kept(t, before, s.dump(t))
}
