package tui

import (
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/exp/teatest/v2"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/hub"
	"github.com/aphelion-labs/aphelion/internal/session"
	"github.com/aphelion-labs/aphelion/internal/window"
)

// keyLineRow is the window's last row, the key line, so that in a terminal h
// rows high the list's pane in full screen has h - keyLineRow - titleRow
// (requirement "One line shows aphelion's keys").
const keyLineRow = 1

// helpIn is the key help in a terminal w by h, opened in the list beside a
// session's code and agent, over the whole window as the help zooms it,
// with the hub serving evs.
func helpIn(w, h int, evs ...feed.Event) (Model, *fakeWindow) {
	f := &fakeWindow{width: w, code: true}
	return press(inWindow(f, w, h-keyLineRow, evs...), "?"), f
}

// helpWant is the key help's groups, keys and texts in their order, as the
// requirement "The key help lists every active key" lists them: a heading,
// or a key's names and its text.
var helpWant = []string{
	"Everywhere",
	"alt-w | to the list, from anywhere",
	"alt-g | to the agent; from the list, the one used last; back to the code",
	"alt-n | to the next session that waits",
	"alt-s | this area over the whole window, and back",
	"alt-x | hide the code or the agent you are in",
	"alt-z | undo the latest alt-n or alt-x",
	"In the list",
	"j ↓ | next session",
	"k ↑ | previous session",
	"enter | open its code",
	"ctrl-v | open its code beside the session used last",
	"a | start a new agent in a folder",
	"d | show what changed in its folder",
	"ctrl-l | from the list to the code",
	"? | this help; esc, q or ? closes it",
	"q ctrl+c | quit",
	"In your code (normal mode)",
	"ctrl-h | to the split on the left, then the session there, then the list",
	"ctrl-l | to the split on the right, then the session there, or Neovim's own",
}

// statesWant are the states the help explains, each its word and text
// (requirement "The key help explains what a session does").
var statesWant = []string{
	"permission | wants your permission",
	"question | wants your answer",
	"working | is at work",
	"compacting | a word of the agent's own",
	"idle 60s+ | idle for more than a minute",
	"idle | has finished its turn",
	"exited | has ended",
	"code open | only its code is still here",
}

// columns splits a line of the help at its gaps of two spaces or more.
var columns = regexp.MustCompile(` {2,}`)

// helpParts reads the help's lines of m as helpWant and statesWant write
// them: the rule, the keys and the states, beside the keys or below them,
// and the empty rows between the first and the last line that is not empty.
func helpParts(m Model) (rule string, keys, states []string, inner int) {
	lines := trimEnd(below(m))
	col := -1 // the column of the states beside the keys
	for _, l := range lines {
		rs := []rune(l)
		if i := strings.Index(l, helpStatesHeading); i >= 0 && strings.TrimSpace(l[:i]) != "" {
			col = len(rs) - len([]rune(l[i:]))
		}
	}
	start := slices.IndexFunc(lines, func(l string) bool { return l != "" })
	inStates := false
	for _, l := range lines[start:] {
		if l == "" {
			inner++
			continue
		}
		left, right := []rune(l), ""
		if col >= 0 && len(left) > col && (len(keys) > 0 || strings.Contains(l, window.HelpEverywhere)) {
			left, right = left[:col], string(left[col:])
		}
		text := strings.TrimSpace(string(left))
		if text == helpStatesHeading {
			inStates = true
			continue
		}
		if inStates {
			right, text = text, ""
		}
		switch fields := columns.Split(text, -1); {
		case text == "":
		case len(keys) == 0 && text != window.HelpEverywhere:
			rule = strings.TrimSpace(rule + " " + text)
		case len(fields) == 1:
			keys = append(keys, text)
		default:
			keys = append(keys, strings.Join(fields[:len(fields)-1], " ")+" | "+fields[len(fields)-1])
		}
		if right = strings.TrimSpace(right); right != "" && right != helpStatesHeading {
			fields := columns.Split(right, -1)
			_, word, _ := strings.Cut(fields[0], " ")
			states = append(states, word+" | "+strings.Join(fields[1:], " "))
		}
	}
	return rule, keys, states, inner
}

