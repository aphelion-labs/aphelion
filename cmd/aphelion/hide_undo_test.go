package main

// Tests of alt-x, alt-z and alt-n with several sessions side by side (issue
// #81, group 6 of its tasks.md), on tmux servers of their own with real
// Neovims and the stand-in agent.

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/session"
)

// nothingBack is what alt-z says with no step left.
const nothingBack = "Nothing to bring back."

// panesAre waits until the sessions on screen show exactly the panes want,
// each column's from the top, left to right.
func panesAre(t *testing.T, priv tmuxServer, want ...[]string) []column {
	t.Helper()
	var cols []column
	waitUntil(t, fmt.Sprint("the panes on screen are ", want), func() (bool, string) {
		cols = columns(t, priv)
		return slices.EqualFunc(cols, want, func(c column, w []string) bool { return slices.Equal(c.panes, w) }), fmt.Sprint(cols)
	})
	return cols
}

// runsOutOfSight fails t unless pane runs, out of the shown window, the
// process pid.
func runsOutOfSight(t *testing.T, priv tmuxServer, pane, pid string) {
	t.Helper()
	if got := priv.format(pane, "#{pane_dead} #{pane_pid} #{window_index}"); got == "0 "+pid+" 0" || !strings.HasPrefix(got, "0 "+pid+" ") {
		t.Errorf("pane %s is %q (dead, process, window), want process %s running out of sight", pane, got, pid)
	}
	n, err := strconv.Atoi(pid)
	if err == nil {
		err = syscall.Kill(n, 0)
	}
	if err != nil {
		t.Errorf("process %s of pane %s: %v", pid, pane, err)
	}
}

// keyLineSays waits until the key line shows text, and then checks that the
// panes did not change from layout.
func keyLineSays(t *testing.T, user, priv tmuxServer, text, layout string) {
	t.Helper()
	lastLineShows(t, user, text)
	if got := allPanes(priv); got != layout {
		t.Errorf("with %q the panes changed to\n%s\nfrom\n%s", text, got, layout)
	}
}

// allPanes are the window's panes, where they are, their sizes and which
// has the focus.
func allPanes(priv tmuxServer) string {
	return priv.run("list-panes", "-s", "-t", "aphelion", "-F", "#{pane_id} #{window_index} #{pane_left},#{pane_top} #{pane_width}x#{pane_height} #{pane_active}")
}

