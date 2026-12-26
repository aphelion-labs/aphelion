package kb

import (
	"context"
	"database/sql"
	"reflect"
	"slices"
	"testing"
)

// kept fails the test unless every row of before is still in after,
// unchanged: a call added rows at most (AC6; requirement "Nothing is
// deleted").
func kept(t *testing.T, before, after map[string][]string) {
	t.Helper()
	for table, rows := range before {
		for _, row := range rows {
			if !slices.Contains(after[table], row) {
				t.Errorf("row of %s changed or gone: %s", table, row)
			}
		}
	}
}

// similarIDs returns the ids of the similar nodes of an answer.
func similarIDs(s Similar) []string {
	ids := []string{}
	for _, n := range s.Nodes {
		ids = append(ids, n.ID)
	}
	return ids
}

// Requirement "A write reports similar nodes and never merges", scenario
// "Likely duplicate shown", and AC6: no write changes or deletes a row.
func TestSimilarNodes(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	older := s.write(t, WriteRequest{
		Folder: s.web, Title: "file events are missed on network folders",
		Body: "The watcher gets no file events for a folder on a network share; it polls there.",
	}).Node.ID
	other := s.note(t, s.web, "the checkout page loads the cart twice")
	before := s.dump(t)
	res := s.write(t, WriteRequest{
		Folder: s.web, Title: "file events do arrive on network folders for writes from the same machine",
		Body: "Only writes from another machine are missed.",
	})
	if got := similarIDs(res.Similar); !reflect.DeepEqual(got, []string{older}) {
		t.Fatalf("similar nodes %q, want %s only", got, older)
	}
	n := res.Similar.Nodes[0]
	for _, w := range []string{"events", "network"} {
		if !slices.Contains(n.Shared, w) {
			t.Errorf("shared words %q, want %q among them", n.Shared, w)
		}
	}
	if n.Title != "file events are missed on network folders" || n.Status != Active || len(n.Links) != 0 {
		t.Errorf("similar node %+v", n)
	}
	kept(t, before, s.dump(t))
	for _, id := range []string{older, other} {
		if got := s.get(t, s.web, id); got.Node.Status != Active {
			t.Errorf("%s became %s", id, got.Node.Status)
		}
	}
}

// Requirement "A write reports similar nodes and never merges", scenarios
// "Link already made", "Closed nodes are not offered" and "Another number".
func TestSimilarNodeRules(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	linked := s.note(t, s.web, "invoices are sent by email at night")
	res := s.write(t, WriteRequest{Folder: s.web, Title: "invoices email retries", Links: []LinkTo{{To: linked}}})
	if len(res.Similar.Nodes) != 1 || !reflect.DeepEqual(res.Similar.Nodes[0].Links, []string{RelatedTo}) {
		t.Errorf("similar nodes %+v, want %s with the link %s", res.Similar.Nodes, linked, RelatedTo)
	}

	s = newShop(t, false)
	superseded := s.note(t, s.web, "refund webhook signature check")
	s.write(t, WriteRequest{Folder: s.web, Title: "signatures are checked by the gateway", Links: []LinkTo{{Label: Replaces, To: superseded}}})
	retracted := s.note(t, s.web, "refund webhook signature retries")
	if _, err := s.kb.Retract(context.Background(), RetractRequest{Folder: s.web, Caller: claude, Node: retracted}); err != nil {
		t.Fatal(err)
	}
	weaker := s.note(t, s.web, "refund page layout")
	res = s.write(t, WriteRequest{Folder: s.web, Title: "refund webhook signature"})
	if got := similarIDs(res.Similar); slices.Contains(got, superseded) || slices.Contains(got, retracted) || !slices.Contains(got, weaker) {
		t.Errorf("similar nodes %q, want %s and neither closed node", got, weaker)
	}

	s = newShop(t, false)
	for _, title := range []string{"payment webhook retries", "payment webhook order", "payment page", "webhook logs"} {
		s.note(t, s.web, title)
	}
	res = s.write(t, WriteRequest{Folder: s.web, Title: "payment webhook", Similar: 2})
	if got := titles2(res.Similar); !reflect.DeepEqual(got, []string{"payment webhook retries", "payment webhook order"}) {
		t.Errorf("similar nodes %q, want the 2 that hold both words", got)
	}
	if res = s.write(t, WriteRequest{Folder: s.web, Title: "payment webhook twice"}); len(res.Similar.Nodes) != 5 {
		t.Errorf("%d similar nodes by default, want 5 of 5", len(res.Similar.Nodes))
	}
}

func titles2(s Similar) []string {
	out := []string{}
	for _, n := range s.Nodes {
		out = append(out, n.Title)
	}
	return out
}

