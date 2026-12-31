package main

// Tests of the keys that move between the sessions side by side (issue #81,
// group 5 of its tasks.md), on tmux servers of their own with real Neovims
// and the stand-in agent.

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// nvimSocket is the socket of the Neovim in pane.
func nvimSocket(e *windowEnv, pane string) string {
	return filepath.Join(e.private(), "nvim-"+strings.TrimPrefix(pane, "%")+".sock")
}

// columnOf is the column whose agent runs the process pid.
func columnOf(t *testing.T, priv tmuxServer, cols []column, pid string) column {
	t.Helper()
	for _, c := range cols {
		if priv.format(c.panes[len(c.panes)-1], "#{pane_pid}") == pid {
			return c
		}
	}
	t.Fatalf("no column's agent is process %s: %v", pid, cols)
	return column{}
}

// threeAgents starts stand-in agents in the folders a, b and c, each below its
// own Neovim, and shows them side by side, c's column, then a's, then b's,
// with ctrl-v; the hub lists sd, started elsewhere, in the first row. It
// returns the three columns in that order, each its code above its agent.
func threeAgents(t *testing.T, e *windowEnv, tmux string) (user, priv tmuxServer, cols []column) {
	t.Helper()
	s := withStandIn(t, e)
	serveHub(t, e, startedSession(t, "d", "sd", e.folder(t, "d"), 0))
	user, priv = openWindow(t, e, tmux, "160", "40", "sd")
	var pids []string
	for _, f := range []string{"a", "b", "c"} {
		pids = append(pids, startAgentIn(t, s, user, priv, e.folder(t, f)))
	}
	for i, row := range []int{1, 2} { // a, then b beside it, used last
		typeKeys(user, "M-w")
		toRow(user, row)
		typeKeys(user, "C-v")
		waitUntil(t, fmt.Sprint(i+2, " sessions, each its code above its agent"), func() (bool, string) {
			cols = columns(t, priv)
			n := 0
			for _, c := range cols {
				n += len(c.panes)
			}
			return len(cols) == i+2 && n == 2*len(cols), fmt.Sprint(cols)
		})
	}
	cols = []column{columnOf(t, priv, cols, pids[2]), columnOf(t, priv, cols, pids[0]), columnOf(t, priv, cols, pids[1])}
	if got := columns(t, priv); fmt.Sprint(got) != fmt.Sprint(cols) {
		t.Fatalf("the sessions on screen are %v, want c's, a's and b's: %v", got, cols)
	}
	for _, c := range cols {
		keysMapped(t, e, nvimSocket(e, c.panes[0]))
	}
	return user, priv, cols
}

// alt-w goes to the list from the right; alt-g goes between the code and the
// agent of the column with the focus, and from the list to the agent of the
// session used last, or of the one before it that shows an agent; ctrl-l
// goes from the list to the session beside it (side-by-side requirement
// "Moving between the sessions side by side", scenarios "ctrl-l from the
// list" and "alt-w from the right"; agents requirements "alt-g stays in its
// column", all its scenarios, and "alt-g switches between the code and the
// agent", scenario "There and back"; tasks 5.2 and 5.3 of change 81).
func TestAltWAltGCtrlLAmongColumns(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	user, priv, cols := threeAgents(t, e, tmux)
	list := priv.format(listPane, "#{pane_id}")
	unchanged := func(when string) {
		t.Helper()
		if got := columns(t, priv); fmt.Sprint(got) != fmt.Sprint(cols) {
			t.Errorf("%s the sessions on screen are %v, before %v", when, got, cols)
		}
	}

	priv.run("select-pane", "-t", cols[2].panes[1])
	typeKeys(user, "M-w")
	focusOn(t, priv, list)
	unchanged("after alt-w from the right")

	priv.run("select-pane", "-t", cols[1].panes[1]) // the middle session's agent
	typeKeys(user, "M-w")
	focusOn(t, priv, list)
	typeKeys(user, "M-g")
	focusOn(t, priv, cols[1].panes[1])

	priv.run("select-pane", "-t", cols[2].panes[0])
	typeKeys(user, "M-g")
	focusOn(t, priv, cols[2].panes[1])
	typeKeys(user, "M-g")
	focusOn(t, priv, cols[2].panes[0])
	typeKeys(user, "M-w")
	focusOn(t, priv, list)
	typeKeys(user, "M-g")
	focusOn(t, priv, cols[2].panes[1])

	typeKeys(user, "M-w")
	focusOn(t, priv, list)
	typeKeys(user, "C-l")
	focusOn(t, priv, cols[0].panes[0])
	unchanged("after alt-g and ctrl-l")

	// sd, started elsewhere, beside the middle session, used last: alt-g
	// does nothing in its code, and from the list goes to the agent used
	// before it.
	priv.run("select-pane", "-t", cols[1].panes[1])
	priv.run("select-pane", "-t", cols[1].panes[0])
	typeKeys(user, "M-w")
	toRow(user, 0)
	typeKeys(user, "C-v")
	var d column
	waitUntil(t, "sd beside the middle session", func() (bool, string) {
		got := columns(t, priv)
		if len(got) == 4 && slices.Equal(got[1].panes, cols[1].panes) && len(got[2].panes) == 1 {
			d = got[2]
		}
		return d.panes != nil, fmt.Sprint(got)
	})
	focusOn(t, priv, d.panes[0])
	typeKeys(user, "M-g", ":let g:after = 1", "Enter") // reaches sd's Neovim only while it has the focus
	exprIs(t, e, nvimSocket(e, d.panes[0]), "get(g:, 'after', 0)", "1")
	if f := focused(priv); f != d.panes[0] {
		t.Errorf("alt-g in the code of a session started elsewhere moved the focus to %s", f)
	}
	typeKeys(user, "M-w")
	focusOn(t, priv, list)
	typeKeys(user, "M-g")
	focusOn(t, priv, cols[1].panes[1])
}