// alt-x hides the agent with the focus, and the code takes the column's
// height and the focus; alt-z brings it back below the code with its
// question, its process and nothing typed into it; in full screen alt-x
// hides the code and brings back the window with its agent; from a Neovim
// that hangs alt-x hides it, still running; in the list alt-x does nothing,
// and in an agent neither alt-x nor alt-z reaches it (side-by-side
// requirements "alt-x hides the area with the focus", both scenarios, "After
// alt-x the rest of the window closes the gap", scenario "Hide the agent",
// "What is hidden keeps running", scenario "A hidden agent still waits";
// tui requirement "Keys", scenario "alt-x in the list"; agents requirement
// "In an agent every other key is the agent's"; tasks 6.1, 6.3 and 6.7 of
// change 81).
func TestAltXOneSession(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	s := withStandIn(t, e)
	// ctrl-v reaches the stand-in as a byte of its line, not as the
	// terminal's key that takes the next one as it is.
	stty, err := exec.LookPath("stty")
	if err != nil {
		t.Fatalf("this test needs stty on PATH: %v", err)
	}
	e.write(t, filepath.Join("records", "start.sh"), stty+" lnext undef\n", 0o600)
	serveHub(t, e)
	user, priv := openWindow(t, e, tmux, "160", "40", noSessions)
	pid := startAgentIn(t, s, user, priv, e.folder(t, "a"))
	cols := columns(t, priv)
	code, agent := cols[0].panes[0], cols[0].panes[1]
	question := priv.run("capture-pane", "-p", "-t", agent)

	typeKeys(user, "M-x")
	panesAre(t, priv, []string{code})
	focusOn(t, priv, code)
	if h, wh := priv.format(code, "#{e|+:#{pane_height},1}"), priv.format(code, "#{window_height}"); h != wh {
		t.Errorf("the code is %s lines high with its title, want the window's %s", h, wh)
	}
	runsOutOfSight(t, priv, agent, pid)

	typeKeys(user, "M-z")
	panesAre(t, priv, []string{code, agent})
	focusOn(t, priv, agent)
	if got := priv.run("capture-pane", "-p", "-t", agent); got != question {
		t.Errorf("the agent shows\n%s\nafter alt-z, before\n%s", got, question)
	}
	typeKeys(user, "C-j")
	readIs(t, s, pid, "")

	priv.run("select-pane", "-t", code)
	typeKeys(user, "M-s")
	zoomedIs(t, priv, true)
	typeKeys(user, "M-x")
	panesAre(t, priv, []string{agent})
	zoomedIs(t, priv, false)
	focusOn(t, priv, agent)
	if h, wh := priv.format(agent, "#{e|+:#{pane_height},1}"), priv.format(agent, "#{window_height}"); h != wh {
		t.Errorf("the agent is %s lines high with its title, want the window's %s", h, wh)
	}

	typeKeys(user, "M-z")
	panesAre(t, priv, []string{code, agent})
	focusOn(t, priv, code)
	sock := nvimSocket(e, code)
	nvim := priv.format(code, "#{pane_pid}")
	looping, released := filepath.Join(e.base, "looping"), filepath.Join(e.base, "released")
	if out, err := exec.Command("nvim", "--server", sock, "--remote-send",
		`:lua io.open("`+looping+`", "w"):close() while not vim.loop.fs_stat("`+released+`") do end<CR>`).CombinedOutput(); err != nil {
		t.Fatalf("A's Neovim takes no loop: %v: %s", err, out)
	}
	waitUntil(t, "Neovim runs its loop", func() (bool, string) {
		_, err := os.Stat(looping)
		return err == nil, ""
	})
	typeKeys(user, "M-x")
	panesAre(t, priv, []string{agent})
	runsOutOfSight(t, priv, code, nvim)
	if err := os.WriteFile(released, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	exprIs(t, e, sock, "1", "1")

	typeKeys(user, "M-z")
	panesAre(t, priv, []string{code, agent})
	typeKeys(user, "M-w")
	list := priv.format(listPane, "#{pane_id}")
	focusOn(t, priv, list)
	layout := allPanes(priv)
	typeKeys(user, "M-x", "M-z") // every step is undone
	keyLineSays(t, user, priv, nothingBack, layout)

	priv.run("select-pane", "-t", agent)
	typeKeys(user, "M-x")
	panesAre(t, priv, []string{code})
	typeKeys(user, "M-z")
	panesAre(t, priv, []string{code, agent})
	focusOn(t, priv, agent)
	layout = allPanes(priv)
	typeKeys(user, "C-v", "C-j")
	readIs(t, s, pid, "", "\x16")
	if got := allPanes(priv); got != layout {
		t.Errorf("ctrl-v in the agent changed the panes to\n%s\nfrom\n%s", got, layout)
	}
}

// sessions are the hub's sessions sa, sb, sc and sd of this machine, each in
// a folder of its own, listed in that order, each name followed by long.
func sessions(t *testing.T, e *windowEnv, long string) []feed.Event {
	t.Helper()
	var evs []feed.Event
	for i, id := range []string{"a", "b", "c", "d"} {
		evs = append(evs, startedSession(t, id, "s"+id+long, e.folder(t, id), i))
	}
	return evs
}

// alt-x on the only area of a session closes its column, the others share
// its width and the focus goes to the column on its left; alt-z brings it
// back in its place with the focus, and its Neovim kept its insert mode;
// with nothing left alt-z says so; enter is no step; a session that enter
// showed again is skipped (side-by-side requirements "After alt-x the rest
// of the window closes the gap", scenario "Hide a whole session", "alt-z
// undoes the latest alt-n or alt-x", scenarios "Nothing to bring back" and
// "Enter is no step", "alt-z brings back what alt-x hid in its place",
// scenario "A whole session back in its place", and "alt-z skips what it
// cannot bring back exactly", scenario "Shown again by enter"; tasks 6.1,
// 6.3 and 6.4 of change 81).
func TestAltXWholeSession(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	serveHub(t, e, sessions(t, e, "")...)
	user, priv := openWindow(t, e, tmux, "160", "40", "sd")
	list := priv.format(listPane, "#{pane_id}")
	typeKeys(user, "Enter") // sa
	shownAre(t, priv, "a")
	for _, want := range []string{"a b", "a b c"} {
		typeKeys(user, "M-w")
		typeKeys(user, "j", "C-v")
		shownAre(t, priv, want)
	}
	cols := columns(t, priv)
	a, b, c := cols[0].panes[0], cols[1].panes[0], cols[2].panes[0]
	sockB, pidB := nvimSocket(e, b), priv.format(b, "#{pane_pid}")
	keysMapped(t, e, sockB)
	priv.run("select-pane", "-t", b)
	typeKeys(user, "i")
	exprIs(t, e, sockB, "mode()", "i")

	typeKeys(user, "M-x")
	panesAre(t, priv, []string{a}, []string{c})
	focusOn(t, priv, a)
	runsOutOfSight(t, priv, b, pidB)
	exprIs(t, e, sockB, "mode()", "i")
	if w := columns(t, priv); w[0].width+w[1].width+1 != 160-paneWidth(t, priv, listPane)-1 {
		t.Errorf("A and C are %d and %d columns wide, beside the list's %d", w[0].width, w[1].width, paneWidth(t, priv, listPane))
	}

	typeKeys(user, "M-z")
	panesAre(t, priv, []string{a}, []string{b}, []string{c})
	focusOn(t, priv, b)
	exprIs(t, e, sockB, "mode()", "i")
	typeKeys(user, "M-w")
	focusOn(t, priv, list)
	typeKeys(user, "M-z")
	keyLineSays(t, user, priv, nothingBack, allPanes(priv))

	priv.run("select-pane", "-t", b)
	typeKeys(user, "Escape")
	exprIs(t, e, sockB, "mode()", "n")
	typeKeys(user, "M-w")
	toRow(user, 3)
	typeKeys(user, "Enter") // sd, in the place of sb
	shownAre(t, priv, "a d c")
	d := columns(t, priv)[1].panes[0]
	focusOn(t, priv, d)
	typeKeys(user, "M-z")
	keyLineSays(t, user, priv, nothingBack, allPanes(priv))

	typeKeys(user, "M-x")
	panesAre(t, priv, []string{a}, []string{c})
	typeKeys(user, "M-w")
	toRow(user, 3)
	typeKeys(user, "Enter") // sd again, in the place of sa, used last
	shownAre(t, priv, "d c")
	typeKeys(user, "M-z")
	keyLineSays(t, user, priv, nothingBack, allPanes(priv))
}

// Two alt-x typed at once, before the list read the first, hide two areas:
// the one with the focus, and then the one that got the focus, as two
// presses one after the other do; alt-z brings them back in reverse order
// (side-by-side requirements "alt-x hides the area with the focus" and
// "alt-z brings back what alt-x hid in its place", scenario "Several
// hidden, back in reverse order").
func TestTwoAltXAtOnce(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	serveHub(t, e, sessions(t, e, "")...)
	user, priv := openWindow(t, e, tmux, "160", "40", "sd")
	typeKeys(user, "Enter") // sa
	shownAre(t, priv, "a")
	typeKeys(user, "M-w")
	typeKeys(user, "j", "C-v") // sb
	cols := shownAre(t, priv, "a b")
	a, b := cols[0].panes[0], cols[1].panes[0]
	focusOn(t, priv, b)

	typeKeys(user, "M-x", "M-x")
	panesAre(t, priv)
	focusOn(t, priv, priv.format(listPane, "#{pane_id}"))
	typeKeys(user, "M-z")
	panesAre(t, priv, []string{a})
	focusOn(t, priv, a)
	typeKeys(user, "M-z")
	panesAre(t, priv, []string{a}, []string{b})
	focusOn(t, priv, b)
}

// Areas hidden one after the other come back in reverse order, each in its
// place with the focus, unsaved edits kept; a step whose agent ended since
// is skipped in the same press, and nothing is left after (side-by-side
// requirements "alt-z brings back what alt-x hid in its place", scenario
// "Several hidden, back in reverse order", and "alt-z skips what it cannot
// bring back exactly", scenario "A hidden agent ended"; tasks 6.3 and 6.4 of
// change 81).
func TestAltZSeveralHidden(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	s := withStandIn(t, e)
	serveHub(t, e)
	user, priv := openWindow(t, e, tmux, "160", "40", noSessions)
	startAgentIn(t, s, user, priv, e.folder(t, "a"))
	startAgentIn(t, s, user, priv, e.folder(t, "b"))
	typeKeys(user, "M-w")
	toRow(user, 0) // a, beside b
	typeKeys(user, "C-v")
	var cols []column
	waitUntil(t, "two sessions, each its code above its agent", func() (bool, string) {
		cols = columns(t, priv)
		return len(cols) == 2 && len(cols[0].panes) == 2 && len(cols[1].panes) == 2, fmt.Sprint(cols)
	})
	lc, la, rc, ra := cols[0].panes[0], cols[0].panes[1], cols[1].panes[0], cols[1].panes[1]
	sockL := nvimSocket(e, lc)
	mustExpr(t, e, sockL, "setline(1, 'edited-line')")

	priv.run("select-pane", "-t", lc)
	typeKeys(user, "M-x")
	panesAre(t, priv, []string{la}, []string{rc, ra})
	focusOn(t, priv, la)
	priv.run("select-pane", "-t", ra)
	typeKeys(user, "M-x")
	panesAre(t, priv, []string{la}, []string{rc})
	focusOn(t, priv, rc)

	typeKeys(user, "M-z")
	panesAre(t, priv, []string{la}, []string{rc, ra})
	focusOn(t, priv, ra)
	typeKeys(user, "M-z")
	panesAre(t, priv, []string{lc, la}, []string{rc, ra})
	focusOn(t, priv, lc)
	if got := mustExpr(t, e, sockL, "&modified .. getline(1)"); got != "1edited-line" {
		t.Errorf("the left Neovim has modified and line 1 %q, want the unsaved edit", got)
	}

	priv.run("select-pane", "-t", lc)
	typeKeys(user, "M-x")
	panesAre(t, priv, []string{la}, []string{rc, ra})
	priv.run("select-pane", "-t", ra)
	typeKeys(user, "M-x")
	panesAre(t, priv, []string{la}, []string{rc})
	priv.run("send-keys", "-t", ra, "-l", "end")
	priv.run("send-keys", "-t", ra, "Enter")
	waitUntil(t, "the right agent ended", func() (bool, string) {
		out := priv.format(ra, "#{pane_dead}")
		return out == "1", out
	})
	typeKeys(user, "M-z")
	panesAre(t, priv, []string{lc, la}, []string{rc})
	focusOn(t, priv, lc)
	if got := priv.format(ra, "#{window_index}"); got == "0" {
		t.Error("the agent that ended is back on screen")
	}
	typeKeys(user, "M-w")
	focusOn(t, priv, priv.format(listPane, "#{pane_id}"))
	typeKeys(user, "M-z")
	keyLineSays(t, user, priv, nothingBack, allPanes(priv))
}

// alt-n shows a waiting session in the place of the session used last, and
// alt-z brings back what was there, the focus with its mode, the session
// that alt-n showed running out of sight; on a session on screen alt-n only
// moves the focus, and alt-z moves it back; alt-z undoes the latest step
// first, an alt-n before an alt-x (side-by-side requirements "alt-n replaces
// the session used last", both scenarios, "alt-z goes back to what was there
// before alt-n", both scenarios, and "alt-z undoes the latest alt-n or
// alt-x", scenario "The latest step first"; tasks 6.3, 6.5 and 6.6 of change
// 81).
func TestAltNAndBack(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	s := withStandIn(t, e)
	h := serveHub(t, e)
	user, priv := openWindow(t, e, tmux, "160", "40", noSessions)
	dirA, dirB, dirC := e.folder(t, "a"), e.folder(t, "b"), e.folder(t, "c")
	pidC := startAgentIn(t, s, user, priv, dirC)
	codeC, agentC := columns(t, priv)[0].panes[0], columns(t, priv)[0].panes[1]
	pidB := startAgentIn(t, s, user, priv, dirB)
	startAgentIn(t, s, user, priv, dirA)
	a := waitingSession(t, "a", "agent-a", session.StatusWorking, "", dirA, 1)
	b := waitingSession(t, "b", "agent-b", session.StatusWorking, pidB, dirB, 2)
	c := waitingSession(t, "c", "agent-c", session.StatusWorking, pidC, dirC, 3)
	a.PID, _ = strconv.Atoi(priv.format(columns(t, priv)[0].panes[1], "#{pane_pid}"))
	publish(t, h, a, b, c)
	rowReads(t, priv, "agent-c", "working")
	typeKeys(user, "M-w")
	toRow(user, 1) // agent-b, beside agent-a
	typeKeys(user, "C-v")
	var cols []column
	waitUntil(t, "two sessions, each its code above its agent", func() (bool, string) {
		cols = columns(t, priv)
		return len(cols) == 2 && len(cols[0].panes) == 2 && len(cols[1].panes) == 2, fmt.Sprint(cols)
	})
	codeA, agentA, codeB, agentB := cols[0].panes[0], cols[0].panes[1], cols[1].panes[0], cols[1].panes[1]
	sockB := nvimSocket(e, codeB)
	keysMapped(t, e, sockB)
	priv.run("select-pane", "-t", codeB)
	typeKeys(user, "i")
	exprIs(t, e, sockB, "mode()", "i")

	c.Status = session.StatusWaitingPrefix + "question"
	publish(t, h, a, b, c)
	waitingRow(t, priv, "agent-c", "question")
	typeKeys(user, "M-n")
	panesAre(t, priv, []string{codeA, agentA}, []string{codeC, agentC})
	focusOn(t, priv, agentC)
	runsOutOfSight(t, priv, agentB, pidB)
	typeKeys(user, "M-z")
	panesAre(t, priv, []string{codeA, agentA}, []string{codeB, agentB})
	focusOn(t, priv, codeB)
	exprIs(t, e, sockB, "mode()", "i")
	runsOutOfSight(t, priv, agentC, pidC)

	typeKeys(user, "Escape")
	exprIs(t, e, sockB, "mode()", "n")
	b.Status, c.Status = session.StatusWaitingPrefix+"question", session.StatusWorking
	publish(t, h, a, b, c)
	waitingRow(t, priv, "agent-b", "question")
	priv.run("select-pane", "-t", codeA)
	typeKeys(user, "M-n")
	focusOn(t, priv, agentB)
	typeKeys(user, "M-z")
	focusOn(t, priv, codeA)
	panesAre(t, priv, []string{codeA, agentA}, []string{codeB, agentB})

	priv.run("select-pane", "-t", agentA)
	typeKeys(user, "M-x")
	panesAre(t, priv, []string{codeA}, []string{codeB, agentB})
	b.Status, c.Status = session.StatusWorking, session.StatusWaitingPrefix+"question"
	publish(t, h, a, b, c)
	waitingRow(t, priv, "agent-c", "question")
	typeKeys(user, "M-n")
	panesAre(t, priv, []string{codeC, agentC}, []string{codeB, agentB})
	typeKeys(user, "M-z")
	panesAre(t, priv, []string{codeA}, []string{codeB, agentB})
	typeKeys(user, "M-z")
	panesAre(t, priv, []string{codeA, agentA}, []string{codeB, agentB})
	focusOn(t, priv, agentA)
}

// Without room for the column it would bring back, alt-z says so, changes
// nothing and keeps the step, which it undoes once there is room again
// (side-by-side requirement "alt-z brings back what alt-x hid in its
// place", scenario "No room to bring it back"; task 6.3 of change 81).
func TestAltZNoRoom(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	e.nvimInit = "vim.o.winwidth = 30\nvim.o.number = true\n" // 34 columns
	serveHub(t, e, sessions(t, e, "-with-a-long-name")...)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "sd-with-a-long-name")
	typeKeys(user, "Enter") // sa
	shownAre(t, priv, "a")
	typeKeys(user, "M-w")
	typeKeys(user, "j", "C-v")
	cols := shownAre(t, priv, "a b")
	a, b := cols[0].panes[0], cols[1].panes[0]
	focusOn(t, priv, b)
	typeKeys(user, "M-x")
	panesAre(t, priv, []string{a})
	typeKeys(user, "M-w")
	typeKeys(user, "j", "C-v") // sc
	c := shownAre(t, priv, "a c")[1].panes[0]

	typeKeys(user, "M-w")
	focusOn(t, priv, priv.format(listPane, "#{pane_id}"))
	layout := allPanes(priv)
	typeKeys(user, "M-z")
	keyLineSays(t, user, priv, "No room for one more", layout)

	if out, err := exec.Command("nvim", "--server", nvimSocket(e, c), "--remote-send", "<C-\\><C-N>:qa!<CR>").CombinedOutput(); err != nil {
		t.Fatalf("C's Neovim: %v: %s", err, out)
	}
	panesAre(t, priv, []string{a})
	typeKeys(user, "M-z")
	panesAre(t, priv, []string{a}, []string{b})
	focusOn(t, priv, b)
}