// The help shows the rule, then every key of the window's one table in its
// group with its text, whatever the list shows, and the states with theirs
// where the rows allow (requirements "The key help lists every active key",
// scenarios "The groups, their keys and texts", "Help is complete" and "Help
// with an empty list", "The key help starts with the rule of its groups" and
// "The key help explains what a session does"; task 5.4 of change 138).
func TestHelpIsComplete(t *testing.T) {
	for name, evs := range map[string][]feed.Event{"sessions": drawn(), "no session": nil} {
		m, _ := helpIn(smallW, smallH, evs...)
		rule, keys, states, _ := helpParts(m)
		if rule != window.HelpRule {
			t.Errorf("%s: the rule reads %q, want %q", name, rule, window.HelpRule)
		}
		if !slices.Equal(keys, helpWant) {
			t.Errorf("%s: the help lists\n%q\nwant\n%q", name, keys, helpWant)
		}
		if states != nil {
			t.Errorf("%s: at 80x24 the help shows states %q", name, states)
		}
		m, _ = helpIn(largeHelpW, largeHelpH, evs...)
		if _, _, states, _ := helpParts(m); !slices.Equal(states, statesWant) {
			t.Errorf("%s: the help explains\n%q\nwant\n%q", name, states, statesWant)
		}
	}
}

// The sizes of the help's goldens and scenarios (task 5.4 of change 138):
// the window-look widths 180, 100 and 80 (issue #125, AC3), and at 80
// columns the heights where the help leaves out its parts one by one, three
// rows more since ctrl-v, alt-x and alt-z (tui requirement "The key help
// leaves out empty rows first, then the states, then the rule" of change
// 81).
const (
	largeHelpW, largeHelpH = 180, 48
	belowW, belowH         = 100, 40
	noEmptyH               = 33
	noRuleH                = 22
	tinyH                  = 12
)

// The states stand beside the keys at 180 columns and below them at 100;
// short of rows the help leaves out the empty rows, then the states, then
// the rule, and where even the keys do not fit it ends in …, never with a
// line wider than the terminal (requirements "The key help fills the
// window", "The states stand beside the keys where there is room", "The key
// help leaves out empty rows first, then the states, then the rule" and "A
// key help cut by the height ends with a sign").
func TestHelpLayout(t *testing.T) {
	for _, c := range []struct {
		name           string
		w, h           int
		rule, empty    bool
		states, beside bool
		cut            bool
	}{
		{"Beside the keys", largeHelpW, largeHelpH, true, true, true, true, false},
		{"Below the keys", belowW, belowH, true, true, true, false, false},
		{"Without the empty rows", smallW, noEmptyH, true, false, true, false, false},
		{"At 80x24", smallW, smallH, true, false, false, false, false},
		{"Without the rule", smallW, noRuleH, false, false, false, false, false},
		{"A very short terminal", smallW, tinyH, false, false, false, false, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			m, _ := helpIn(c.w, c.h, drawn()...)
			lines := below(m)
			if len(lines) != c.h-keyLineRow-titleRow {
				t.Errorf("the help has %d lines, want %d", len(lines), c.h-keyLineRow-titleRow)
			}
			for i, l := range strings.Split(m.screen(), "\n") {
				if ansi.StringWidth(l) > c.w {
					t.Errorf("line %d is %d cells wide: %q", i+1, ansi.StringWidth(l), ansi.Strip(l))
				}
			}
			rule, keys, states, inner := helpParts(m)
			if (rule != "") != c.rule || (inner > 0) != c.empty || (states != nil) != c.states {
				t.Errorf("rule %q, %d empty rows, states %q; want rule %v, empty rows %v, states %v:\n%s",
					rule, inner, states, c.rule, c.empty, c.states, plain(m))
			}
			if c.states && !slices.Equal(states, statesWant) {
				t.Errorf("the states are %q, want every one whole", states)
			}
			heading := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, helpStatesHeading) })
			if c.states && strings.Contains(lines[max(heading, 0)], window.HelpEverywhere) != c.beside {
				t.Errorf("the states stand beside the keys: %v, want %v:\n%s", !c.beside, c.beside, plain(m))
			}
			last := trimEnd(lines)[len(trimEnd(lines))-1]
			if strings.HasSuffix(last, tail) != c.cut {
				t.Errorf("the last row %q ends in %s: %v, want %v", last, tail, !c.cut, c.cut)
			}
			if !c.cut && !slices.Equal(keys, helpWant) {
				t.Errorf("the keys are\n%q\nwant every one whole:\n%q", keys, helpWant)
			}
			if c.cut && (len(lines) != len(trimEnd(lines)) || keys[0] != window.HelpEverywhere) {
				t.Errorf("the help does not show the keys from its first row to its last:\n%s", plain(m))
			}
		})
	}
}

