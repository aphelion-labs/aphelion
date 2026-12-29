package tui

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/hub"
	"github.com/aphelion-labs/aphelion/internal/session"
	"github.com/aphelion-labs/aphelion/internal/window"
)

// besideWindow is the width of the window of these tests, which the list's
// pane and the sessions on screen share.
const besideWindow = 120

// besideOf is the list on thisHost with sessions a, b and c, b selected, in
// a window whose sessions on screen are cols, the first used last, with the
// Neovims eds, which answer needs.
func besideOf(t *testing.T, cols []window.Column, needs map[string]int, eds ...window.Editor) (Model, *fakeWindow) {
	t.Helper()
	f := &fakeWindow{width: besideWindow, code: len(cols) > 0, editors: eds, cols: cols, needs: needs}
	if cols == nil {
		f.cols = []window.Column{} // nothing on screen, which the fake would take from what stands beside the list
	}
	m := answered(Model{home: home, clock: clockAt(now), win: f, host: thisHost})
	m = update(m, tea.WindowSizeMsg{Width: besideWindow, Height: largeH})
	var evs []feed.Event
	for _, id := range []string{"a", "b", "c"} {
		ev := hubLists(id, session.StatusWorking, 0)
		ev.CWD = t.TempDir()
		evs = append(evs, ev)
	}
	m = update(m, listMsg(hub.List{Sessions: evs}))
	m = press(m, "j")
	if m.selID != "b" {
		t.Fatalf("selected %q, want b", m.selID)
	}
	return m, f
}

// ctrlV presses ctrl-v in m and returns the new model and the answers of the
// Neovims it asked, each of which answers at once.
func ctrlV(m Model) (Model, []tea.Msg) {
	next, cmd := m.Update(keyPress("ctrl+v"))
	return next.(Model), needMsgs(cmd)
}

// needMsgs runs cmd and returns the answers of Neovims among its messages.
func needMsgs(cmd tea.Cmd) []tea.Msg {
	if cmd == nil {
		return nil
	}
	var out []tea.Msg
	switch msg := cmd().(type) {
	case tea.BatchMsg:
		for _, c := range msg {
			out = append(out, needMsgs(c)...)
		}
	case needMsg:
		out = append(out, msg)
	}
	return out
}

// answer hands m each answer.
func answer(m Model, msgs []tea.Msg) Model {
	for _, msg := range msgs {
		m = update(m, msg)
	}
	return m
}

// codeA is session a's Neovim, on screen.
var codeA = codeOf("%c1", "a", 0)

// onScreenA is session a's code on screen, alone.
var onScreenA = []window.Column{{Code: "%c1", ID: "a"}}

// ctrl-v shows b beside a when a's Neovim keeps what it needs, and b's
// column, without a Neovim, needs what a's needs; with a need larger than
// the narrower column would get, it says so and shows nothing; it brings
// back the whole window before a's Neovim answers (side-by-side
// requirements "ctrl-v opens a session beside the one used last", "One more
// session fits when each Neovim keeps its need", "A column without a Neovim
// to ask needs what the others need" and "Without room nothing on screen
// changes"; tasks 3.1, 4.1 and 4.2 of change 81).
func TestBesideRoom(t *testing.T) {
	m, _ := besideOf(t, onScreenA, nil, codeA)
	ws := window.Widths(besideWindow, m.listWidth(), len(onScreenA)+1)
	for _, c := range []struct {
		name  string
		need  int
		shown bool
	}{
		{"as wide as the narrower", slices.Min(ws), true},
		{"one more than the narrower", slices.Min(ws) + 1, false},
	} {
		m, f := besideOf(t, onScreenA, map[string]int{codeA.Pane: c.need}, codeA)
		wholes := f.wholes
		m, msgs := ctrlV(m)
		if len(msgs) != 1 {
			t.Fatalf("%s: %d Neovims answered, want a's", c.name, len(msgs))
		}
		if f.wholes != wholes+1 {
			t.Errorf("%s: before a's Neovim answered, ctrl-v brought back the whole window %d times, want once", c.name, f.wholes-wholes)
		}
		m = answer(m, msgs)
		if shown := slices.ContainsFunc(f.besides, func(s shownCode) bool { return s.ID == "b" }); shown != c.shown || len(f.besides) > 1 {
			t.Errorf("%s: shown beside %v, want b: %v", c.name, f.besides, c.shown)
		}
		noRoom := fmt.Sprintf(noRoomText, slices.Min(ws), c.need)
		if said := slices.Contains(f.said, noRoom); said == c.shown {
			t.Errorf("%s: said %q, want %q: %v", c.name, f.said, noRoom, !c.shown)
		}
		if m.sizing != nil || len(f.shown) > 0 {
			t.Errorf("%s: still asking %v, or shown in place of a: %v", c.name, m.sizing, f.shown)
		}
	}
}

