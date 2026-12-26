package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// direct is the hub's own answer to GET path with q, without the tool.
func (h *testHub) direct(t *testing.T, path string, q url.Values) map[string]any {
	t.Helper()
	rec := httptest.NewRecorder()
	h.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path+"?"+q.Encode(), nil))
	var v map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("GET %s: %d %s", path, rec.Code, rec.Body)
	}
	return v
}

// idOf is the id of the node of a write's answer.
func idOf(v map[string]any) string {
	n, _ := v["node"].(map[string]any)
	id, _ := n["id"].(string)
	return id
}

// results is the results of a search answer.
func results(v map[string]any) []map[string]any {
	list, _ := v["results"].([]any)
	var out []map[string]any
	for _, r := range list {
		m, _ := r.(map[string]any)
		out = append(out, m)
	}
	return out
}

// Requirement "Knowledge answers are the hub's answers": search, get and
// neighbors answer with the hub's fields and values.
func TestKnowledgeAnswersAreTheHubs(t *testing.T) {
	folder := realDir(t, t.TempDir())
	h := newHub(t, session("s-1", folder))
	cs := connect(t, Config{Socket: h.sock, Folder: folder, Caller: byID("s-1")})
	id := idOf(answer(t, cs, "write", map[string]any{
		"label": "decision", "title": "Refunds take five days", "body": "The bank needs them.",
		"tags": []string{"#refunds"}, "files": []string{"src/refund.ts"},
	}))
	for _, c := range []struct {
		tool, path string
		args       map[string]any
		q          url.Values
	}{
		{"search", "/kb/search", map[string]any{"q": []string{"refunds"}}, url.Values{"q": {"refunds"}}},
		{"get", "/kb/node", map[string]any{"id": id}, url.Values{"id": {id}}},
		{"neighbors", "/kb/neighbors", map[string]any{"id": id}, url.Values{"id": {id}}},
	} {
		c.q.Set("folder", folder)
		got, want := answer(t, cs, c.tool, c.args), h.direct(t, c.path, c.q)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %v, the hub's answer is %v", c.tool, got, want)
		}
	}
}

// Same requirement, scenario "Default numbers": without count a search
// answers the hub's 10 results and says how to get the rest, and a write
// lists the hub's 5 similar nodes (draft ADR 0030).
func TestDefaultNumbers(t *testing.T) {
	folder := realDir(t, t.TempDir())
	h := newHub(t, session("s-1", folder))
	cs := connect(t, Config{Socket: h.sock, Folder: folder, Caller: byID("s-1")})
	for i := range 30 {
		answer(t, cs, "write", map[string]any{"title": fmt.Sprintf("Checkout step %d times out", i+1)})
	}
	v := answer(t, cs, "search", map[string]any{"q": []string{"checkout times out"}})
	if n := len(results(v)); n != 10 || v["with_all_words"] != 30.0 || v["next_start"] != 11.0 {
		t.Errorf("search: %d results, with_all_words %v, next_start %v; want 10, 30 and 11", n, v["with_all_words"], v["next_start"])
	}
	if next, _ := json.Marshal(v["next"]); !strings.Contains(string(next), "start 11") {
		t.Errorf("search: next %s, want it to say to ask again with start 11", next)
	}
	w := answer(t, cs, "write", map[string]any{"title": "Checkout times out under load"})
	similar, _ := w["similar"].(map[string]any)
	if nodes, _ := similar["nodes"].([]any); len(nodes) != 5 {
		t.Errorf("write: %d similar nodes, want 5", len(nodes))
	}
}

// Requirement "The statement about a coming replacement stays at the top",
// scenario "Search with a coming replacement": the answer starts with the
// hub's notice, and the result of the old decision holds its replacement.
func TestNoticeFirst(t *testing.T) {
	folder := realDir(t, t.TempDir())
	h := newHub(t, session("s-1", folder))
	cs := connect(t, Config{Socket: h.sock, Folder: folder, Caller: byID("s-1")})
	old := idOf(answer(t, cs, "write", map[string]any{"label": "decision", "title": "Card payments go through Stripe"}))
	from := time.Now().Add(30 * 24 * time.Hour).UTC().Format(time.RFC3339)
	plan := idOf(answer(t, cs, "write", map[string]any{
		"label": "decision", "title": "Card payments go through Adyen",
		"links": []map[string]any{{"label": "replaces", "to": old}}, "valid_from": from,
	}))
	text, isErr := call(t, cs, "search", map[string]any{"q": []string{"Stripe"}})
	if isErr || !strings.HasPrefix(text, `{"notice":"`+old+` `) || !strings.Contains(text, plan) {
		t.Fatalf("search: %s, want it to start with the notice about %s and %s", text, old, plan)
	}
	var v map[string]any
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		t.Fatal(err)
	}
	r := results(v)
	if len(r) == 0 || r[0]["id"] != old || r[0]["replacement"] == nil {
		t.Errorf("search: results %v, want %s with its replacement", r, old)
	}
}

// Requirement "Read tools are marked as reading only", scenario
// "Annotations": exactly the four read tools have readOnlyHint.
func TestReadToolsAreReadOnly(t *testing.T) {
	cs := connect(t, Config{Folder: t.TempDir(), Caller: byID("s-1")})
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var reading []string
	for _, tool := range res.Tools {
		if tool.Annotations != nil && tool.Annotations.ReadOnlyHint {
			reading = append(reading, tool.Name)
		}
	}
	slices.Sort(reading)
	if want := []string{"get", "neighbors", "search", "sessions"}; !slices.Equal(reading, want) {
		t.Errorf("tools with readOnlyHint %q, want %q", reading, want)
	}
}
