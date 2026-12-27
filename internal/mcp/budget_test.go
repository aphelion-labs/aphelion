package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/kb"
	agentsession "github.com/aphelion-labs/aphelion/internal/session"
)

// seed writes req into the project of folder through the hub itself, as
// the session s-1 of Claude Code, and returns the node's id.
func (h *testHub) seed(t *testing.T, folder string, req map[string]any) string {
	t.Helper()
	req["folder"], req["agent"], req["session"], req["source"] = folder, "claude-code", "s-1", "agent"
	b, err := h.post(context.Background(), "/kb/write", req)
	return idOf(decoded(t, "/kb/write", b, err))
}

// within calls tool with args, fails unless it answers valid JSON of at
// most maxAnswer bytes, and returns the answer decoded and as text
// (requirement "Answers stay within 10,000 bytes").
func within(t *testing.T, cs *sdk.ClientSession, tool string, args map[string]any) (map[string]any, string) {
	t.Helper()
	text, isErr := call(t, cs, tool, args)
	if isErr {
		t.Fatalf("%s %v: error %s", tool, args, text)
	}
	if len(text) > maxAnswer {
		t.Errorf("%s %v: %d bytes, more than %d", tool, args, len(text), maxAnswer)
	}
	var v map[string]any
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		t.Fatalf("%s %v: not JSON: %v", tool, args, err)
	}
	return v, text
}

// cutOf is the sentences of cut of an answer.
func cutOf(v map[string]any) []string {
	var out []string
	list, _ := v["cut"].([]any)
	for _, s := range list {
		str, _ := s.(string)
		out = append(out, str)
	}
	return out
}

// startIn is the number after "start" or "body_start" in cut, or 0.
func startIn(v map[string]any, word string) int {
	m := regexp.MustCompile(`\b` + word + ` (\d+)`).FindStringSubmatch(strings.Join(cutOf(v), " "))
	if m == nil {
		return 0
	}
	n, _ := strconv.Atoi(m[1])
	return n
}

// A project of 200 notes about one file, each with a body of some 200 bytes.
func project200(t *testing.T) (*testHub, *sdk.ClientSession, string) {
	t.Helper()
	folder := realDir(t, t.TempDir())
	h := newHub(t, session("s-1", folder))
	for i := range 200 {
		h.seed(t, folder, map[string]any{
			"title": fmt.Sprintf("Checkout step %d times out", i+1), "files": []string{"src/cart.ts"},
			"body": strings.Repeat(fmt.Sprintf("Step %d waits for the payment service. ", i+1), 5),
		})
	}
	return h, connect(t, Config{Socket: h.sock, Folder: folder, Caller: byID("s-1")}), folder
}