// The selected session's own Neovim out of sight is asked too, and its need
// counts for its column; a column of an agent alone counts as needing the
// most that a Neovim needs; with no Neovim to ask, nothing fits (OD 1).
func TestBesideAsksEachNeovim(t *testing.T) {
	codeB := codeOf("%c2", "b", 0)
	m, f := besideOf(t, onScreenA, map[string]int{codeA.Pane: 1, codeB.Pane: besideWindow}, codeA, codeB)
	m, msgs := ctrlV(m)
	if len(msgs) != 2 {
		t.Fatalf("%d Neovims answered, want a's and b's", len(msgs))
	}
	answer(m, msgs)
	if len(f.besides) > 0 || len(f.said) != 1 || !strings.HasPrefix(f.said[0], "No room for one more") {
		t.Errorf("b's own Neovim needs the whole window, but shown %v, said %q", f.besides, f.said)
	}

	agentAlone := []window.Column{{Code: "%c1", ID: "a"}, {Agent: "%a3", ID: "c"}}
	m, f = besideOf(t, agentAlone, map[string]int{codeA.Pane: besideWindow / len(agentAlone)}, codeA)
	m, msgs = ctrlV(m)
	answer(m, msgs)
	if len(f.besides) > 0 {
		t.Errorf("the column of c's agent needs what a's Neovim needs, but b is shown: %v", f.besides)
	}

	m, f = besideOf(t, []window.Column{{Agent: "%a1", ID: "a"}}, nil)
	m, msgs = ctrlV(m)
	if len(msgs) > 0 || m.sizing != nil || !slices.Equal(f.said, []string{noNeovimText}) || len(f.besides) > 0 {
		t.Errorf("with no Neovim to ask: asked %d, said %q, shown %v", len(msgs), f.said, f.besides)
	}
}

// While a Neovim has not answered, the key line says whose it waits for and
// nothing is shown; the next key, also one that opens a question or the key
// help, or the focus moving elsewhere, drops the ctrl-v, and an answer after
// that changes nothing (side-by-side requirement
// "The room question waits for no clock"; OD 2; task 4.1 of change 81).
func TestBesideWaitsForNoClock(t *testing.T) {
	for name, away := range map[string]tea.Msg{
		"j": keyPress("j"), "the folder question": keyPress("a"), "the quit question": keyPress("q"),
		"the key help": keyPress("?"), "the focus moves": focusMovedMsg{},
	} {
		m, f := besideOf(t, onScreenA, nil, codeA)
		m = update(m, keyPress("ctrl+v")) // a's Neovim does not answer
		ask := m.sizing
		if ask == nil || len(f.asked) != 1 || !strings.Contains(f.asked[0].Does, fmt.Sprintf(waitsText, codeA.Name)) {
			t.Fatalf("%s: waiting %v, the key line says %q", name, ask, f.asked)
		}
		if away == (focusMovedMsg{}) {
			f.moves++
		}
		m = update(m, away)
		if m.sizing != nil || len(f.asked) > 0 && strings.HasPrefix(f.asked[0].Does, "Waiting") {
			t.Errorf("%s: still waits %v, the key line says %q", name, m.sizing, f.asked)
		}
		update(m, needMsg{ask: ask, pane: codeA.Pane, need: 1})
		if len(f.besides) > 0 || len(f.said) > 0 {
			t.Errorf("%s: the late answer showed %v, said %q", name, f.besides, f.said)
		}
	}

	m, f := besideOf(t, onScreenA, map[string]int{codeA.Pane: 1}, codeA)
	m, msgs := ctrlV(m)
	f.moves += 2 // elsewhere and back, before the list hears of it
	answer(m, msgs)
	if len(f.besides) > 0 {
		t.Errorf("shown after the focus went elsewhere and came back: %v", f.besides)
	}
}

