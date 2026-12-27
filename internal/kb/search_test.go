package kb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// Requirement "One search can ask in several wordings", scenario "Other
// words for the same thing".
func TestSeveralWordings(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	id := s.write(t, WriteRequest{Folder: s.web, Title: "Signing in goes through POST /api/v1/sessions"}).Node.ID
	res := s.find(t, "login endpoint", "sign in route")
	if len(res.Results) != 1 || res.Results[0].ID != id {
		t.Fatalf("results %q", titles(res.Results))
	}
	if got := explained(res); !reflect.DeepEqual(got, []string{"login=none", "endpoint=none", "sign=whole", "in=common", "route=none"}) {
		t.Errorf("words %q", got)
	}
	if len(res.Words) != 2 || res.Words[0].Q != "login endpoint" || res.Words[1].Q != "sign in route" {
		t.Errorf("phrasings %+v", res.Words)
	}
	if m := res.Results[0].Missing; !reflect.DeepEqual(m, []string{"route"}) {
		t.Errorf("missing %q, want route of the phrasing where it has its best place", m)
	}
}

// The answer of the example in design.md of change 3, D7, field by field.
func TestAnswerOfD7(t *testing.T) {
	t.Parallel()
	s := newShop(t, true)
	s.join(t, s.web, "shop", "")
	s.join(t, s.api, "shop", "")
	w := s.write(t, WriteRequest{
		Folder: s.api, Title: "Signing in goes through POST /api/v1/sessions", Body: "...",
		Tags: []string{"api", "auth"}, Files: []string{"src/routes/session.ts"},
	})
	res := s.find(t, "sesion endpoint", "login route")
	got, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	want := strings.NewReplacer("note-12", w.Node.ID, "thing-4", things(w)[0].ID).Replace(`{
  "project": "shop",
  "matches": 1, "with_all_words": 0,
  "results": [
    { "id": "note-12", "label": "note", "tags": ["#api", "#auth"], "repository": "shop-api",
      "title": "Signing in goes through POST /api/v1/sessions", "body": "...",
      "written_by": { "agent": "claude", "session": "s-claude", "at": "2026-10-01T09:00:00Z" },
      "about": [{ "id": "thing-4", "name": "src/routes/session.ts" }],
      "missing": ["endpoint"], "contradicted_by": [] }
  ],
  "words": [
    { "q": "sesion endpoint", "words": [
      { "word": "sesion", "found": "slip", "as": ["session"] },
      { "word": "endpoint", "found": "none" } ] },
    { "q": "login route", "words": [
      { "word": "login", "found": "none" },
      { "word": "route", "found": "whole" } ] }
  ],
  "hidden": { "matches": 0, "results": [] },
  "next": ["No note holds all the words, so these are only partial matches. Ask again in other words; one call can hold several phrasings."]
}`)
	var g, wnt any
	if err := json.Unmarshal(got, &g); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(want), &wnt); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(g, wnt) {
		t.Errorf("answer\n%s\nwant\n%s", got, want)
	}
}