// Requirement "New things come with similar names", every scenario.
func TestSimilarNames(t *testing.T) {
	t.Parallel()
	s := newShop(t, true)
	s.join(t, s.web, "shop", "")
	s.join(t, s.api, "shop", "")
	picker := things(s.write(t, WriteRequest{Folder: s.web, Title: "date picker", Files: []string{"src/components/DatePicker.tsx"}}))[0]
	res := s.write(t, WriteRequest{Folder: s.web, Title: "the picker shows Monday first", Files: []string{"DatePicker.tsx"}})
	if got := things(res); len(got) != 1 || got[0].Name != "DatePicker.tsx" || !res.Links[0].Created {
		t.Errorf("things %+v, want the new thing DatePicker.tsx", got)
	}
	if !reflect.DeepEqual(res.Similar.Names, []Summary{picker}) {
		t.Errorf("similar names %+v, want %+v", res.Similar.Names, picker)
	}

	flow := things(s.write(t, WriteRequest{Folder: s.web, Title: "sign in", About: []string{"login flow"}}))[0]
	res = s.write(t, WriteRequest{Folder: s.web, Title: "sign in again", About: []string{"Login Flow"}})
	if got := things(res); len(got) != 1 || got[0].Name != "Login Flow" || !reflect.DeepEqual(res.Similar.Names, []Summary{flow}) {
		t.Errorf("thing %+v, similar names %+v, want Login Flow and %+v", got, res.Similar.Names, flow)
	}

	jira := things(s.write(t, WriteRequest{Folder: s.api, Title: "ticket of the api", About: []string{"JIRA-123"}}))[0]
	res = s.write(t, WriteRequest{Folder: s.web, Title: "ticket of the web", About: []string{"JIRA-123"}})
	if got := things(res); len(got) != 1 || got[0].Repository != "shop-web" || got[0].ID == jira.ID {
		t.Errorf("things %+v, want a new JIRA-123 of shop-web", got)
	}
	if len(res.Similar.Names) != 1 || res.Similar.Names[0].ID != jira.ID || res.Similar.Names[0].Repository != "shop-api" {
		t.Errorf("similar names %+v, want %s of shop-api", res.Similar.Names, jira.ID)
	}

	// A thing that exists comes with no similar names, and link reports
	// them for the thing it creates.
	if res = s.write(t, WriteRequest{Folder: s.web, Title: "more on the flow", About: []string{"login flow"}}); len(res.Similar.Names) != 0 {
		t.Errorf("similar names %+v for a thing that exists", res.Similar.Names)
	}
	l := s.link(t, LinkRequest{Folder: s.web, From: res.Node.ID, Label: About, Name: "login-flow"})
	if !l.Link.Created || len(l.Similar.Names) != 2 {
		t.Errorf("link created %v with similar names %+v, want login flow and Login Flow", l.Link.Created, l.Similar.Names)
	}
}

// Requirement "New tags come with similar tags", both scenarios, and the
// rules of D5 for what looks alike.
func TestSimilarTags(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	for i := range 4 {
		s.write(t, WriteRequest{Folder: s.web, Title: "auth note " + string(rune('a'+i)), Tags: []string{"auth"}})
	}
	s.write(t, WriteRequest{Folder: s.web, Title: "a payment", Tags: []string{"payments"}})
	res := s.write(t, WriteRequest{Folder: s.web, Title: "sign in", Tags: []string{"authentication"}})
	if !reflect.DeepEqual(res.Node.Tags, []string{"#authentication"}) || !reflect.DeepEqual(res.Similar.Tags, []TagCount{{"#auth", 4}}) {
		t.Errorf("tags %q, similar tags %+v, want #authentication and #auth with 4 nodes", res.Node.Tags, res.Similar.Tags)
	}
	if res = s.write(t, WriteRequest{Folder: s.web, Title: "sign out", Tags: []string{"auth"}}); len(res.Similar.Tags) != 0 {
		t.Errorf("similar tags %+v for a tag in use", res.Similar.Tags)
	}
	tagged := s.kbTag(t, TagRequest{Folder: s.web, Node: res.Node.ID, Tags: []string{"payment", "auth"}})
	if !reflect.DeepEqual(tagged.Similar.Tags, []TagCount{{"#payments", 1}}) {
		t.Errorf("similar tags of tag %+v, want #payments with 1 node", tagged.Similar.Tags)
	}

	s.inTx(t, func(tx *sql.Tx) {
		for _, c := range []struct {
			a, b string
			want bool
		}{
			{"payment", "payments", true},    // a word apart from its ending
			{"hooks", "git-hooks", true},     // a word of several
			{"auth", "authentication", true}, // the beginning
			{"ux", "ux-review", true},
			{"watchr", "watcher", true}, // one slip
			{"a", "api", false},         // one character is not guessed
			{"ci", "cd", false},         // no slip in two characters
			{"v1", "v12", false},        // no digit is added
			{"v1", "v1-beta", true},
			{"frontend", "backend", false},
			{"the-api", "the-ui", false}, // common words do not count
		} {
			stems, err := stemsOf(context.Background(), tx, []string{c.a, c.b})
			if err != nil {
				t.Fatal(err)
			}
			if got := looksAlike(c.a, c.b, stems[0], stems[1]); got != c.want {
				t.Errorf("looksAlike(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
			}
		}
	})
}

func (s *shop) kbTag(t *testing.T, req TagRequest) TagResult {
	t.Helper()
	if req.Caller == (Caller{}) {
		req.Caller = claude
	}
	res, err := s.kb.Tag(context.Background(), req)
	if err != nil {
		t.Fatalf("tag %+v: %v", req, err)
	}
	return res
}