// Requirement "Answers stay within 10,000 bytes", scenario "Large count",
// and requirement "An answer that was cut says how to get the rest",
// scenarios "Rest of a search" and "Rest of the sessions and of the links",
// in a project of 200 notes.
func TestLargeCountAndItsRest(t *testing.T) {
	t.Parallel()
	h, cs, folder := project200(t)
	args := map[string]any{"q": []string{"checkout times out"}, "count": 50}
	v, _ := within(t, cs, "search", args)
	hub := h.direct(t, "/kb/search", url.Values{"folder": {folder}, "q": {"checkout times out"}, "count": {"50"}})
	got, all := results(v), results(hub)
	k := len(got)
	if k < 1 || k >= 50 {
		t.Fatalf("search for 50: %d results, want the first that fit", k)
	}
	if !reflect.DeepEqual(got, all[:k]) {
		t.Errorf("search for 50: the results are not the hub's first %d, each whole", k)
	}
	if v["matches"] != hub["matches"] || v["with_all_words"] != hub["with_all_words"] {
		t.Errorf("search for 50: counts %v and %v, want the whole search's %v and %v",
			v["matches"], v["with_all_words"], hub["matches"], hub["with_all_words"])
	}
	if v["next_start"] != float64(k+1) || startIn(v, "start") != k+1 {
		t.Errorf("search for 50: next_start %v and cut %q, want both to name %d", v["next_start"], cutOf(v), k+1)
	}
	args["start"] = k + 1
	if next, _ := within(t, cs, "search", args); results(next)[0]["id"] != all[k]["id"] {
		t.Errorf("search from %d begins with %v, want %v", k+1, results(next)[0]["id"], all[k]["id"])
	}

	// The links of the file, page by page.
	seen := map[string]int{}
	for start, pages := 1, 0; start != 0; pages++ {
		v, _ := within(t, cs, "neighbors", map[string]any{"file": "src/cart.ts", "start": start})
		links, _ := v["links"].([]any)
		for _, l := range links {
			m, _ := l.(map[string]any)
			from, _ := m["from"].(string)
			seen[from]++
		}
		if start = startIn(v, "start"); pages > 200 {
			t.Fatal("neighbors does not come to an end")
		}
	}
	if len(seen) != 200 {
		t.Errorf("neighbors in parts: %d nodes, want 200", len(seen))
	}
	for id, n := range seen {
		if n != 1 {
			t.Errorf("neighbors in parts: %s %d times", id, n)
		}
	}
}

// Same requirements, scenario "Many sessions": 40 sessions come in parts,
// each whole, and the parts together hold each once.
func TestManySessions(t *testing.T) {
	t.Parallel()
	folder := realDir(t, t.TempDir())
	at := time.Date(2026, 12, 26, 9, 30, 0, 0, time.UTC)
	var evs []feed.Event
	for i := range 40 {
		ev := session(fmt.Sprintf("s-%d", i+1), folder)
		ev.Activity = &agentsession.Activity{Action: "Edit", Target: fmt.Sprintf("src/payments/provider-%d.ts", i+1), At: at}
		ev.StatusFacts = []agentsession.Fact{{Text: "edits the payment providers", At: at}}
		evs = append(evs, ev)
	}
	h := newHub(t, evs...)
	cs := connect(t, Config{Socket: h.sock, Folder: folder, Caller: byID("s-1")})
	var got []string
	for start, pages := 1, 0; start != 0; pages++ {
		v, _ := within(t, cs, "sessions", map[string]any{"start": start})
		got = append(got, ids(listed(t, v))...)
		if start = startIn(v, "start"); pages > 40 {
			t.Fatal("sessions does not come to an end")
		}
		if pages == 0 && start == 0 {
			t.Fatal("40 sessions fit in one answer; the test needs more")
		}
	}
	if want := ids(listed(t, h.direct(t, "/sessions", url.Values{"folder": {folder}}))); !slices.Equal(got, want) {
		t.Errorf("sessions in parts %q, want %q", got, want)
	}
}

// Same requirement, scenario "Answer within the budget": all of it, and no
// cut, up to the last byte.
func TestAnswerWithinTheBudget(t *testing.T) {
	t.Parallel()
	folder := realDir(t, t.TempDir())
	h := newHub(t, session("s-1", folder))
	id := h.seed(t, folder, map[string]any{"title": "Refunds take five days", "body": "x"})
	cs := connect(t, Config{Socket: h.sock, Folder: folder, Caller: byID("s-1")})
	v, _ := within(t, cs, "search", map[string]any{"q": []string{"refunds"}})
	if _, ok := v["cut"]; ok || len(results(v)) != 1 {
		t.Errorf("search: %v, want the one result and no cut", v)
	}
	_, short := within(t, cs, "get", map[string]any{"id": id})
	for _, want := range []int{10_000, 10_001} {
		id := h.seed(t, folder, map[string]any{"title": "Refunds take five days", "body": strings.Repeat("x", want-len(short)+1)})
		v, text := within(t, cs, "get", map[string]any{"id": id})
		if whole := len(cutOf(v)) == 0; whole != (want == 10_000) || whole && len(text) != want {
			t.Errorf("get of %d bytes: %d bytes, cut %q; want a cut only above 10,000", want, len(text), cutOf(v))
		}
	}
}

