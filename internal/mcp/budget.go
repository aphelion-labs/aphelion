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
	kept  bool   // one of kept, or in one
}

// kept are the fields that stay whole while one item of each list and the
// start of each text fit beside them: what the hub says to the agent, which
// node or session something is, and who wrote it when (design.md, D4, "What
// stays"; requirements "The statement about a coming replacement stays at
// the top" and "An answer says who wrote each note").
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
	f := &fitting{root: v, self: self, notice: v.get("notice"), nodes: map[string]bool{}}
	if f.notice != nil {
		f.lines = strings.Split(f.notice.text, "\n")
		each(v, part{}, false, func(p part) {
			if p.key == "id" {
				f.nodes[p.text] = true
			}
		})
	}
	each(v, part{}, false, func(p part) {
		p.full = fullLen(p.text)
		p.size = p.full
		if p.kind == '"' && p.full <= len(goesOn) {
			p.says = p.full // saying that it goes on always takes more
			return
		}
		// The largest numbers that the sentence can have.
		all := len(p.items) + len(p.text)
		s, how := f.say(p, all+p.more, p.before+all+1)
		p.says = escapedLen(s+" "+how) + len(`"",`)
		p.leaveOut()
	})
	f.measure()
	if length(f.now()) <= maxAnswer {
		return f.encode(), nil
	}
	for _, all := range []bool{false, true} {
		if f.shorten(all) {
			return f.encode(), nil
		}
	}
	return nil, errTooLarge
}

// leaveOut leaves out the items of a list that no answer can show, because
// those before them take more than an answer. So a list of any length costs no
// more to shorten than what an answer holds.
func (v *value) leaveOut() {
	n := 0
	for i, e := range v.items {
		if n > maxAnswer {
			v.more += len(v.items) - (i + 1)
			v.items = v.items[:i+1] // one that is not shown, so that the list counts as cut
			v.shown = len(v.items)
			return
		}
		n += e.atLeast()
	}
}

// longestEscape is the most bytes that a character takes in JSON.
const longestEscape = len(`\udb40\udc41`)

// atLeast is how many bytes an item without its lists takes in every try of
// showItems, at least: a text then shows as much as saying that it goes on
// takes, but for one character that does not fit any more.
func (v *value) atLeast() int {
	n := len(v.raw) + min(len(v.text), len(goesOn)-longestEscape)
	for i, k := range v.keys {
		n += len(k) + v.vals[i].atLeast()
	}
	return n
}

// shorten shortens the lists and texts of the answer until it fits, and
// reports whether it does. What stays whole it touches only if all is set;
// without all it fails when one item of each list and the start of each text
// do not fit beside that, so that an agent always gets on in a long body.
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
	each(f.root, part{}, false, func(p part) { p.keep, p.size = len(p.text), p.full })
	showStart(texts)
	f.measure()
	f.showItems(lists, 0)
	showStart(texts)
	least := length(f.now())
	if !all && least > maxAnswer {
		return false // what stays leaves no room for the start of the rest
	}
	for _, t := range texts {
		if t.long = t.keep < len(t.text) && least-t.says-t.size+t.full > maxAnswer; !t.long {
			t.keep, t.size = len(t.text), t.full
		}
	}
	f.measure()
	items := most(func(n int) bool {
		f.showItems(lists, n)
		return length(f.now()) <= maxAnswer
	})
	// If one item of each list is too much, every text gives, else only the
	// long ones.
	f.showItems(lists, items)
	others, othersSaid := f.now() // without the texts that give
	var give []part
	each(f.root, part{}, true, func(p part) {
		if p.kind == '"' && (all || !p.kept) && (items < 0 || p.long) {
			give = append(give, p)
			size, said := p.takes()
			others, othersSaid = others-size, othersSaid-said
		}
	})
	n := most(func(n int) bool {
		now, said := others, othersSaid
		for _, t := range give {
			t.showText(n)
			size, s := t.takes()
			if now, said = now+size, said+s; length(now, said) > maxAnswer {
				return false
			}
		}
		return length(now, said) <= maxAnswer
	})
	for _, t := range give {
		t.showText(n)
	}
	return n >= 0
}

// most is the largest n up to maxAnswer for which fits holds, or -1. fits
// holds for every n below one for which it holds.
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

// neverWhole is full of a text that has more bytes than an answer. Such a
// text is always cut, so it is not counted to its end: all that matters is
// that an answer and a sentence of cut take less.
const neverWhole = 3 * maxAnswer

// fullLen is escapedLen of a text that may fit into an answer, and neverWhole
// of a longer one.
func fullLen(s string) int {
	if len(s) > maxAnswer {
		return neverWhole
	}
	return escapedLen(s)
}

