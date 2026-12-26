package kb

import (
	"context"
	"fmt"
	"maps"
	"math/rand/v2"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// The sizes of the generated sequences. They are test data and no limits of
// the product (ADR 0001).
const (
	// sequences is how many sequences are run, one for each seed from 1 on,
	// so that every run of the test makes the same ones. They find what the
	// two reviews of #120 found, at c6f2d69 and at 52004e9, and every rule of
	// design.md of change 106 that is taken out; more only take longer, and
	// under the race detector these take several seconds.
	sequences = 32
	// sequenceParts is how many parts of the sequences run beside each other,
	// each with a database of its own. It changes only how long the test takes.
	sequenceParts = 8
	// sequenceSteps is the length of a sequence before its end (wayOut): twice
	// the four steps that lead to the failed call of the first review, so that
	// others can stand between them.
	sequenceSteps = 8
	// sequenceDecisions is how many decisions a sequence writes at most: the
	// three of that finding, and two that can come between them.
	sequenceDecisions = 5
	// earliestStart and latestStart are when a decision starts, in days from
	// the day of its write: before it, on it, and on three later days, so that
	// one planned decision can start before, with and after another.
	earliestStart, latestStart = -1, 3
	// everyDecision is a count for a search that all decisions of a sequence
	// fit in: those of its steps and one more for each at its end.
	everyDecision = 2 * sequenceDecisions
)

// The calls of a step.
const (
	stepWrite     = "write"
	stepSupersede = "supersede"
	stepLink      = "link"
	stepRetract   = "retract"
	stepDay       = "next day"
)

// step is one step of a sequence: a call, or a day that passes. A step that
// names a decision that was not written does nothing, so that every part of
// a sequence is a sequence too.
type step struct {
	call  string
	name  string   // the decision that is written or retracted, or that replaces
	old   []string // the decisions that it replaces
	start int      // of a write, in days from its day
}

func (s step) String() string {
	switch s.call {
	case stepDay:
		return "a day passes"
	case stepRetract:
		return "retract " + s.name
	case stepSupersede:
		return fmt.Sprintf("supersede %s by %s", s.old[0], s.name)
	case stepLink:
		return fmt.Sprintf("link %s replaces %s", s.name, s.old[0])
	}
	out := fmt.Sprintf("write %s, which starts %+d days from now", s.name, s.start)
	if len(s.old) > 0 {
		out += " and replaces " + strings.Join(s.old, " and ")
	}
	return out
}

// generate makes the sequence of seed.
func generate(seed uint64) []step {
	r := rand.New(rand.NewPCG(seed, 0))
	var names []string
	var out []step
	for len(out) < sequenceSteps {
		calls := []string{stepWrite, stepWrite, stepSupersede, stepLink, stepRetract, stepDay}
		call := calls[r.IntN(len(calls))]
		if len(names) == 0 {
			call = stepWrite
		}
		// The decisions in any order, half of the time the newest first: plans
		// are made for what was decided last.
		some := r.Perm(len(names))
		if newest := slices.Index(some, len(names)-1); newest > 0 && r.IntN(2) == 0 {
			some[0], some[newest] = some[newest], some[0]
		}
		switch {
		case call == stepDay:
			out = append(out, step{call: call})
		case call == stepRetract:
			out = append(out, step{call: call, name: names[some[0]]})
		case call == stepWrite && len(names) < sequenceDecisions:
			st := step{call: call, name: string(rune('A' + len(names))), start: earliestStart + r.IntN(latestStart-earliestStart+1)}
			for _, i := range some[:r.IntN(min(len(some), 2)+1)] {
				st.old = append(st.old, names[i])
			}
			names = append(names, st.name)
			out = append(out, st)
		case call != stepWrite && len(names) > 1:
			out = append(out, step{call: call, name: names[some[0]], old: []string{names[some[1]]}})
		}
	}
	return out
}

// decided is a decision of a sequence, as the calls that the hub accepted
// made it.
type decided struct {
	name, id  string
	start     int // the day
	retracted bool
	gone      bool // retracted on its start or later: somebody took it away on purpose
}

// title is the title of d. All hold the word that seen searches for.
func (d *decided) title() string { return "rule " + d.name }

// story runs one sequence in a project of its own.
type story struct {
	t          *testing.T
	s          *shop
	folder     string
	day        int
	decisions  []*decided
	replacings []*replacing      // every accepted replacement, whatever became of it
	held       map[string]bool   // every decision that a search returned on a day that passed
	now        seen              // what a search returns today
	where      string            // in the sequence, for broken
	broken     map[string]string // what must hold and did not, with how it first failed
}

// play runs steps from day 0 and returns what did not hold.
func play(t *testing.T, s *shop, folder string, steps []step) map[string]string {
	t.Helper()
	y := &story{t: t, s: s, folder: folder, held: map[string]bool{}, broken: map[string]string{}}
	y.at(0)
	for i, st := range steps {
		y.where = fmt.Sprintf("step %d", i+1)
		if y.take(st) {
			y.check()
		}
	}
	y.wayOut(steps)
	return y.broken
}

// onDay is midnight of a day of a sequence.
func onDay(day int) string {
	return time.Date(2027, 1, 1+day, 0, 0, 0, 0, time.UTC).Format(timeLayout)
}

func (y *story) at(day int) { y.s.clock.set(y.t, onDay(day)) }

func (y *story) fail(what, how string, args ...any) {
	if _, ok := y.broken[what]; !ok {
		y.broken[what] = y.where + ": " + fmt.Sprintf(how, args...)
	}
}

func (y *story) find(name string) *decided {
	for _, d := range y.decisions {
		if d.name == name {
			return d
		}
	}
	return nil
}

// take makes the call of st and reports whether it changed anything. A call
// may be refused; it may not fail in any other way.
func (y *story) take(st step) bool {
	if st.call == stepDay {
		y.day++
		y.at(y.day)
		return true
	}
	var old []*decided
	for _, name := range st.old {
		d := y.find(name)
		if d == nil {
			return false
		}
		old = append(old, d)
	}
	d := y.find(st.name)
	if (d == nil) != (st.call == stepWrite) {
		return false
	}
	// refused is what follows from a call that is not accepted.
	refused := func(err error, involved ...*decided) bool {
		y.checkRefusal(st, err, append(involved, old...))
		return false
	}
	ctx := context.Background()
	var got, want []string // what the answer says, and what the call did
	switch st.call {
	case stepWrite:
		d = &decided{name: st.name, start: y.day + st.start}
		req := WriteRequest{Folder: y.folder, Caller: claude, Label: Decision, Title: d.title(), ValidFrom: onDay(d.start)}
		for _, o := range old {
			req.Links = append(req.Links, LinkTo{Label: Replaces, To: o.id})
		}
		res, err := y.s.kb.Write(ctx, req)
		if err != nil {
			return refused(err)
		}
		d.id = res.Node.ID
		y.decisions = append(y.decisions, d)
		for _, o := range old {
			r := y.replace(o, d)
			want = append(want, r.link(), "closed "+o.id+"; "+r.link())
		}
		for i, l := range res.Links {
			got = append(got, linkText(l.Link), closedText(res.Closed[i]))
		}
	case stepSupersede:
		c, err := y.s.kb.Supersede(ctx, SupersedeRequest{Folder: y.folder, Caller: claude, Old: old[0].id, New: d.id})
		if err != nil {
			return refused(err, d)
		}
		got = []string{closedText(c)}
		want = []string{"closed " + old[0].id + "; " + y.replace(old[0], d).link()}
	case stepLink:
		res, err := y.s.kb.Link(ctx, LinkRequest{Folder: y.folder, Caller: claude, From: d.id, Label: Replaces, To: old[0].id})
		if err != nil {
			return refused(err, d)
		}
		r := y.replace(old[0], d)
		got = []string{linkText(res.Link.Link), closedText(*res.Closed)}
		want = []string{r.link(), "closed " + old[0].id + "; " + r.link()}
	case stepRetract:
		c, err := y.s.kb.Retract(ctx, RetractRequest{Folder: y.folder, Caller: claude, Node: d.id})
		if err != nil {
			return refused(err, d)
		}
		got = []string{closedText(c)}
		want = []string{"closed " + d.id + "; retracted"}
		for _, r := range y.retract(d) {
			want[0] += "; reopened " + r.old.id
		}
	}
	y.checkAnswer(st, got, want)
	return true
}

// seen is what a normal search says on one day.
type seen struct {
	shown  map[string]bool
	hidden map[string]string // each with the reason
	// Who is replaced by whom when, as the start of a line of notice, from
	// replacement, from replaces and from notice.
	replacement, replaces, notice []string
}

// plan is the start of the line of notice that says that nw replaces old on
// the day from.
func plan(oldID, oldTitle, newID, newTitle, from string) string {
	return fmt.Sprintf("%s %q is replaced by %s %q on %s", oldID, oldTitle, newID, newTitle, shownTime(from))
}

// look searches for every decision on day.
func (y *story) look(day int) seen {
	y.t.Helper()
	y.at(day)
	res, err := y.s.kb.Search(context.Background(), SearchRequest{Folder: y.folder, Q: []string{"rule"}, Count: everyDecision})
	if err != nil {
		y.t.Fatal(err)
	}
	y.checkSearch("a normal search", day, ViewCurrent, res)
	names := map[string]string{}
	for _, d := range y.decisions {
		names[d.id] = d.name
	}
	v := seen{shown: map[string]bool{}, hidden: map[string]string{}}
	read := func(r Result) {
		if r.Replacement != nil {
			v.replacement = append(v.replacement, plan(r.ID, r.Title, r.Replacement.Node.ID, r.Replacement.Node.Title, r.Replacement.From))
		}
		for _, o := range r.Replaces {
			v.replaces = append(v.replaces, plan(o.Node.ID, o.Node.Title, r.ID, r.Title, o.From))
		}
	}
	for _, r := range res.Results {
		v.shown[names[r.ID]] = true
		read(r)
	}
	for _, h := range res.Hidden.Results {
		v.hidden[names[h.ID]] = h.Reason
		read(h.Result)
	}
	if res.Notice != "" {
		for line := range strings.SplitSeq(res.Notice, "\n") {
			start, _, _ := strings.Cut(line, ". ")
			v.notice = append(v.notice, start)
		}
	}
	if n := len(v.shown) + len(v.hidden); n != len(y.decisions) {
		y.fail("a search accounts for every decision", "day %d: %d of %d", day, n, len(y.decisions))
	}
	return v
}

// chain returns d and everything that replaced it or a replacement of it.
func (y *story) chain(d *decided) []*decided {
	out := []*decided{d}
	for i := 0; i < len(out); i++ {
		for _, r := range y.replacings {
			if r.old == out[i] && !slices.Contains(out, r.by) {
				out = append(out, r.by)
			}
		}
	}
	return out
}

// check looks at today and, as reading stores nothing, at each later day
// until every decision has started, as those days will be if nobody calls
// again. What is announced is compared with what then happens, and what every
// answer says about replacements with the model (replacing).
func (y *story) check() {
	y.t.Helper()
	on := []int{y.day}
	for _, d := range y.decisions {
		if d.start > y.day {
			on = append(on, d.start)
		}
	}
	slices.Sort(on)
	on = slices.Compact(on)
	var days []seen
	for _, day := range on {
		days = append(days, y.look(day))
	}
	y.at(y.day)
	y.checkAnswers()
	held := maps.Clone(y.held)
	for i, v := range days {
		what := fmt.Sprintf("on day %d", on[i])
		for _, d := range y.decisions {
			y.checkOne(what, d, on[i], v, held)
		}
		y.checkPlans(what, days[i:])
		maps.Copy(held, v.shown)
	}
	y.now = days[0]
	maps.Copy(y.held, y.now.shown)
}

// checkOne checks what a search on day says of d and its replacements. held
// is what a search returned on any day before.
func (y *story) checkOne(on string, d *decided, day int, v seen, held map[string]bool) {
	chain := y.chain(d)
	var shown []string
	gone := false
	for _, n := range chain {
		if v.shown[n.name] {
			shown = append(shown, n.name)
		}
		gone = gone || n.gone
	}
	switch {
	case v.shown[d.name] && d.start > day:
		y.fail("a decision holds from its start", "%s: %s holds already", on, d.name)
	case v.shown[d.name] && d.retracted:
		y.fail("a retracted decision does not hold", "%s: %s holds", on, d.name)
	case d.start > day || d.retracted:
		return
	case len(shown) > 1:
		y.fail("of a decision and its replacements only one holds", "%s: %s hold", on, strings.Join(shown, " and "))
	case len(shown) == 0 && !gone:
		y.fail("of a decision and its replacements one holds", "%s: neither %s nor a replacement holds", on, d.name)
	}
	if v.shown[d.name] {
		for _, n := range chain[1:] {
			if held[n.name] {
				y.fail("a decision does not come back", "%s: %s holds, although %s replaced it and held", on, d.name, n.name)
			}
		}
	}
}

// checkPlans checks that the first of days announces exactly what happens on
// the later ones: each decision that stops holding, with what holds then and
// from when, and that it lists as not yet valid exactly what will hold.
func (y *story) checkPlans(on string, days []seen) {
	var want []string
	for _, d := range y.decisions {
		later := slices.IndexFunc(days, func(v seen) bool { return v.shown[d.name] != days[0].shown[d.name] })
		if days[0].shown[d.name] && later > 0 {
			for _, n := range y.chain(d)[1:] {
				if days[later].shown[n.name] {
					want = append(want, plan(d.id, d.title(), n.id, n.title(), onDay(n.start)))
				}
			}
		}
		if reason, hidden := days[0].hidden[d.name]; hidden && (reason == NotYetValid) != (later > 0) {
			y.fail("not yet valid is what will hold", "%s: %s is hidden as %s; will hold: %t", on, d.name, reason, later > 0)
		}
	}
	slices.Sort(want)
	for what, got := range map[string][]string{
		"replacement": days[0].replacement, "replaces": days[0].replaces, "notice": days[0].notice,
	} {
		slices.Sort(got)
		if !slices.Equal(got, want) {
			y.fail("what is announced happens, and what happens is announced", "%s: %s says %q, and what happens is %q", on, what, got, want)
		}
	}
}

// wayOut ends the sequence and checks that no decision is stuck in the state
// that it led to. It takes the plans back, the last one first, and after each
// asks once more for every replacement of steps, which may be refused; then
// it plans a replacement of each decision that holds for the next day, by a
// write, a supersede or a link in turn, retracts the last of these plans and
// then the decision that it was to replace, and the day of the others comes.
func (y *story) wayOut(steps []step) {
	y.where = "at the end"
	do := func(st step) bool {
		before := y.where
		y.where += ", " + st.String()
		if !y.take(st) {
			y.where = before
			return false
		}
		y.check()
		return true
	}
	must := func(st step) {
		if !do(st) {
			y.fail("a call leads out of every state", "it is not possible to %s", st)
		}
	}
	written := slices.Clone(y.decisions)
	for _, d := range slices.Backward(written) {
		if y.now.hidden[d.name] != NotYetValid {
			continue
		}
		must(step{call: stepRetract, name: d.name})
		for _, st := range steps {
			for _, old := range st.old {
				do(step{call: stepLink, name: st.name, old: []string{old}})
			}
		}
	}
	last := ""
	ways := []string{stepWrite, stepSupersede, stepLink}
	for i, d := range written {
		if !y.now.shown[d.name] {
			continue
		}
		plan := step{call: stepWrite, name: "new " + d.name, start: 1}
		way := ways[i%len(ways)]
		if way == stepWrite {
			plan.old = []string{d.name}
		}
		must(plan)
		if way != stepWrite {
			must(step{call: way, name: plan.name, old: []string{d.name}})
		}
		last = d.name
	}
	if last != "" {
		must(step{call: stepRetract, name: "new " + last})
		must(step{call: stepRetract, name: last})
	}
	do(step{call: stepDay})
}

// shorten leaves out steps for as long as what still breaks.
func shorten(steps []step, breaks func([]step) bool) []step {
	for i := len(steps) - 1; i >= 0; i-- {
		if less := slices.Delete(slices.Clone(steps), i, i+1); breaks(less) {
			return shorten(less, breaks)
		}
	}
	return steps
}

// Whatever sequence of writes, supersedes, replaces links and retracts is
// made while the days pass: of a decision and its replacements a normal
// search returns exactly the one that holds, unless somebody retracted it; a
// replacement is announced exactly as long as it will happen; and no call
// fails or leaves something that no call can change (requirements "Supersede
// closes the old node", "Search shows what is valid now by default", "A
// coming replacement comes with a statement at the top" and "A replacement
// that is retracted before it starts leaves the old node in force"). On a
// failure it prints, for each thing that did not hold, the shortest sequence
// that it found.
func TestAnySequenceOfCalls(t *testing.T) {
	t.Parallel()
	type found struct {
		seed  uint64
		steps []step
		how   string
	}
	var mu sync.Mutex
	shortest := map[string]found{}
	t.Run("seeds", func(t *testing.T) {
		for part := range sequenceParts {
			t.Run(strconv.Itoa(part), func(t *testing.T) {
				t.Parallel()
				s := newShop(t, false)
				runs := 0
				run := func(steps []step) map[string]string {
					runs++
					return play(t, s, mkdir(t, filepath.Join(s.root, strconv.Itoa(runs))), steps)
				}
				for seed := uint64(part + 1); seed <= sequences; seed += sequenceParts {
					steps := generate(seed)
					for what := range run(steps) {
						less := shorten(steps, func(part []step) bool { return run(part)[what] != "" })
						f := found{seed, less, run(less)[what]}
						mu.Lock()
						if best, ok := shortest[what]; !ok || len(less) < len(best.steps) || (len(less) == len(best.steps) && seed < best.seed) {
							shortest[what] = f
						}
						mu.Unlock()
					}
				}
			})
		}
	})
	for _, what := range slices.Sorted(maps.Keys(shortest)) {
		f := shortest[what]
		var b strings.Builder
		for i, st := range f.steps {
			fmt.Fprintf(&b, "\n  %d. %s", i+1, st)
		}
		t.Errorf("%s: broken by seed %d in %d steps%s\n  %s", what, f.seed, len(f.steps), &b, f.how)
	}
}
