package main

// Tests of the key line by the window's width (issue #80, task 2.2 of its
// change): tmux chooses the items that fit for each terminal, from the one
// format of each kind of pane.

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/aphelion-labs/aphelion/internal/window"
)

// widthIs makes the user's terminal width columns wide.
func widthIs(user tmuxServer, width int) {
	user.run("resize-window", "-t", "user", "-x", strconv.Itoa(width))
}

// keyLineFits waits until the key line, in a terminal width columns wide,
// reads want after one space, and checks that it is not wider than the
// terminal.
func keyLineFits(t *testing.T, user tmuxServer, width int, want string) {
	t.Helper()
	widthIs(user, width)
	keyLineIs(t, user, want)
	if w := ansi.StringWidth(strings.TrimRight(lastLine(user), " ")); w > width {
		t.Errorf("at %d columns the key line is %d wide", width, w)
	}
}

// The list's, the code's and an agent's key line at 120, 80, 60, 50 and 30
// columns, and at every width from 120 columns down: whole items leave, the
// least important first, no item is cut and no line is wider than the
// window, and only where the items that stay do not fit is the line cut with
// … (requirements "The key line names the keys of the pane with the focus",
// scenarios "Focus in the list", "80 columns", "A narrow window", "The code
// in a narrow window" and "No word is cut", and "One line shows aphelion's
// keys", scenario "Too narrow for the keys that stay"; task 2.2 of change
// 80).
func TestKeyLineByWidth(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	a := withStandIn(t, e)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, listShown)
	startAgentIn(t, a, user, priv, e.folder(t, "app"))
	both := window.Beside{Code: true, Agent: true}
	list := func(k window.Key) window.Does { return k.List }
	code := func(k window.Key) window.Does { return k.Code }
	agent := func(k window.Key) window.Does { return k.Agent }

	typeKeys(user, "M-w")
	focusIs(t, priv, "0")
	for _, c := range []struct {
		width int
		want  string
	}{
		{120, "enter open · a new · d changes · ctrl-v beside · ctrl-l code · ? keys · q quit · alt: g agent n next s full"},
		{80, "enter open · a new · d changes · ? keys · q quit · alt: g agent n next s full"},
		{60, "enter open · a new · ? keys · alt: g agent n next s full"},
		{50, "enter open · ? keys · alt: g agent n next s full"},
	} {
		keyLineFits(t, user, c.width, c.want)
	}
	const tooNarrow = 30 // scenario "Too narrow for the keys that stay"
	widthIs(user, tooNarrow)
	waitUntil(t, "the key line cut with …", func() (bool, string) {
		l := lastLine(user)
		return strings.HasPrefix(l, " ? keys · alt: g agent") && strings.HasSuffix(l, "…") && ansi.StringWidth(l) == tooNarrow, l
	})

	typeKeys(user, "M-g")
	focusIs(t, priv, "2")
	typeKeys(user, "M-g")
	focusIs(t, priv, "1")
	for _, c := range []struct {
		width int
		want  string
	}{
		{120, "ctrl-h ctrl-l splits, list · alt: w list g agent n next s full x hide"},
		{80, "ctrl-h ctrl-l splits, list · alt: w list g agent n next s full x hide"},
		{60, "alt: w list g agent n next s full x hide"},
		{50, "alt: w list g agent n next s full x hide"},
	} {
		keyLineFits(t, user, c.width, c.want)
	}

	// Every width, in each kind of pane, as window.KeyLineIn says: the
	// focus in the code, then alt-g to the agent and alt-w to the list.
	for _, p := range []struct {
		key, pane string
		does      func(window.Key) window.Does
	}{{"", "1", code}, {"M-g", "2", agent}, {"M-w", "0", list}} {
		if p.key != "" {
			typeKeys(user, p.key)
		}
		focusIs(t, priv, p.pane)
		everyWidth(t, user, p.does, both)
	}
}

// everyWidth checks the key line at every width from the widest of the
// scenarios down to that of the items that stay, as window.KeyLineIn says
// with b shown.
func everyWidth(t *testing.T, user tmuxServer, does func(window.Key) window.Does, b window.Beside) {
	t.Helper()
	const widest = 120 // the widest width of the scenarios
	for w := widest; ; w-- {
		want := window.KeyLineIn(window.Keys, does, b, w)
		if ansi.StringWidth(" "+want) > w {
			return
		}
		keyLineFits(t, user, w, want)
	}
}

