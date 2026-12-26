package kb

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// knowledge returns every row of the knowledge tables, without the
// repositories, which join and leave change.
func (s *shop) knowledge(t *testing.T) map[string][]string {
	t.Helper()
	rows := s.dump(t)
	delete(rows, "repositories")
	return rows
}

// unchanged fails the test if the knowledge changed since before.
func (s *shop) unchanged(t *testing.T, before map[string][]string, what string) {
	t.Helper()
	if after := s.knowledge(t); !reflect.DeepEqual(after, before) {
		t.Errorf("%s changed nodes, links or tags", what)
	}
}

// Requirement "Every call works inside the project of its folder", scenario
// "Two repositories of one project".
func TestTwoRepositoriesOfOneProject(t *testing.T) {
	t.Parallel()
	s := newShop(t, true)
	s.join(t, s.web, "shop", "")
	s.join(t, s.api, "shop", "")
	s.write(t, WriteRequest{Folder: s.api, Title: "the login route answers 401 for a wrong password", Files: []string{"src/routes/login.ts"}})
	res := s.find(t, "login route")
	if len(res.Results) != 1 || res.Results[0].Repository != "shop-api" || res.Project != "shop" {
		t.Errorf("results %+v in %s, want the note of shop-api", res.Results, res.Project)
	}
}

// Requirement "Every call works inside the project of its folder", scenario
// "No usable folder": every call answers 400 and stores nothing.
func TestNoUsableFolder(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	bad := mkdir(t, filepath.Join(s.root, "caf\xe9"))
	ctx := context.Background()
	calls := map[string]func(folder string) error{
		"write": func(f string) error {
			_, err := s.kb.Write(ctx, WriteRequest{Folder: f, Caller: claude, Title: "x"})
			return err
		},
		"link": func(f string) error {
			_, err := s.kb.Link(ctx, LinkRequest{Folder: f, Caller: claude, From: "note-1", To: "note-2"})
			return err
		},
		"tag": func(f string) error {
			_, err := s.kb.Tag(ctx, TagRequest{Folder: f, Caller: claude, Node: "note-1", Tags: []string{"x"}})
			return err
		},
		"supersede": func(f string) error {
			_, err := s.kb.Supersede(ctx, SupersedeRequest{Folder: f, Caller: claude, Old: "note-1", New: "note-2"})
			return err
		},
		"retract": func(f string) error {
			_, err := s.kb.Retract(ctx, RetractRequest{Folder: f, Caller: claude, Node: "note-1"})
			return err
		},
		"get": func(f string) error {
			_, err := s.kb.Get(ctx, NodeRequest{Folder: f, ID: "note-1"})
			return err
		},
		"neighbors": func(f string) error {
			_, err := s.kb.Neighbors(ctx, NeighborsRequest{NodeRequest: NodeRequest{Folder: f, ID: "note-1"}})
			return err
		},
		"search": func(f string) error {
			_, err := s.kb.Search(ctx, SearchRequest{Folder: f, Q: []string{"x"}})
			return err
		},
	}
	for name, call := range calls {
		for _, folder := range []string{"", "relative/shop-web", filepath.Join(s.root, "missing"), bad} {
			refused(t, call(folder), http.StatusBadRequest, "folder")
			if t.Failed() {
				t.Fatalf("%s from %q", name, folder)
			}
		}
	}
	if n := s.count(t, "repositories") + s.count(t, "nodes"); n != 0 {
		t.Errorf("the refused calls stored %d rows", n)
	}
}

// Requirement "Every call works inside the project of its folder", scenario
// "Subfolder and worktree".
func TestSubfolderAndWorktree(t *testing.T) {
	t.Parallel()
	s := newShop(t, true)
	s.write(t, WriteRequest{Folder: mkdir(t, filepath.Join(s.web, "src")), Title: "the cart total rounds to cents"})
	fix := filepath.Join(s.root, "shop-web-fix")
	gitIn(t, s.web, "worktree", "add", "-q", fix)
	if res := s.search(t, SearchRequest{Folder: fix, Q: []string{"cart total"}}); len(res.Results) != 1 {
		t.Errorf("results %q from the worktree, want the note", titles(res.Results))
	}
}

