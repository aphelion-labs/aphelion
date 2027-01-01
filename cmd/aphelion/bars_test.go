package main

// Tests of the title bars that tmux draws at the top of the list, the code
// and the agent (issue #125), on tmux servers of their own, with a real
// Neovim and a stand-in for the agent.

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/session"
)

// iconQuestion is the icon of waiting: question (ADR 0053, "Icons").
const iconQuestion = "\U000F0186"

// topLine is the first line of the user's terminal, which holds the title
// bars of the list and of the code beside it (level).
func topLine(user tmuxServer) string {
	top, _, _ := strings.Cut(user.run("capture-pane", "-p", "-t", userPane), "\n")
	return level(top)
}

// topShows waits until the first line of the user's terminal holds each of
// want, but for spaces at its end, which capture-pane leaves out at the end
// of the line, and none of not.
func topShows(t *testing.T, user tmuxServer, want []string, not ...string) {
	t.Helper()
	waitUntil(t, fmt.Sprintf("the first line holds %q and not %q", want, not), func() (bool, string) {
		top := topLine(user)
		for _, w := range want {
			if !strings.Contains(top, strings.TrimRight(w, " ")) {
				return false, top
			}
		}
		for _, n := range not {
			if strings.Contains(top, n) {
				return false, top
			}
		}
		return true, top
	})
}

// The list's title bar shows its icon, Sessions, the number of sessions and
// the waiting count, and drops the number first and then the word where its
// pane is narrow; the code's names Code, the session and its folder, which
// goes before the name is cut; the agent's names Agent, the session and its
// state, waiting as a badge (window-look requirements "Each area has a title
// bar", scenario "Three areas", and "The list's title bar counts the
// sessions", scenarios "The list's title bar" and "A narrow list";
// requirement "The code's title names its session", scenarios "Title" and "A
// narrow bar"; agents requirement "The agent's title says what its session
// does", scenario "Waiting").
func TestTitleBars(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	a := withStandIn(t, e)
	long := e.folder(t, "a-folder-whose-name-is-long-enough-to-leave-the-title-bar-first")
	var evs []feed.Event
	for i := range 8 {
		ev := codeSession(t, fmt.Sprint("s", i), fmt.Sprint("session-", i), long)
		if i < 3 {
			ev.Status = session.StatusWaitingPermission
		}
		evs = append(evs, ev)
	}
	h := serveHub(t, e, evs...)
	user, priv := openWindow(t, e, tmux, "60", termHeight, "session-0")
	topShows(t, user, []string{"── " + iconList + " Sessions   8   3 waiting "})

	user.run("resize-window", "-t", "user", "-x", "30")
	topShows(t, user, []string{iconList + " Sessions    3 waiting "}, " 8 ")
	user.run("resize-window", "-t", "user", "-x", "20")
	topShows(t, user, []string{iconList + "    3 waiting "}, "Sessions")

	user.run("resize-window", "-t", "user", "-x", "200")
	openCode(t, e, priv)
	topShows(t, user, []string{codeTitle("session-0") + "  " + iconFolder + " " + long})
	user.run("resize-window", "-t", "user", "-x", "120")
	topShows(t, user, []string{codeTitle("session-0")}, iconFolder)

	pid := startAgentIn(t, a, user, priv, e.folder(t, "agent"))
	publish(t, h, append(evs, waitingSession(t, "ag", "the-agent", session.StatusWaitingQuestion, pid, long, 0))...)
	agentTitleLine(t, user, agentTitle("the-agent")+"   "+iconQuestion+" question")
}

// Moonfly's colours that mark the focus, as SGR parameters after 38 or 48
// in 24-bit colour, which the user's terminal of the window tests gets:
// blue, the focus surface and the bar surface (ADR 0051).
const (
	moonflyBlue  = "2;128;160;255"
	moonflyFocus = "2;77;93;141"
	moonflyBar   = "2;46;46;46"
)

// cell is a character of a terminal with the colours in effect there, each
// as the SGR parameters that set it, "" for the default.
type cell struct {
	r      rune
	fg, bg string
}

// screenCells is what the user's terminal shows, as lines of cells, also the
// spaces at the end of a line, whose background counts. The colours go on
// from one line to the next, as capture-pane may set them on a line before
// (shownIn).
func screenCells(user tmuxServer) [][]cell {
	var lines [][]cell
	fg, bg := "", ""
	for l := range strings.SplitSeq(user.run("capture-pane", "-p", "-e", "-N", "-t", userPane), "\n") {
		var line []cell
		for len(l) > 0 {
			if loc := anySGR.FindStringSubmatchIndex(l); loc != nil && loc[0] == 0 {
				fg, bg = sgrColours(l[loc[2]:loc[3]], fg, bg)
				l = l[loc[1]:]
				continue
			}
			r, size := utf8.DecodeRuneInString(l)
			line, l = append(line, cell{r, fg, bg}), l[size:]
		}
		lines = append(lines, line)
	}
	return lines
}

// at is the cell in column x of line y of screen, or a space without colour
// where capture-pane left out the end of the line.
func at(screen [][]cell, x, y int) cell {
	if y < 0 || y >= len(screen) || x < 0 || x >= len(screen[y]) {
		return cell{r: ' '}
	}
	return screen[y][x]
}

// area is a part of the window: the kind its title bar names, and its pane.
type area struct{ kind, pane string }

