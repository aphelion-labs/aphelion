package mcp

import (
	"cmp"
	"context"
	"fmt"
	"regexp"
	"slices"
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
// and every text cut to nothing, such as a search with hundreds of words.
const errTooLarge = told("aphelion cannot make this answer small enough to show. " +
	"Ask for less, for example with fewer words or a smaller count.")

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

// list is a list of an answer from whose end whole items may be left out
// (design.md, D4, "Whole items first").
type list struct {
	path string // the fields from the answer to the list, with * for each item of a list on the way
	// rest is the sentence of cut when left items of the list in owner, the
	// object that holds it, were left out and shown items are in the answer.
	rest func(owner *value, left, shown int) string
}

// leftOut says that n items were left out, with one or many, which end in
// "was" or "were", and returns the pronoun for them.
func leftOut(n int, one, many string) (sentence, pronoun string) {
	if n == 1 {
		return "1 more " + one + " left out to keep the answer small.", "it"
	}
	return fmt.Sprintf("%d more %s left out to keep the answer small.", n, many), "them"
}

// paged is a list that the tool pages itself with start, the place of its
// first item, counted from 1 (design.md, D4, "Where the rest is").
func paged(path, one, many string, start int) list {
	return list{path: path, rest: func(_ *value, left, shown int) string {
		s, them := leftOut(left, one, many)
		return fmt.Sprintf("%s Ask again with start %d to get %s.", s, max(start, 1)+shown, them)
	}}
}

// rest is a list of an answer that cannot be asked again, whose rest how
// gets. one and many may name the node of the owner with %[1]s, and how
// names it with %[1]s and the pronoun with %[2]s.
func rest(path, one, many, how string) list {
	return list{path: path, rest: func(owner *value, left, _ int) string {
		id := nodeID(owner)
		s, them := leftOut(left, fmt.Sprintf(one, id), fmt.Sprintf(many, id))
		return s + " " + fmt.Sprintf(how, id, them)
	}}
}

// afterWrite is the lists of the answers of write, link, tag, supersede and
// retract. These calls cannot be asked again, so cut names get, neighbors or
// search (design.md, D4, "Where the rest is").
var afterWrite = []list{
	rest("links", "link of %[1]s was", "links of %[1]s were", "Use neighbors with id %[1]s to see %[2]s."),
	rest("tags", "tag of %[1]s was", "tags of %[1]s were", "Use get with id %[1]s to see %[2]s."),
	rest("closed", "node that %[1]s closed was", "nodes that %[1]s closed were", "Use neighbors with id %[1]s to see %[2]s."),
	dependents("closed.*.dependents"), dependents("closed.dependents"), dependents("dependents"),
	reopened("closed.*.reopened"), reopened("closed.reopened"), reopened("reopened"),
	rest("similar.nodes", "similar decision or note was", "similar decisions and notes were", "Use search to find %[2]s."),
	rest("similar.names", "similar name was", "similar names were", "Use search with the label thing to find %[2]s."),
	rest("similar.tags", "similar tag was", "similar tags were", "Use search to find %[2]s."),
}

func dependents(path string) list {
	return rest(path, "node that depends on %[1]s was", "nodes that depend on %[1]s were", "Use neighbors with id %[1]s to see %[2]s.")
}

func reopened(path string) list {
	return rest(path, "node that is in force again was", "nodes that are in force again were", "Use neighbors with id %[1]s to see %[2]s.")
}

// nodeID is the id of the node of owner: its field node, or its own id.
func nodeID(owner *value) string {
	if n := owner.get("node"); n != nil {
		owner = n
		if n.kind == '"' {
			return n.text
		}
	}
	if id := owner.get("id"); id != nil {
		return id.text
	}
	return ""
}

// fitting is an answer while it is fitted into maxAnswer.
type fitting struct {
	root    *value
	lists   []list
	cut     []string // what the tool left out before
	bodyGap int      // the bytes of the stored body before the body in the answer
}

// fit returns v as the answer of at most maxAnswer bytes, with cut, the
// sentences of what the tool left out before, and a sentence for each list
// and text that fit left out in part (design.md, D4). bodyGap is the bytes
// of the stored body before each body in v, which get leaves out for
// body_start.
func fit(v *value, lists []list, cut []string, bodyGap int) ([]byte, error) {
	f := &fitting{root: v, lists: lists, cut: cut, bodyGap: bodyGap}
	if f.size() <= maxAnswer {
		return f.encode(), nil
	}
	// Whole items first, from the end of the longest list, never the last
	// item of one, so that no item is cut in half to save another. A text
	// that does not fit alone counts as empty here, because it is cut below
	// in any case.
	texts := f.texts()
	var long []*value
	for _, t := range texts {
		if escapedLen(t.text) > maxAnswer {
			t.keep, long = 0, append(long, t)
		}
	}
	for _, l := range f.found() {
		if len(l.items) > 1 && f.size() > maxAnswer {
			// The most items that fit, and at least one.
			l.shown = max(1, sort.Search(len(l.items)+1, func(n int) bool {
				l.shown = n
				return f.size() > maxAnswer
			})-1)
		}
	}
	for _, t := range long {
		t.keep = len(t.text)
	}
	// Then texts, the longest first: each to at most n bytes of JSON, the
	// most that fits.
	if f.size() > maxAnswer {
		n := sort.Search(maxAnswer+1, func(n int) bool {
			capTexts(texts, n)
			return f.size() > maxAnswer
		}) - 1
		// The numbers in cut can make one more byte of text take one byte
		// less of the answer; go down until it fits.
		for ; n >= 0; n-- {
			if capTexts(texts, n); f.size() <= maxAnswer {
				break
			}
		}
		if n < 0 {
			return nil, errTooLarge
		}
	}
	return f.encode(), nil
}

// size is how many bytes the answer has now.
func (f *fitting) size() int { return len(f.encode()) }

func (f *fitting) encode() []byte {
	cut := slices.Clone(f.cut)
	f.say(f.root, nil, f.root, "", &cut)
	return f.root.encode(cut)
}

// say adds to cut a sentence for each list and text of v that is shown in
// part, in their order in the answer. path is the fields to v, owner the
// object that holds it, and key its field there.
func (f *fitting) say(v *value, path []string, owner *value, key string, cut *[]string) {
	switch v.kind {
	case '{':
		for i, k := range v.keys {
			f.say(v.vals[i], append(path, k), v, k, cut)
		}
	case '[':
		if v.shown < len(v.items) {
			p := strings.Join(path, ".")
			if i := slices.IndexFunc(f.lists, func(l list) bool { return l.path == p }); i >= 0 {
				*cut = append(*cut, f.lists[i].rest(owner, len(v.items)-v.shown, v.shown))
			}
		}
		for _, e := range v.items[:v.shown] {
			f.say(e, append(path, "*"), owner, key, cut)
		}
	case '"':
		if v.keep < len(v.text) {
			inList := len(path) > 0 && path[len(path)-1] == "*"
			*cut = append(*cut, f.textCut(owner, key, inList, v))
		}
	}
}

// textCut is the sentence for the text v, field key of owner or, if inList,
// an entry in that field's list, that the answer holds in part (requirement
// "A long text comes in parts").
func (f *fitting) textCut(owner *value, key string, inList bool, v *value) string {
	id := nodeID(owner)
	if id == "" {
		if s := owner.get("session_id"); s != nil {
			id = s.text
		}
	}
	what := "The " + key
	if inList {
		what = "An entry in " + key
	}
	if id != "" {
		what += " of " + id
	}
	s := fmt.Sprintf("%s goes on for %d more bytes.", what, len(v.text)-v.keep)
	if key == "body" && !inList && id != "" {
		s += fmt.Sprintf(" Use get with id %s and body_start %d to read on.", id, f.bodyGap+v.keep+1)
	}
	return s
}

// found returns the lists of f that the answer holds, the longest first.
func (f *fitting) found() []*value {
	var out []*value
	var walk func(v *value, path []string)
	walk = func(v *value, path []string) {
		switch v.kind {
		case '{':
			for i, k := range v.keys {
				walk(v.vals[i], append(path, k))
			}
		case '[':
			p := strings.Join(path, ".")
			if slices.ContainsFunc(f.lists, func(l list) bool { return l.path == p }) {
				out = append(out, v)
			}
			for _, e := range v.items {
				walk(e, append(path, "*"))
			}
		}
	}
	walk(f.root, nil)
	slices.SortStableFunc(out, func(a, b *value) int { return cmp.Compare(len(b.encode(nil)), len(a.encode(nil))) })
	return out
}

// texts returns the texts of the answer that may be cut: all but ids and
// who wrote something and when, which every note keeps (requirement "An
// answer says who wrote each note").
func (f *fitting) texts() []*value {
	var out []*value
	var walk func(v *value, key string)
	walk = func(v *value, key string) {
		switch {
		case key == "written_by" || key == "provenance" || key == "recorded_at" || key == "id" || key == "session_id":
		case v.kind == '{':
			for i, k := range v.keys {
				walk(v.vals[i], k)
			}
		case v.kind == '[':
			for _, e := range v.items {
				walk(e, key)
			}
		case v.kind == '"':
			out = append(out, v)
		}
	}
	walk(f.root, "")
	return out
}

// capTexts shows of each text at most n bytes of JSON, cut between two
// characters (requirement "A long text comes in parts").
func capTexts(texts []*value, n int) {
	for _, t := range texts {
		t.keep = 0
		size := 0
		for i, r := range t.text {
			if size += escapedRuneLen(r); size > n {
				break
			}
			t.keep = i + len(string(r))
		}
	}
}