// helpShape is the help of m as a word: R the rule, 1 to 3 the groups, S the
// states, each once whatever its rows, and . each empty row before the last
// row that is not.
func helpShape(m Model) string {
	parts := map[string]string{window.HelpEverywhere: "1", window.HelpList: "2", window.HelpCode: "3", helpStatesHeading: "S"}
	shape := ""
	for _, l := range trimEnd(below(m)) {
		text := strings.TrimSpace(l)
		switch part := parts[text]; {
		case text == "":
			shape += "."
		case part != "":
			shape += part
		case strings.Trim(shape, ".") == "":
			shape += "R"
		}
	}
	return shape
}

// As the rows get fewer, the empty row at the top goes first, then those
// between the parts, the lowest first, then the states, then the rule, each
// time with the empty rows that then fit (requirement "The key help leaves
// out empty rows first, then the states, then the rule").
func TestHelpEmptyRows(t *testing.T) {
	for _, c := range []struct {
		rows  int // of the help, below its title bar and above the key line
		shape string
	}{
		{37, ".R.1.2.3.S"},
		{36, ".R.1.2.3.S"},
		{35, "R.1.2.3.S"}, // 80x37
		{34, "R.1.2.3S"},
		{33, "R.1.23S"},
		{32, "R.123S"},
		{31, "R123S"}, // 80x33
		{30, ".R.1.2.3"},
		{26, ".R.1.2.3"},
		{25, "R.1.2.3"},
		{24, "R.1.23"},
		{23, "R.123"},
		{22, "R123"}, // 80x24
		{21, "1.23"},
		{20, "123"}, // 80x22
	} {
		m, _ := helpIn(smallW, c.rows+keyLineRow+titleRow, drawn()...)
		if got := helpShape(m); got != c.shape {
			t.Errorf("in %d rows the help is %s, want %s:\n%s", c.rows, got, c.shape, plain(m))
		}
	}
}

// At 80x24, over code and an agent, the help fills the 22 rows between the
// list's title bar and the key line to the last, every key and its text
// whole, and no line ends in … (scenarios "Over code and agent at 80x24" and
// "At 80x24").
func TestHelpFillsEightyByTwentyFour(t *testing.T) {
	m, _ := helpIn(smallW, smallH, drawn()...)
	lines := below(m)
	if want := smallH - keyLineRow - titleRow; len(trimEnd(lines)) != want {
		t.Errorf("the help has %d rows, want %d:\n%s", len(lines), want, plain(m))
	}
	if _, keys, _, _ := helpParts(m); !slices.Equal(keys, helpWant) {
		t.Errorf("the keys are\n%q\nwant every one whole:\n%q", keys, helpWant)
	}
	for _, l := range lines {
		if strings.HasSuffix(l, tail) {
			t.Errorf("line %q ends in %s", l, tail)
		}
	}
}

// helpSizes are the sizes of the help's goldens (task 5.4 of change 138).
var helpSizes = [][2]int{
	{largeHelpW, largeHelpH}, {belowW, belowH}, {smallW, noEmptyH}, {smallW, smallH}, {smallW, noRuleH}, {smallW, tinyH},
}

// TestHelpScreens compares the key help at each of helpSizes in Moonfly, in
// GitHub Light and without colour with golden files in testdata (task 5.4 of
// change 138). Run go test ./internal/tui -update to rewrite them, and look
// at them drawn.
func TestHelpScreens(t *testing.T) {
	for _, size := range helpSizes {
		m, _ := helpIn(size[0], size[1], drawn()...)
		for name, m := range looks(m) {
			t.Run(fmt.Sprintf("help-%dx%d-%s", size[0], size[1], name), func(t *testing.T) {
				teatest.RequireEqualOutput(t, []byte(m.screen()))
				checkIcons(t, m)
			})
		}
	}
}