// showText shows of a text at most n bytes of JSON, cut between two
// characters (requirement "A long text comes in parts"), and all of it when
// saying what is left out would take more. In a text that is cut it goes on
// from the cut, which the tries of most come closer to each time.
func (v *value) showText(n int) {
	keep, size := v.keep, v.size
	if keep == len(v.text) {
		keep, size = 0, 0
	}
	v.keep, v.size = len(v.text), v.full
	if v.full <= n {
		return
	}
	for size > n {
		r, l := utf8.DecodeLastRuneInString(v.text[:keep])
		keep, size = keep-l, size-escapedRuneLen(r)
	}
	for keep < len(v.text) {
		r, l := utf8.DecodeRuneInString(v.text[keep:])
		if size+escapedRuneLen(r) > n {
			break
		}
		keep, size = keep+l, size+escapedRuneLen(r)
	}
	if v.full-size > v.says {
		v.keep, v.size = keep, size
	}
}

// takes is how many bytes the characters of a text take as it is shown, and
// how many the sentence of cut about it takes at most.
func (v *value) takes() (size, said int) {
	if v.keep < len(v.text) {
		return v.size, v.says
	}
	return v.size, 0
}

// follow keeps of notice the lines about nodes that are still in the answer.
// The hub writes one line for each replacement, which begins with the id of
// the node that is replaced (requirement "The statement about a coming
// replacement stays at the top").
func (f *fitting) follow() {
	if f.notice == nil {
		return
	}
	shown := map[string]bool{}
	each(f.root, part{}, true, func(p part) {
		if p.key == "id" {
			shown[p.text] = true
		}
	})
	var lines []string
	for _, l := range f.lines {
		if id, _, _ := strings.Cut(l, " "); shown[id] || !f.nodes[id] {
			lines = append(lines, l)
		}
	}
	n := f.notice
	n.text, n.gone = strings.Join(lines, "\n"), len(lines) == 0
	n.full = fullLen(n.text)
	n.keep, n.size = len(n.text), n.full
	if n.long {
		n.showText(n.says)
	}
}

// noCall is the last sentence of cut when one before it names no call.
const noCall = "Where no call is named here, none shows the rest."

// inPart reports whether something of p was left out.
func (p part) inPart() bool {
	return p.shown+p.keep < len(p.items)+len(p.text) || p.more > 0
}

// noticeNow is what notice adds to now of the answer. It changes with each
// try, as follow says, and so stands outside of what measure finds.
func (f *fitting) noticeNow() (n, said int) {
	if f.notice == nil || f.notice.gone {
		return 0, 0
	}
	size, said := f.notice.takes()
	return len(`"notice":"",`) + size, said
}

// measure is value.measure of the answer without its notice.
func (f *fitting) measure() {
	f.root.measure()
	n, said := f.noticeNow()
	f.root.own, f.root.said = f.root.own-n, f.root.said-said
}

// now is value.now of the answer with its notice.
func (f *fitting) now() (n, said int) {
	n, said = f.root.now()
	noticeN, noticeSaid := f.noticeNow()
	return n + noticeN, said + noticeSaid
}

// length is how many bytes encode writes of an answer of now bytes with
// sentences of said bytes in cut: exactly when nothing was left out, and else
// at most, as if noCall were in cut and every sentence had the largest
// numbers.
func length(now, said int) int {
	n := now - len(",")
	if said > 0 {
		n += len(`,"cut":[]`) + said + len(`"",`) + len(noCall)
	}
	return n
}

// encode is the answer as it is shown now, followed by the field cut when
// something was left out (design.md, D4).
func (f *fitting) encode() []byte {
	b := f.root.encode()
	cut := &value{kind: '['}
	say := func(s string) {
		cut.items = append(cut.items, &value{kind: '"', text: s, keep: len(s)})
		cut.shown++
	}
	unnamed := false
	each(f.root, part{}, true, func(p part) {
		if !p.inPart() {
			return
		}
		held := p.shown + p.keep
		s, how := f.say(p, len(p.items)+len(p.text)-held+p.more, p.before+held+1)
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

// say is the sentence of cut for p, of which left items or bytes were left
// out, the first of them at the place next, and how to get the rest, or ""
// (requirements "An answer that was cut says how to get the rest" and "A
// long text comes in parts").
func (f *fitting) say(p part, left, next int) (s, how string) {
	id := nodeID(p.owner)
	if p.kind == '"' {
		return f.sayText(p, id, left, next)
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
	what, were, them := r.many, "were", "them"
	if left == 1 {
		what, were, them = r.one, "was", "it"
	}
	s = fmt.Sprintf("%d more %s %s left out to keep the answer small.", left, named(what, id), were)
	if p.page != nil {
		return s, fmt.Sprintf("Ask again with start %d to get %s.", next, them)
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

// goesOn is how the sentence about each text ends.
const goesOn = " goes on for %d more bytes."

// sayText is say for a text of the node or session id.
func (f *fitting) sayText(p part, id string, left, next int) (s, how string) {
	what := "The " + p.key
	if p.entry {
		what = "An entry in " + p.key
	}
	if id != "" {
		what += " of " + id
	}
	s = what + fmt.Sprintf(goesOn, left)
	switch {
	case p.owner.get("id") == nil || id == "":
	case p.key == "body":
		how = fmt.Sprintf("Use get with id %s and body_start %d to read on.", id, next)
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