// Requirement "A search result says who wrote it", scenarios "Result with
// its origin" and "Hidden node".
func TestWrittenBy(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	s.clock.set(t, "2026-12-26T09:14:02Z")
	old := s.write(t, WriteRequest{
		Folder: s.web, Caller: Caller{Agent: "claude-code", Session: "s-41", Source: "agent"},
		Label: Decision, Title: "Card payments go through Stripe",
	}).Node.ID
	s.clock.set(t, "2026-12-26T09:20:31Z")
	nw := s.write(t, WriteRequest{
		Folder: s.web, Caller: Caller{Agent: "codex", Session: "s-7", Source: "agent"},
		Label: Decision, Title: "Card payments go through Adyen", Links: []LinkTo{{Label: Replaces, To: old}},
	}).Node.ID
	wantOld := WrittenBy{Agent: "claude-code", Session: "s-41", At: "2026-12-26T09:14:02Z"}
	wantNew := WrittenBy{Agent: "codex", Session: "s-7", At: "2026-12-26T09:20:31Z"}

	t.Run("result with its origin", func(t *testing.T) {
		by := map[string]WrittenBy{}
		for _, r := range s.search(t, SearchRequest{Q: []string{"card payments"}, View: ViewHistory}).Results {
			by[r.ID] = r.WrittenBy
		}
		if !reflect.DeepEqual(by, map[string]WrittenBy{old: wantOld, nw: wantNew}) {
			t.Errorf("written_by %+v, want %s by %+v and %s by %+v", by, old, wantOld, nw, wantNew)
		}
	})
	t.Run("hidden node", func(t *testing.T) {
		res := s.find(t, "card payments")
		if len(res.Hidden.Results) != 1 || res.Hidden.Results[0].ID != old {
			t.Fatalf("hidden %+v, want %s", res.Hidden.Results, old)
		}
		if got := res.Hidden.Results[0].WrittenBy; got != wantOld {
			t.Errorf("hidden written_by %+v, want %+v", got, wantOld)
		}
		b, err := json.Marshal(res.Hidden.Results[0])
		if err != nil {
			t.Fatal(err)
		}
		if want := `"written_by":{"agent":"claude-code","session":"s-41","at":"2026-12-26T09:14:02Z"}`; !strings.Contains(string(b), want) {
			t.Errorf("hidden node %s, want %s", b, want)
		}
	})
}

