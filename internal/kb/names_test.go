package kb

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

// things returns the things that the about links of a write lead to.
func things(res WriteResult) []Summary {
	var out []Summary
	for _, e := range res.Links {
		if e.Label == About {
			out = append(out, e.Other)
		}
	}
	return out
}

// aboutOne writes a note from folder about one file and returns its thing.
func (s *shop) aboutFile(t *testing.T, folder, file string) Summary {
	t.Helper()
	got := things(s.write(t, WriteRequest{Folder: folder, Title: "a note about " + file, Files: []string{file}}))
	if len(got) != 1 {
		t.Fatalf("a note about %s links to %d things", file, len(got))
	}
	return got[0]
}

func wantThing(t *testing.T, got Summary, name, repo string) {
	t.Helper()
	if got.Label != Thing || !got.File || got.Name != name || got.Repository != repo {
		t.Errorf("thing %+v, want the file %s of %s", got, name, repo)
	}
}

// Requirement "File paths are tidied", scenario "Ways to write one file",
// and requirement "Notes about the same thing meet" (AC4): from a
// subfolder, from the top, and from a worktree by the full path.
func TestWaysToWriteOneFile(t *testing.T) {
	t.Parallel()
	s := newShop(t, true)
	src := mkdir(t, filepath.Join(s.web, "src"))
	tree := filepath.Join(s.root, "shop-web-feature")
	gitIn(t, s.web, "worktree", "add", "-q", "-b", "feature", tree)
	mkdir(t, filepath.Join(tree, "src"))

	a := s.aboutFile(t, src, "login.ts")
	b := s.aboutFile(t, s.web, "./src//login.ts")
	c := s.aboutFile(t, s.web, filepath.Join(tree, "src", "login.ts"))
	d := s.aboutFile(t, tree, "src/../src/login.ts")
	for _, got := range []Summary{a, b, c, d} {
		wantThing(t, got, "src/login.ts", "shop-web")
		if got.ID != a.ID {
			t.Errorf("thing %s, want the one thing %s", got.ID, a.ID)
		}
	}
	if n := s.count(t, "nodes WHERE label = 'thing'"); n != 1 {
		t.Errorf("%d things, want 1", n)
	}
}

// Requirement "Notes about the same thing meet", scenarios "Two agents, one
// file", "New thing reported" and "Same name twice in one write" (AC4).
func TestTwoAgentsOneFile(t *testing.T) {
	t.Parallel()
	s := newShop(t, true)
	first := s.write(t, WriteRequest{
		Folder: s.web, Label: Decision, Title: "sessions expire after a day",
		Files: []string{"src/login.ts", "./src/login.ts"},
	})
	if len(first.Links) != 1 || !first.Links[0].Created {
		t.Fatalf("first write links %+v, want one link to a thing it created", first.Links)
	}
	second := s.write(t, WriteRequest{
		Folder: s.web, Caller: codex, Title: "login keeps the session in a cookie",
		Files: []string{"src/login.ts"},
	})
	if len(second.Links) != 1 || second.Links[0].Created || second.Links[0].Other.ID != first.Links[0].Other.ID {
		t.Fatalf("second write links %+v, want the thing %s, not created", second.Links, first.Links[0].Other.ID)
	}
	if n := s.count(t, "nodes WHERE label = 'thing' AND title = 'src/login.ts'"); n != 1 {
		t.Errorf("%d things src/login.ts, want 1", n)
	}
}

// Requirement "Things carry their repository": the same file name in two
// repositories of a project, a path into the other repository, a symbolic
// link into it, and the thing of another repository by its id.
func TestThingsCarryTheirRepository(t *testing.T) {
	t.Parallel()
	s := newShop(t, true)
	s.join(t, s.web, "shop", "")
	s.join(t, s.api, "shop", "")
	web := s.aboutFile(t, s.web, "src/main.ts")
	api := s.aboutFile(t, s.api, "src/main.ts")
	wantThing(t, web, "src/main.ts", "shop-web")
	wantThing(t, api, "src/main.ts", "shop-api")
	if web.ID == api.ID {
		t.Errorf("both repositories share %s", web.ID)
	}

	if got := s.aboutFile(t, s.web, "../shop-api/src/main.ts"); got.ID != api.ID {
		t.Errorf("../shop-api/src/main.ts from shop-web is %+v, want %s", got, api.ID)
	}
	symlink(t, s.api, filepath.Join(s.web, "api"))
	if got := s.aboutFile(t, s.web, "api/src/main.ts"); got.ID != api.ID {
		t.Errorf("api/src/main.ts through a link is %+v, want %s", got, api.ID)
	}

	res := s.write(t, WriteRequest{Folder: s.web, Title: "the frontend calls main", Links: []LinkTo{{Label: About, To: api.ID}}})
	if got := things(res); len(got) != 1 || got[0].ID != api.ID {
		t.Errorf("a link to the id %s leads to %+v", api.ID, got)
	}

	// Every other name carries its repository too (owner decision 12).
	n1 := things(s.write(t, WriteRequest{Folder: s.web, Title: "ticket", About: []string{"JIRA-123"}}))
	n2 := things(s.write(t, WriteRequest{Folder: s.api, Title: "ticket", About: []string{"JIRA-123"}}))
	if n1[0].ID == n2[0].ID || n1[0].Repository != "shop-web" || n2[0].Repository != "shop-api" || n1[0].File {
		t.Errorf("JIRA-123 of both repositories: %+v and %+v", n1[0], n2[0])
	}
}

