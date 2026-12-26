package kb

import (
	"context"
	"net/http"
	"reflect"
	"testing"
)

func (s *shop) link(t *testing.T, req LinkRequest) LinkResult {
	t.Helper()
	if req.Caller == (Caller{}) {
		req.Caller = claude
	}
	res, err := s.kb.Link(context.Background(), req)
	if err != nil {
		t.Fatalf("link %+v: %v", req, err)
	}
	return res
}

// Requirement "Link adds a link between two nodes", scenario "Recording a
// contradiction", and requirement "Links have one of five labels".
func TestLink(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	n8 := s.note(t, s.web, "the cart is kept for a week")
	n11 := s.note(t, s.web, "the cart is emptied every night")
	res := s.link(t, LinkRequest{Folder: s.web, Caller: codex, From: n11, Label: Contradicts, To: n8})
	l := res.Link
	if l.From != n11 || l.To != n8 || l.Label != Contradicts || l.Other.ID != n8 || l.Provenance.Agent != "codex" || res.Closed != nil {
		t.Errorf("link %+v", res)
	}
	if l.ValidFrom != l.RecordedAt || l.ValidTo != "" || l.ExpiredAt != "" {
		t.Errorf("link times %+v, want valid from its recording and open", l.Link)
	}
	for _, id := range []string{n8, n11} {
		if st := s.get(t, s.web, id).Node.Status; st != Active {
			t.Errorf("%s is %s", id, st)
		}
	}
	if got := s.link(t, LinkRequest{Folder: s.web, From: n8, To: n11}).Link.Label; got != RelatedTo {
		t.Errorf("a link without a label is %q, want related to", got)
	}

	before := s.dump(t)
	for _, c := range []struct {
		req    LinkRequest
		status int
	}{
		{LinkRequest{From: n11, Label: Contradicts, To: n8}, http.StatusConflict}, // duplicate
		{LinkRequest{From: n11, Label: "duplicates", To: n8}, http.StatusBadRequest},
		{LinkRequest{From: n11, Label: Contradicts, To: n11}, http.StatusBadRequest}, // itself
		{LinkRequest{From: n11, To: "note-99"}, http.StatusNotFound},
		{LinkRequest{From: "note-99", To: n11}, http.StatusNotFound},
		{LinkRequest{From: n11, Label: Contradicts, Name: "login flow"}, http.StatusBadRequest}, // a name only for about
		{LinkRequest{From: n11, Label: About, Name: "login flow", File: "a.ts"}, http.StatusBadRequest},
		{LinkRequest{From: n11, Label: About}, http.StatusBadRequest},
		{LinkRequest{From: n11, Label: About, Name: "  "}, http.StatusBadRequest},
		{LinkRequest{From: n11, Label: About, File: "src/\uFFFD.ts"}, http.StatusBadRequest},
	} {
		c.req.Folder, c.req.Caller = s.web, claude
		_, err := s.kb.Link(context.Background(), c.req)
		refused(t, err, c.status)
	}
	if after := s.dump(t); !reflect.DeepEqual(before, after) {
		t.Error("a refused link changed the database")
	}
}

// Scenario "About a file, later", and an about link to a name: the thing
// is created once, and its name is found in the index.
func TestLinkAbout(t *testing.T) {
	t.Parallel()
	s := newShop(t, true)
	note := s.note(t, s.web, "sessions are checked twice")
	res := s.link(t, LinkRequest{Folder: s.web, From: note, Label: About, File: "./src/login.ts"})
	if !res.Link.Created || res.Link.Other.Name != "src/login.ts" || !res.Link.Other.File {
		t.Errorf("about a file: %+v", res.Link)
	}
	if got := s.match(t, `"login ts"`); !reflect.DeepEqual(got, []string{note, res.Link.Other.ID}) {
		t.Errorf("login.ts finds %q", got)
	}
	named := s.link(t, LinkRequest{Folder: s.web, From: note, Label: About, Name: "login flow"})
	if !named.Link.Created || named.Link.Other.Name != "login flow" || named.Link.Other.File {
		t.Errorf("about a name: %+v", named.Link)
	}
	other := s.note(t, s.web, "a second note")
	again := s.link(t, LinkRequest{Folder: s.web, From: other, Label: About, File: "src/login.ts"})
	if again.Link.Created || again.Link.Other.ID != res.Link.Other.ID {
		t.Errorf("the second about link %+v, want the thing %s", again.Link, res.Link.Other.ID)
	}
}