// Requirement "A search result says who wrote it", scenario "Imported
// without a session".
func TestWrittenByImport(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	id := s.write(t, WriteRequest{
		Folder: s.web, Caller: Caller{Agent: "importer", Source: sourceImport}, Title: "Webhooks are retried for three days",
	}).Node.ID
	res := s.find(t, "webhooks")
	if len(res.Results) != 1 || res.Results[0].ID != id {
		t.Fatalf("results %+v, want %s", res.Results, id)
	}
	b, err := json.Marshal(res.Results[0].WrittenBy)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"agent":"importer","at":"2026-10-01T09:00:00Z"}`; string(b) != want {
		t.Errorf("written_by %s, want %s", b, want)
	}
}

// Requirement "Several phrasings are merged by the best place", both
// scenarios.
func TestMergeByBestPlace(t *testing.T) {
	t.Parallel()
	all := func(int64) bool { return true }
	// Full match in one phrasing: A (1) holds all the words of the second
	// phrasing, B (2) is the first partial match of the first.
	keys, full, best := merge([]ranked{
		{keys: []int64{2, 1}, full: map[int64]bool{}},
		{keys: []int64{1}, full: map[int64]bool{1: true}},
	}, all)
	if !reflect.DeepEqual(keys, []int64{1, 2}) || !full[1] || full[2] || best[1] != 1 || best[2] != 0 {
		t.Errorf("full match in one phrasing: %v, full %v, best %v", keys, full, best)
	}
	// Found twice: A (9) is at place 2 in two lists, B (8) at place 2 in
	// one list and in no other.
	keys, _, _ = merge([]ranked{
		{keys: []int64{3, 9}, full: map[int64]bool{}},
		{keys: []int64{4, 9}, full: map[int64]bool{}},
		{keys: []int64{5, 8}, full: map[int64]bool{}},
	}, all)
	if !reflect.DeepEqual(keys, []int64{3, 4, 5, 9, 8}) {
		t.Errorf("found twice: %v, want 9 before 8", keys)
	}
	// Places count among the nodes that are kept.
	keys, _, _ = merge([]ranked{
		{keys: []int64{7, 2}, full: map[int64]bool{}},
		{keys: []int64{1}, full: map[int64]bool{}},
	}, func(k int64) bool { return k != 7 })
	if !reflect.DeepEqual(keys, []int64{1, 2}) {
		t.Errorf("kept: %v", keys)
	}

	s := newShop(t, false)
	b := s.note(t, s.web, "payment page")
	a := s.note(t, s.web, "the refund webhook retries")
	res := s.search(t, SearchRequest{Q: []string{"payment form", "refund webhook"}, Count: 10})
	if len(res.Results) != 2 || res.Results[0].ID != a || res.Results[1].ID != b || res.WithAllWords != 1 {
		t.Errorf("results %+v, want %s before %s", res.Results, a, b)
	}
}

// writeNotes writes n notes titled title and a number from folder.
func (s *shop) writeNotes(t *testing.T, folder, title string, n int) {
	t.Helper()
	for i := range n {
		s.write(t, WriteRequest{Folder: folder, Title: fmt.Sprintf("%s %d", title, i+1)})
	}
}

// Requirements "The caller decides how many results it gets, and partial
// matches fill the default" and "An answer says how to get the rest", every
// scenario.
func TestCountAndStart(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	s.copies(t, s.note(t, s.web, "invoice email 1"), "invoice email ", 14)
	res := s.find(t, "invoice email")
	if len(res.Results) != 10 || res.Matches != 14 || res.WithAllWords != 14 || res.NextStart != 11 {
		t.Errorf("default number: %d results, %d matches, %d with all words, next start %d",
			len(res.Results), res.Matches, res.WithAllWords, res.NextStart)
	}
	if len(res.Next) != 1 || !strings.Contains(res.Next[0], "4 more nodes match; ask again with start 11") {
		t.Errorf("next %q", res.Next)
	}
	every := s.search(t, SearchRequest{Q: []string{"invoice email"}, Count: 100})
	if len(every.Results) != 14 || every.NextStart != 0 || len(every.Next) != 0 {
		t.Errorf("all: %d results, next start %d, next %q", len(every.Results), every.NextStart, every.Next)
	}
	page := s.search(t, SearchRequest{Q: []string{"invoice email"}, Start: 11, Count: 10})
	if got, want := titles(page.Results), titles(every.Results[10:]); !reflect.DeepEqual(got, want) || page.NextStart != 0 {
		t.Errorf("next page %q, want %q", got, want)
	}
	if got, want := titles(res.Results), titles(every.Results[:10]); !reflect.DeepEqual(got, want) {
		t.Errorf("first page %q, want %q", got, want)
	}
	if past := s.search(t, SearchRequest{Q: []string{"invoice email"}, Start: 99}); len(past.Results) != 0 || past.Matches != 14 {
		t.Errorf("start past the end: %+v", past)
	}

	s = newShop(t, false)
	s.writeNotes(t, s.web, "refund webhook", 2)
	s.copies(t, s.note(t, s.web, "refund page 1"), "refund page ", 30)
	res = s.find(t, "refund webhook")
	if len(res.Results) != 10 || res.Matches != 32 || res.WithAllWords != 2 || res.NextStart != 11 {
		t.Errorf("more partial matches: %d results, %d matches, %d with all words, next start %d",
			len(res.Results), res.Matches, res.WithAllWords, res.NextStart)
	}
	every = s.search(t, SearchRequest{Q: []string{"refund webhook"}, Count: 100})
	if got, want := titles(res.Results), append([]string{"refund webhook 1", "refund webhook 2"}, titles(every.Results[2:10])...); !reflect.DeepEqual(got, want) {
		t.Errorf("partial matches fill up: %q, want %q", got, want)
	}
	if res = s.search(t, SearchRequest{Q: []string{"refund webhook"}, Count: 5}); len(res.Results) != 5 || res.NextStart != 6 {
		t.Errorf("a count fills up with partial matches: %d results, next start %d", len(res.Results), res.NextStart)
	}

	s = newShop(t, false)
	s.note(t, s.web, "refund webhook")
	s.writeNotes(t, s.web, "refund page", 3)
	res = s.find(t, "refund webhook")
	if got := titles(res.Results); len(got) != 4 || got[0] != "refund webhook" || res.WithAllWords != 1 || res.NextStart != 0 {
		t.Errorf("fewer matches than the default: %q, %d with all words, next start %d", got, res.WithAllWords, res.NextStart)
	}

	s = newShop(t, false)
	s.writeNotes(t, s.web, "invoice email", 3)
	a := s.note(t, s.web, "the refund page")
	res = s.find(t, "invoice email", "refund webhook")
	if len(res.Results) != 4 || res.Results[3].ID != a || res.WithAllWords != 3 {
		t.Errorf("partial match of another phrasing: %q, %d with all words, want %s after the 3",
			titles(res.Results), res.WithAllWords, a)
	}
}

// Requirement "The caller decides how many results it gets, and partial
// matches fill the default", scenario "Large number".
func TestLargeCount(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	first := s.note(t, s.web, "audit entry 1")
	s.copies(t, first, "audit entry ", 1200)
	res := s.search(t, SearchRequest{Q: []string{"audit entry"}, Count: 1000})
	if len(res.Results) != 1000 || res.Matches != 1200 || res.NextStart != 1001 {
		t.Errorf("%d results, %d matches, next start %d", len(res.Results), res.Matches, res.NextStart)
	}
}

// copies fills the project with copies of the node id until there are n of
// them, titled title and a number. SQL copies the rows of the node and its
// index, so that a test pays for the size and not for each write.
func (s *shop) copies(t *testing.T, id, title string, n int) {
	t.Helper()
	_, key, err := parseID(id)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`WITH RECURSIVE i(n) AS (SELECT 2 UNION ALL SELECT n + 1 FROM i WHERE n < ?3)
			INSERT INTO nodes (repository_id, label, title, is_file, body, status, valid_from, recorded_at, agent, session, machine, branch, commit_sha, source)
			SELECT repository_id, label, ?2 || i.n, is_file, body, status, valid_from, recorded_at, agent, session, machine, branch, commit_sha, source
			FROM i, nodes WHERE id = ?1 ORDER BY i.n`,
		`INSERT INTO nodes_fts (rowid, title, body, tags, hidden) SELECT id, title, body, '', '' FROM nodes WHERE id > ?1 AND title LIKE ?2 || '%'`,
	} {
		if _, err := s.db.Exec(q, key, title, n); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPage(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ total, start, count, from, to int }{
		{14, 0, 0, 0, 10},
		{32, 0, 0, 0, 10},
		{4, 0, 0, 0, 4},
		{1200, 0, 1000, 0, 1000},
		{14, 11, 10, 10, 14},
		{32, 3, 0, 2, 12},
		{5, 9, 0, 5, 5},
		{5, 0, int(^uint(0) >> 1), 0, 5},
	} {
		if from, to := page(c.total, c.start, c.count); from != c.from || to != c.to {
			t.Errorf("page(%d, %d, %d) = %d, %d; want %d, %d", c.total, c.start, c.count, from, to, c.from, c.to)
		}
	}
}

// Requirement "An answer says how to get the rest", scenario "Not a
// number", and the other invalid input of a search.
func TestInvalidSearch(t *testing.T) {
	t.Parallel()
	for _, v := range []string{"0", "many", "-1", "1.5", ""} {
		_, err := ParsePlace("count", v)
		refused(t, err, http.StatusBadRequest, "count")
	}
	if n, err := ParsePlace("start", "11"); n != 11 || err != nil {
		t.Errorf("ParsePlace(11) = %d, %v", n, err)
	}
	s := newShop(t, false)
	ctx := context.Background()
	for _, req := range []SearchRequest{
		{Folder: s.web},
		{Folder: s.web, Q: []string{"x"}, Count: -1},
		{Folder: s.web, Q: []string{"x"}, Start: -1},
		{Folder: s.web, Q: []string{"x"}, View: "now"},
		{Folder: s.web, Q: []string{"x"}, View: ViewAsOf},
		{Folder: s.web, Q: []string{"x"}, View: ViewAsOf, At: "yesterday"},
		{Folder: s.web, Q: []string{"x"}, At: "2026-10-01T00:00:00Z"},
		{Folder: s.web, Q: []string{"x"}, View: ViewHistory, At: "2026-10-01T00:00:00Z"},
		{Folder: s.web, Q: []string{"x"}, Labels: []string{"incident"}},
		{Folder: s.web, Q: []string{"x"}, File: "a.go", Name: "a"},
		{Folder: s.web, Q: []string{"x"}, Repository: "bad\uFFFD"},
		{Folder: "relative", Q: []string{"x"}},
	} {
		_, err := s.kb.Search(ctx, req)
		refused(t, err, http.StatusBadRequest)
	}
}

// Requirement "An answer says what to try next", every scenario.
func TestWhatToTryNext(t *testing.T) {
	t.Parallel()
	s := newShop(t, true)
	s.join(t, s.web, "shop", "")
	s.join(t, s.api, "shop", "")
	s.note(t, s.web, "the cart keeps items for a week")
	res := s.find(t, "audio transcription")
	if len(res.Results) != 0 || !reflect.DeepEqual(explained(res), []string{"audio=none", "transcription=none"}) {
		t.Errorf("nothing found: %q, %q", titles(res.Results), explained(res))
	}
	if len(res.Next) != 1 || !strings.Contains(res.Next[0], "Ask again in other words; one call can hold several phrasings") {
		t.Errorf("nothing found: next %q", res.Next)
	}

	s.writeNotes(t, s.api, "the login route", 3)
	res = s.search(t, SearchRequest{Q: []string{"login route"}, Repository: "shop-web"})
	if len(res.Results) != 0 || len(res.Next) != 1 {
		t.Fatalf("left out by a filter: %q, next %q", titles(res.Results), res.Next)
	}
	for _, want := range []string{"repository shop-web", "3 nodes", "in shop-api (3)", "without the filter"} {
		if !strings.Contains(res.Next[0], want) {
			t.Errorf("next %q does not say %q", res.Next[0], want)
		}
	}

	if res = s.find(t, "login route"); len(res.Results) != 3 || len(res.Next) != 0 {
		t.Errorf("nothing to suggest: %d results, next %q", len(res.Results), res.Next)
	}

	closed := s.note(t, s.web, "a refund needs a receipt")
	if _, err := s.kb.Retract(context.Background(), RetractRequest{Folder: s.web, Caller: claude, Node: closed}); err != nil {
		t.Fatal(err)
	}
	res = s.find(t, "refund receipt")
	if len(res.Results) != 0 || len(res.Next) != 1 || !strings.Contains(res.Next[0], "view history") {
		t.Errorf("only a closed note: %q, next %q", titles(res.Results), res.Next)
	}
	// The closed note holds all the words, so other words are not needed.
	s.note(t, s.web, "the refund policy")
	res = s.find(t, "refund receipt")
	if len(res.Results) != 1 || !reflect.DeepEqual(res.Next, []string{"No result holds all the words, so these are only partial matches."}) {
		t.Errorf("a closed note holds all the words: %q, next %q", titles(res.Results), res.Next)
	}
}

// Requirement "An answer says what to try next": one node is not "1 nodes".
func TestOneNodeInSuggestions(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	s.write(t, WriteRequest{Folder: s.web, Label: Decision, Title: "refunds take a week"})
	s.note(t, s.web, "refunds need a receipt")
	closed := s.note(t, s.web, "the voucher expires")
	if _, err := s.kb.Retract(context.Background(), RetractRequest{Folder: s.web, Caller: claude, Node: closed}); err != nil {
		t.Fatal(err)
	}
	for want, req := range map[string]SearchRequest{
		"The filter label decision left out 1 node that matches, in shop-web (1); the search covers it without the filter.": {Q: []string{"refunds"}, Labels: []string{Decision}},
		"1 more node matches; ask again with start 2 to get it.":                                                            {Q: []string{"refunds"}, Count: 1},
		"1 node matches that the view current hides; it is listed in hidden. Search with the view history to get it as a result.": {
			Q: []string{"voucher"},
		},
	} {
		if got := s.search(t, req).Next; len(got) != 1 || got[0] != want {
			t.Errorf("next %q, want %q", got, want)
		}
	}
}

// view searches word in view at at, and returns the titles of the results
// and each hidden title with its reason.
func (s *shop) view(t *testing.T, word, view, at string) ([]string, map[string]string) {
	t.Helper()
	res := s.search(t, SearchRequest{Q: []string{word}, View: view, At: at, Count: 100})
	hidden := map[string]string{}
	for _, h := range res.Hidden.Results {
		hidden[h.Title] = h.Reason
	}
	if res.Hidden.Matches != len(hidden) {
		t.Errorf("hidden matches %d, listed %d", res.Hidden.Matches, len(hidden))
	}
	got := titles(res.Results)
	slices.Sort(got)
	return got, hidden
}

// Requirements "Search shows what is valid now by default" and "Hidden
// nodes are listed with the reason": each view at the edges of both time
// axes, and each reason.
func TestViews(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	ctx := context.Background()
	const (
		old, newer, future, wrong = "old lease", "newer lease", "future lease", "wrong lease"
		recorded                  = "2026-10-01T09:00:00Z" // old and future are recorded
		validTo                   = "2026-10-03T00:00:00Z" // newer is valid from, old to
		replaced                  = "2026-10-05T00:00:00Z" // newer and wrong are recorded, old expires
		retracted                 = "2026-10-06T00:00:00Z" // wrong expires
		valid                     = "2026-10-10T00:00:00Z" // future is valid from
	)
	oldID := s.write(t, WriteRequest{Folder: s.web, Label: Decision, Title: old, ValidFrom: "2026-09-01T00:00:00Z"}).Node.ID
	s.write(t, WriteRequest{Folder: s.web, Title: future, ValidFrom: valid})
	s.clock.set(t, replaced)
	newID := s.write(t, WriteRequest{Folder: s.web, Label: Decision, Title: newer, ValidFrom: validTo, Links: []LinkTo{{Label: Replaces, To: oldID}}}).Node.ID
	wrongID := s.note(t, s.web, wrong)
	s.clock.set(t, retracted)
	if _, err := s.kb.Retract(ctx, RetractRequest{Folder: s.web, Caller: claude, Node: wrongID}); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name, view, at string
		results        []string
		hidden         map[string]string
	}{
		{"current", "", "", []string{newer}, map[string]string{old: Superseded, wrong: Retracted, future: NotYetValid}},
		{"current by name", ViewCurrent, "", []string{newer}, map[string]string{old: Superseded, wrong: Retracted, future: NotYetValid}},
		{"before anything was recorded", ViewAsOf, "2026-10-01T08:59:59Z", []string{}, map[string]string{
			old: NotYetRecorded, future: NotYetRecorded, newer: NotYetRecorded, wrong: NotYetRecorded,
		}},
		{"at recorded_at", ViewAsOf, recorded, []string{old}, map[string]string{
			future: NotYetValid, newer: NotYetRecorded, wrong: NotYetRecorded,
		}},
		{"a second before valid_to", ViewAsOf, "2026-10-02T23:59:59Z", []string{old}, map[string]string{
			future: NotYetValid, newer: NotYetRecorded, wrong: NotYetRecorded,
		}},
		{"at valid_to", ViewAsOf, validTo, []string{}, map[string]string{
			old: NoLongerValid, future: NotYetValid, newer: NotYetRecorded, wrong: NotYetRecorded,
		}},
		{"at expired_at", ViewAsOf, replaced, []string{newer, wrong}, map[string]string{old: Superseded, future: NotYetValid}},
		{"a second before the retraction", ViewAsOf, "2026-10-05T23:59:59Z", []string{newer, wrong}, map[string]string{
			old: Superseded, future: NotYetValid,
		}},
		{"at the retraction", ViewAsOf, retracted, []string{newer}, map[string]string{old: Superseded, wrong: Retracted, future: NotYetValid}},
		{"a second before valid_from", ViewAsOf, "2026-10-09T23:59:59Z", []string{newer}, map[string]string{
			old: Superseded, wrong: Retracted, future: NotYetValid,
		}},
		{"at valid_from", ViewAsOf, valid, []string{future, newer}, map[string]string{old: Superseded, wrong: Retracted}},
		{"with an offset", ViewAsOf, "2026-10-10T02:00:00+02:00", []string{future, newer}, map[string]string{old: Superseded, wrong: Retracted}},
		{"history", ViewHistory, "", []string{future, newer, old, wrong}, map[string]string{}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, hidden := s.view(t, "lease", c.view, c.at)
			want := slices.Clone(c.results)
			slices.Sort(want)
			if !reflect.DeepEqual(got, want) {
				t.Errorf("results %q, want %q", got, want)
			}
			if !reflect.DeepEqual(hidden, c.hidden) {
				t.Errorf("hidden %v, want %v", hidden, c.hidden)
			}
		})
	}

	marks := map[string]Result{}
	for _, r := range s.search(t, SearchRequest{Q: []string{"lease"}, View: ViewHistory}).Results {
		marks[r.Title] = r
	}
	if by := marks[old].SupersededBy; by == nil || by.Node == nil || by.Node.ID != newID || by.At != replaced {
		t.Errorf("history marks the superseded node with %+v", by)
	}
	if r := marks[wrong]; r.RetractedAt != retracted || r.SupersededBy != nil {
		t.Errorf("history marks the retracted node with %q, %+v", r.RetractedAt, r.SupersededBy)
	}
	if r := marks[newer]; r.RetractedAt != "" || r.SupersededBy != nil {
		t.Errorf("history marks an active node: %+v", r)
	}
	for _, r := range s.search(t, SearchRequest{Q: []string{"lease"}, View: ViewAsOf, At: recorded}).Results {
		if r.SupersededBy != nil || r.RetractedAt != "" {
			t.Errorf("as of marks %s: %+v", r.Title, r)
		}
	}
	res := s.find(t, "lease")
	for _, h := range res.Hidden.Results {
		if h.Title == old && (h.SupersededBy == nil || h.SupersededBy.Node == nil || h.SupersededBy.Node.ID != newID) {
			t.Errorf("the hidden superseded node names %+v", h.SupersededBy)
		}
	}
}

// The hidden list follows the count rules of results.
func TestHiddenCount(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	for i := range 12 {
		id := s.note(t, s.web, fmt.Sprintf("closed tariff %d", i+1))
		if _, err := s.kb.Retract(context.Background(), RetractRequest{Folder: s.web, Caller: claude, Node: id}); err != nil {
			t.Fatal(err)
		}
	}
	res := s.find(t, "tariff")
	if res.Hidden.Matches != 12 || len(res.Hidden.Results) != 10 {
		t.Errorf("hidden %d matches, %d listed", res.Hidden.Matches, len(res.Hidden.Results))
	}
	res = s.search(t, SearchRequest{Q: []string{"tariff"}, Count: 3})
	if res.Hidden.Matches != 12 || len(res.Hidden.Results) != 3 {
		t.Errorf("hidden %d matches, %d listed", res.Hidden.Matches, len(res.Hidden.Results))
	}
	// Partial matches fill the hidden list up as they fill results.
	id := s.note(t, s.web, "tariff refund")
	if _, err := s.kb.Retract(context.Background(), RetractRequest{Folder: s.web, Caller: claude, Node: id}); err != nil {
		t.Fatal(err)
	}
	res = s.find(t, "tariff refund")
	if res.Hidden.Matches != 13 || len(res.Hidden.Results) != 10 || res.Hidden.Results[0].ID != id {
		t.Errorf("hidden partial matches: %d matches, %q listed", res.Hidden.Matches, titles(res.Hidden.Results))
	}
}

// Requirement "Search returns decisions and notes unless asked for more",
// every scenario, and a tag that reads like a label.
func TestLabels(t *testing.T) {
	t.Parallel()
	s := newShop(t, true)
	s.join(t, s.web, "shop", "")
	s.join(t, s.api, "shop", "")
	s.write(t, WriteRequest{Folder: s.web, Title: "the invoice template has a logo", Files: []string{"src/invoice.ts"}})
	s.write(t, WriteRequest{Folder: s.web, Label: Decision, Title: "an invoice is never edited"})
	s.write(t, WriteRequest{Folder: s.api, Title: "invoice numbers have no gaps", Tags: []string{"decision"}})
	res := s.find(t, "invoice")
	if got := titles(res.Results); len(got) != 3 || slices.Contains(got, "src/invoice.ts") {
		t.Errorf("default labels: %q", got)
	}
	res = s.search(t, SearchRequest{Q: []string{"invoice"}, Labels: []string{Decision}})
	if got := titles(res.Results); !reflect.DeepEqual(got, []string{"an invoice is never edited"}) {
		t.Errorf("decisions only: %q", got)
	}
	if len(res.Next) != 1 || !strings.Contains(res.Next[0], "label decision left out 2 nodes") {
		t.Errorf("decisions only: next %q", res.Next)
	}
	res = s.search(t, SearchRequest{Q: []string{"invoice"}, Labels: []string{Thing, Thing}})
	if got := titles(res.Results); !reflect.DeepEqual(got, []string{"src/invoice.ts"}) || !res.Results[0].File || res.Results[0].Label != Thing {
		t.Errorf("things: %+v", res.Results)
	}

	res = s.search(t, SearchRequest{Q: []string{"invoice"}, Repository: "shop-api"})
	if len(res.Results) != 1 || res.Results[0].Repository != "shop-api" {
		t.Errorf("one repository: %+v", res.Results)
	}
	for _, repo := range []string{"nowhere", "/"} {
		if res = s.search(t, SearchRequest{Q: []string{"invoice"}, Repository: repo}); len(res.Results) != 0 {
			t.Errorf("repository %q: %+v", repo, res.Results)
		}
	}
}

// Requirement "Search can be narrowed to one thing", every scenario.
func TestNarrowedToOneThing(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	watch := "internal/daemon/watch.go"
	s.write(t, WriteRequest{Folder: s.web, Title: "fsnotify misses events on network drives", Files: []string{watch}})
	s.write(t, WriteRequest{Folder: s.web, Title: "debounce drops missed events", Files: []string{watch}})
	s.write(t, WriteRequest{Folder: s.web, Title: "GITHUB_TOKEN events are missed by the poller", Files: []string{"internal/github/poll.go"}})
	res := s.search(t, SearchRequest{Q: []string{"missed events"}, File: watch, Count: 10})
	if got := titles(res.Results); len(got) != 2 || slices.Contains(got, "GITHUB_TOKEN events are missed by the poller") {
		t.Errorf("one file: %q", got)
	}
	if len(res.Things) != 1 || res.Things[0].Name != watch {
		t.Errorf("one file: things %+v", res.Things)
	}
	res = s.search(t, SearchRequest{Q: []string{"missed events"}, File: "watch.go"})
	if len(res.Things) != 1 || res.Things[0].Name != watch || len(res.Results) != 2 {
		t.Errorf("part of a path: things %+v, results %q", res.Things, titles(res.Results))
	}
	if !strings.Contains(strings.Join(res.Next, " "), "file watch.go left out 1 node that matches") {
		t.Errorf("part of a path: next %q", res.Next)
	}

	for i, name := range []string{"JIRA-123", "JIRA-123", "JIRA-1234"} {
		s.write(t, WriteRequest{Folder: s.web, Title: fmt.Sprintf("ticket work %d", i+1), About: []string{name}})
	}
	res = s.search(t, SearchRequest{Q: []string{"ticket work"}, Name: "JIRA-123"})
	if got := titles(res.Results); !reflect.DeepEqual(got, []string{"ticket work 1", "ticket work 2"}) || len(res.Things) != 1 {
		t.Errorf("any other thing: %q, things %+v", got, res.Things)
	}
	res = s.search(t, SearchRequest{Q: []string{"ticket"}, Name: "JIRA"})
	if len(res.Things) != 2 || len(res.Results) != 3 {
		t.Errorf("beginning of a name: things %+v, results %q", res.Things, titles(res.Results))
	}

	res = s.search(t, SearchRequest{Q: []string{"events"}, File: "nothing.txt"})
	if len(res.Results) != 0 || res.Things != nil {
		t.Errorf("no such thing: %+v", res)
	}
}
