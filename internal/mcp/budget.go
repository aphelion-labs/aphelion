package mcp

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// maxAnswer is the most bytes of UTF-8 that an answer has, an error too, as
// the agent receives it: under Claude Code's warning above 10,000 tokens,
// which 10,000 bytes stayed below for every text measured (owner, issue #7,
// 2026-12-26; design.md, D4; draft ADR 0048; requirement "Answers stay
// within 10,000 bytes").
const maxAnswer = 10_000

// errTooLarge is an answer that stays too large with every list at one item
// and every text cut to nothing. The hub has none: one has so few fields that
// they fit, which TestGeneratedAnswers checks with every field of every
// answer.
const errTooLarge = told("aphelion cannot make this answer small enough to show.")

// fitErrors makes the text of each error of a tool tidy and cuts it to at
// most maxAnswer bytes, those of the SDK about invalid arguments too, which
// can repeat what the agent sent (requirements "Answers stay within 10,000
// bytes" and "Text in an answer is tidy").
func fitErrors(next sdk.MethodHandler) sdk.MethodHandler {
	return func(ctx context.Context, method string, req sdk.Request) (sdk.Result, error) {
		res, err := next(ctx, method, req)
		if r, ok := res.(*sdk.CallToolResult); ok && r.IsError {
			for _, c := range r.Content {
				if t, ok := c.(*sdk.TextContent); ok {
					t.Text = fitError(t.Text)
				}
			}
		}
		return res, err
	}
}

// partEscape is an escape at the end of a text that goes on after it, such
// as one that strconv.Quote wrote into a message: \u and up to three hex
// digits, \U and up to seven, or \x and up to one.
var partEscape = regexp.MustCompile(`\\(?:u[0-9a-fA-F]{0,3}|U[0-9a-fA-F]{0,7}|x[0-9a-fA-F]?)$`)

// fitError is the error s, tidy, within maxAnswer bytes: its start, cut
// between two characters and never inside an escape, and how many bytes of
// s were left out.
func fitError(s string) string {
	if t := tidyError(s); len(t) <= maxAnswer {
		return t
	}
	const more = " The message goes on for %d more bytes."
	room := maxAnswer - len(fmt.Sprintf(more, len(s)))
	var b strings.Builder
	kept := 0 // bytes of s in b
	for kept < len(s) {
		_, size := utf8.DecodeRuneInString(s[kept:])
		part := tidyError(s[kept : kept+size])
		if b.Len()+len(part) > room {
			break
		}
		b.WriteString(part)
		kept += size
	}
	out := b.String()
	if m := partEscape.FindStringIndex(out); m != nil {
		kept -= len(out) - m[0] // the escape is text of s, a byte for each byte
		out = out[:m[0]]
	}
	return out + fmt.Sprintf(more, len(s)-kept)
}

// part is a list or a text of an answer, which can be shown in part.
type part struct {
	*value
	owner *value // the object that holds it
	of    string // the field that holds owner, "" for the answer itself
	key   string // the field of owner that holds it
	entry bool   // a text that is an entry of the list in key
	kept  bool   // whole while anything else can be shortened
}

// kept are the fields that stay whole while anything else can be shortened:
// what the hub says to the agent, which node or session something is, and
// who wrote it when (design.md, D4, "What stays"; requirements "The
// statement about a coming replacement stays at the top" and "An answer says
// who wrote each note").
var kept = map[string]bool{
	"notice": true, "words": true, "next": true, "id": true, "session_id": true,
	"written_by": true, "provenance": true, "recorded_at": true,
}

// each calls do for every list and text in v, in the order of the answer, a
// list before what is in it; of a list only for the items shown, if shown is
// set. p is what holds v.
func each(v *value, p part, shown bool, do func(part)) {
	p.value = v
	switch v.kind {
	case '{':
		for i, k := range v.keys {
			each(v.vals[i], part{owner: v, of: p.key, key: k, kept: p.kept || kept[k]}, shown, do)
		}
	case '[':
		do(p)
		items := v.items
		if shown {
			items = items[:v.shown]
		}
		p.entry = true
		for _, e := range items {
			each(e, p, shown, do)
		}
	case '"':
		do(p)
	}
}