// Requirement "An answer that was cut says how to get the rest", scenario
// "Rest after a write": a note with 100 links.
func TestRestAfterAWrite(t *testing.T) {
	t.Parallel()
	folder := realDir(t, t.TempDir())
	h := newHub(t, session("s-1", folder))
	var links []map[string]any
	for i := range 100 {
		links = append(links, map[string]any{"label": "related to", "to": h.seed(t, folder, map[string]any{"title": fmt.Sprintf("Provider %d", i+1)})})
	}
	cs := connect(t, Config{Socket: h.sock, Folder: folder, Caller: byID("s-1")})
	v, _ := within(t, cs, "write", map[string]any{"title": "Every provider retries twice", "links": links})
	id := idOf(v)
	kept, _ := v["links"].([]any)
	want := fmt.Sprintf("%d more links of %s were left out to keep the answer small. Use neighbors with id %s to see them.", 100-len(kept), id, id)
	if !slices.Contains(cutOf(v), want) {
		t.Errorf("write with 100 links: cut %q, want %q", cutOf(v), want)
	}
}

// body30k is a body of 30,000 bytes in Latin, Korean and emoji.
var body30k = func() string {
	var b strings.Builder
	for b.Len() < 30_000-len("x") {
		b.WriteString("Refunds 환불은 닷새 걸립니다 😀 ")
	}
	return b.String()
}()

// Requirement "A long text comes in parts", scenario "Reading a long body",
// and requirement "An answer says who wrote each note", scenario "Part of a
// long body".
func TestReadingALongBody(t *testing.T) {
	t.Parallel()
	folder := realDir(t, t.TempDir())
	h := newHub(t, session("s-1", folder))
	id := h.seed(t, folder, map[string]any{"title": "Refunds take five days", "body": body30k})
	cs := connect(t, Config{Socket: h.sock, Folder: folder, Caller: byID("s-1")})
	var read strings.Builder
	args := map[string]any{"id": id}
	for parts := 0; ; parts++ {
		v, _ := within(t, cs, "get", args)
		n, _ := v["node"].(map[string]any)
		body, _ := n["body"].(string)
		read.WriteString(body)
		if n["provenance"] == nil || n["recorded_at"] == nil {
			t.Errorf("part %d has no provenance and recorded_at: %v", parts+1, n)
		}
		start := startIn(v, "body_start")
		if start == 0 {
			break
		}
		if parts > 30 {
			t.Fatal("the body does not come to an end")
		}
		args["body_start"] = start
	}
	if read.String() != body30k {
		t.Errorf("the parts together have %d bytes, not the stored body of %d", read.Len(), len(body30k))
	}
}

// Same requirement, and "Answers stay within 10,000 bytes": however much of
// the answer is taken by what stays, here a branch of up to 12,000 bytes, get
// shows some of the body, so that body_start gets on. It is a part of
// TestGeneratedAnswers, for the same reason to run without the race detector.
func aBodyAlwaysGoesOn(t *testing.T) {
	const step = 40 // test data: less than what the start of the body takes
	for n := 0; n <= 12_000; n += step {
		b, _ := json.Marshal(kb.GetResult{Node: kb.Node{
			ID: "note-1", Body: strings.Repeat("\U000e0041", 1000), Provenance: kb.Provenance{Branch: strings.Repeat("b", n)},
		}})
		v, err := parse(b)
		if err != nil {
			t.Fatal(err)
		}
		out, err := fit(v, "note-1")
		if err != nil {
			t.Fatal(err)
		}
		if got, err := parse(out); err != nil || len(out) > 10_000 || got.get("node").get("body").text == "" {
			t.Errorf("get with a branch of %d bytes: %d bytes (%v), want some of the body: %.300s", n, len(out), err, out)
		}
	}
}

