package mcp

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net"
	"net/http"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/kb"
)

// This file makes random answers of the hub for each tool and checks what
// the tool makes of them (requirements "Answers stay within 10,000 bytes",
// "An answer that was cut says how to get the rest", "A long text comes in
// parts" and "An answer says who wrote each note"). The answers are filled
// by reflection from the hub's own types, so a field that is added to one of
// them is in the test at once, and a new list fails it until rests in
// budget.go or noCallFor below says what an agent can do about its rest.

// How many answers are made and how large, as test data (ADR 0001): sizes
// from nothing to some five times maxAnswer, in a few seconds for all tools.
// The shapes with one long place take each place of a tool's answer once and
// follow every sentence of cut, so that each kind of sentence is followed.
// The others make genSeeds random answers and follow some sentences of each,
// because following takes far more calls than the rest.
const (
	genSeeds   = 2      // answers of each shape for each tool
	followSome = 2      // sentences followed in an answer of genSeeds
	fewItems   = 3      // a list that nobody has to cut
	usualItems = 9      // near the hub's default of 10 results
	manyItems  = 15     // too many when every list has them
	longItems  = 200    // too many even when it is the one long list, as the files of a folder
	largeItems = 50     // the same for items with more than a few fields
	mostItems  = 300    // in all lists of one answer, because lists hold lists
	mostBytes  = 25_000 // in all texts of one answer; after that they have fullText
	shortText  = 20     // bytes, as a title or a name may have
	usualText  = 200    // bytes, a short body
	fullText   = 300    // bytes: too long for every text of an answer to have it
	entryText  = 60     // bytes: longItems entries of them do not fit
	largeText  = 3_000  // bytes: fits alone, but not a few of them
	hugeText   = 12_000 // bytes: more than an answer holds
	mostPages  = 1_000  // calls after which following cut does not come to an end
)

// shape says how many items a list and how many bytes a text of a
// generated answer has, by its path in the answer.
type shape struct {
	name string
	list func(g *gen, path string) int
	text func(g *gen, path string) int
}

func upTo(n int) func(*gen, string) int { return func(g *gen, _ string) int { return g.r.IntN(n + 1) } }

// onePlace is n for one place of the answer and, for a list, for the texts
// of its items, and else up to few, but at least 1 for the lists that hold
// the place.
func onePlace(n, few int) func(*gen, string) int {
	return func(g *gen, path string) int {
		switch {
		case path == g.place || strings.HasPrefix(path, g.place+".") && !strings.Contains(path[len(g.place)+1:], "."):
			return n
		case strings.HasPrefix(g.place, path+"."):
			return 1 + g.r.IntN(few)
		}
		return g.r.IntN(few + 1)
	}
}

// ordinary is n where nothing has to stay, and few else, so that what stays
// fits beside it.
func ordinary(n, few int) func(*gen, string) int {
	return func(g *gen, path string) int {
		for _, k := range strings.Split(path, ".") {
			if mustStay[k] {
				return g.r.IntN(few + 1)
			}
		}
		return n
	}
}

var shapes = []shape{
	{"tiny", upTo(1), upTo(shortText)},
	{"usual", upTo(fewItems), upTo(usualText)},
	{"near the limit", upTo(usualItems), upTo(usualText)},
	{"one long list", func(g *gen, path string) int {
		if path != g.place && !strings.HasPrefix(g.place, path+".") {
			return g.r.IntN(fewItems + 1) // a list in an item of the long one
		}
		return onePlace(longItems, fewItems)(g, path)
	}, onePlace(entryText, shortText)},
	{"one long text", onePlace(1, fewItems), onePlace(hugeText, shortText)},
	{"one giant item", func(g *gen, path string) int {
		if g.count[path]++; g.count[path] == 1 {
			return manyItems
		}
		return g.r.IntN(fewItems + 1)
	}, func(g *gen, path string) int {
		if g.count[path]++; g.count[path] == 1 {
			return largeText
		}
		return g.r.IntN(shortText + 1)
	}},
	{"every list long", ordinary(manyItems, fewItems), upTo(shortText)},
	{"every text long", upTo(usualItems), ordinary(largeText, shortText)},
	{"some texts long", upTo(usualItems), func(g *gen, path string) int {
		if g.r.IntN(manyItems) == 0 {
			return hugeText
		}
		return ordinary(g.r.IntN(fullText), shortText)(g, path)
	}},
	{"empty lists, long texts", ordinary(0, 1), ordinary(hugeText, shortText)},
	{"everything long", func(*gen, string) int { return manyItems }, func(*gen, string) int { return largeText }},
	// Every field of every type is there and too long, also who wrote
	// something: what is left with one item of each list has to fit.
	{"every field full", func(*gen, string) int { return 2 }, func(*gen, string) int { return fullText }},
}

