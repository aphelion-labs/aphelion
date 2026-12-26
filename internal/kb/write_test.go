package kb

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

// Requirement "Nodes are decisions, notes and things", scenario "No label
// given", and requirement "Nodes and links have two time axes".
func TestWriteNote(t *testing.T) {
	t.Parallel()
	s := newShop(t, true)
	s.clock.set(t, "2026-10-04T12:30:45.9+02:00")
	res := s.write(t, WriteRequest{Folder: s.web, Title: "checkout retries twice", Body: "then it gives up"})
	n := res.Node
	if n.Label != Note || n.Status != Active || !strings.HasPrefix(n.ID, "note-") {
		t.Errorf("node %+v, want an active note", n)
	}
	if n.RecordedAt != "2026-10-04T10:30:45Z" || n.ValidFrom != n.RecordedAt {
		t.Errorf("recorded_at %s, valid_from %s; want both the time of the write in UTC to the second", n.RecordedAt, n.ValidFrom)
	}
	if n.ValidTo != "" || n.ExpiredAt != "" {
		t.Errorf("valid_to %q, expired_at %q; want both open", n.ValidTo, n.ExpiredAt)
	}
	if n.Title != "checkout retries twice" || n.Body != "then it gives up" || n.Repository != "shop-web" {
		t.Errorf("node %+v", n)
	}
	if len(res.Links) != 0 || len(res.Closed) != 0 || res.Similar.Nodes == nil {
		t.Errorf("answer %+v, want no links, nothing closed and an empty list of similar nodes", res)
	}
}

// Scenario "Valid from in the past".
func TestWriteValidFrom(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	s.clock.set(t, "2026-10-04T08:00:00Z")
	n := s.write(t, WriteRequest{Folder: s.web, Label: Decision, Title: "use one database", ValidFrom: "2026-10-02T02:00:00+02:00"}).Node
	if n.ValidFrom != "2026-10-02T00:00:00Z" || n.RecordedAt != "2026-10-04T08:00:00Z" {
		t.Errorf("valid_from %s, recorded_at %s", n.ValidFrom, n.RecordedAt)
	}
	_, err := s.kb.Write(context.Background(), WriteRequest{Folder: s.web, Caller: claude, Title: "x", ValidFrom: "2 October"})
	refused(t, err, http.StatusBadRequest, "valid_from")
}