// Requirement "Every call works inside the project of its folder", scenarios
// "Repositories in no project", "Below a folder without git" and "Repository
// without a remote".
func TestFolderIsItsOwnProject(t *testing.T) {
	t.Parallel()
	s := newShop(t, true)
	if remotes := gitIn(t, s.web, "remote"); remotes != "" {
		t.Fatalf("shop-web has the remotes %q", remotes)
	}
	s.note(t, s.web, "invoices are sent at night")
	s.note(t, s.api, "invoices have a number")
	for folder, want := range map[string]string{s.web: "invoices are sent at night", s.api: "invoices have a number"} {
		res := s.search(t, SearchRequest{Folder: folder, Q: []string{"invoices"}})
		if got := titles(res.Results); !reflect.DeepEqual(got, []string{want}) || res.Matches != 1 {
			t.Errorf("results %q from %s, want only %q", got, folder, want)
		}
	}

	home := mkdir(t, filepath.Join(s.root, "home"))
	s.note(t, home, "the backup drive is mounted on Fridays")
	below := mkdir(t, filepath.Join(home, "projects", "site"))
	if res := s.search(t, SearchRequest{Folder: below, Q: []string{"backup drive"}}); len(res.Results) != 0 || res.Matches != 0 {
		t.Errorf("results %q below the home folder", titles(res.Results))
	}
}