// gen fills the hub's types with random values.
type gen struct {
	r     *rand.Rand
	shape shape
	place string // of the long list or text of oneOf
	count map[string]int
	all   bool // set every pointer, else about half
	items int  // made so far, in all lists
	bytes int  // made so far, in all texts
	ids   int
}

// fixed are the words that the hub takes from a list of its own.
var fixed = map[string][]string{
	"status": {kb.Active, kb.Superseded, kb.Retracted}, "label": {kb.Decision, kb.Note, kb.Contradicts, kb.DependsOn},
	"found": {kb.FoundWhole, kb.FoundBeginning, kb.FoundNone}, "source": {"agent", "import"},
	"reason": {kb.Superseded, kb.NotYetValid}, "schema": {feed.Schema}, "type": {feed.TypeSnapshot},
	"links": {kb.DependsOn, kb.Contradicts, kb.RelatedTo}, // the labels of a similar node's links
}

// tooShort are the places that cannot be long alone: the hub makes notice
// from the titles, as the test does, and a link has one of five labels.
var tooShort = map[string]bool{"notice": true, "similar.nodes.links": true}

const someTime = "2026-12-26T09:30:00Z"

func (g *gen) id() string {
	g.ids++
	return fmt.Sprintf("note-%d", g.ids)
}

// alphabets are what texts are made of: one byte and up to four for a
// character, characters that JSON or the tool escapes, and several scripts.
var alphabets = [][]rune{
	[]rune("abcdefghijklmnopqrstuvwxyz     "),
	[]rune("환불은 닷새 걸립니다"),
	[]rune("退款需要五天"),
	[]rune("😀🚀👩‍💻"),
	[]rune("\"\\\n\t\r<>&"),
	{0x200b, 0xe0041, 0x1, 0x2028, 'a', 'b'},
}

// newText is a text of n bytes, or up to three fewer where a character does
// not fit in.
func (g *gen) newText(n int) string {
	var b strings.Builder
	a := alphabets[g.r.IntN(len(alphabets))]
	for {
		if g.r.IntN(usualText) == 0 {
			a = alphabets[g.r.IntN(len(alphabets))]
		}
		c := string(a[g.r.IntN(len(a))])
		if b.Len()+len(c) > n {
			return b.String()
		}
		b.WriteString(c)
	}
}

// fill gives v, the field at path, a random value.
func (g *gen) fill(v reflect.Value, path string) {
	key := path[strings.LastIndex(path, ".")+1:]
	switch v.Kind() {
	case reflect.Struct:
		if v.Type() == reflect.TypeFor[time.Time]() {
			v.Set(reflect.ValueOf(time.Date(2026, 12, 26, 9, 30, 0, 0, time.UTC)))
			return
		}
		for i := range v.NumField() {
			f := v.Type().Field(i)
			name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
			switch {
			case f.Anonymous:
				g.fill(v.Field(i), path)
			case f.IsExported():
				g.fill(v.Field(i), strings.TrimPrefix(path+"."+name, "."))
			}
		}
	case reflect.Pointer:
		if g.all || g.r.IntN(2) == 0 {
			v.Set(reflect.New(v.Type().Elem()))
			g.fill(v.Elem(), path)
		}
	case reflect.Slice:
		n := g.shape.list(g, path)
		if e := v.Type().Elem(); n == longItems && e.Kind() == reflect.Struct && len(reflect.VisibleFields(e)) > fewItems {
			n = largeItems
		}
		v.Set(reflect.MakeSlice(v.Type(), 0, n))
		for i := 0; i < n && (i == 0 || g.items < mostItems); i++ {
			g.items++
			e := reflect.New(v.Type().Elem()).Elem()
			g.fill(e, path)
			v.Set(reflect.Append(v, e))
		}
	case reflect.String:
		v.SetString(g.stringAt(path, key))
	case reflect.Int:
		v.SetInt(int64(g.r.IntN(longItems)))
	case reflect.Bool:
		v.SetBool(g.r.IntN(2) == 0)
	case reflect.Map: // raw of a session, which the tool drops
	default:
		panic("the hub answers with a " + v.Kind().String() + " at " + path)
	}
}

