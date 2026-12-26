package kb

import (
	"context"
	"encoding/json"
	"net/http"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func (s *shop) neighbors(t *testing.T, folder, id, label string) NeighborsResult {
	t.Helper()
	res, err := s.kb.Neighbors(context.Background(), NeighborsRequest{NodeRequest: NodeRequest{Folder: folder, ID: id}, Label: label})
	if err != nil {
		t.Fatalf("neighbors of %s: %v", id, err)
	}
	return res
}

// Requirement "Get returns one node with its history", scenario "Get a
// superseded node".
func TestGetSuperseded(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	dec1 := s.write(t, WriteRequest{Folder: s.web, Label: Decision, Title: "claims hold a lease", Tags: []string{"claims"}}).Node.ID
	s.clock.set(t, "2026-10-02T15:10:00Z")
	dec3 := s.write(t, WriteRequest{Folder: s.web, Label: Decision, Title: "no claims", Links: []LinkTo{{Label: Replaces, To: dec1}}}).Node.ID
	got := s.get(t, s.web, dec1)
	n := got.Node
	if n.Status != Superseded || n.ValidTo == "" || n.ExpiredAt == "" || n.Title != "claims hold a lease" {
		t.Errorf("node %+v", n)
	}
	if by := got.SupersededBy; by == nil || by.Node == nil || by.Node.ID != dec3 || by.Note != "" || by.At != "2026-10-02T15:10:00Z" {
		t.Errorf("superseded by %+v, want %s", got.SupersededBy, dec3)
	}
	if got.Retraction != nil || len(got.Tagged) != 1 || got.Tagged[0].Tag != "#claims" {
		t.Errorf("get %+v", got)
	}
	if active := s.get(t, s.web, dec3); active.SupersededBy != nil || active.Retraction != nil {
		t.Errorf("active node %+v", active)
	}
}

// Scenario "Get a thing by its path", a thing by its name, and what is not
// there.
func TestGetThing(t *testing.T) {
	t.Parallel()
	s := newShop(t, true)
	note := s.write(t, WriteRequest{Folder: s.web, Title: "login checks the token", Files: []string{"src/login.ts"}, About: []string{"login flow"}})
	file, name := things(note)[0], things(note)[1]
	ctx := context.Background()
	for req, want := range map[NodeRequest]string{
		{Folder: s.web, File: "./src/login.ts"}:                           file.ID,
		{Folder: s.web, File: filepath.Join(s.web, "src", "login.ts")}:    file.ID,
		{Folder: s.web, Name: "login flow"}:                               name.ID,
		{Folder: s.web, ID: file.ID}:                                      file.ID,
		{Folder: mkdir(t, filepath.Join(s.web, "src")), File: "login.ts"}: file.ID,
	} {
		got, err := s.kb.Get(ctx, req)
		if err != nil || got.Node.ID != want {
			t.Errorf("get %+v = %+v, %v; want %s", req, got.Node, err, want)
		}
	}
	got := s.get(t, s.web, file.ID).Node
	if got.Label != Thing || got.Name != "src/login.ts" || !got.File || got.Title != "" || got.Body != "" || got.Repository != "shop-web" {
		t.Errorf("thing %+v", got)
	}
	for req, status := range map[NodeRequest]int{
		{Folder: s.web, File: "src/logout.ts"}:            http.StatusNotFound,
		{Folder: s.web, Name: "src/login.ts"}:             http.StatusNotFound, // a name is no file
		{Folder: s.web, Name: "Login Flow"}:               http.StatusNotFound,
		{Folder: s.api, File: "../shop-web/src/login.ts"}: http.StatusNotFound,
		{Folder: s.web}: http.StatusBadRequest,
		{Folder: s.web, ID: file.ID, Name: "login flow"}: http.StatusBadRequest,
		{Folder: s.web, ID: "login"}:                     http.StatusBadRequest,
		{Folder: "relative", ID: file.ID}:                http.StatusBadRequest,
	} {
		_, err := s.kb.Get(ctx, req)
		refused(t, err, status)
	}
	if n := s.count(t, "repositories"); n != 1 {
		t.Errorf("reading added rows: %d repositories", n)
	}
}

// Requirement "Neighbors lists the links of a node", scenarios "Both
// directions" and "One label"; an answer shows labels without # and tags
// with # (AC1).
func TestNeighbors(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	n8 := s.write(t, WriteRequest{Folder: s.web, Title: "the cart is kept for a week", Tags: []string{"cart"}, About: []string{"cart"}})
	thing := things(n8)[0].ID
	n11 := s.note(t, s.web, "the cart is emptied every night")
	s.link(t, LinkRequest{Folder: s.web, Caller: codex, From: n11, Label: Contradicts, To: n8.Node.ID})

	all := s.neighbors(t, s.web, n8.Node.ID, "")
	if all.Node.ID != n8.Node.ID || len(all.Links) != 2 {
		t.Fatalf("neighbors %+v", all)
	}
	about, contra := all.Links[0], all.Links[1]
	if about.From != n8.Node.ID || about.Label != About || about.To != thing || about.Other.ID != thing || about.Other.Name != "cart" {
		t.Errorf("about link %+v", about)
	}
	if contra.From != n11 || contra.Label != Contradicts || contra.To != n8.Node.ID || contra.Other.ID != n11 ||
		contra.Other.Title != "the cart is emptied every night" || contra.Other.Status != Active ||
		contra.Other.Repository != "shop-web" || contra.Provenance.Agent != "codex" {
		t.Errorf("contradicts link %+v", contra)
	}
	one := s.neighbors(t, s.web, n8.Node.ID, Contradicts)
	if len(one.Links) != 1 || one.Links[0].Label != Contradicts {
		t.Errorf("neighbors with the label contradicts: %+v", one.Links)
	}
	if got := s.neighbors(t, s.web, thing, "").Links; len(got) != 1 || got[0].From != n8.Node.ID {
		t.Errorf("neighbors of the thing %+v", got)
	}
	_, err := s.kb.Neighbors(context.Background(), NeighborsRequest{NodeRequest: NodeRequest{Folder: s.web, ID: n11}, Label: "#contradicts"})
	refused(t, err, http.StatusBadRequest, "replaces, contradicts")

	b, err := json.Marshal(s.get(t, s.web, n8.Node.ID))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"label":"note"`, `"tags":["#cart"]`, `"tag":"#cart"`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("get answers %s without %s", b, want)
		}
	}
	b, err = json.Marshal(all)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"label":"contradicts"`) || strings.Contains(string(b), `"label":"#`) {
		t.Errorf("neighbors answer %s, want labels without #", b)
	}
}