// ctrl-h and ctrl-l in Neovim's normal mode go through its splits, then to
// the session beside, its code or else its agent, ctrl-h from the leftmost
// session to the list, and ctrl-l in the rightmost session's rightmost split
// is Neovim's own (tui requirements "ctrl-h and ctrl-l in Neovim go through
// its splits first", scenarios "From one session to the other", "To the
// session on the right" and "A session beside with only its agent", and
// "ctrl-l in Neovim's rightmost split works as without aphelion", scenario
// "The rightmost session"; task 5.1 of change 81). TestCtrlHCtrlL and
// TestCtrlLGivesBack hold the other scenarios.
func TestCtrlHCtrlLAmongColumns(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	user, priv, cols := threeAgents(t, e, tmux)
	list := priv.format(listPane, "#{pane_id}")
	sock := func(i int) string { return nvimSocket(e, cols[i].panes[0]) }

	priv.run("select-pane", "-t", cols[2].panes[0])
	typeKeys(user, "C-h")
	focusOn(t, priv, cols[1].panes[0])
	typeKeys(user, "C-h")
	focusOn(t, priv, cols[0].panes[0])
	typeKeys(user, "C-h")
	focusOn(t, priv, list)

	mustExpr(t, e, sock(0), "execute('vsplit')")
	exprIs(t, e, sock(0), "winnr('$')", "2")
	exprIs(t, e, sock(0), "winnr()", "1")
	typeKeys(user, "C-l")
	focusOn(t, priv, cols[0].panes[0])
	typeKeys(user, "C-l")
	exprIs(t, e, sock(0), "winnr()", "2")
	typeKeys(user, "C-l")
	focusOn(t, priv, cols[1].panes[0])

	layout := priv.run("list-panes", "-t", "aphelion:0", "-F", "#{pane_id} #{pane_width}x#{pane_height}")
	priv.run("select-pane", "-t", cols[2].panes[0])
	typeKeys(user, "C-l", ":let g:after = 1", "Enter")
	exprIs(t, e, sock(2), "get(g:, 'after', 0)", "1")
	if f := focused(priv); f != cols[2].panes[0] {
		t.Errorf("ctrl-l in the rightmost session moved the focus to %s", f)
	}
	if got := priv.run("list-panes", "-t", "aphelion:0", "-F", "#{pane_id} #{pane_width}x#{pane_height}"); got != layout {
		t.Errorf("ctrl-l in the rightmost session changed the panes to\n%s\nfrom\n%s", got, layout)
	}

	if out, err := exec.Command("nvim", "--server", sock(1), "--remote-send", "<C-\\><C-N>:qa!<CR>").CombinedOutput(); err != nil {
		t.Fatalf("the middle session's Neovim: %v: %s", err, out)
	}
	waitUntil(t, "the middle session shows only its agent", func() (bool, string) {
		got := columns(t, priv)
		return len(got) == 3 && slices.Equal(got[1].panes, cols[1].panes[1:]), fmt.Sprint(got)
	})
	mustExpr(t, e, sock(0), "execute('only')")
	priv.run("select-pane", "-t", cols[0].panes[0])
	typeKeys(user, "C-l")
	focusOn(t, priv, cols[1].panes[1])
}