func (g *gen) stringAt(path, key string) string {
	switch {
	case key == "id" || key == "to" || key == "node" || strings.HasSuffix(path, "link.from") || strings.HasSuffix(path, "links.from"):
		return g.id()
	case key == "session_id":
		return "s-" + g.id()
	case key == "at" || key == "from" || strings.HasSuffix(key, "_at") || strings.HasPrefix(key, "valid_"):
		return someTime
	case len(fixed[key]) > 0:
		return fixed[key][g.r.IntN(len(fixed[key]))]
	}
	s := g.newText(min(g.shape.text(g, path), max(fullText, mostBytes-g.bytes)))
	g.bytes += len(s)
	return s
}

// lineOf is a line of the hub's notice about the node id that starts later
// and replaces r.
func lineOf(id, title string, r kb.Replacement) string {
	return fmt.Sprintf("%s %q is replaced by %s %q on %s.", r.Node.ID, r.Node.Title, id, title, r.From)
}

// places are the paths of the lists or of the free texts of an answer.
func places(t reflect.Type, path string, lists bool) []string {
	switch t.Kind() {
	case reflect.Pointer:
		return places(t.Elem(), path, lists)
	case reflect.Slice:
		in := places(t.Elem(), path, lists)
		if lists {
			return append([]string{path}, in...)
		}
		return in
	case reflect.String:
		g := gen{r: rand.New(rand.NewPCG(1, 1)), shape: shape{text: func(*gen, string) int { return hugeText }}}
		if !lists && len(g.stringAt(path, path[strings.LastIndex(path, ".")+1:])) > usualText {
			return []string{path}
		}
	case reflect.Struct:
		var out []string
		for i := range t.NumField() {
			f := t.Field(i)
			name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
			switch {
			case f.Anonymous:
				out = append(out, places(f.Type, path, lists)...)
			case f.IsExported():
				out = append(out, places(f.Type, strings.TrimPrefix(path+"."+name, "."), lists)...)
			}
		}
		return out
	}
	return nil
}

// madeHub answers every call from one generated answer: with it, with the
// parts of a search that count, start, the view and the label ask for, and
// with the nodes, links and tags that it names. So a test can follow what
// cut says and compare all that it gets with all that there is.
type madeHub struct {
	path   string // the call that answer answers
	answer any
	nodes  map[string]*madeNode
}

type madeNode struct {
	node  kb.Node
	links []kb.Edge
}

func (h *madeHub) node(id string) *madeNode {
	if h.nodes[id] == nil {
		h.nodes[id] = &madeNode{node: kb.Node{ID: id, Label: kb.Note, Tags: []string{}, Status: kb.Active}}
	}
	return h.nodes[id]
}

// learn keeps every node that v, the generated answer, names, with its
// texts, its tags and its links.
func (h *madeHub) learn(v *value) {
	if v.kind == '{' {
		if id := nodeID(v); id != "" {
			n := h.node(id)
			for i, k := range v.keys {
				h.learnField(n, id, k, v.vals[i])
			}
		}
	}
	for _, e := range slices.Concat(v.vals, v.items) {
		h.learn(e)
	}
}

func (h *madeHub) learnField(n *madeNode, id, key string, e *value) {
	switch key {
	case "title":
		n.node.Title = e.text
	case "name":
		n.node.Name = e.text
	case "body":
		n.node.Body = e.text
	case "repository":
		n.node.Repository = e.text
	case "tags":
		for _, t := range e.items {
			if tag := t.get("tag"); tag != nil {
				t = tag
			}
			n.node.Tags = append(n.node.Tags, t.text)
		}
	}
	label := map[string]string{
		"about": kb.About, "contradicted_by": kb.Contradicts, "replaces": kb.Replaces, "closed": kb.Replaces,
		"reopened": kb.Replaces, "dependents": kb.DependsOn, "links": kb.RelatedTo,
	}[key]
	if label == "" {
		return
	}
	for _, l := range e.items {
		link := kb.Edge{Link: kb.Link{From: id, Label: label}, Other: kb.Summary{ID: otherEnd(l)}}
		if l.kind == '"' {
			link.Label = l.text // a similar node names only the label of a link
		}
		n.links = append(n.links, link)
	}
}

// otherEnd is the id of the node that the item l of a list of nodes or links
// is about.
func otherEnd(l *value) string {
	if o := l.get("other"); o != nil {
		l = o
	}
	return nodeID(l)
}