// Requirement "A link that leads out of the project is not shown", scenarios
// "Repository that left", "Joining again" and "Replaced by a node that
// left".
func TestLinksOutOfTheProject(t *testing.T) {
	t.Parallel()
	s := newShop(t, true)
	s.join(t, s.web, "shop", "")
	s.join(t, s.api, "shop", "")
	web := s.write(t, WriteRequest{Folder: s.web, Label: Decision, Title: "dates are shown in UTC"}).Node.ID
	api := s.note(t, s.api, "the api answers in UTC")
	s.link(t, LinkRequest{Folder: s.web, From: web, To: api})
	dec := s.write(t, WriteRequest{
		Folder: s.api, Label: Decision, Title: "dates are shown in local time",
		Links: []LinkTo{{Label: Replaces, To: web}},
	}).Node.ID
	if got := s.neighbors(t, s.web, web, ""); len(got.Links) != 2 {
		t.Fatalf("neighbors in one project %+v", got.Links)
	}
	before := s.dump(t)

	s.leave(t, s.api)
	if got := s.neighbors(t, s.web, web, ""); len(got.Links) != 0 {
		t.Errorf("neighbors after shop-api left: %+v", got.Links)
	}
	got := s.get(t, s.web, web)
	if got.Node.Status != Superseded || got.SupersededBy == nil || got.SupersededBy.Node != nil || got.SupersededBy.Note != goneNote {
		t.Errorf("superseded by a node that left: %+v", got.SupersededBy)
	}
	b, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), dec) || strings.Contains(string(b), "local time") {
		t.Errorf("the answer names the node that left: %s", b)
	}

	s.join(t, s.api, "shop", "")
	if got := s.neighbors(t, s.web, web, ""); len(got.Links) != 2 {
		t.Errorf("neighbors after shop-api joined again: %+v", got.Links)
	}
	after := s.dump(t)
	delete(before, "repositories")
	delete(after, "repositories")
	if !reflect.DeepEqual(before, after) {
		t.Error("leave and join changed the knowledge")
	}
}