// The steps outlive the list: after the list's process was killed and
// aphelion tui ran again, the sessions on screen are as before, their rows
// carry the mark of a session on screen, and alt-z brings back the agent
// hidden before (side-by-side requirement "The sessions on screen outlive
// the list and the terminal", scenario "The list is started again"; tasks
// 6.2 and 7.2 of change 81).
func TestStepsOutliveTheList(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	s := withStandIn(t, e)
	serveHub(t, e, startedSession(t, "b", "sb", e.folder(t, "b"), 0))
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "sb")
	startAgentIn(t, s, user, priv, e.folder(t, "a"))
	typeKeys(user, "M-w")
	toRow(user, 0) // sb, beside a
	typeKeys(user, "C-v")
	var cols []column
	waitUntil(t, "a's code and agent, and sb", func() (bool, string) {
		cols = columns(t, priv)
		return len(cols) == 2 && len(cols[0].panes) == 2 && len(cols[1].panes) == 1, fmt.Sprint(cols)
	})
	codeA, agentA, codeB := cols[0].panes[0], cols[0].panes[1], cols[1].panes[0]
	priv.run("select-pane", "-t", agentA)
	typeKeys(user, "M-x")
	panesAre(t, priv, []string{codeA}, []string{codeB})

	endList(t, priv, syscall.SIGKILL)
	openAgain(t, e, user)
	waitUntil(t, "the list shows again", priv.shows(listPane, "sb"))
	panesAre(t, priv, []string{codeA}, []string{codeB})
	waitUntil(t, "the rows of a and sb carry the mark of a session on screen", func() (bool, string) {
		names, out := marked(priv)
		return len(names) == 2 && slices.Contains(names, "sb"), out
	})
	typeKeys(user, "M-z")
	panesAre(t, priv, []string{codeA, agentA}, []string{codeB})
	focusOn(t, priv, agentA)
}