func (h *madeHub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var v any
	switch s, ok := h.answer.(*kb.SearchResult); {
	case ok && r.URL.Path == h.path:
		count, _ := strconv.Atoi(q.Get("count"))
		start, _ := strconv.Atoi(q.Get("start"))
		v = searchOf(s, q.Get("view"), q.Get("label"), start, count)
	case r.URL.Path == h.path && (q.Get("id") == "" || q.Get("id") == asked):
		v = h.answer
	case r.URL.Path == "/sessions":
		v = map[string]any{"sessions": []feed.Event{{SessionID: "s-1", Agent: "claude-code"}}}
	case r.URL.Path == "/kb/node":
		n := h.node(q.Get("id"))
		res := kb.GetResult{Node: n.node}
		for _, t := range n.node.Tags {
			res.Tagged = append(res.Tagged, kb.TagRecord{Tag: t})
		}
		v = res
	case r.URL.Path == "/kb/neighbors":
		res := kb.NeighborsResult{Node: kb.Summary{ID: q.Get("id")}, Links: []kb.Edge{}}
		for _, l := range h.node(q.Get("id")).links {
			if q.Get("label") == "" || q.Get("label") == l.Label {
				res.Links = append(res.Links, l)
			}
		}
		v = res
	}
	_ = json.NewEncoder(w).Encode(v)
}

// asked is the id with which the test asks for the generated answer.
const asked = "note-asked"

// searchOf is the search s with count results from start on, as the hub
// pages it: count limits the hidden nodes too, the history view has them
// all as results, and next_start, next and notice are about what is in the
// answer.
func searchOf(s *kb.SearchResult, view, label string, start, count int) kb.SearchResult {
	res := *s
	all := s.Results
	switch {
	case label == kb.Thing:
		all = nil
		for _, th := range s.Things {
			all = append(all, kb.Result{ID: th.ID, Label: kb.Thing, Name: th.Name})
		}
		res.Hidden, res.Things = kb.HiddenList{Results: []kb.HiddenResult{}}, nil
	case view == kb.ViewHistory:
		all = slices.Clone(all)
		for _, n := range s.Hidden.Results {
			all = append(all, n.Result)
		}
		res.Hidden = kb.HiddenList{Results: []kb.HiddenResult{}}
	}
	if count == 0 {
		count = 10
	}
	from := min(max(start, 1)-1, len(all))
	to := min(from+count, len(all))
	res.Matches, res.Results = len(all), append([]kb.Result{}, all[from:to]...)
	res.Hidden.Results = res.Hidden.Results[:min(count, len(res.Hidden.Results))]
	res.NextStart, res.Next = 0, append([]string{}, s.Next...)
	if to < len(all) {
		res.NextStart = to + 1
		res.Next = append(res.Next, fmt.Sprintf("%d more nodes match; ask again with start %d to get them.", len(all)-to, to+1))
	}
	lines := []string{}
	line := func(r kb.Result) {
		for _, x := range r.Replaces {
			if x.Node != nil {
				lines = append(lines, lineOf(r.ID, r.Title, x))
			}
		}
	}
	for _, r := range res.Results {
		line(r)
	}
	for _, r := range res.Hidden.Results {
		line(r.Result)
	}
	res.Notice = strings.Join(lines, "\n")
	return res
}

// madeCase is a tool with the call of the hub it makes, the type of the
// hub's answer, and what the test calls it with.
type madeCase struct {
	tool, path string
	answer     any
	args       map[string]any
}

var madeCases = []madeCase{
	{"sessions", "/sessions", struct {
		Sessions []feed.Event `json:"sessions"`
	}{}, map[string]any{}},
	{"search", "/kb/search", kb.SearchResult{}, map[string]any{"q": []string{"refunds"}, "file": "src", "count": longItems}},
	{"get", "/kb/node", kb.GetResult{}, map[string]any{"id": asked}},
	{"neighbors", "/kb/neighbors", kb.NeighborsResult{}, map[string]any{"id": asked}},
	{"write", "/kb/write", kb.WriteResult{}, map[string]any{"title": "Refunds"}},
	{"link", "/kb/link", kb.LinkResult{}, map[string]any{"from": "note-1", "to": "note-2"}},
	{"tag", "/kb/tag", kb.TagResult{}, map[string]any{"node": "note-1", "tags": []string{"#refunds"}}},
	{"supersede", "/kb/supersede", kb.Closed{}, map[string]any{"old": "note-1", "new": "note-2"}},
	{"retract", "/kb/retract", kb.Closed{}, map[string]any{"node": "note-1"}},
}

