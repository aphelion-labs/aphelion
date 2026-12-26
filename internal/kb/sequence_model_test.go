package kb

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// replacing is one replacement that the hub accepted. All of a sequence are
// the model of what holds, with which every answer that names a replacement
// is compared: it is a plan until the day from, on which by takes over, or
// until by is retracted before that day, after which it never happens.
type replacing struct {
	old, by   *decided
	made      int // the day of the call
	from      int
	undone    bool
	undoneDay int
}

// link is r as a replaces link has to say it: it holds from the day on which
// by takes over, and is off the record since the day on which it was undone.
func (r *replacing) link() string {
	expired := ""
	if r.undone {
		expired = onDay(r.undoneDay)
	}
	return linkText(Link{From: r.by.id, Label: Replaces, To: r.old.id, ValidFrom: onDay(r.from), ExpiredAt: expired})
}

func linkText(l Link) string {
	out := fmt.Sprintf("%s %s %s from %s to %q", l.From, l.Label, l.To, l.ValidFrom, l.ValidTo)
	if l.ExpiredAt != "" {
		out += ", undone " + l.ExpiredAt
	}
	return out
}

// replace adds to the model that by replaces old, in a call of today.
func (y *story) replace(old, by *decided) *replacing {
	r := &replacing{old: old, by: by, made: y.day, from: y.day}
	if by.start > old.start {
		r.from = by.start
	}
	y.replacings = append(y.replacings, r)
	return r
}

// retract adds to the model that d is retracted today, and returns the plans
// that this undoes.
func (y *story) retract(d *decided) []*replacing {
	d.retracted, d.gone = true, d.start <= y.day
	var out []*replacing
	for _, r := range y.replacings {
		if r.by == d && !r.undone && y.day < r.from {
			r.undone, r.undoneDay = true, y.day
			out = append(out, r)
		}
	}
	return out
}

// told is what an answer says about the replacements of one decision.
type told struct{ supersededBy, replacement, replaces string }

// holds is what an answer about d has to say on day.
func (y *story) holds(d *decided, day int) told {
	var out told
	var replaces []string
	for _, r := range y.replacings {
		switch {
		case r.undone:
		case r.old == d:
			out.supersededBy = r.by.id + " " + onDay(r.made)
			if day < r.from {
				out.replacement = r.by.id + " " + onDay(r.from)
			}
		case r.by == d && day < r.from:
			replaces = append(replaces, r.old.id+" "+onDay(r.from))
		}
	}
	out.replaces = strings.Join(replaces, ", ")
	return out
}

// tells reads told from the fields of an answer.
func tells(by *SupersededBy, coming *Replacement, replaces []Replacement) told {
	name := func(n *Summary, note string) string {
		if n == nil {
			return note
		}
		return n.ID
	}
	var out told
	if by != nil {
		out.supersededBy = name(by.Node, by.Note) + " " + by.At
	}
	if coming != nil {
		out.replacement = name(coming.Node, coming.Note) + " " + coming.From
	}
	var olds []string
	for _, r := range replaces {
		olds = append(olds, name(r.Node, r.Note)+" "+r.From)
	}
	out.replaces = strings.Join(olds, ", ")
	return out
}

// checkTold compares what an answer says about d on day with the model.
// marked is whether that answer says what superseded a node.
func (y *story) checkTold(where string, d *decided, day int, got told, marked bool) {
	want := y.holds(d, day)
	if !marked {
		want.supersededBy = ""
	}
	if got != want {
		y.fail(where+" says of replacements what holds", "on day %d of %s: %+v, want %+v", day, d.name, got, want)
	}
}

// checkSearch compares every result and hidden node of a search made on day
// with the model.
func (y *story) checkSearch(where string, day int, view string, res SearchResult) {
	byID := map[string]*decided{}
	for _, d := range y.decisions {
		byID[d.id] = d
	}
	for _, r := range res.Results {
		y.checkTold(where, byID[r.ID], day, tells(r.SupersededBy, r.Replacement, r.Replaces), view == ViewHistory)
	}
	for _, h := range res.Hidden.Results {
		y.checkTold(where, byID[h.ID], day, tells(h.SupersededBy, h.Replacement, h.Replaces), true)
	}
}

// checkAnswers compares with the model what today's answers other than the
// normal search say about replacements: the history, the view as of
// yesterday, and of each decision get and neighbors.
func (y *story) checkAnswers() {
	y.t.Helper()
	ctx := context.Background()
	for view, at := range map[string]string{ViewHistory: "", ViewAsOf: onDay(y.day - 1)} {
		res, err := y.s.kb.Search(ctx, SearchRequest{Folder: y.folder, Q: []string{"rule"}, Count: everyDecision, View: view, At: at})
		if err != nil {
			y.t.Fatal(err)
		}
		y.checkSearch("the view "+view, y.day, view, res)
	}
	for _, d := range y.decisions {
		req := NodeRequest{Folder: y.folder, ID: d.id}
		g, err := y.s.kb.Get(ctx, req)
		if err != nil {
			y.t.Fatal(err)
		}
		y.checkTold("get", d, y.day, tells(g.SupersededBy, g.Replacement, g.Replaces), true)
		n, err := y.s.kb.Neighbors(ctx, NeighborsRequest{NodeRequest: req, Label: Replaces})
		if err != nil {
			y.t.Fatal(err)
		}
		var got, want []string
		for _, l := range n.Links {
			got = append(got, linkText(l.Link))
		}
		for _, r := range y.replacings {
			if r.old == d || r.by == d {
				want = append(want, r.link())
			}
		}
		if !slices.Equal(got, want) {
			y.fail("neighbors says of replacements what holds", "of %s: %q, want %q", d.name, got, want)
		}
	}
}

// closedText is what the answer to a call says about a node that it closed.
func closedText(c Closed) string {
	out := []string{"closed " + c.Node.ID}
	if c.Link != nil {
		out = append(out, linkText(*c.Link))
	}
	if c.Retraction != nil {
		out = append(out, "retracted")
	}
	for _, r := range c.Reopened {
		out = append(out, "reopened "+r.ID)
	}
	return strings.Join(out, "; ")
}

// checkAnswer compares what the answer to the call of st says with what the
// call did, after the model has it.
func (y *story) checkAnswer(st step, got, want []string) {
	if !slices.Equal(got, want) {
		y.fail("the answer to "+st.call+" says what the call did", "%s: %q, want %q", st, got, want)
	}
}

// decisionID finds the ids of decisions in a refusal.
var decisionID = regexp.MustCompile(Decision[:3] + `-\d+`)

// checkRefusal checks that the refusal of a call that names involved names no
// other decision, but for the two ends of a plan that holds.
func (y *story) checkRefusal(st step, err error, involved []*decided) {
	var refusal *Error
	if !errors.As(err, &refusal) {
		y.fail("a call succeeds or is refused", "%v", err)
		return
	}
	var may []string
	for _, d := range involved {
		may = append(may, d.id)
		for _, r := range y.replacings {
			if !r.undone && y.day < r.from && (r.old == d || r.by == d) {
				may = append(may, r.old.id, r.by.id)
			}
		}
	}
	for _, id := range decisionID.FindAllString(refusal.Msg, -1) {
		if !slices.Contains(may, id) {
			y.fail("a refusal names only what holds", "%s: %q names %s", st, refusal.Msg, id)
		}
	}
}