// Same requirement, scenario "Long body in a search": the first result
// holds the start of its body, and cut names get with its id and
// body_start.
func TestLongBodyInASearch(t *testing.T) {
	t.Parallel()
	folder := realDir(t, t.TempDir())
	h := newHub(t, session("s-1", folder))
	id := h.seed(t, folder, map[string]any{"title": "Refunds take five days", "body": body30k})
	h.seed(t, folder, map[string]any{"title": "Refunds need the bank"})
	cs := connect(t, Config{Socket: h.sock, Folder: folder, Caller: byID("s-1")})
	v, _ := within(t, cs, "search", map[string]any{"q": []string{"refunds"}})
	r := results(v)
	body, _ := r[0]["body"].(string)
	if r[0]["id"] != id || body == "" || !strings.HasPrefix(body30k, body) {
		t.Errorf("search: first result %v, want %s with the start of its body", r[0]["id"], id)
	}
	if want := fmt.Sprintf("Use get with id %s and body_start %d to read on.", id, len(body)+1); !strings.Contains(strings.Join(cutOf(v), " "), want) {
		t.Errorf("search: cut %q, want it to say %q", cutOf(v), want)
	}
}

// Same requirement, scenario "Wrong place", and a place past the end.
func TestBodyStartInTheWrongPlace(t *testing.T) {
	t.Parallel()
	folder := realDir(t, t.TempDir())
	h := newHub(t, session("s-1", folder))
	id := h.seed(t, folder, map[string]any{"title": "Refunds", "body": "환불"})
	cs := connect(t, Config{Socket: h.sock, Folder: folder, Caller: byID("s-1")})
	for start, want := range map[int]string{2: "inside a character", 7: "past the end"} {
		text, isErr := call(t, cs, "get", map[string]any{"id": id, "body_start": start})
		if !isErr || !strings.Contains(text, want) {
			t.Errorf("get with body_start %d: %q (error %v), want an error that says %q", start, text, isErr, want)
		}
	}
	if v, _ := within(t, cs, "get", map[string]any{"id": id, "body_start": 4}); provenanceOf(v, "node")["body"] != "불" {
		t.Errorf("get with body_start 4: %v, want the second character", v)
	}
}

// Requirement "Answers stay within 10,000 bytes", scenario "Bytes, not
// characters", and a title of 20,000 bytes in the answers of write, get
// and search.
func TestLongTexts(t *testing.T) {
	t.Parallel()
	folder := realDir(t, t.TempDir())
	h := newHub(t, session("s-1", folder))
	id := h.seed(t, folder, map[string]any{"title": "Refunds", "body": strings.Repeat("退款需要五天", 1000)})
	cs := connect(t, Config{Socket: h.sock, Folder: folder, Caller: byID("s-1")})
	within(t, cs, "get", map[string]any{"id": id})

	title := strings.Repeat("Checkout ", 20_000/len("Checkout "))
	v, _ := within(t, cs, "write", map[string]any{"title": title})
	long := idOf(v)
	within(t, cs, "get", map[string]any{"id": long})
	within(t, cs, "search", map[string]any{"q": []string{"checkout"}})
	if c := strings.Join(cutOf(v), " "); !strings.Contains(c, "The title of "+long+" goes on for ") {
		t.Errorf("write: cut %q, want it to say how much of the title is left", c)
	}

	// A text that is an entry of a list, here a tag of 20,000 bytes.
	v, _ = within(t, cs, "write", map[string]any{"title": "Refunds", "tags": []string{"#" + strings.Repeat("refunds", 20_000/len("refunds"))}})
	tags, _ := provenanceOf(v, "node")["tags"].([]any)
	shown, _ := tags[0].(string)
	want := fmt.Sprintf("An entry in tags of %[1]s goes on for %[2]d more bytes. Use get with id %[1]s to see as much of it as fits.",
		idOf(v), 1+20_000/len("refunds")*len("refunds")-len(shown))
	if !slices.Contains(cutOf(v), want) {
		t.Errorf("write with a tag of 20,000 bytes: cut %q, want %q", cutOf(v), want)
	}
}