// fitting is an answer while it is made to fit into maxAnswer.
type fitting struct {
	root *value
	self string // the node that the answer shows with everything, "" for none

	notice *value          // the hub's notice, nil when there is none
	lines  []string        // its lines
	nodes  map[string]bool // the ids in the answer before anything was left out
}

// fit returns v as an answer of at most maxAnswer bytes, with a sentence in
// cut for each list and text that it holds in part. One rule fits every
// answer, whatever fields it has (design.md, D4; requirement "Answers stay
// within 10,000 bytes"): whole items first, from the end of the longest
// list, then texts, and what stays whole only if nothing else is enough.
// self is the node that the answer shows with everything, as get does.
func fit(v *value, self string) ([]byte, error) {
	f := &fitting{root: v, self: self}
	if b := f.encode(); len(b) <= maxAnswer {
		return b, nil
	}
	if f.notice = v.get("notice"); f.notice != nil {
		f.lines = strings.Split(f.notice.text, "\n")
		f.nodes = f.ids(false)
	}
	each(v, part{}, false, func(p part) {
		s, how := f.say(p)
		p.says = escapedLen(s+" "+how) + len(`"",`)
	})
	for _, all := range []bool{false, true} {
		if f.shorten(all) {
			return f.encode(), nil
		}
	}
	return nil, errTooLarge
}

// shorten shortens the lists and texts of the answer until it fits, and
// reports whether it does. What stays whole it touches only if all is set.
func (f *fitting) shorten(all bool) bool {
	var lists, texts []part
	each(f.root, part{}, false, func(p part) {
		switch {
		case p.kept && !all:
		case p.kind == '[':
			lists = append(lists, p)
		default:
			texts = append(texts, p)
		}
	})
	// A text that does not fit even beside the least of everything else is
	// cut in any case. So its start is all that counts for the lists, and it
	// pushes no other item out.
	showStart(texts)
	f.root.measure()
	f.showItems(lists, 0)
	showStart(texts)
	least := len(f.encode())
	var long []part
	for _, t := range texts {
		if t.long = t.keep < len(t.text) && least-t.says+escapedLen(t.text[t.keep:]) > maxAnswer; t.long {
			long = append(long, t)
		} else {
			t.keep = len(t.text)
		}
	}
	f.root.measure()
	items := most(func(n int) bool {
		f.showItems(lists, n)
		showStart(long)
		return len(f.encode()) <= maxAnswer
	})
	// If one item of each list is too much, every text gives, else only the
	// long ones.
	f.showItems(lists, items)
	var give []part
	each(f.root, part{}, true, func(p part) {
		if p.kind == '"' && (all || !p.kept) && (items < 0 || p.long) {
			give = append(give, p)
		}
	})
	n := most(func(n int) bool {
		showBytes(give, n)
		return len(f.encode()) <= maxAnswer
	})
	if n < 0 {
		showStart(give)
		return items >= 0
	}
	showBytes(give, n)
	return true
}

// most is the largest n up to maxAnswer for which fits holds, or -1. fits
// holds for every n below one for which it holds, but for the few bytes by
// which the numbers in cut differ in length; it held for the n returned.
func most(fits func(n int) bool) int {
	return sort.Search(maxAnswer+1, func(n int) bool { return !fits(n) }) - 1
}

// showItems shows of each list the first items that take at most n bytes
// together, so the longest list loses the most, but always one, so that the
// agent gets on. The items of a list in an item count for that list alone. A
// list stays whole when saying what is left out would take more.
func (f *fitting) showItems(lists []part, n int) {
	for _, l := range lists {
		size, left := 0, 0
		l.shown = 0
		for l.shown < len(l.items) && (l.shown == 0 || size+l.items[l.shown].own <= n) {
			size += l.items[l.shown].own
			l.shown++
		}
		for i := l.shown; i < len(l.items) && left <= l.says; i++ {
			left += l.items[i].whole
		}
		if left <= l.says {
			l.shown = len(l.items)
		}
	}
	f.follow()
}