// With no session on screen, and on a session on screen, ctrl-v does what
// enter does and asks no Neovim (side-by-side requirements "ctrl-v opens a
// session beside the one used last", scenario "Nothing on screen", and "A
// session on screen is never shown twice", scenario "ctrl-v on a session on
// screen"; tasks 3.1 and 3.3 of change 81).
func TestBesideAsEnter(t *testing.T) {
	m, f := besideOf(t, nil, nil)
	m, msgs := ctrlV(m)
	if len(msgs) > 0 || m.sizing != nil || len(f.shown) != 1 || f.shown[0].ID != "b" {
		t.Errorf("nothing on screen: asked %d, shown %v", len(msgs), f.shown)
	}
	m, f = besideOf(t, []window.Column{{Code: "%c1", ID: "a"}, {Code: "%c2", ID: "b"}}, nil, codeA, codeOf("%c2", "b", 0))
	m, msgs = ctrlV(m)
	if len(msgs) > 0 || m.sizing != nil || len(f.shown) != 1 || f.shown[0].ID != "b" || len(f.besides) > 0 {
		t.Errorf("b on screen: asked %d, shown %v, beside %v", len(msgs), f.shown, f.besides)
	}
}

// Without colour the rows of the sessions on screen end with the mark of a
// session on screen after their status, and no other row does; the mark is
// an icon with room for a space after it, which a surface fills, counted in
// the list's width, and it goes with the next look at the window once its
// session left the screen
// (side-by-side requirement "The list marks the sessions on screen", both
// scenarios; window-look requirement "Each icon takes one cell and a space";
// task 8.2 of change 81).
func TestOnScreenMark(t *testing.T) {
	m, f := besideOf(t, []window.Column{{Code: "%c1", ID: "a"}, {Agent: "%a2", ID: "b"}}, nil, codeA)
	m.noColor = true
	marked := func(m Model) string {
		var ids []string
		for i, r := range m.rows {
			if strings.HasSuffix(listRows(m)[i], listStatus(r)+" "+iconOnScreen) {
				ids = append(ids, r.id)
			}
		}
		return strings.Join(ids, " ")
	}
	if got := marked(m); got != "a b" {
		t.Errorf("the rows of %q end with the mark, want a and b", got)
	}
	// Without colour no line ends in spaces; with it the row's surface
	// fills the mark's space.
	coloured := reported(m, nord)
	coloured.noColor = false
	if n := strings.Count(ansi.Strip(coloured.screen()), iconOnScreen+iconGap); n != 2 {
		t.Errorf("%d marks with a space after them, want 2:\n%s", n, plain(m))
	}
	if got, want := m.listWidth(), rowWidth(len("name-a"), len(session.StatusWorking))+onScreenW; got != want {
		t.Errorf("the list's pane is %d columns wide, want %d with the mark", got, want)
	}
	f.cols = []window.Column{{Code: "%c1", ID: "a"}}
	m = press(m, "alt+x")
	if got := marked(m); got != "a" {
		t.Errorf("after alt-x the rows of %q end with the mark, want a", got)
	}
}

// alt-g, which tmux hands to the list from the list's pane, asks the window
// for the agent of the session used last, also while the key help is shown,
// and changes nothing in the list (agents requirement "alt-g stays in its
// column", scenario "From the list"; task 5.3 of change 81).
func TestAltGInTheList(t *testing.T) {
	for _, keys := range [][]string{{"alt+g"}, {"?", "alt+g"}} {
		m, f := besideOf(t, onScreenA, nil, codeA)
		m = press(m, keys...)
		if f.toAgent != 1 || m.selID != "b" || len(f.shown) > 0 {
			t.Errorf("after %q: %d calls of FocusAgent, want 1; selected %q, shown %v", keys, f.toAgent, m.selID, f.shown)
		}
	}
}