// The help's headings are bold in the strong text, its key names and the
// rule's key bold in blue, its texts in the normal text, and each state's
// icon and word in the colour the list gives them (requirements "The key
// help tells headings, keys and texts apart" and "The key help explains what
// a session does"; window-look requirement "Each colour has one meaning").
func TestHelpColours(t *testing.T) {
	for _, s := range schemes {
		th := nord
		if s.light {
			th = latte
		}
		m, _ := helpIn(largeHelpW, largeHelpH, drawn()...)
		screen := reported(m, th).screen()
		blue, strong, normal := fgOf(s.word(meaningKeys, surfaceDetails)), fgOf(s.text(textStrong, surfaceDetails)), fgOf(s.text(textNormal, surfaceDetails))
		for _, k := range []string{"alt", "alt-w", "j  ↓", "q  ctrl+c", "ctrl-h"} {
			if l := lookAt(t, screen, k); l.fg != blue || !l.bold {
				t.Errorf("%s: key %q drawn %+v, want bold and blue", s.name, k, l)
			}
		}
		for _, h := range []string{window.HelpEverywhere, window.HelpList, window.HelpCode, helpStatesHeading} {
			if l := lookAt(t, screen, h); l.fg != strong || !l.bold {
				t.Errorf("%s: heading %q drawn %+v, want bold in the strong text", s.name, h, l)
			}
		}
		for _, text := range []string{"next session", "quit", "wants your answer", "has ended"} {
			if l := lookAt(t, screen, text); l.fg != normal || l.bold {
				t.Errorf("%s: text %q drawn %+v, want the normal text", s.name, text, l)
			}
		}
		for word, want := range map[string]string{
			"permission": fgOf(s.word(meaningWait, surfaceDetails)), "working": fgOf(s.word(meaningWork, surfaceDetails)),
			"compacting": fgOf(s.word(meaningBusy, surfaceDetails)), "idle": fgOf(s.text(textQuiet, surfaceDetails)),
		} {
			if l := lookAt(t, screen, word); l.fg != want {
				t.Errorf("%s: state %q drawn %+v, want %s", s.name, word, l, want)
			}
		}
	}
}

// helpCodeAgent is the list beside the code and the agent of a session that
// waits, with the agent's session selected, in a terminal 80x24.
func helpCodeAgent(t *testing.T) (Model, *fakeWindow) {
	t.Helper()
	m, f := withAgent(t, "/src/app")
	a := agentOf("s-a", "review", fakeAgentPid, "/src/app")
	b := agentOf("s-b", "other", 0, "/src/other")
	m = update(m, listMsg(hub.List{Sessions: []feed.Event{a, b}}))
	m = update(m, paneOf(smallW, smallH-keyLineRow))
	return selectRow(t, m, "other"), f
}

