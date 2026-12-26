package mcp

import (
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// mustStay are the fields that stay whole while one item of each list and
// the start of each text fit beside them: what the hub says to the agent,
// which node or session something is, and who wrote it when (requirement
// "Answers stay within 10,000 bytes").
var mustStay = map[string]bool{
	"notice": true, "words": true, "next": true, "id": true, "session_id": true,
	"written_by": true, "provenance": true, "recorded_at": true,
}

// noCallFor are the lists whose rest no call shows, which cut then says.
var noCallFor = map[string]bool{"next": true, "status_facts": true, "changed": true}

// The words with which cut says how to get the rest.
var (
	againRe     = regexp.MustCompile(`Ask again with start (\d+) to get `)
	neighborsRe = regexp.MustCompile(`Use neighbors with id (\S+)(?: and the label (.+))? to see `)
	tagsRe      = regexp.MustCompile(`Use get with id (\S+) to see (?:it|them)\.`)
	bodyRe      = regexp.MustCompile(`Use get with id (\S+) and body_start (\d+) to read on\.`)
	moreRe      = regexp.MustCompile(`Use get with id (\S+) to see as much of it as fits\.`)
	saysHow     = regexp.MustCompile(`left out to keep the answer small\. (?:Ask again|Use|Search|Give) |more bytes\. Use `)
)

const noCallSentence = "Where no call is named here, none shows the rest."

// cutAt is a list or a text that an answer holds in part.
type cutAt struct {
	path, key string
	got, want *value
	entry     bool // a text that is an entry of the list in key
}

// follower compares one answer of a tool with all that the hub has, and
// follows what cut says.
type follower struct {
	t    *testing.T
	c    madeCase
	cs   *sdk.ClientSession
	name string

	least   int     // about the bytes of the answer with one item of each list
	keepAll bool    // what must stay fits, so it has to be whole
	cuts    []cutAt // in the order of the answer
	some    string  // a list with items left that could go before a text is cut
	short   string  // a text that was cut although it fits alone
}

// oneSentence is about how many bytes a sentence of cut takes at most, as
// test data: to save fewer, nothing need be left out.
const oneSentence = 200

func (f *follower) errorf(format string, args ...any) {
	f.t.Helper()
	f.t.Errorf("%s: %s", f.name, fmt.Sprintf(format, args...))
}

// call calls tool with args and returns its answer, which must be valid JSON
// of at most 10,000 bytes and no error.
func (f *follower) call(tool string, args map[string]any) *value {
	f.t.Helper()
	text, isErr := call(f.t, f.cs, tool, args)
	if isErr {
		f.errorf("%s %v: error %.200s", tool, args, text)
		return nil
	}
	if len(text) > 10_000 {
		f.errorf("%s %v: %d bytes, more than 10,000", tool, args, len(text))
	}
	v, err := parse([]byte(text))
	if err != nil || !json.Valid([]byte(text)) || !utf8.ValidString(text) {
		f.errorf("%s %v: not valid JSON: %v", tool, args, err)
		return nil
	}
	return v
}

// nodesIn adds the ids of the nodes in v to out.
func nodesIn(v *value, out map[string]bool) map[string]bool {
	if id := v.get("id"); id != nil {
		out[id.text] = true
	}
	for _, e := range slices.Concat(v.vals, v.items) {
		nodesIn(e, out)
	}
	return out
}

// leastOf is about how many bytes v takes with one item of each list, each
// text whole or its start and the sentence about it, and all that must stay.
func leastOf(v *value) int {
	held := map[string]bool{}
	var size func(v *value, stay bool) int
	size = func(v *value, stay bool) int {
		if id := v.get("id"); id != nil {
			held[id.text] = true
		}
		n := len(v.raw) + len("{},")
		for i, k := range v.keys {
			if k != "notice" {
				n += len(k) + len(`"":`) + size(v.vals[i], stay || mustStay[k])
			}
		}
		switch {
		case v.kind == '"' && stay:
			n += escapedLen(v.text)
		case v.kind == '"':
			n += min(escapedLen(v.text), 2*oneSentence)
		case v.kind == '[' && !stay && len(v.items) > 1:
			return n + oneSentence + size(v.items[0], stay)
		}
		for _, e := range v.items {
			n += size(e, stay)
		}
		return n
	}
	n := size(v, false)
	if notice := v.get("notice"); notice != nil {
		for _, l := range strings.Split(notice.text, "\n") {
			if id, _, _ := strings.Cut(l, " "); held[id] {
				n += escapedLen(l)
			}
		}
	}
	return n
}

// checkNotice checks that notice is the first field and holds the hub's
// lines about the nodes in the answer and no other.
func (f *follower) checkNotice(got, want *value) {
	f.t.Helper()
	full, shown := want.get("notice"), got.get("notice")
	if full == nil {
		full = &value{kind: '"'}
	}
	if shown == nil {
		shown = &value{kind: '"'}
	} else if got.keys[0] != "notice" {
		f.errorf("the answer starts with %s, not with notice", got.keys[0])
	}
	in := nodesIn(got, map[string]bool{})
	var lines []string
	for _, l := range strings.Split(full.text, "\n") {
		if id, _, _ := strings.Cut(l, " "); in[id] {
			lines = append(lines, l)
		}
	}
	about := &value{kind: '"', text: strings.Join(lines, "\n")}
	f.compare(shown, about, cutAt{path: "notice", key: "notice"}, true)
}

// compare checks that got is want, or that it holds its first items and the
// start of its texts, and keeps where it does in f.cuts.
func (f *follower) compare(got, want *value, at cutAt, stay bool) {
	f.t.Helper()
	at.got, at.want = got, want
	if got.kind != want.kind || got.raw != want.raw {
		f.errorf("%s is %.200q, want %.200q", at.path, got.encode(), want.encode())
		return
	}
	switch want.kind {
	case '{':
		without := func(v *value) []string {
			return slices.DeleteFunc(slices.Clone(v.keys), func(k string) bool { return at.path == "" && (k == "notice" || k == "cut") })
		}
		if !slices.Equal(without(got), without(want)) {
			f.errorf("%q has the fields %q, want %q", at.path, without(got), without(want))
			return
		}
		for _, k := range without(want) {
			f.compare(got.get(k), want.get(k), cutAt{path: strings.TrimPrefix(at.path+"."+k, "."), key: k}, stay || mustStay[k])
		}
	case '[':
		if len(got.items) > len(want.items) || len(got.items) == 0 && len(want.items) > 0 {
			f.errorf("%s has %d items of the hub's %d", at.path, len(got.items), len(want.items))
			return
		}
		if len(got.items) < len(want.items) {
			f.cuts = append(f.cuts, at)
			if stay && f.keepAll {
				f.errorf("%s has %d items of %d, but has to stay whole", at.path, len(got.items), len(want.items))
			}
		}
		more := 0 // about what the items after the first take, each text at most a little
		for i := 1; i < len(got.items); i++ {
			more += min(len(got.items[i].encode()), entryText)
		}
		if !stay && more > oneSentence {
			f.some = at.path
		}
		at.entry = true
		for i, g := range got.items {
			f.compare(g, want.items[i], at, stay)
		}
	case '"':
		if !utf8.ValidString(got.text) || !strings.HasPrefix(want.text, got.text) {
			f.errorf("%s is %.200q, not the start of %.200q", at.path, got.text, want.text)
			return
		}
		if len(got.text) == len(want.text) {
			return
		}
		f.cuts = append(f.cuts, at)
		if stay && f.keepAll {
			f.errorf("%s has %d bytes of %d, but has to stay whole", at.path, len(got.text), len(want.text))
		}
		if f.c.tool == "get" && at.path == "node.body" && got.text == "" {
			f.errorf("get shows nothing of the body, so an agent does not get on in it")
		}
		if f.least+escapedLen(want.text) <= maxAnswer {
			f.short = at.path
		}
	}
}

// sentences are the sentences of cut of v, without the last one about those
// that name no call, and whether that is there.
func sentences(v *value) (out []string, noCall bool) {
	cut := v.get("cut")
	if cut == nil {
		return nil, false
	}
	for _, s := range cut.items {
		if s.text == noCallSentence {
			noCall = true
		} else {
			out = append(out, s.text)
		}
	}
	return out, noCall
}

// checkCut checks that cut has one sentence for each list and text that got
// holds in part, with the right number and what to do about the rest, and
// that following those that follow chooses leads to all of it. An answer that
// fits as it is has none.
func (f *follower) checkCut(got *value, fits bool, follow func(i, n int) bool) {
	f.t.Helper()
	said, noCall := sentences(got)
	if fits != (len(f.cuts) == 0) {
		f.errorf("the hub's answer fits: %v, but %d lists and texts were cut", fits, len(f.cuts))
	}
	if f.some != "" && f.short != "" {
		f.errorf("%s was cut although it fits alone, while several items of %s are left", f.short, f.some)
	}
	if len(said) != len(f.cuts) {
		f.errorf("cut has %d sentences for %d lists and texts: %q", len(said), len(f.cuts), said)
		return
	}
	if f.t.Failed() {
		return
	}
	named := true
	for i, c := range f.cuts {
		number := fmt.Sprintf("%d more ", len(c.want.items)-len(c.got.items))
		if c.want.kind == '"' {
			number = fmt.Sprintf(" goes on for %d more bytes.", len(c.want.text)-len(c.got.text))
		}
		if !strings.Contains(said[i], number) {
			f.errorf("cut says %q about %s, want %q", said[i], c.path, number)
		}
		// The numbers in the sentence may be a few digits longer than when
		// the tool decided.
		saved := escapedLen(c.want.text[len(c.got.text):]) + shortText
		for _, e := range c.want.items[len(c.got.items):] {
			saved += len(e.encode()) + len(",")
		}
		if saved < len(said[i]) {
			f.errorf("leaving out of %s saved %d bytes, fewer than saying %q", c.path, saved, said[i])
		}
		switch {
		case !saysHow.MatchString(said[i]):
			named = false
			if c.want.kind == '[' && !noCallFor[c.key] || c.key == "body" {
				f.errorf("cut says only %q about %s: say in rests how to get the rest, or name it in noCallFor", said[i], c.path)
			}
		case !follow(i, len(f.cuts)):
		case c.want.kind == '[':
			f.followList(c, said[i])
		default:
			f.followText(c, said[i])
		}
	}
	if noCall == named {
		f.errorf("cut says that some rest has no call: %v, but every sentence names what to do: %v: %q", noCall, named, said)
	}
}

// at is the field path of v, or an empty list.
func at(v *value, path string) *value {
	for _, k := range strings.Split(path, ".") {
		if v = v.get(k); v == nil {
			return &value{kind: '['}
		}
	}
	return v
}

// noun is what a sentence of cut is about, without the number.
func noun(s string) string {
	w := strings.Fields(s)
	return strings.TrimSuffix(w[min(2, len(w)-1)], "s")
}

// pages calls tool with args and again with each start that cut names for
// the list at path, and returns the items of all answers.
func (f *follower) pages(tool, path string, args map[string]any, about string) []*value {
	f.t.Helper()
	args = maps.Clone(args)
	var out []*value
	for range mostPages {
		v := f.call(tool, args)
		if v == nil {
			return out
		}
		got := at(v, path).items
		out = append(out, got...)
		next := 0
		said, _ := sentences(v)
		for _, s := range said {
			if m := againRe.FindStringSubmatch(s); m != nil && noun(s) == about {
				next, _ = strconv.Atoi(m[1])
			}
		}
		if n := v.get("next_start"); next == 0 && n != nil {
			next, _ = strconv.Atoi(n.raw) // the hub's own count of results was reached
		}
		if next == 0 {
			return out
		}
		if len(got) == 0 {
			f.errorf("%s %v: no item of %s, and it goes on", tool, args, path)
			return out
		}
		args["start"] = next
	}
	f.errorf("%s %v does not come to an end", tool, args)
	return out
}

// begins reports whether got is want or a part of it, as compare checks.
func begins(got, want *value) bool {
	if got.kind != want.kind || got.raw != want.raw || !strings.HasPrefix(want.text, got.text) ||
		len(got.items) > len(want.items) || !slices.Equal(got.keys, want.keys) {
		return false
	}
	for i, e := range got.vals {
		if !begins(e, want.vals[i]) {
			return false
		}
	}
	for i, e := range got.items {
		if !begins(e, want.items[i]) {
			return false
		}
	}
	return true
}

// inOrder checks that got are the items of want, each once and in order.
func (f *follower) inOrder(got, want []*value, said string) {
	f.t.Helper()
	if len(got) != len(want) {
		f.errorf("following %q gives %d items, want %d", said, len(got), len(want))
		return
	}
	for i, g := range got {
		if !begins(g, want[i]) {
			f.errorf("following %q gives %.200s as item %d, want %.200s", said, g.encode(), i+1, want[i].encode())
			return
		}
	}
}

// hasOnce checks that the node or label of each item of want is in got, and
// no node twice.
func (f *follower) hasOnce(got, want []*value, said string) {
	f.t.Helper()
	times := map[string]int{}
	for _, g := range got {
		times[otherEnd(g)]++
		if l := g.get("label"); l != nil {
			times["label "+l.text]++
		}
	}
	for _, w := range want {
		switch id := otherEnd(w); {
		case w.kind == '"' && times["label "+w.text] == 0:
			f.errorf("following %q does not lead to the link %s", said, w.text)
		case w.kind == '{' && id != "" && times[id] != 1:
			f.errorf("following %q leads to %s %d times, want once", said, id, times[id])
		default:
			continue
		}
		return
	}
}

// followList does what said says about the list c. The sentences that only
// say how to search otherwise are tried on a real hub, in budget_test.go.
func (f *follower) followList(c cutAt, said string) {
	f.t.Helper()
	left := c.want.items[len(c.got.items):]
	search := map[string]any{"q": []string{"refunds"}}
	again, near, tags := againRe.FindStringSubmatch(said), neighborsRe.FindStringSubmatch(said), tagsRe.FindStringSubmatch(said)
	switch {
	case again != nil:
		if start, _ := strconv.Atoi(again[1]); start != len(c.got.items)+1 {
			f.errorf("cut says %q about %s, which has %d items", said, c.path, len(c.got.items))
		}
		f.inOrder(f.pages(f.c.tool, c.path, f.c.args, noun(said)), c.want.items, said)
	case near != nil:
		args := map[string]any{"id": near[1]}
		if near[2] != "" {
			args["label"] = near[2]
		}
		f.hasOnce(f.pages("neighbors", "links", args, "link"), left, said)
	case tags != nil:
		want := slices.Clone(c.want.items)
		for i, w := range want {
			if tag := w.get("tag"); tag != nil {
				want[i] = tag
			}
		}
		f.inOrder(f.pages("get", "node.tags", map[string]any{"id": tags[1]}, "tag"), want, said)
	case strings.Contains(said, "Search with the view history"):
		search["view"] = "history"
		f.hasOnce(f.pages("search", "results", search, "result"), left, said)
	case strings.Contains(said, "search for it with only the label thing"):
		search["label"] = []string{"thing"}
		f.hasOnce(f.pages("search", "results", search, "result"), left, said)
	}
}

// followText does what said says about the text c.
func (f *follower) followText(c cutAt, said string) {
	f.t.Helper()
	m := bodyRe.FindStringSubmatch(said)
	if m == nil {
		if m = moreRe.FindStringSubmatch(said); m == nil || c.key == "body" {
			f.errorf("cut says %q about %s", said, c.path)
			return
		}
		v := f.call("get", map[string]any{"id": m[1]})
		if v == nil || c.entry {
			return
		}
		if more := at(v, "node."+c.key); more.text == "" || !strings.HasPrefix(c.want.text, more.text) {
			f.errorf("following %q gives %.200q for %s", said, more.text, c.path)
		}
		return
	}
	read := c.got.text
	for range mostPages {
		start, _ := strconv.Atoi(m[2])
		if start != len(read)+1 {
			f.errorf("cut says %q after %d bytes of %s", said, len(read), c.path)
			return
		}
		id := m[1]
		v := f.call("get", map[string]any{"id": id, "body_start": start})
		if v == nil {
			return
		}
		read += at(v, "node.body").text
		next, _ := sentences(v)
		m = nil
		for _, s := range next {
			if n := bodyRe.FindStringSubmatch(s); n != nil && n[1] == id {
				m = n
			}
		}
		if m == nil {
			break
		}
	}
	if read != c.want.text {
		f.errorf("following %q gives a text of %d bytes, not the one of %d in %s", said, len(read), len(c.want.text), c.path)
	}
}