// Requirement "Notes come along when their repository joins or leaves a
// project", scenario "Note written before joining": nodes, links and tags
// stay as they are through each join.
func TestNotesComeAlongWhenJoining(t *testing.T) {
	t.Parallel()
	s := newShop(t, true)
	old := s.write(t, WriteRequest{
		Folder: s.api, Label: Decision, Title: "orders are stored in Postgres",
		Tags: []string{"orders"}, Files: []string{"src/db.ts"},
	}).Node.ID
	s.clock.set(t, "2026-10-02T09:00:00Z")
	dec := s.write(t, WriteRequest{
		Folder: s.api, Label: Decision, Title: "orders are stored in SQLite", Tags: []string{"orders", "storage"},
		Files: []string{"src/db.ts"}, Links: []LinkTo{{Label: Replaces, To: old}},
	}).Node.ID
	s.write(t, WriteRequest{Folder: s.api, Title: "backups copy the SQLite file", Links: []LinkTo{{Label: DependsOn, To: dec}}})
	answers := func(folder string) string {
		var all []any
		for _, id := range []string{old, dec} {
			all = append(all, s.get(t, folder, id), s.neighbors(t, folder, id, ""))
		}
		b, err := json.Marshal(all)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	before, seen := s.knowledge(t), answers(s.api)

	s.join(t, s.web, "shop", "")
	s.unchanged(t, before, "joining shop-web")
	s.join(t, s.api, "shop", "")
	s.unchanged(t, before, "joining shop-api")
	if got := answers(s.web); got != seen {
		t.Errorf("from shop-web the nodes are\n%s\nwant\n%s", got, seen)
	}
	res := s.find(t, "orders stored")
	if got := titles(res.Results); !reflect.DeepEqual(got, []string{"orders are stored in SQLite"}) || res.Results[0].Repository != "shop-api" {
		t.Errorf("results %q from shop-web, want the decision of shop-api", got)
	}
	res = s.search(t, SearchRequest{Q: []string{"orders stored"}, View: ViewHistory})
	i := slices.IndexFunc(res.Results, func(r Result) bool { return r.ID == old })
	if len(res.Results) != 2 || i < 0 || res.Results[i].SupersededBy == nil || res.Results[i].SupersededBy.Node.ID != dec {
		t.Errorf("history from shop-web %+v, want the old decision superseded by %s", res.Results, dec)
	}
}

// Requirement "Notes come along when their repository joins or leaves a
// project", scenario "Moved folder".
func TestMovedFolder(t *testing.T) {
	t.Parallel()
	s := newShop(t, true)
	s.join(t, s.api, "shop", "")
	res := s.write(t, WriteRequest{Folder: s.api, Title: "the server reads its port from PORT", Files: []string{"src/main.go"}})
	thing := things(res)[0].ID
	moved := filepath.Join(s.root, "moved", "shop-api")
	mkdir(t, filepath.Dir(moved))
	if err := os.Rename(s.api, moved); err != nil {
		t.Fatal(err)
	}
	before := s.knowledge(t)
	s.join(t, moved, "shop", "shop-api")
	s.unchanged(t, before, "joining the moved folder")
	if got := s.search(t, SearchRequest{Folder: moved, Q: []string{"port"}}); len(got.Results) != 1 || got.Results[0].ID != res.Node.ID {
		t.Errorf("results %q in the moved folder, want the note of the old one", titles(got.Results))
	}
	if got := things(s.write(t, WriteRequest{Folder: moved, Title: "PORT defaults to 8080", Files: []string{"src/main.go"}})); got[0].ID != thing {
		t.Errorf("src/main.go from the moved folder is %+v, want %s", got[0], thing)
	}
}

// Requirement "Notes come along when their repository joins or leaves a
// project", scenario "Leaving".
func TestLeaving(t *testing.T) {
	t.Parallel()
	s := newShop(t, true)
	s.join(t, s.web, "shop", "")
	s.join(t, s.api, "shop", "")
	s.note(t, s.api, "refunds take five days")
	if res := s.find(t, "refunds"); len(res.Results) != 1 {
		t.Fatalf("results %q before leaving", titles(res.Results))
	}
	before := s.knowledge(t)
	s.leave(t, s.api)
	s.unchanged(t, before, "leaving")
	if res := s.find(t, "refunds"); len(res.Results) != 0 || res.Matches != 0 {
		t.Errorf("results %q in shop-web after shop-api left", titles(res.Results))
	}
	if res := s.search(t, SearchRequest{Folder: s.api, Q: []string{"refunds"}}); len(res.Results) != 1 {
		t.Errorf("results %q in shop-api after it left", titles(res.Results))
	}
}

// Requirement "A link that leads out of the project is not shown", scenario
// "Replaced by a node that left", in the answers of a search: the history
// and the hidden list say that the node that replaced it is gone, without
// its id or title.
func TestReplacedByANodeThatLeftInSearch(t *testing.T) {
	t.Parallel()
	s := newShop(t, true)
	s.join(t, s.web, "shop", "")
	s.join(t, s.api, "shop", "")
	web := s.write(t, WriteRequest{Folder: s.web, Label: Decision, Title: "dates are shown in UTC"}).Node.ID
	api := s.write(t, WriteRequest{
		Folder: s.api, Label: Decision, Title: "dates are shown in local time",
		Links: []LinkTo{{Label: Replaces, To: web}},
	}).Node.ID
	s.leave(t, s.api)
	history := s.search(t, SearchRequest{Q: []string{"dates shown"}, View: ViewHistory})
	current := s.find(t, "dates shown")
	if len(history.Results) != 1 || history.Results[0].ID != web || !gone(history.Results[0].SupersededBy) {
		t.Errorf("history %+v, want %s superseded by a node that is gone", history.Results, web)
	}
	if len(current.Results) != 0 || len(current.Hidden.Results) != 1 || current.Hidden.Results[0].Reason != Superseded ||
		!gone(current.Hidden.Results[0].SupersededBy) {
		t.Errorf("current %+v hidden %+v, want %s hidden as superseded by a node that is gone", current.Results, current.Hidden.Results, web)
	}
	b, err := json.Marshal([]SearchResult{history, current})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), `"`+api+`"`) || strings.Contains(string(b), "local time") {
		t.Errorf("an answer names the node that left: %s", b)
	}
	if got := s.get(t, s.web, web); got.Node.Status != Superseded {
		t.Errorf("%s is %s after shop-api left", web, got.Node.Status)
	}
}

