package main

// Tests of the key help over aphelion's window (issue #138, group 5 of its
// tasks.md), each on tmux servers of its own, with a real Neovim and a
// stand-in for the agent. Keys are typed in the terminal that shows the
// window.

import (
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The key help's first group and the last text of its keys, which the list's
// pane shows while the help is shown; and the key line while it is (tui
// requirements "The key help lists every active key" and "One line shows
// aphelion's keys", scenario "The key help").
const (
	helpShown = "Everywhere"
	helpLast  = "ctrl-l     to the split on the right, then the session there, or Neovim's own"
	helpKeys  = "esc q ? close"
)

// helpRows is the number of rows of the list's pane over the whole window at
// 80x24: below its title bar and above the key line (tui scenario "Over code
// and agent at 80x24").
const helpRows = 22

// panesNow is the size of each pane of the window's first window.
func panesNow(priv tmuxServer) string {
	return priv.run("list-panes", "-t", "aphelion:0", "-F", "#{pane_index} #{pane_width}x#{pane_height}")
}

// helpOpen presses ? in the list and waits until the help fills the window
// above the key line, below the list's title bar, and names its own keys
// there.
func helpOpen(t *testing.T, user, priv tmuxServer) {
	t.Helper()
	typeKeys(user, "?")
	zoomedIs(t, priv, true)
	focusIs(t, priv, "0")
	waitUntil(t, "the help shows its last key", priv.shows(listPane, helpLast))
	keyLineIs(t, user, helpKeys)
}

// helpGone waits until the list's pane no longer shows the help.
func helpGone(t *testing.T, priv tmuxServer) {
	t.Helper()
	waitUntil(t, "the help is closed", func() (bool, string) {
		ok, out := priv.shows(listPane, helpShown)()
		return !ok, out
	})
}

// ? in the list beside a session's code and agent at 80x24 fills the 22 rows
// between the list's title bar and the key line with the help, every key
// whole, and names esc q ? close in the key line; the code and the agent
// receive no key while it is shown; esc, q and ? bring back the window as it
// was, the list as wide as before and the code and the agent 10 and 11 lines
// high, and the list's key line; ctrl-l closes it and moves to the code,
// and alt-g closes it and moves to the agent with the whole window back
// (tui requirements "The key help fills the window", scenario "Over code and
// agent at 80x24", "Closing the key help brings back the window as it was",
// scenarios "Back as before" and "Leaving with alt-g", "The key help takes
// the list's keys", "ctrl-l moves from the list to the code", scenario "From
// the key help", and "One line shows aphelion's keys", scenario "The key
// help"; tasks 5.1 and 5.3 of change 138).
func TestKeyHelpOverWindow(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	a := withStandIn(t, e)
	user, priv := openWindow(t, e, tmux, smallWidth, smallHeight, listShown)
	pid := startAgentIn(t, a, user, priv, e.folder(t, "app"))
	heightsAre(t, priv, smallCodeLines, smallAgentLines)
	typeKeys(user, "M-w")
	focusIs(t, priv, "0")
	keyLineIs(t, user, listKeys80)
	layout := panesNow(priv)
	sock := codeSocket(e, priv)

	helpOpen(t, user, priv)
	if got, want := priv.format(listPane, "#{pane_width}x#{e|+:#{pane_height},1}"), priv.format(listPane, "#{window_width}x#{window_height}"); got != want {
		t.Errorf("the list and its title are %s over the help, want the window's %s", got, want)
	}
	rows := strings.Split(priv.run("capture-pane", "-p", "-t", listPane), "\n")
	// Since d (issue #80) the help's empty rows no longer fit at 80x24, and
	// its last key leaves rows below it (tui scenario "At 80x24").
	if len(rows) != helpRows || !slices.ContainsFunc(rows, func(r string) bool { return strings.Contains(r, helpLast) }) {
		t.Errorf("the help has %d rows, want %d, with %q:\n%s", len(rows), helpRows, helpLast, strings.Join(rows, "\n"))
	}
	for _, r := range rows {
		if strings.HasSuffix(strings.TrimRight(r, " "), "…") {
			t.Errorf("row %q of the help ends in …", r)
		}
	}
	// Keys the list does nothing with in the help, and that Neovim and the
	// agent would show.
	typeKeys(user, "i", "x", "a", "j", "Enter")

	for _, k := range []string{"Escape", "q", "?"} {
		if k != "Escape" {
			helpOpen(t, user, priv)
		}
		typeKeys(user, k)
		helpGone(t, priv)
		zoomedIs(t, priv, false)
		focusIs(t, priv, "0")
		keyLineIs(t, user, listKeys80)
		if got := panesNow(priv); got != layout {
			t.Errorf("after %s the panes are\n%s\nwant\n%s", k, got, layout)
		}
		heightsAre(t, priv, smallCodeLines, smallAgentLines)
	}
	exprIs(t, e, sock, "mode() .. '|' .. getline(1) .. '|' .. &modified", "n||0")

	helpOpen(t, user, priv)
	typeKeys(user, "C-l")
	focusIs(t, priv, "1")
	zoomedIs(t, priv, false)
	helpGone(t, priv)

	typeKeys(user, "M-w")
	focusIs(t, priv, "0")
	helpOpen(t, user, priv)
	typeKeys(user, "M-g")
	focusIs(t, priv, "2")
	zoomedIs(t, priv, false)
	helpGone(t, priv)
	if got := panesNow(priv); got != layout {
		t.Errorf("after alt-g the panes are\n%s\nwant\n%s", got, layout)
	}
	// ctrl-j ends the line the agent has read: nothing of the help's keys.
	typeKeys(user, "C-j")
	readIs(t, a, pid, "")
}

// With the list over the whole window after alt-s, ? and ? show the help
// and leave the list over the whole window, showing the sessions (tui
// requirement "Closing the key help brings back the window as it was",
// scenario "The list was in full screen"; task 5.1 of change 138).
func TestKeyHelpListFullScreen(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	serveHub(t, e, codeSession(t, "a", "session-a", e.folder(t, "a")))
	user, priv := openWindow(t, e, tmux, smallWidth, smallHeight, "session-a")
	openCode(t, e, priv)
	typeKeys(user, "M-w")
	focusIs(t, priv, "0")
	typeKeys(user, "M-s")
	zoomedIs(t, priv, true)
	whole, err := strconv.Atoi(priv.format(listPane, "#{window_width}"))
	if err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "the list draws itself across the window", drawnAcross(priv, listPane, whole))

	helpOpen(t, user, priv)
	typeKeys(user, "?")
	helpGone(t, priv)
	waitUntil(t, "the list shows the sessions", priv.listShows("session-a"))
	zoomedIs(t, priv, true)
	focusIs(t, priv, "0")
}