// Requirement "A file's repository is found like a folder's", scenario
// "Repository inside another one", and requirement "File paths are tidied",
// scenario "File outside the project".
func TestFileRules(t *testing.T) {
	t.Parallel()
	s := newShop(t, true)
	newRepo(t, filepath.Join(s.web, "vendor", "lib"))
	wantThing(t, s.aboutFile(t, s.web, "vendor/lib/main.ts"), "vendor/lib/main.ts", "shop-web")
	wantThing(t, s.aboutFile(t, s.web, "/etc/nginx/nginx.conf"), "/etc/nginx/nginx.conf", "shop-web")
	// shop-api is in no project with shop-web, so its file keeps its full path.
	wantThing(t, s.aboutFile(t, s.web, "../shop-api/src/main.ts"), filepath.Join(s.api, "src/main.ts"), "shop-web")
	// A file that does not exist yet, in folders that do not exist yet.
	wantThing(t, s.aboutFile(t, s.web, "docs/new/plan.md"), "docs/new/plan.md", "shop-web")
}

// Requirement "Every call works inside the project of its folder",
// scenario "Folder without git", and requirement "The hub fills in what it
// knows itself", scenario "Folder without git".
func TestFolderWithoutGit(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	thesis := mkdir(t, filepath.Join(s.root, "thesis"))
	res := s.write(t, WriteRequest{Folder: thesis, Title: "methods need a figure", Files: []string{"chapter3/methods.tex"}})
	wantThing(t, things(res)[0], "chapter3/methods.tex", "thesis")
	if p := res.Node.Provenance; p.Branch != "" || p.Commit != "" || p.Repository != "thesis" {
		t.Errorf("provenance %+v, want no branch and commit", p)
	}
	// The file exists now, and the top still names it from there.
	mkdir(t, filepath.Join(thesis, "chapter3"))
	if got := s.aboutFile(t, thesis, "chapter3/methods.tex"); got.ID != things(res)[0].ID {
		t.Errorf("chapter3/methods.tex once its folder exists is %+v", got)
	}
}

// Requirement "Notes come along when their repository joins or leaves a
// project", scenario "Moved folder": a copy that joins with the name of the
// old folder meets the things of the old one, the oldest first.
func TestCopiesShareThings(t *testing.T) {
	t.Parallel()
	s := newShop(t, true)
	s.join(t, s.api, "shop", "")
	old := s.aboutFile(t, s.api, "src/main.go")
	moved := newRepo(t, filepath.Join(s.root, "moved", "shop-api"))
	s.join(t, moved, "shop", "shop-api")
	if got := s.aboutFile(t, moved, "src/main.go"); got.ID != old.ID {
		t.Errorf("src/main.go from the moved copy is %+v, want %s", got, old.ID)
	}
}

// Requirements "File paths are tidied", scenario "Empty path", and "A name
// that could stand for another one is refused", and the write stores
// nothing.
func TestBadFileNames(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	if err := os.WriteFile(filepath.Join(s.web, "ok.ts"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"", "  ", "src/\uFFFD.ts", "src/\xff.ts"} {
		_, err := s.kb.Write(context.Background(), WriteRequest{Folder: s.web, Caller: claude, Title: "x", Files: []string{"ok.ts", f}})
		refused(t, err, http.StatusBadRequest, "Nothing was saved")
	}
	for _, folder := range []string{"", "shop-web", filepath.Join(s.root, "gone"), s.web + "/\xff"} {
		_, err := s.kb.Write(context.Background(), WriteRequest{Folder: folder, Caller: claude, Title: "x"})
		refused(t, err, http.StatusBadRequest, "folder")
	}
	if n := s.count(t, "nodes"); n != 0 {
		t.Errorf("%d nodes stored", n)
	}
	if n := s.count(t, "repositories"); n != 0 {
		t.Errorf("%d repositories stored", n)
	}
}