// Requirement "A label comes from a fixed list and a tag with # was made up
// by an agent" (AC1): scenarios "Label and tags in an answer" and "Tag that
// reads like a label".
func TestLabelAndTags(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	dec := s.write(t, WriteRequest{Folder: s.web, Label: Decision, Title: "refunds go through the provider", Tags: []string{"payments", "#Checkout"}})
	got := s.get(t, s.web, dec.Node.ID)
	b, err := json.Marshal(got.Node)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"label":"decision"`, `"tags":["#payments","#checkout"]`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("answer %s lacks %s", b, want)
		}
	}
	note := s.write(t, WriteRequest{Folder: s.web, Title: "a note", Tags: []string{"decision"}}).Node
	if note.Label != Note || !reflect.DeepEqual(note.Tags, []string{"#decision"}) {
		t.Errorf("note %s has label %s and tags %q", note.ID, note.Label, note.Tags)
	}
}

// Requirements "A refused call stores nothing and says why", "Things are
// only names" and the label scenarios: each refusal stores nothing.
func TestWriteRefusals(t *testing.T) {
	t.Parallel()
	s := newShop(t, true)
	before := s.dump(t)
	for _, c := range []struct {
		req  WriteRequest
		want []string
	}{
		{WriteRequest{Title: " "}, []string{"title"}},
		{WriteRequest{Title: "x", Label: "incident"}, []string{"incident", "tags"}},
		{WriteRequest{Title: "x", Label: Thing}, []string{"note about"}},
		{WriteRequest{Title: "x", Links: []LinkTo{{Label: "duplicates", To: "note-1"}}}, []string{"replaces, contradicts"}},
		{WriteRequest{Title: "x", Tags: []string{"ok", " # "}}, []string{"tag"}},
		{WriteRequest{Title: "x", Similar: -1}, []string{"similar"}},
		{WriteRequest{Title: "x", Links: []LinkTo{{To: "dec"}}}, []string{"id"}},
	} {
		c.req.Folder, c.req.Caller = s.web, claude
		_, err := s.kb.Write(context.Background(), c.req)
		refused(t, err, http.StatusBadRequest, c.want...)
	}
	if after := s.dump(t); !reflect.DeepEqual(before, after) {
		t.Errorf("a refused write changed the database:\n%v\n%v", before, after)
	}
}

// Requirement "A write is all or nothing" (AC5): a write that fails at any
// part leaves nothing, not even its repository's row.
func TestWriteIsAllOrNothing(t *testing.T) {
	t.Parallel()
	s := newShop(t, true)
	s.join(t, s.api, "shop", "")
	old := s.write(t, WriteRequest{Folder: s.api, Label: Decision, Title: "old"}).Node.ID
	thing := things(s.write(t, WriteRequest{
		Folder: s.api, Title: "closes it", Files: []string{"src/old.ts"},
		Links: []LinkTo{{Label: Replaces, To: old}},
	}))[0].ID
	before := s.dump(t)
	// shop-web has no row and is in another project, so every node of
	// shop-api is unknown to it.
	for _, c := range []struct {
		req      WriteRequest
		api, web int
	}{
		{WriteRequest{Files: []string{"src/new.ts"}, Tags: []string{"new"}, Links: []LinkTo{{To: "note-99"}}}, http.StatusNotFound, http.StatusNotFound},
		{WriteRequest{About: []string{"login flow", " "}, Tags: []string{"new"}}, http.StatusBadRequest, http.StatusBadRequest},
		{WriteRequest{About: []string{"login flow"}, Files: []string{"a.ts", ""}}, http.StatusBadRequest, http.StatusBadRequest},
		{WriteRequest{Files: []string{"src/new.ts"}, Links: []LinkTo{{Label: Replaces, To: old}}}, http.StatusConflict, http.StatusNotFound},
		{WriteRequest{Files: []string{"src/new.ts"}, Links: []LinkTo{{Label: Replaces, To: thing}}}, http.StatusBadRequest, http.StatusNotFound},
	} {
		for folder, status := range map[string]int{s.api: c.api, s.web: c.web} {
			c.req.Folder, c.req.Caller, c.req.Title = folder, claude, "new note"
			_, err := s.kb.Write(context.Background(), c.req)
			refused(t, err, status)
		}
	}
	if after := s.dump(t); !reflect.DeepEqual(before, after) {
		t.Errorf("a failed write left something:\nbefore %v\nafter  %v", before, after)
	}
}

// Requirement "A write is all or nothing", scenario "Link to the write's own
// nodes": an id that a node of this write is about to get names no node yet,
// whatever the label of the link.
func TestWriteCannotLinkToWhatItCreates(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	s.note(t, s.web, "the only note so far")
	before := s.dump(t)
	for _, to := range []string{"note-2", "thing-3"} {
		for _, label := range linkLabels {
			_, err := s.kb.Write(context.Background(), WriteRequest{
				Folder: s.web, Caller: claude, Title: "guesses an id", About: []string{"Stripe"}, Links: []LinkTo{{Label: label, To: to}},
			})
			refused(t, err, http.StatusNotFound, "there is no node "+to)
		}
	}
	if after := s.dump(t); !reflect.DeepEqual(before, after) {
		t.Errorf("a refused write changed the database:\n%v\n%v", before, after)
	}
}

// Requirements "Everything stored carries provenance", scenario "Write
// stamps everything it creates", and "The hub fills in what it knows
// itself" (AC9).
func TestWriteStampsEverything(t *testing.T) {
	t.Parallel()
	s := newShop(t, true)
	branch := gitIn(t, s.web, "rev-parse", "--abbrev-ref", "HEAD")
	commit := gitIn(t, s.web, "rev-parse", "HEAD")
	other := s.note(t, s.web, "the other note")
	res := s.write(t, WriteRequest{
		Folder: s.web, Caller: codex, Title: "stamped", Tags: []string{"auth"},
		Files: []string{"src/login.ts"}, Links: []LinkTo{{Label: DependsOn, To: other}},
	})
	want := Provenance{Agent: "codex", Session: "s-codex", Machine: machine, Repository: "shop-web", Branch: branch, Commit: commit, Source: "agent"}
	if branch != "main" || len(commit) != 40 {
		t.Fatalf("branch %q, commit %q", branch, commit)
	}
	got := s.get(t, s.web, res.Node.ID)
	stamps := map[string]Provenance{"node": got.Node.Provenance, "tag": got.Tagged[0].Provenance}
	for _, e := range res.Links {
		stamps["link "+e.Label] = e.Provenance
		if e.Created {
			stamps["thing"] = s.get(t, s.web, e.Other.ID).Node.Provenance
		}
	}
	if len(stamps) != 5 {
		t.Fatalf("stamps of %v, want node, tag, thing and two links", stamps)
	}
	for what, p := range stamps {
		if p != want {
			t.Errorf("%s carries %+v, want %+v", what, p, want)
		}
	}
	// Every row of the tables holds it too.
	for _, table := range []string{"nodes", "links", "tags"} {
		if n := s.count(t, table+" WHERE agent = 'codex' AND session = 's-codex' AND machine = ? AND branch = ? AND commit_sha = ? AND source = 'agent'",
			machine, branch, commit); n == 0 {
			t.Errorf("no row of %s carries the provenance", table)
		}
	}
	if n := s.count(t, "nodes WHERE agent = '' OR machine = '' OR source = ''"); n != 0 {
		t.Errorf("%d nodes without provenance", n)
	}
}

// Scenario "Missing provenance": a call without agent, session or source is
// refused and stores nothing (AC9).
func TestWriteNeedsProvenance(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	for _, c := range []Caller{
		{Session: "s", Source: "agent"},
		{Agent: "claude", Source: "agent"},
		{Agent: "claude", Session: "s"},
	} {
		_, err := s.kb.Write(context.Background(), WriteRequest{Folder: s.web, Caller: c, Title: "x"})
		refused(t, err, http.StatusBadRequest)
	}
	imported := s.write(t, WriteRequest{Folder: s.web, Caller: Caller{Agent: "importer", Source: "import"}, Title: "from the old wiki"}).Node
	if imported.Provenance.Source != "import" || imported.Provenance.Session != "" {
		t.Errorf("imported node %+v", imported.Provenance)
	}
	if n := s.count(t, "nodes"); n != 1 {
		t.Errorf("%d nodes, want only the imported one", n)
	}
}