// showStart shows of each text as much as saying that it goes on takes.
func showStart(texts []part) {
	for _, t := range texts {
		t.showText(t.says)
	}
}

// showBytes shows of each text at most n bytes of JSON.
func showBytes(texts []part, n int) {
	for _, t := range texts {
		t.showText(n)
	}
}

// showText shows of a text at most n bytes of JSON, cut between two
// characters (requirement "A long text comes in parts"), and all of it when
// saying what is left out would take more.
func (v *value) showText(n int) {
	size, left := 0, 0
	v.keep = 0
	for i, r := range v.text {
		if size += escapedRuneLen(r); size > n {
			break
		}
		v.keep = i + utf8.RuneLen(r)
	}
	for _, r := range v.text[v.keep:] {
		if left += escapedRuneLen(r); left > v.says {
			return
		}
	}
	v.keep = len(v.text)
}

// follow keeps of notice the lines about nodes that are still in the answer.
// The hub writes one line for each replacement, which begins with the id of
// the node that is replaced (requirement "The statement about a coming
// replacement stays at the top").
func (f *fitting) follow() {
	if f.notice == nil {
		return
	}
	shown := f.ids(true)
	var lines []string
	for _, l := range f.lines {
		if id, _, _ := strings.Cut(l, " "); shown[id] || !f.nodes[id] {
			lines = append(lines, l)
		}
	}
	f.notice.text = strings.Join(lines, "\n")
	f.notice.keep, f.notice.gone = len(f.notice.text), len(lines) == 0
}

// ids is the ids of the nodes in the answer, only of those shown if shown is
// set.
func (f *fitting) ids(shown bool) map[string]bool {
	out := map[string]bool{}
	each(f.root, part{}, shown, func(p part) {
		if p.key == "id" {
			out[p.text] = true
		}
	})
	return out
}

// noCall is the last sentence of cut when one before it names no call.
const noCall = "Where no call is named here, none shows the rest."

// encode is the answer as it is shown now, followed by the field cut when
// something was left out (design.md, D4), or more than maxAnswer bytes when
// it is larger.
func (f *fitting) encode() []byte {
	b := f.root.encode()
	if len(b) > maxAnswer {
		return b
	}
	cut := &value{kind: '['}
	say := func(s string) {
		cut.items = append(cut.items, &value{kind: '"', text: s, keep: len(s)})
		cut.shown++
	}
	unnamed := false
	each(f.root, part{}, true, func(p part) {
		if p.shown+p.keep == len(p.items)+len(p.text) && p.more == 0 {
			return
		}
		s, how := f.say(p)
		if how == "" {
			unnamed = true
		} else {
			s += " " + how
		}
		say(s)
	})
	if unnamed {
		say(noCall)
	}
	if cut.shown == 0 {
		return b
	}
	return fmt.Appendf(b[:len(b)-len("}")], `,"cut":%s}`, cut.encode())
}

// rest is what cut says about a list from which items were left out: one or
// many of them, and which call gets them or what else to do. Each may hold
// the id of the owner's node as %[1]s, and how the pronoun as %[2]s.
type rest struct{ one, many, how string }