// With a step left for alt-z, the key line names z back among the alt keys
// in the list, the code and an agent, at 120, 80, 60 and 50 columns and at
// every width between, and no more once alt-z has undone the step; x hide in
// the code and an agent; ctrl-v beside in the list, with sessions on screen
// (side-by-side requirement "The key line names ctrl-v, alt-x and alt-z
// where they do something", every scenario; task 9.1 of change 81).
func TestKeyLineWithAStep(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	s := withStandIn(t, e)
	serveHub(t, e)
	user, priv := openWindow(t, e, tmux, "160", "40", noSessions)
	startAgentIn(t, s, user, priv, e.folder(t, "a"))
	startAgentIn(t, s, user, priv, e.folder(t, "b"))
	typeKeys(user, "M-w")
	toRow(user, 0)
	typeKeys(user, "C-v")
	var cols []column
	waitUntil(t, "two sessions, each its code above its agent", func() (bool, string) {
		cols = columns(t, priv)
		return len(cols) == 2 && len(cols[0].panes) == 2 && len(cols[1].panes) == 2, fmt.Sprint(cols)
	})
	priv.run("select-pane", "-t", cols[1].panes[0])
	typeKeys(user, "M-x")
	panesAre(t, priv, cols[0].panes, cols[1].panes[1:])
	withStep := window.Beside{Code: true, Agent: true, Step: true}
	list := func(k window.Key) window.Does { return k.List }

	typeKeys(user, "M-w")
	focusOn(t, priv, priv.format(listPane, "#{pane_id}"))
	for _, c := range []struct {
		width int
		want  string
	}{
		{120, "enter open · a new · d changes · ctrl-v beside · ctrl-l code · ? keys · q quit · alt: g agent n next s full z back"},
		{80, "enter open · a new · d changes · ? keys · alt: g agent n next s full z back"},
		{60, "enter open · ? keys · alt: g agent n next s full z back"},
		{50, "? keys · alt: g agent n next s full z back"},
	} {
		keyLineFits(t, user, c.width, c.want)
	}
	everyWidth(t, user, list, withStep)

	priv.run("select-pane", "-t", cols[0].panes[0])
	keyLineFits(t, user, 80, "ctrl-h ctrl-l splits, list · alt: w list g agent n next s full x hide z back")
	keyLineFits(t, user, 50, "alt: w list g agent n next s full x hide z back")
	everyWidth(t, user, func(k window.Key) window.Does { return k.Code }, withStep)
	typeKeys(user, "M-g")
	focusOn(t, priv, cols[0].panes[1])
	keyLineFits(t, user, 120, "alt: w list g code n next s full x hide z back")

	typeKeys(user, "M-z")
	panesAre(t, priv, cols[0].panes, cols[1].panes)
	typeKeys(user, "M-w")
	keyLineIs(t, user, listKeys)
}

// With two sessions on screen, the key line of the code and of an agent
// names alt-g only where its own column shows the other area: an agent alone
// in its column has no g code beside code in the next column, and code whose
// agent is hidden no g agent beside an agent in the next column, also while
// it fills the window (agents requirement "alt-g stays in its column"; tui
// requirement "The key line names the keys of the pane with the focus",
// scenario "Focus in the code without an agent").
func TestKeyLineInItsColumn(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	s := withStandIn(t, e)
	serveHub(t, e)
	user, priv := openWindow(t, e, tmux, "160", "40", noSessions)
	startAgentIn(t, s, user, priv, e.folder(t, "a"))
	startAgentIn(t, s, user, priv, e.folder(t, "b"))
	typeKeys(user, "M-w")
	toRow(user, 0)
	typeKeys(user, "C-v")
	var cols []column
	waitUntil(t, "two sessions, each its code above its agent", func() (bool, string) {
		cols = columns(t, priv)
		return len(cols) == 2 && len(cols[0].panes) == 2 && len(cols[1].panes) == 2, fmt.Sprint(cols)
	})

	priv.run("select-pane", "-t", cols[1].panes[0])
	typeKeys(user, "M-x")
	panesAre(t, priv, cols[0].panes, cols[1].panes[1:])
	focusOn(t, priv, cols[1].panes[1])
	keyLineFits(t, user, 80, "alt: w list n next s full x hide z back")

	priv.run("select-pane", "-t", cols[0].panes[1])
	typeKeys(user, "M-x")
	panesAre(t, priv, cols[0].panes[:1], cols[1].panes[1:])
	focusOn(t, priv, cols[0].panes[0])
	alone := "ctrl-h ctrl-l splits, list · alt: w list n next s full x hide z back"
	keyLineFits(t, user, 80, alone)

	typeKeys(user, "M-s")
	keyLineIs(t, user, alone)
	typeKeys(user, "M-z") // the whole window again, with the agent below its code
	panesAre(t, priv, cols[0].panes, cols[1].panes[1:])
	focusOn(t, priv, cols[0].panes[1])
	typeKeys(user, "M-s")
	keyLineIs(t, user, "alt: w list g code n next s full x hide z back")
	typeKeys(user, "M-g")
	keyLineIs(t, user, "ctrl-h ctrl-l splits, list · alt: w list g agent n next s full x hide z back")
}

// Without a row in the list, as without a daemon, enter and d do nothing and
// are not named; they are once a session is listed, and no more once it has
// left (requirement "The key line names the keys of the pane with the
// focus", scenario "No session in the list").
func TestKeyLineWithoutASession(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	user, _ := openWindow(t, e, tmux, termWidth, termHeight, listShown)
	keyLineIs(t, user, listEmptyKeys)
	h := serveHub(t, e, codeSession(t, "a", "session-a", e.folder(t, "a")))
	keyLineIs(t, user, listAloneKeys)
	publish(t, h)
	keyLineIs(t, user, listEmptyKeys)
}