// Requirement "Answers stay within 10,000 bytes": an error too, also the
// SDK's, which repeats a field name of 20,000 bytes.
func TestLongError(t *testing.T) {
	cs := connect(t, Config{Folder: t.TempDir(), Caller: byID("s-1")})
	name := strings.Repeat("folder", 20_000/len("folder"))
	text, isErr := call(t, cs, "search", map[string]any{"q": []string{"refunds"}, name: "../shop"})
	if !isErr || len(text) > maxAnswer || !strings.HasPrefix(text, "validating") || !strings.HasSuffix(text, " more bytes.") {
		t.Errorf("search with a field of 20,000 bytes: %d bytes (error %v) ending %q, want an error of at most %d that says it goes on",
			len(text), isErr, text[max(0, len(text)-80):], maxAnswer)
	}
}

// An error that is too long is cut between two characters and never inside
// an escape: neither one of the tool's own nor one in the hub's or the SDK's
// words (requirement "A long text comes in parts").
func TestLongErrorKeepsEscapesWhole(t *testing.T) {
	t.Parallel()
	folder := realDir(t, t.TempDir())
	h := newHub(t, session("s-1", folder))
	cs := connect(t, Config{Socket: h.sock, Folder: folder, Caller: byID("s-1")})
	partial := regexp.MustCompile(`\\u[0-9a-f]{0,3}($|[^0-9a-f])`)
	for _, c := range []struct {
		tool string
		args map[string]any
	}{
		// The hub names the id as it was sent, so the tool writes each
		// zero-width space as \u200b.
		{"retract", map[string]any{"node": strings.Repeat("환\u200b", 2_000)}},
		// The SDK quotes the field's name, with its own \u200b.
		{"search", map[string]any{"q": []string{"refunds"}, strings.Repeat("환\u200b", 2_000): 1}},
	} {
		text, isErr := call(t, cs, c.tool, c.args)
		body, ok := strings.CutSuffix(text, text[strings.LastIndex(text, " The message goes on for "):])
		if !isErr || !ok || len(text) > maxAnswer || !utf8.ValidString(text) || !strings.Contains(body, `환\u200b`) {
			t.Fatalf("%s: %d bytes (error %v), want a cut error of at most %d", c.tool, len(text), isErr, maxAnswer)
		}
		if m := partial.FindString(body); m != "" || strings.HasSuffix(body, `\`) {
			t.Errorf("%s: the error is cut inside an escape: …%s", c.tool, body[max(0, len(body)-20):])
		}
	}
}

// Requirement "Answers stay within 10,000 bytes", scenario "Long lists in a
// result", and requirement "An answer that was cut says how to get the rest",
// scenarios "Things of a folder" and "Many tags": a note about 300 files
// with 300 tags, all that is left out reached the way cut says.
func TestLongListsAndTheirRest(t *testing.T) {
	t.Parallel()  // it makes some hundred calls
	const n = 300 // test data: the files of a folder, some 13,000 bytes
	folder := realDir(t, t.TempDir())
	h := newHub(t, session("s-1", folder))
	var files, tags []string
	for i := range n {
		files = append(files, fmt.Sprintf("src/payments/provider-%d.ts", i+1))
		tags = append(tags, fmt.Sprintf("#retries-provider-%d", i+1))
	}
	id := h.seed(t, folder, map[string]any{"title": "Every provider retries twice", "files": files, "tags": tags})
	cs := connect(t, Config{Socket: h.sock, Folder: folder, Caller: byID("s-1")})
	f := &follower{t: t, cs: cs, name: "real hub"}

	v, _ := within(t, cs, "search", map[string]any{"q": []string{"provider retries"}, "file": "src"})
	r := results(v)
	if len(r) != 1 || r[0]["id"] != id {
		t.Fatalf("search about src: results %v, want %s", r, id)
	}
	for _, c := range []struct {
		field string
		list  any
		said  string
	}{
		{"things", v["things"], "%d more things that match file or name were left out to keep the answer small. " +
			"Give more of the path or name to match fewer, or search for it with only the label thing."},
		{"about", r[0]["about"], "%d more things that " + id + " is about were left out to keep the answer small. " +
			"Use neighbors with id " + id + " and the label about to see them."},
		{"tags", r[0]["tags"], "%d more tags of " + id + " were left out to keep the answer small. Use get with id " + id + " to see them."},
	} {
		list, _ := c.list.([]any)
		if len(list) < 2 || len(list) >= n {
			t.Errorf("search about src: %d of %d in %s, want the first that fit", len(list), n, c.field)
		}
		if want := fmt.Sprintf(c.said, n-len(list)); !slices.Contains(cutOf(v), want) {
			t.Errorf("search about src: cut %q, want %q", cutOf(v), want)
		}
	}
	names := func(items []*value, name func(*value) string) []string {
		var out []string
		for _, e := range items {
			out = append(out, name(e))
		}
		return out
	}
	other := func(e *value) string { return e.get("other").get("name").text }
	if got := names(f.pages("neighbors", "links", map[string]any{"id": id, "label": "about"}, "link"), other); !slices.Equal(got, files) {
		t.Errorf("neighbors with the label about: %d files, want the note's %d", len(got), n)
	}
	things := f.pages("search", "results", map[string]any{"q": []string{"src"}, "label": []string{"thing"}}, "result")
	got := names(things, func(e *value) string { return e.get("name").text })
	slices.Sort(got)
	if want := slices.Sorted(slices.Values(files)); !slices.Equal(got, want) {
		t.Errorf("search for src with the label thing: %d things, want the %d files, each once", len(got), n)
	}
	get := map[string]any{"id": id}
	if got := names(f.pages("get", "node.tags", get, "tag"), func(e *value) string { return e.text }); !slices.Equal(got, tags) {
		t.Errorf("get in parts: %d tags, want %d", len(got), n)
	}
	if got := names(f.pages("get", "tagged", get, "record"), func(e *value) string { return e.get("tag").text }); !slices.Equal(got, tags) {
		t.Errorf("get in parts: %d records of who added a tag, want %d", len(got), n)
	}
	if v, _ := within(t, cs, "search", map[string]any{"q": []string{"provider retries"}, "file": files[0]}); len(cutOf(v)) == 0 {
		t.Errorf("search about one file: %v, want the note's lists cut", v)
	} else if things, _ := v["things"].([]any); len(things) != 1 {
		t.Errorf("search about one file: things %v, want the one", things)
	}
}

// Requirement "Answers stay within 10,000 bytes", scenario "Hidden results":
// beside the one result, the decisions that it replaced one after the other
// are left out whole, and the history view has them.
func TestHiddenResultsAreLeftOutWhole(t *testing.T) {
	t.Parallel()
	const n = 8 // test data: more bodies than fit, each well below an answer
	body := strings.Repeat("The bank needs five working days for it. ", 50)
	folder := realDir(t, t.TempDir())
	h := newHub(t, session("s-1", folder))
	var last string
	for i := range n {
		req := map[string]any{"label": "decision", "title": fmt.Sprintf("Refunds take %d days", i+1), "body": body}
		if last != "" {
			req["links"] = []map[string]any{{"label": "replaces", "to": last}}
		}
		last = h.seed(t, folder, req)
	}
	cs := connect(t, Config{Socket: h.sock, Folder: folder, Caller: byID("s-1")})
	v, _ := within(t, cs, "search", map[string]any{"q": []string{"refunds"}})
	r := results(v)
	if len(r) != 1 || r[0]["id"] != last || r[0]["body"] != body {
		t.Errorf("search: results %v, want %s with its whole body", r, last)
	}
	hidden, _ := v["hidden"].(map[string]any)
	old := results(hidden)
	if len(old) == 0 || len(old) >= n-1 {
		t.Fatalf("search: %d hidden results of %d, want the first that fit", len(old), n-1)
	}
	for _, o := range old {
		if o["body"] != body {
			t.Errorf("search: the hidden %v has %d bytes of its body, want all %d", o["id"], len(fmt.Sprint(o["body"])), len(body))
		}
	}
	want := fmt.Sprintf("%d more hidden results were left out to keep the answer small. "+
		"Search with the view history, without at, to get them as results.", n-1-len(old))
	if !slices.Equal(cutOf(v), []string{want}) {
		t.Errorf("search: cut %q, want %q", cutOf(v), want)
	}
	f := &follower{t: t, cs: cs, name: "real hub"}
	all := f.pages("search", "results", map[string]any{"q": []string{"refunds"}, "view": "history"}, "result")
	if ids := nodesIn(&value{items: all}, map[string]bool{}); len(all) != n || len(ids) < n {
		t.Errorf("search with the view history: %d results, want %d", len(all), n)
	}
}

// Requirement "Answers stay within 10,000 bytes", scenario "Saved all the
// same": a note that shares some 1,500 words with an older one is answered
// and not an error, after which an agent would write it again.
func TestWriteThatSharesManyWords(t *testing.T) {
	t.Parallel()
	var words strings.Builder
	for i := range 1500 { // test data: some 17,000 bytes of shared words
		fmt.Fprintf(&words, "provider%d ", i)
	}
	folder := realDir(t, t.TempDir())
	h := newHub(t, session("s-1", folder))
	first := h.seed(t, folder, map[string]any{"title": "Providers", "body": words.String()})
	cs := connect(t, Config{Socket: h.sock, Folder: folder, Caller: byID("s-1")})
	v, _ := within(t, cs, "write", map[string]any{"title": "Providers again", "body": words.String()})
	if idOf(v) == "" || !strings.Contains(strings.Join(cutOf(v), " "), "Use get with id "+first+" to read its text.") {
		t.Errorf("write: node %q and cut %q, want the new id and how to read %s", idOf(v), cutOf(v), first)
	}
}

// Requirement "Answers stay within 10,000 bytes", scenario "What stays":
// the words of a search stay while the result's long body is cut, and give
// way when they alone are too much.
func TestManyWordsInASearch(t *testing.T) {
	t.Parallel()
	folder := realDir(t, t.TempDir())
	h := newHub(t, session("s-1", folder))
	h.seed(t, folder, map[string]any{"title": "Refunds take five days", "body": body30k})
	cs := connect(t, Config{Socket: h.sock, Folder: folder, Caller: byID("s-1")})
	for _, c := range []struct {
		words int // test data: some 5,000 bytes of the answer, and 25,000
		whole bool
	}{{150, true}, {700, false}} {
		q := "refunds"
		for i := 1; i < c.words; i++ {
			q += fmt.Sprintf(" absent%d", i)
		}
		v, _ := within(t, cs, "search", map[string]any{"q": []string{q}})
		phrasings, _ := v["words"].([]any)
		p, _ := phrasings[0].(map[string]any)
		words, _ := p["words"].([]any)
		if len(words) == 0 || (len(words) == c.words) != c.whole || len(results(v)) != 1 {
			t.Errorf("search for %d words: %d of them and %d results, want all: %v, and the one", c.words, len(words), len(results(v)), c.whole)
		}
	}
}

// Requirement "The statement about a coming replacement stays at the top",
// scenario "Many replaced at once": get of a plan that replaces 60 decisions
// has the hub's line for each that is still in the answer.
func TestNoticeOfAPlanForMany(t *testing.T) {
	t.Parallel()
	const n = 60 // test data: some 15,000 bytes of notice
	folder := realDir(t, t.TempDir())
	h := newHub(t, session("s-1", folder))
	var links []map[string]any
	for i := range n {
		links = append(links, map[string]any{"label": "replaces", "to": h.seed(t, folder, map[string]any{"title": fmt.Sprintf("Provider %d", i+1)})})
	}
	plan := h.seed(t, folder, map[string]any{
		"title": "One provider for all", "links": links,
		"valid_from": time.Now().Add(30 * 24 * time.Hour).UTC().Format(time.RFC3339),
	})
	cs := connect(t, Config{Socket: h.sock, Folder: folder, Caller: byID("s-1")})
	v, text := within(t, cs, "get", map[string]any{"id": plan})
	notice, _ := v["notice"].(string)
	lines := strings.Split(notice, "\n")
	replaces, _ := v["replaces"].([]any)
	if !strings.HasPrefix(text, `{"notice":`) || len(lines) != len(replaces) || len(lines) < 2 || len(lines) == n {
		t.Fatalf("get: %d lines of notice for %d of %d replaced nodes, want one for each in the answer", len(lines), len(replaces), n)
	}
	for i, x := range replaces {
		node, _ := x.(map[string]any)
		if id := provenanceOf(node, "node")["id"]; !strings.HasPrefix(lines[i], fmt.Sprint(id, " ")) || !strings.HasSuffix(lines[i], ".") {
			t.Errorf("line %d of notice is %q, want the hub's line about %v", i+1, lines[i], id)
		}
	}
	f := &follower{t: t, cs: cs, name: "real hub"}
	if all := f.pages("neighbors", "links", map[string]any{"id": plan, "label": "replaces"}, "link"); len(all) != n {
		t.Errorf("neighbors with the label replaces: %d links, want %d", len(all), n)
	}
}

// Requirement "The statement about a coming replacement stays at the top",
// scenario "Cut answer": 50 results, each with a planned replacement, do
// not fit, and notice has the hub's line for each result in the answer and
// none about others.
func TestNoticeOfACutAnswer(t *testing.T) {
	t.Parallel()
	folder := realDir(t, t.TempDir())
	h := newHub(t, session("s-1", folder))
	from := time.Now().Add(30 * 24 * time.Hour).UTC().Format(time.RFC3339)
	for i := range 50 {
		old := h.seed(t, folder, map[string]any{"label": "decision", "title": fmt.Sprintf("Card payments go through provider %d", i+1)})
		h.seed(t, folder, map[string]any{
			"label": "decision", "title": fmt.Sprintf("Move to Adyen account %d", i+1),
			"links": []map[string]any{{"label": "replaces", "to": old}}, "valid_from": from,
		})
	}
	cs := connect(t, Config{Socket: h.sock, Folder: folder, Caller: byID("s-1")})
	v, text := within(t, cs, "search", map[string]any{"q": []string{"card payments"}, "count": 50})
	if !strings.HasPrefix(text, `{"notice":`) {
		t.Fatalf("search: %.80s…, want it to start with notice", text)
	}
	r := results(v)
	if len(r) == 0 || len(r) == 50 {
		t.Fatalf("search: %d results, want the first that fit", len(r))
	}
	notice, _ := v["notice"].(string)
	lines := strings.Split(notice, "\n")
	if len(lines) != len(r) {
		t.Errorf("notice has %d lines for %d results", len(lines), len(r))
	}
	for i, res := range r {
		id, _ := res["id"].(string)
		if i < len(lines) && !strings.HasPrefix(lines[i], id+" ") {
			t.Errorf("line %d of notice is %q, want the hub's line about %s", i+1, lines[i], id)
		}
	}
}