// Requirement "Tags are free and record who added them", scenario "Tag
// added by another agent" (AC1).
func TestTag(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	note := s.write(t, WriteRequest{Folder: s.web, Title: "tokens are signed", Tags: []string{"auth"}}).Node.ID
	s.clock.set(t, "2026-10-02T10:00:00Z")
	res, err := s.kb.Tag(context.Background(), TagRequest{Folder: s.web, Caller: codex, Node: note, Tags: []string{"Security", "#auth"}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Node != note || len(res.Tags) != 2 {
		t.Fatalf("tag answer %+v", res)
	}
	got := s.get(t, s.web, note)
	if !reflect.DeepEqual(got.Node.Tags, []string{"#auth", "#security"}) {
		t.Errorf("tags %q", got.Node.Tags)
	}
	for i, want := range []struct{ tag, agent, at string }{
		{"#auth", "claude", "2026-10-01T09:00:00Z"},
		{"#security", "codex", "2026-10-02T10:00:00Z"},
	} {
		r := got.Tagged[i]
		if r.Tag != want.tag || r.Provenance.Agent != want.agent || r.RecordedAt != want.at || r.Provenance.Machine != machine {
			t.Errorf("tag %d: %+v, want %+v", i, r, want)
		}
	}
	if got := s.match(t, "security"); !reflect.DeepEqual(got, []string{note}) {
		t.Errorf("security finds %q", got)
	}

	thing := things(s.write(t, WriteRequest{Folder: s.web, Title: "x", About: []string{"login flow"}}))[0].ID
	before := s.dump(t)
	for _, c := range []struct {
		req    TagRequest
		status int
	}{
		{TagRequest{Node: thing, Tags: []string{"x"}}, http.StatusBadRequest},
		{TagRequest{Node: note}, http.StatusBadRequest},
		{TagRequest{Node: note, Tags: []string{" "}}, http.StatusBadRequest},
		{TagRequest{Node: "note-99", Tags: []string{"x"}}, http.StatusNotFound},
	} {
		c.req.Folder, c.req.Caller = s.web, claude
		_, err := s.kb.Tag(context.Background(), c.req)
		refused(t, err, c.status)
	}
	if _, err := s.kb.Tag(context.Background(), TagRequest{Folder: s.web, Node: note, Tags: []string{"x"}}); err == nil {
		t.Error("a tag without provenance was added")
	}
	if after := s.dump(t); !reflect.DeepEqual(before, after) {
		t.Error("a refused tag changed the database")
	}
}

// Requirement "Supersede closes the old node", scenario "Superseding a
// decision", by each of the three ways: supersede, link replaces, and a
// write with a replaces link. Each is attributed to the closing caller
// (requirement "Any agent may close a node, on the record").
func TestSupersede(t *testing.T) {
	t.Parallel()
	ways := map[string]func(t *testing.T, s *shop, old, nw string) Closed{
		"supersede": func(t *testing.T, s *shop, old, nw string) Closed {
			c, err := s.kb.Supersede(context.Background(), SupersedeRequest{Folder: s.web, Caller: codex, Old: old, New: nw})
			if err != nil {
				t.Fatal(err)
			}
			return c
		},
		"link": func(t *testing.T, s *shop, old, nw string) Closed {
			res := s.link(t, LinkRequest{Folder: s.web, Caller: codex, From: nw, Label: Replaces, To: old})
			if res.Link.Other.Status != Superseded || res.Closed == nil {
				t.Fatalf("the link answer %+v does not show the old node closed", res)
			}
			return *res.Closed
		},
	}
	for way, supersede := range ways {
		t.Run(way, func(t *testing.T) {
			s := newShop(t, false)
			s.clock.set(t, "2026-10-01T09:00:00Z")
			dec1 := s.write(t, WriteRequest{Folder: s.web, Label: Decision, Title: "claims hold a lease"}).Node.ID
			s.clock.set(t, "2026-10-02T15:10:00Z")
			dec3 := s.write(t, WriteRequest{Folder: s.web, Label: Decision, Title: "no claims in v1"}).Node.ID
			c := supersede(t, s, dec1, dec3)
			wantSuperseded(t, s, c, dec1, dec3, "2026-10-02T15:10:00Z", "2026-10-02T15:10:00Z")
		})
	}
	t.Run("write", func(t *testing.T) {
		s := newShop(t, false)
		dec1 := s.write(t, WriteRequest{Folder: s.web, Label: Decision, Title: "claims hold a lease"}).Node.ID
		s.clock.set(t, "2026-10-02T15:10:00Z")
		res := s.write(t, WriteRequest{
			Folder: s.web, Caller: codex, Label: Decision, Title: "no claims in v1",
			ValidFrom: "2026-10-02T12:00:00Z", Links: []LinkTo{{Label: Replaces, To: dec1}},
		})
		if len(res.Closed) != 1 || len(res.Links) != 1 || res.Links[0].Other.Status != Superseded {
			t.Fatalf("write answer %+v", res)
		}
		wantSuperseded(t, s, res.Closed[0], dec1, res.Node.ID, "2026-10-02T12:00:00Z", "2026-10-02T15:10:00Z")
	})
}

func wantSuperseded(t *testing.T, s *shop, c Closed, old, nw, validTo, expiredAt string) {
	t.Helper()
	n := c.Node
	if n.ID != old || n.Status != Superseded || n.ValidTo != validTo || n.ExpiredAt != expiredAt {
		t.Errorf("closed %+v, want %s superseded with valid_to %s and expired_at %s", n, old, validTo, expiredAt)
	}
	if c.Link == nil || c.Link.From != nw || c.Link.Label != Replaces || c.Link.To != old || c.Link.Provenance.Agent != "codex" {
		t.Errorf("replaces link %+v, want %s replaces %s by codex", c.Link, nw, old)
	}
	got := s.get(t, s.web, old)
	if got.SupersededBy == nil || got.SupersededBy.Node == nil || got.SupersededBy.Node.ID != nw || got.SupersededBy.At != expiredAt {
		t.Errorf("get %s: superseded by %+v", old, got.SupersededBy)
	}
	if got.Node.Provenance.Agent != "claude" {
		t.Errorf("the old node's provenance changed to %+v", got.Node.Provenance)
	}
}

// The old node's valid_to is the time of the call when the new node's
// valid_from is not later than the old one's, so that no interval ends
// before it starts (D6).
func TestSupersedeKeepsIntervalsInOrder(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	old := s.write(t, WriteRequest{Folder: s.web, Title: "old", ValidFrom: "2026-10-05T00:00:00Z"}).Node.ID
	nw := s.write(t, WriteRequest{Folder: s.web, Title: "new", ValidFrom: "2026-10-03T00:00:00Z"}).Node.ID
	s.clock.set(t, "2026-10-06T00:00:00Z")
	c, err := s.kb.Supersede(context.Background(), SupersedeRequest{Folder: s.web, Caller: claude, Old: old, New: nw})
	if err != nil {
		t.Fatal(err)
	}
	if c.Node.ValidTo != "2026-10-06T00:00:00Z" {
		t.Errorf("valid_to %s, want the time of the call", c.Node.ValidTo)
	}
}

// Requirement "Retract closes a node that was wrong", scenario "Retracting a
// wrong note".
func TestRetract(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	n6 := s.write(t, WriteRequest{Folder: s.web, Title: "the queue is FIFO", Tags: []string{"queue"}}).Node.ID
	other := s.note(t, s.web, "the queue drops old jobs")
	s.link(t, LinkRequest{Folder: s.web, From: n6, To: other})
	s.clock.set(t, "2026-09-28T10:05:00Z")
	c, err := s.kb.Retract(context.Background(), RetractRequest{Folder: s.web, Caller: claude, Node: n6})
	if err != nil {
		t.Fatal(err)
	}
	if c.Node.Status != Retracted || c.Node.ExpiredAt != "2026-09-28T10:05:00Z" || c.Node.ValidTo != "" || c.Link != nil {
		t.Errorf("closed %+v", c)
	}
	got := s.get(t, s.web, n6)
	if got.Retraction == nil || got.Retraction.Provenance.Agent != "claude" || got.Retraction.RecordedAt != "2026-09-28T10:05:00Z" {
		t.Errorf("retraction %+v", got.Retraction)
	}
	if len(got.Node.Tags) != 1 || s.count(t, "links WHERE src = (SELECT id FROM nodes WHERE title = 'the queue is FIFO')") != 1 {
		t.Errorf("the retracted node lost its tags or links: %+v", got)
	}
}

// Closing a closed node (409, expired_at unchanged) or a thing (400), and a
// node by itself (400); scenarios "Already closed" and "Retracting a
// superseded node".
func TestCloseRefusals(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	a := s.note(t, s.web, "a")
	b := s.note(t, s.web, "b")
	c := s.note(t, s.web, "c")
	gone := s.note(t, s.web, "gone")
	thing := things(s.write(t, WriteRequest{Folder: s.web, Title: "d", About: []string{"login flow"}}))[0].ID
	ctx := context.Background()
	if _, err := s.kb.Supersede(ctx, SupersedeRequest{Folder: s.web, Caller: claude, Old: a, New: b}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.kb.Retract(ctx, RetractRequest{Folder: s.web, Caller: claude, Node: gone}); err != nil {
		t.Fatal(err)
	}
	s.clock.set(t, "2026-12-01T00:00:00Z")
	before := s.dump(t)
	sup := func(old, nw string) error {
		_, err := s.kb.Supersede(ctx, SupersedeRequest{Folder: s.web, Caller: codex, Old: old, New: nw})
		return err
	}
	ret := func(n string) error {
		_, err := s.kb.Retract(ctx, RetractRequest{Folder: s.web, Caller: codex, Node: n})
		return err
	}
	refused(t, sup(a, c), http.StatusConflict, "superseded already")
	refused(t, sup(gone, c), http.StatusConflict, "retracted already")
	refused(t, ret(a), http.StatusConflict, "superseded already")
	refused(t, ret(gone), http.StatusConflict, "retracted already")
	refused(t, sup(c, c), http.StatusBadRequest, "itself")
	refused(t, sup(thing, c), http.StatusBadRequest, "thing")
	refused(t, sup(c, thing), http.StatusBadRequest, "thing")
	refused(t, ret(thing), http.StatusBadRequest, "thing")
	refused(t, sup(c, "note-99"), http.StatusNotFound)
	refused(t, ret("dec-1"), http.StatusNotFound) // note-1 exists, but it is no decision
	if _, err := s.kb.Retract(ctx, RetractRequest{Folder: s.web, Node: c}); err == nil {
		t.Error("a retract without provenance closed the node")
	}
	if after := s.dump(t); !reflect.DeepEqual(before, after) {
		t.Error("a refused close changed the database")
	}
}

// Requirement "Closing a node names what depended on it", scenario
// "Decision that others rest on".
func TestDependents(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	dec3 := s.write(t, WriteRequest{Folder: s.web, Label: Decision, Title: "prices include tax"}).Node.ID
	n9 := s.write(t, WriteRequest{Folder: s.web, Title: "the cart shows gross prices", Links: []LinkTo{{Label: DependsOn, To: dec3}}}).Node.ID
	closedDep := s.write(t, WriteRequest{Folder: s.web, Title: "closed", Links: []LinkTo{{Label: DependsOn, To: dec3}}}).Node.ID
	if _, err := s.kb.Retract(context.Background(), RetractRequest{Folder: s.web, Caller: claude, Node: closedDep}); err != nil {
		t.Fatal(err)
	}
	s.note(t, s.web, "unrelated")
	res := s.write(t, WriteRequest{Folder: s.web, Label: Decision, Title: "prices exclude tax", Links: []LinkTo{{Label: Replaces, To: dec3}}})
	deps := res.Closed[0].Dependents
	if len(deps) != 1 || deps[0].ID != n9 || deps[0].Status != Active {
		t.Errorf("dependents %+v, want only %s", deps, n9)
	}
	if st := s.get(t, s.web, n9).Node.Status; st != Active {
		t.Errorf("%s is %s", n9, st)
	}
}

// Requirements "Every call works inside the project of its folder", scenario
// "Another project", and "A downloaded folder reaches only its own notes",
// scenario "Id of another project": each call answers 404 in the words for
// an id that does not exist, and changes nothing.
func TestOtherProjectIs404(t *testing.T) {
	t.Parallel()
	s := newShop(t, true)
	s.join(t, s.api, "shop", "")
	n8 := s.note(t, s.api, "the api signs tokens")
	thing := things(s.write(t, WriteRequest{Folder: s.api, Title: "x", Files: []string{"src/main.ts"}}))[0].ID
	download := newRepo(t, s.root+"/download")
	own := s.note(t, download, "a note of the download")
	ctx := context.Background()
	before := s.dump(t)
	missing := func(id string) string { return "there is no node " + id + "." }
	_, err := s.kb.Get(ctx, NodeRequest{Folder: download, ID: n8})
	refused(t, err, http.StatusNotFound, missing(n8))
	_, err = s.kb.Neighbors(ctx, NeighborsRequest{NodeRequest: NodeRequest{Folder: download, ID: n8}})
	refused(t, err, http.StatusNotFound, missing(n8))
	_, err = s.kb.Link(ctx, LinkRequest{Folder: download, Caller: claude, From: own, To: n8})
	refused(t, err, http.StatusNotFound, missing(n8))
	_, err = s.kb.Link(ctx, LinkRequest{Folder: download, Caller: claude, From: n8, To: own})
	refused(t, err, http.StatusNotFound, missing(n8))
	_, err = s.kb.Link(ctx, LinkRequest{Folder: download, Caller: claude, From: own, Label: About, To: thing})
	refused(t, err, http.StatusNotFound, missing(thing))
	_, err = s.kb.Tag(ctx, TagRequest{Folder: download, Caller: claude, Node: n8, Tags: []string{"x"}})
	refused(t, err, http.StatusNotFound, missing(n8))
	_, err = s.kb.Supersede(ctx, SupersedeRequest{Folder: download, Caller: claude, Old: n8, New: own})
	refused(t, err, http.StatusNotFound, missing(n8))
	_, err = s.kb.Supersede(ctx, SupersedeRequest{Folder: download, Caller: claude, Old: own, New: n8})
	refused(t, err, http.StatusNotFound, missing(n8))
	_, err = s.kb.Retract(ctx, RetractRequest{Folder: download, Caller: claude, Node: n8})
	refused(t, err, http.StatusNotFound, missing(n8))
	_, err = s.kb.Write(ctx, WriteRequest{Folder: download, Caller: claude, Title: "x", Links: []LinkTo{{To: n8}}})
	refused(t, err, http.StatusNotFound, missing(n8))
	// The same words as for an id that exists nowhere.
	_, err = s.kb.Get(ctx, NodeRequest{Folder: download, ID: "note-999"})
	refused(t, err, http.StatusNotFound, missing("note-999"))
	if after := s.dump(t); !reflect.DeepEqual(before, after) {
		t.Error("a call from another project changed the database")
	}
}