// Requirements "Answers stay within 10,000 bytes", scenario "Any answer",
// and "An answer that was cut says how to get the rest", scenario "Following
// every sentence".
//
// With the race detector it takes some thirty times as long (issue #127), so
// there it starts itself in a build without it. It is about what one call
// answers; the other tests run the same code beside one another with the
// detector, and so find its data races.
func TestGeneratedAnswers(t *testing.T) {
	t.Parallel()
	info, _ := debug.ReadBuildInfo()
	if slices.Contains(info.Settings, debug.BuildSetting{Key: "-race", Value: "true"}) {
		out, err := exec.Command("go", "test", "-race=false", "-vet=off", "-count=1", "-run=^"+t.Name()+"$", ".").CombinedOutput()
		if err != nil {
			t.Errorf("%v\n%s", err, out)
		}
		return
	}
	t.Run("a body always goes on", aBodyAlwaysGoesOn)
	for _, c := range madeCases {
		for _, s := range shapes {
			t.Run(c.tool+"/"+s.name, func(t *testing.T) {
				t.Parallel()
				typ := reflect.TypeOf(c.answer)
				where := make([]string, genSeeds)
				one := strings.HasPrefix(s.name, "one long")
				if one {
					seen := map[string]bool{}
					where = slices.DeleteFunc(places(typ, "", s.name == "one long list"), func(p string) bool {
						// The text of a field in several objects of a kind, such
						// as provenance.agent, is tried in the first.
						k := strings.Split(p, ".")
						field := strings.Join(k[max(0, len(k)-2):], ".")
						again := s.name == "one long text" && seen[field]
						seen[field] = true
						return again || tooShort[p]
					})
				}
				h := &madeHub{path: c.path}
				sock := filepath.Join(t.TempDir(), "hub.sock")
				ln, err := net.Listen("unix", sock)
				if err != nil {
					t.Fatal(err)
				}
				srv := &http.Server{Handler: h}
				go func() { _ = srv.Serve(ln) }()
				t.Cleanup(func() { _ = srv.Close() })
				cs := connect(t, Config{Socket: sock, Folder: "/home/ana/shop", Caller: byID("s-1")})
				for seed, place := range where {
					g := &gen{
						r: rand.New(rand.NewPCG(uint64(seed), 7)), shape: s, place: place,
						count: map[string]int{}, all: one || s.name == "every field full" || seed%2 == 0,
					}
					v := reflect.New(typ)
					g.fill(v.Elem(), "")
					switch v := v.Interface().(type) {
					case *kb.GetResult:
						v.Node.ID, v.Notice = asked, ""
						for _, r := range v.Replaces {
							if r.Node != nil {
								v.Notice += "\n" + lineOf(asked, v.Node.Title, r)
							}
						}
						v.Notice = strings.TrimPrefix(v.Notice, "\n")
					case *kb.NeighborsResult:
						v.Node.ID = asked
					}
					follow := func(int, int) bool { return true }
					if !one {
						// Two neighbours, elsewhere with each seed.
						follow = func(i, n int) bool { return (i+seed*n/genSeeds)%n < followSome }
					}
					h.answer, h.nodes = v.Interface(), map[string]*madeNode{}
					f := &follower{t: t, c: c, cs: cs, name: fmt.Sprintf("seed %d %s", seed, place)}
					f.check(h, follow)
					if one && !slices.ContainsFunc(f.cuts, func(c cutAt) bool { return c.path == place }) {
						f.errorf("nothing of %s was left out, so the test does not try it", place)
					}
				}
			})
		}
	}
}

// check calls the tool on the hub h and checks what it gets. follow says
// whether to follow the sentence i of n in cut.
func (f *follower) check(h *madeHub, follow func(i, n int) bool) {
	f.t.Helper()
	b, err := json.Marshal(h.answer)
	if err != nil {
		f.t.Fatal(err)
	}
	full, err := parse(b)
	if err != nil {
		f.t.Fatal(err)
	}
	h.learn(full)
	got := f.call(f.c.tool, f.c.args)
	if got == nil {
		return
	}
	if s, ok := h.answer.(*kb.SearchResult); ok {
		// What the hub answers to the call, with next_start and next as they
		// are right for the results that the tool shows of it.
		first := searchOf(s, "", "", 0, longItems)
		if n := len(got.get("results").items); n < len(first.Results) {
			again := searchOf(s, "", "", 0, max(n, 1))
			first.Next, first.NextStart = again.Next, again.NextStart
		}
		b, _ = json.Marshal(first)
		full, _ = parse(b)
	} else if evs := full.get("sessions"); evs != nil {
		for _, ev := range evs.items {
			ev.drop("raw")
		}
	}
	f.least = leastOf(full)
	f.keepAll = f.least <= maxAnswer
	fits := len(full.encode()) <= maxAnswer
	f.checkNotice(got, full)
	f.compare(got, full, cutAt{}, false)
	f.checkCut(got, fits, follow)
}
