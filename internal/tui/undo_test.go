package tui

import (
	"fmt"
	"slices"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/hub"
	"github.com/aphelion-labs/aphelion/internal/session"
	"github.com/aphelion-labs/aphelion/internal/window"
)

// altZ presses alt-z in m and returns the new model and the answers of the
// Neovims it asked, each of which answers at once.
func altZ(m Model) (Model, []tea.Msg) {
	next, cmd := m.Update(keyPress("alt+z"))
	return next.(Model), needMsgs(cmd)
}

// alt-z with no step left says so and undoes nothing; with a step that
// adds no column it brings back the whole window and undoes it at once
// (side-by-side requirement "alt-z undoes the latest alt-n or alt-x",
// scenario "Nothing to bring back"; task 6.3 of change 81).
func TestAltZUndoes(t *testing.T) {
	m, f := besideOf(t, onScreenA, nil, codeA)
	_, msgs := altZ(m)
	if !slices.Equal(f.said, []string{nothingBack}) || len(f.undone) > 0 || len(msgs) > 0 {
		t.Errorf("with no step alt-z said %q, undid %v and asked %d Neovims", f.said, f.undone, len(msgs))
	}
	hidden := window.Undone{Step: window.Step{Hide: true, Before: window.Column{Code: "%c1", Agent: "%a1"}, After: window.Column{Code: "%c1"}}}
	m, f = besideOf(t, onScreenA, nil, codeA)
	f.steps = []window.Undone{hidden}
	wholes := f.wholes
	m, msgs = altZ(m)
	if len(f.undone) != 1 || f.undone[0] != hidden || len(msgs) > 0 || f.wholes != wholes+1 || m.sizing != nil {
		t.Errorf("alt-z undid %v, asked %d Neovims, brought back the whole window %d times", f.undone, len(msgs), f.wholes-wholes)
	}
}

// A step that brings back a column beside others asks each Neovim for room
// first, the column's own Neovim out of sight too: with room it is undone,
// without it alt-z says so and keeps it (side-by-side requirements "alt-z
// brings back what alt-x hid in its place", scenario "No room to bring it
// back", and "One more session fits when each Neovim keeps its need"; task
// 6.3 of change 81).
func TestAltZAsksForRoom(t *testing.T) {
	codeB := codeOf("%c2", "b", 0)
	back := window.Undone{Step: window.Step{Hide: true, Col: 1, Before: window.Column{Code: codeB.Pane}}, Adds: true}
	ws := window.Widths(besideWindow, 0, len(onScreenA)+1)
	for _, c := range []struct {
		name string
		need int
		done bool
	}{
		{"room", 1, true},
		{"no room", ws[0] + 1, false},
	} {
		m, f := besideOf(t, onScreenA, map[string]int{codeA.Pane: 1, codeB.Pane: c.need}, codeA, codeB)
		f.steps = []window.Undone{back}
		m, msgs := altZ(m)
		if len(msgs) != 2 || len(f.undone) > 0 {
			t.Fatalf("%s: %d Neovims answered, want a's and b's; undone before: %v", c.name, len(msgs), f.undone)
		}
		m = answer(m, msgs)
		if (len(f.undone) == 1) != c.done || len(f.steps) != map[bool]int{true: 0, false: 1}[c.done] {
			t.Errorf("%s: undone %v, steps left %v", c.name, f.undone, f.steps)
		}
		noRoom := fmt.Sprintf(noRoomText, slices.Min(window.Widths(besideWindow, m.listWidth(), 2)), c.need)
		if said := slices.Contains(f.said, noRoom); said == c.done {
			t.Errorf("%s: said %q, want %q: %v", c.name, f.said, noRoom, !c.done)
		}
	}
}