// place is where pane is in aphelion's window: its first and last column,
// its first and last line, and the window's height without the key line.
func place(priv tmuxServer, pane string) (left, right, top, bottom, height int, err error) {
	_, err = fmt.Sscan(priv.format(pane, "#{pane_left} #{pane_right} #{pane_top} #{pane_bottom} #{window_height}"),
		&left, &right, &top, &bottom, &height)
	return left, right, top, bottom, height, err
}

// barMarked says whether the title bar of a on screen has its chip on blue
// and the bar on the focus surface, where on, or else its chip not on blue
// and the bar on the bar surface.
func barMarked(priv tmuxServer, screen [][]cell, a area, on bool) (bool, string) {
	left, right, top, _, _, err := place(priv, a.pane)
	if err != nil {
		return false, err.Error()
	}
	y, kind := top-1, []rune(a.kind)
	for x := max(left-1, 0); x+len(kind) <= right+1; x++ {
		if string(kind) != string(runes(screen, x, x+len(kind), y)) {
			continue
		}
		chip, end := at(screen, x, y), at(screen, x+len(kind)+1, y) // after the kind the chip's pad, then its slanted end on the bar
		want := moonflyBar
		if on {
			want = moonflyFocus
		}
		if chip.bg == "48;"+moonflyBlue != on || end != (cell{[]rune(chipEnd)[0], "38;" + strings.TrimPrefix(chip.bg, "48;"), "48;" + want}) {
			return false, fmt.Sprintf("%s's chip is on %q and ends in %q, with the focus %v", a.kind, chip.bg, end, on)
		}
		return true, ""
	}
	return false, fmt.Sprintf("no %s in line %d", a.kind, y)
}

// runes are the characters of the cells from column from to column to of
// line y of screen.
func runes(screen [][]cell, from, to, y int) []rune {
	var rs []rune
	for x := from; x < to; x++ {
		rs = append(rs, at(screen, x, y).r)
	}
	return rs
}

// focusMarked says whether screen marks the area with the focus, focus, and
// none of the others among areas (barMarked), and draws the edge right of the
// list and the two cells that tmux draws before each title bar without a
// line to see: on the focus surface beside the area with the focus, from the
// line of its title bar to the line above the key line, and before its title
// bar, and on the bar surface elsewhere. With the code above an agent, whose
// title bar's line tmux counts as the code's edge, the focus in the code
// shows on neither.
func focusMarked(priv tmuxServer, screen [][]cell, areas []area, focus area) (bool, string) {
	line := func(x, y int, on bool) (bool, string) {
		want := moonflyBar
		if on && (focus.pane != codePane || len(areas) < 3) {
			want = moonflyFocus
		}
		got := at(screen, x, y)
		return got.fg == "38;"+want && got.bg == "48;"+want, fmt.Sprintf("the edge in column %d of line %d is %q, want it on %q", x, y, got, want)
	}
	for _, a := range areas {
		if ok, why := barMarked(priv, screen, a, a == focus); !ok {
			return false, why
		}
		left, _, top, _, _, err := place(priv, a.pane)
		if err != nil {
			return false, err.Error()
		}
		for x := left; x < left+2; x++ {
			if ok, why := line(x, top-1, a == focus); !ok {
				return false, why
			}
		}
	}
	_, edge, _, _, _, err := place(priv, listPane)
	if err != nil {
		return false, err.Error()
	}
	edge++ // the column right of the list
	_, _, top, bottom, height, err := place(priv, focus.pane)
	if err != nil {
		return false, err.Error()
	}
	for y := range height {
		if ok, why := line(edge, y, y >= top-1 && y <= bottom); !ok { // from its title bar's line
			return false, why
		}
	}
	return true, ""
}

// With the list, the code and the agent shown, the area with the focus, each
// in turn, is the only one whose title bar is on the focus surface with its
// chip on blue, and the edge beside the list or the agent is on the focus
// surface from its title bar to the line above the key line and on the bar
// surface elsewhere; the code above the agent has no edge, but its title bar
// begins on the focus surface once it fills the window; with the list and
// the code alone the edge between them, which is beside both, is on the
// focus surface over its whole height whichever has the focus (window-look
// requirement "The area with the focus is marked", scenarios "The agent has
// the focus", "The list has the focus" and "The code above an agent", and
// "A chip ends in a slant").
func TestFocusMarked(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	a := withStandIn(t, e)
	serveHub(t, e, codeSession(t, "a", "session-a", e.folder(t, "a")))
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	keysMapped(t, e, openCode(t, e, priv))
	list, code, agent := area{"Sessions", listPane}, area{"Code", codePane}, area{"Agent", agentPane}
	marked := func(key string, focus area, areas ...area) {
		t.Helper()
		typeKeys(user, key)
		waitUntil(t, "the focus marked in "+focus.kind, func() (bool, string) {
			ok, why := focusMarked(priv, screenCells(user), areas, focus)
			return ok, why + "\n" + user.run("capture-pane", "-p", "-t", userPane)
		})
	}
	marked("M-w", list, list, code)
	marked("C-l", code, list, code)
	startAgentIn(t, a, user, priv, e.folder(t, "b"))
	marked("M-w", list, list, code, agent)
	marked("C-l", code, list, code, agent)
	typeKeys(user, "M-s")
	waitUntil(t, "the title bar of the code over the whole window on the focus surface", func() (bool, string) {
		start := at(screenCells(user), 0, 0)
		return start.bg == "48;"+moonflyFocus, fmt.Sprintf("%q", start)
	})
	typeKeys(user, "M-s")
	marked("M-g", agent, list, code, agent)
}