// While the help is shown, esc, q and ? close it and bring back the window
// as it was, the list's keys do nothing, q asks no quit question, ctrl-l
// closes it and moves to the code, and ctrl+c quits as in the list
// (requirements "Keys", scenario "q in the key help", "The key help takes
// the list's keys", "The window's own keys still work from the key help"
// and "ctrl-l moves from the list to the code", scenario "From the key
// help"; task 5.2 of change 138).
func TestHelpKeys(t *testing.T) {
	for _, k := range []string{"esc", "q", "?"} {
		m, f := helpCodeAgent(t)
		before := m.screen()
		m = press(m, "?")
		if !m.help || f.zooms != 1 {
			t.Fatalf("? shows the help %v and zoomed the list %d times", m.help, f.zooms)
		}
		next, cmd := m.Update(keyPress(k))
		m = next.(Model)
		if m.help || f.wholes != 1 || f.zoomed || m.asking != nil || cmd != nil && reflect.DeepEqual(cmd(), tea.Quit()) {
			t.Errorf("%s: help %v, %d ends of full screen, question %v", k, m.help, f.wholes, m.asking != nil)
		}
		if m.screen() != before || m.selID != "s-b" {
			t.Errorf("%s: the list is not as before the help:\n%s", k, plain(m))
		}
	}

	m, f := helpCodeAgent(t)
	m = press(m, "?", "j", "k", "down", "enter", "a", "g", "/")
	if !m.help || len(f.shown) != 0 || m.asking != nil || m.folder != nil || f.wholes != 0 {
		t.Errorf("the list's keys did something under the help: help %v, code shown %v, question %v, folder %v",
			m.help, f.shown, m.asking != nil, m.folder != nil)
	}
	if m = press(m, "?"); m.selID != "s-b" || m.help {
		t.Errorf("after ? the selection is %q and the help is shown %v", m.selID, m.help)
	}

	m, f = helpCodeAgent(t)
	m = press(m, "?", "ctrl+l")
	if m.help || f.focused != 1 || f.wholes != 1 {
		t.Errorf("ctrl-l: help %v, %d moves to the code, %d ends of full screen", m.help, f.focused, f.wholes)
	}

	m, f = helpCodeAgent(t)
	a := agentOf("s-a", "review", fakeAgentPid, "/src/app")
	a.Status = session.StatusWaitingQuestion
	m = update(m, listMsg(hub.List{Sessions: []feed.Event{a, agentOf("s-b", "other", 0, "/src/other")}}))
	m = update(press(m, "?"), altN)
	if m.help || !slices.Equal(f.agentAt, []string{"s-a"}) || f.zoomed {
		t.Errorf("alt-n: help %v, agents shown %q, full screen %v", m.help, f.agentAt, f.zoomed)
	}

	for name, m := range map[string]Model{"in the window": inWindow(&fakeWindow{width: smallW}, smallW, smallH), "outside": listed(smallW, smallH, drawn()...)} {
		m = press(m, "?")
		if _, cmd := m.Update(keyPress("ctrl+c")); cmd == nil || !reflect.DeepEqual(cmd(), tea.Quit()) {
			t.Errorf("%s: ctrl+c in the help does not quit", name)
		}
		next, cmd := m.Update(keyPress("q"))
		if next.(Model).help || cmd != nil && reflect.DeepEqual(cmd(), tea.Quit()) {
			t.Errorf("%s: q in the help quits or leaves it shown", name)
		}
	}
}

// ? fills the window with the list's pane only when it does not fill it
// yet, and closing the help brings back only what the help changed; whatever
// else ends the full screen closes the help, a focus loss or a new size of
// the terminal alone does not; the key line names the help's keys while it
// is shown and the list's own once it is closed (requirements "The key help
// fills the window", "Closing the key help brings back the window as it
// was", scenario "The list was in full screen", and "One line shows
// aphelion's keys", scenario "The key help"; tasks 5.1 and 5.3 of change
// 138).
func TestHelpZoom(t *testing.T) {
	m, f := helpCodeAgent(t)
	m = press(m, "?")
	if want := []window.Item{{Keys: "esc q ?", Does: "close"}}; !slices.Equal(f.asked, want) {
		t.Errorf("the key line names %q, want %q", f.asked, want)
	}
	m = update(m, tea.BlurMsg{})
	m = update(m, paneOf(smallW-1, smallH-keyLineRow))
	if !m.help {
		t.Fatal("a focus loss or a new size in full screen closed the help")
	}
	f.zoomed = false // alt-s, or select-pane without -Z
	m = update(m, paneOf(smallW/thirds, smallH-keyLineRow))
	if m.help || f.wholes != 0 || f.asked != nil {
		t.Errorf("after the full screen ended: help %v, %d ends of full screen, key line %q", m.help, f.wholes, f.asked)
	}

	m, f = helpCodeAgent(t)
	f.zoomed = true // alt-s in the list
	m = press(m, "?", "?")
	if f.zooms != 0 || f.wholes != 0 || !f.zoomed || m.help {
		t.Errorf("with the list in full screen: %d zooms, %d ends of full screen, full screen %v, help %v", f.zooms, f.wholes, f.zoomed, m.help)
	}

	f = &fakeWindow{width: smallW}
	m = press(inWindow(f, smallW, smallH, drawn()...), "?")
	m = update(m, paneOf(smallW, smallH-keyLineRow-1))
	if f.zooms != 0 || !m.help {
		t.Errorf("with the list alone: %d zooms, help %v", f.zooms, m.help)
	}
}