// An alt-z that waits is dropped once the focus has moved since its key, in
// whatever area it was typed, also when the list hears of the move only with
// the answer; news of a move from before the key, which tmux tells late, does
// not drop it, nor does the terminal's losing the focus (side-by-side
// requirement "The room question waits for no clock"). With the folder
// question open alt-z brings back a column too, and the question waits, as
// with alt-n.
func TestAltZWaitsUntilTheFocusMoves(t *testing.T) {
	back := window.Undone{Step: window.Step{Hide: true, Col: 1, Before: window.Column{Code: "%c2"}}, Adds: true}
	for _, c := range []struct {
		name   string
		before []string
		moves  int
		then   tea.Msg
		done   bool
	}{
		{"news of an earlier move", nil, 0, focusMovedMsg{}, true},
		{"the list lost the focus before", nil, 0, tea.BlurMsg{}, true},
		{"a move, and its news", nil, 1, focusMovedMsg{}, false},
		{"away and back, and no news yet", nil, 2, nil, false},
		{"with the folder question", []string{"a"}, 0, nil, true},
	} {
		m, f := besideOf(t, onScreenA, map[string]int{codeA.Pane: 1}, codeA)
		f.steps = []window.Undone{back}
		m, msgs := altZ(press(m, c.before...))
		f.moves += c.moves
		if c.then != nil {
			m = update(m, c.then)
			if (m.sizing != nil) != c.done {
				t.Errorf("%s: it still waits: %v", c.name, m.sizing != nil)
			}
		}
		m = answer(m, msgs)
		if (len(f.undone) == 1) != c.done {
			t.Errorf("%s: undone %v, want it undone: %v", c.name, f.undone, c.done)
		}
		if (m.folder != nil) != (c.before != nil) {
			t.Errorf("%s: the folder question is open: %v", c.name, m.folder != nil)
		}
	}
}

// alt-z skips a step that would bring back what belongs to a session the
// hub lists as exited (side-by-side requirement "alt-z skips what it cannot
// bring back exactly"; task 6.4 of change 81).
func TestAltZSkipsExited(t *testing.T) {
	m, f := besideOf(t, onScreenA, nil, codeA)
	var evs []feed.Event
	for _, id := range []string{"a", "b", "c"} {
		ev := hubLists(id, session.StatusWorking, 0)
		if id == "c" {
			ev.Status = session.StatusExited
		}
		ev.CWD = t.TempDir()
		evs = append(evs, ev)
	}
	m = update(m, listMsg(hub.List{Sessions: evs}))
	ofB := window.Undone{Step: window.Step{Hide: true, Before: window.Column{Code: "%c2", Agent: "%a2", ID: "b"}, After: window.Column{Code: "%c2"}}}
	ofC := window.Undone{Step: window.Step{Hide: true, Before: window.Column{Code: "%c3", Agent: "%a3", ID: "c"}, After: window.Column{Code: "%c3"}}}
	f.steps = []window.Undone{ofB, ofC}
	altZ(m)
	if len(f.undone) != 1 || f.undone[0] != ofB {
		t.Errorf("alt-z undid %v, want b's step only", f.undone)
	}
}

// alt-x, which tmux hands to the list from the pane to hide, hides it also
// while the quit question is shown; alt-n records what it changed from the
// window as it was (side-by-side requirements "alt-x hides the area with the
// focus" and "alt-z goes back to what was there before alt-n"; tasks 6.1,
// 6.2 and 6.5 of change 81).
func TestAltXAndAltNSteps(t *testing.T) {
	m, f := besideOf(t, onScreenA, nil, codeA)
	m = press(m, "alt+x")
	if f.hides != 1 {
		t.Errorf("alt-x hid %d times, want once", f.hides)
	}
	m = press(m, "q", "alt+x")
	if f.hides != 2 {
		t.Errorf("alt-x in the quit question hid %d times in all, want twice", f.hides)
	}
	m = press(m, "n") // stays
	press(m, "alt+n")
	if len(f.jumps) != 1 || !slices.Equal(f.jumps[0].Columns, onScreenA) {
		t.Errorf("alt-n recorded %v, want one step from a on screen", f.jumps)
	}
}