// Requirement "A link that leads out of the project is not shown", scenario
// "Name of a thing that left": the names, words and numbers that two
// repositories shared are gone from every answer to either when one leaves,
// and are back when they are in one project again.
func TestNothingOfTheOtherRepositoryStays(t *testing.T) {
	t.Parallel()
	s := newShop(t, true)
	s.join(t, s.web, "shop", "")
	s.join(t, s.api, "shop", "")
	web := s.write(t, WriteRequest{
		Folder: s.web, Title: "the button waits for an answer", Tags: []string{"ui"},
		Files: []string{"src/button.ts", "../shop-api/src/ledgerExport.go"},
	})
	api := s.write(t, WriteRequest{
		Folder: s.api, Title: "answers are cached for a minute", Tags: []string{"cache"},
		Files: []string{"src/cache.ts", "../shop-web/src/spinnerWheel.css"},
	})
	// Added later, by an id and by a name.
	invoice := things(s.write(t, WriteRequest{Folder: s.api, Title: "numbers have no gaps", About: []string{"invoiceNumber"}}))[0].ID
	s.link(t, LinkRequest{Folder: s.web, From: web.Node.ID, Label: About, To: invoice})

	// Each word is only in the name of a thing of the other repository: whole,
	// as a beginning, as a slip and as a part of a name.
	foreign := map[string][]string{
		s.web: {"ledgerExport.go", "ledger", "ledg", "legder", "xledger_export", "invoiceNumber", "invoi"},
		s.api: {"spinnerWheel.css", "spinner", "spin", "spiner", "xspinner_wheel"},
	}
	notes := map[string]string{s.web: web.Node.ID, s.api: api.Node.ID}
	together := func(when string) {
		t.Helper()
		for folder, words := range foreign {
			for _, w := range words {
				res := s.search(t, SearchRequest{Folder: folder, Q: []string{w}})
				if !slices.ContainsFunc(res.Results, func(r Result) bool { return r.ID == notes[folder] }) {
					t.Errorf("%s, %s finds %q in %s, want %s", when, w, titles(res.Results), filepath.Base(folder), notes[folder])
				}
			}
		}
	}
	apart := func(when string) {
		t.Helper()
		for folder, words := range foreign {
			for _, w := range words {
				res := s.search(t, SearchRequest{Folder: folder, Q: []string{w}, View: ViewHistory, Labels: []string{Decision, Note}})
				if res.Matches != 0 || explained(res)[0] != w+"=none" {
					t.Errorf("%s, %s finds %q in %s as %q", when, w, titles(res.Results), filepath.Base(folder), explained(res))
				}
				if len(res.Next) != 1 || !strings.Contains(res.Next[0], "No note holds all the words") {
					t.Errorf("%s, %s in %s: next %q", when, w, filepath.Base(folder), res.Next)
				}
			}
		}
	}
	// A thing that only a note of the other repository was about says nothing
	// alone, so the answer says what to try next.
	alone := func(when string) {
		t.Helper()
		for folder, w := range map[string]string{s.api: "ledger", s.web: "spinner"} {
			res := s.search(t, SearchRequest{Folder: folder, Q: []string{w}})
			if len(res.Results) != 0 || len(res.Next) != 1 || !strings.Contains(res.Next[0], "No note holds all the words") {
				t.Errorf("%s, %s in %s: %q, next %q", when, w, filepath.Base(folder), titles(res.Results), res.Next)
			}
		}
	}
	together("in one project")
	before := s.knowledge(t)
	s.leave(t, s.api)
	s.unchanged(t, before, "leaving")
	apart("after leaving")
	alone("after leaving")
	// A tag or a link that is added now does not bring the names back.
	for folder, id := range notes {
		s.kbTag(t, TagRequest{Folder: folder, Node: id, Tags: []string{"later"}})
		s.link(t, LinkRequest{Folder: folder, From: id, Label: About, Name: "something else"})
	}
	apart("after a tag and a link")
	// Another write there lists nothing of the other repository.
	for folder, w := range map[string][]string{s.web: {"ledgerExport invoiceNumber", "caches"}, s.api: {"spinnerWheel", "uis"}} {
		res := s.write(t, WriteRequest{Folder: folder, Title: w[0], About: strings.Fields(w[0]), Tags: w[1:]})
		if len(res.Similar.Names)+len(res.Similar.Nodes)+len(res.Similar.Tags) != 0 {
			t.Errorf("similar to %q in %s: %+v", w, filepath.Base(folder), res.Similar)
		}
		if _, err := s.kb.Retract(context.Background(), RetractRequest{Folder: folder, Caller: claude, Node: res.Node.ID}); err != nil {
			t.Fatal(err)
		}
	}
	s.join(t, s.api, "shop", "")
	together("joined again")
	// The other one leaves, and joins a project of a third name with the first.
	s.leave(t, s.web)
	s.join(t, s.web, "store", "")
	s.join(t, s.api, "store", "")
	together("in another project")
}

func gone(b *SupersededBy) bool { return b != nil && b.Node == nil && b.Note == goneNote && b.At != "" }