// rests is what cut says about each list of the hub's answers that the tool
// does not go on in itself (value.page), by its field, and with the field of
// its owner before it where that makes a difference (design.md, D4, "Where
// the rest is"). A list that is not here is cut like every other, and cut
// then says that no call shows the rest.
var rests = map[string]rest{
	"hidden.results": {"hidden result", "hidden results", "Search with the view history, without at, to get %[2]s as results."},
	"things": {
		"thing that matches file or name", "things that match file or name",
		"Give more of the path or name to match fewer, or search for it with only the label thing.",
	},
	"about":           {"thing that %[1]s is about", "things that %[1]s is about", "Use neighbors with id %[1]s and the label about to see %[2]s."},
	"contradicted_by": {"node that contradicts %[1]s", "nodes that contradict %[1]s", "Use neighbors with id %[1]s and the label contradicts to see %[2]s."},
	"replaces":        {"node that %[1]s replaces", "nodes that %[1]s replaces", "Use neighbors with id %[1]s and the label replaces to see %[2]s."},
	"missing":         {"word that %[1]s does not hold", "words that %[1]s does not hold", "Search with fewer words to see %[2]s."},
	"words":           {"word of the search", "words of the search", "Search with fewer words to see how each was found."},
	"as":              {"word found in place of one of yours", "words found in place of one of yours", "Search with a longer word to find fewer."},
	"tags":            {"tag of %[1]s", "tags of %[1]s", "Use get with id %[1]s to see %[2]s."},
	"links":           {"link of %[1]s", "links of %[1]s", "Use neighbors with id %[1]s to see %[2]s."},
	"closed":          {"node that %[1]s closed", "nodes that %[1]s closed", "Use neighbors with id %[1]s and the label replaces to see %[2]s."},
	"dependents":      {"node that depends on %[1]s", "nodes that depend on %[1]s", "Use neighbors with id %[1]s and the label depends on to see %[2]s."},
	"reopened":        {"node that is in force again", "nodes that are in force again", "Use neighbors with id %[1]s and the label replaces to see %[2]s."},
	"similar.nodes":   {"similar decision or note", "similar decisions and notes", "Use search with words of the title to find %[2]s."},
	"similar.names":   {"similar name", "similar names", "Use search with words of the name and the label thing to find %[2]s."},
	"similar.tags":    {"similar tag", "similar tags", "Use search with words of the tag to find what has %[2]s."},
	"shared":          {"word that %[1]s shares", "words that %[1]s shares", "Use get with id %[1]s to read its text."},
}

// say is the sentence of cut for p, which the answer holds in part, and how
// to get the rest, or "" (requirements "An answer that was cut says how to
// get the rest" and "A long text comes in parts").
func (f *fitting) say(p part) (s, how string) {
	id := nodeID(p.owner)
	if p.kind == '"' {
		return f.sayText(p, id)
	}
	r, ok := rests[p.of+"."+p.key]
	if !ok {
		r, ok = rests[p.key]
	}
	switch {
	case p.page != nil:
		r = *p.page
	case !ok || id == "" && strings.Contains(r.how, "%[1]s"):
		r = rest{one: "entry of " + p.key, many: "entries of " + p.key}
	}
	left := len(p.items) - p.shown + p.more
	what, were, them := r.many, "were", "them"
	if left == 1 {
		what, were, them = r.one, "was", "it"
	}
	s = fmt.Sprintf("%d more %s %s left out to keep the answer small.", left, named(what, id), were)
	if p.page != nil {
		return s, fmt.Sprintf("Ask again with start %d to get %s.", p.before+p.shown+1, them)
	}
	return s, named(r.how, id, them)
}

// named fills args into s, which may name some of them, or none.
func named(s string, args ...any) string {
	if !strings.Contains(s, "%[") {
		return s
	}
	return fmt.Sprintf(s, args...)
}

// shownByGet are the other long texts of a node that get shows, which has
// more room for them than an answer about many nodes.
var shownByGet = map[string]bool{"title": true, "name": true, "repository": true, "tags": true}

// sayText is say for a text of the node or session id.
func (f *fitting) sayText(p part, id string) (s, how string) {
	what := "The " + p.key
	if p.entry {
		what = "An entry in " + p.key
	}
	if id != "" {
		what += " of " + id
	}
	s = fmt.Sprintf("%s goes on for %d more bytes.", what, len(p.text)-p.keep)
	switch {
	case p.owner.get("id") == nil || id == "":
	case p.key == "body":
		how = fmt.Sprintf("Use get with id %s and body_start %d to read on.", id, p.before+p.keep+1)
	case shownByGet[p.key] && id != f.self:
		how = fmt.Sprintf("Use get with id %s to see as much of it as fits.", id)
	}
	return s, how
}

// nodeID is the id of the node or session that the fields of owner are
// about, its own or that of its field node, or "" if it has none or the
// answer does not hold it whole.
func nodeID(owner *value) string {
	id := owner.get("node")
	if id == nil {
		id = owner
	}
	if id.kind == '{' {
		if id = id.get("id"); id == nil {
			id = owner.get("session_id")
		}
	}
	if id == nil || id.keep < len(id.text) {
		return ""
	}
	return id.text
}
