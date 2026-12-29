package window

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The steps for alt-z hold only pane ids, places and kinds, and read back as
// they were written, the latest last (side-by-side requirement "The sessions
// on screen outlive the list and the terminal"; design.md of change 81, D 3;
// task 6.2 of change 81).
func TestStepsText(t *testing.T) {
	sts := []Step{
		{Hide: true, Col: 1, Before: Column{Code: "%3", Agent: "%4"}, After: Column{Agent: "%4"}, Focus: "%3"},
		{Col: 0, Before: Column{Code: "%5"}, After: Column{Code: "%7", Agent: "%8"}, Focus: "%5"},
		{Hide: true, Col: 2, Before: Column{Agent: "%9"}, Focus: "%9"},
		{Col: 0, After: Column{Code: "%1"}}, // from the list
	}
	text := stepsText(sts)
	if want := ",x 1 %3 %3 %4 - %4,n 0 %5 %5 - %7 %8,x 2 %9 - %9 - -,n 0 - - - %1 -"; text != want {
		t.Errorf("the steps' text is %q, want %q", text, want)
	}
	if !regexp.MustCompile(`^(,[xn] \d+( (%\d+|-)){5})*$`).MatchString(text) {
		t.Errorf("the steps' text %q holds more than kinds, places and pane ids", text)
	}
	got, err := parseSteps(text)
	if err != nil || !slices.Equal(got, sts) {
		t.Errorf("the steps read back as %v (%v), want %v", got, err, sts)
	}
	if got, err := parseSteps(""); err != nil || len(got) != 0 {
		t.Errorf("no steps read back as %v (%v)", got, err)
	}
	if _, err := parseSteps(",x 1 %3"); err == nil {
		t.Error("a step without all its fields reads back")
	}
}

// The code and the agent of a session join in one hidden window only when
// both are out of sight in windows of their own (design.md of change 81,
// D 4).
func TestRejoined(t *testing.T) {
	ps := panes{
		{id: "%3", code: inHex("a"), window: "2"}, {id: "%4", agent: inHex("a"), window: "3"}, // both hidden apart
		{id: "%5", code: inHex("b"), window: "0"}, {id: "%6", agent: inHex("b"), window: "4"}, // the code on screen
		{id: "%7", code: inHex("c"), window: "5"}, {id: "%8", agent: inHex("c"), window: "5"}, // together already
	}
	if got, want := strings.Join(ps.rejoined(), " "), "join-pane -d -v -s %4 -t %3 ;"; got != want {
		t.Errorf("rejoined %q, want %q", got, want)
	}
}

// A step can be undone exactly only while what it would bring back runs out
// of sight, belongs to no session that ended, and its column shows what the
// step left there (side-by-side requirement "alt-z skips what it cannot
// bring back exactly"; design.md of change 81, OD 10; task 6.4 of change 81).
func TestUndoable(t *testing.T) {
	ps := panes{{id: "%3", code: inHex("a")}, {id: "%4", agent: inHex("a")}, {id: "%5", code: inHex("b")}, {id: "%6", agent: inHex("b")}}
	hideA := Step{Hide: true, Col: 0, Before: Column{Code: "%3", Agent: "%4"}, After: Column{Agent: "%4"}, Focus: "%3"}
	onlyAgentA := Screen{List: "%0", Columns: []Column{{Agent: "%4", ID: "a"}, {Code: "%5", Agent: "%6", ID: "b"}}}
	noneEnded := func(string) bool { return false }
	for _, c := range []struct {
		name  string
		sc    Screen
		ags   []Agent
		ended func(string) bool
		want  bool
	}{
		{"A's code out of sight", onlyAgentA, nil, noneEnded, true},
		{"A's session ended", onlyAgentA, nil, func(id string) bool { return id == "a" }, false},
		{"A's code on screen again", Screen{List: "%0", Columns: []Column{{Code: "%3", Agent: "%4", ID: "a"}}}, nil, noneEnded, false},
		{"A's agent no longer in its column", Screen{List: "%0", Columns: []Column{{Code: "%5", Agent: "%6", ID: "b"}}}, nil, noneEnded, false},
	} {
		if got := c.sc.undoable(hideA, ps, c.ags, c.ended); got != c.want {
			t.Errorf("%s: undoable %v, want %v", c.name, got, c.want)
		}
	}
	hideB := Step{Hide: true, Col: 1, Before: Column{Code: "%5", Agent: "%6"}, After: Column{Code: "%5"}, Focus: "%6"}
	onlyCodeB := Screen{List: "%0", Columns: []Column{{Code: "%5", ID: "b"}}}
	if onlyCodeB.undoable(hideB, ps, []Agent{{Pane: "%6", Dead: true}}, noneEnded) {
		t.Error("a step that would bring back an agent that ended can be undone")
	}
	if !onlyCodeB.undoable(hideB, ps, []Agent{{Pane: "%6"}}, noneEnded) {
		t.Error("a step that would bring back a running agent cannot be undone")
	}
	if onlyCodeB.undoable(hideB, ps[:3], nil, noneEnded) {
		t.Error("a step that would bring back a pane that has gone can be undone")
	}
	focusOnly := Step{Col: 0, Before: Column{Code: "%5"}, After: Column{Code: "%5"}, Focus: "%9"}
	if onlyCodeB.undoable(focusOnly, ps, nil, noneEnded) {
		t.Error("an alt-n that only moved the focus can be undone when the pane that had it has gone")
	}
	focusOnly.Focus = "" // the list's, whichever pane it is now
	if !onlyCodeB.undoable(focusOnly, ps, nil, noneEnded) {
		t.Error("an alt-n that only moved the focus out of the list cannot be undone")
	}
}
