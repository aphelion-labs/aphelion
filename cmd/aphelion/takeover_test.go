package main

// Tests of an agent that takes over a session whose code is in another
// column or hidden, as /resume in Claude Code does (issue #155), on tmux
// servers of their own with real Neovims and the stand-in agent.

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/aphelion-labs/aphelion/internal/session"
	"github.com/aphelion-labs/aphelion/internal/window"
)

// The size of the terminal of these tests: three columns side by side, each
// with room for its Neovim's 'winwidth' and number columns.
const takeoverWidth, takeoverHeight = "200", "40"

// takeover is a window in which agent A, alone in its column because its
// Neovim ended, has taken over the session ses, whose code has an unsaved
// edit; the agent and the code of session c stand in a column of their own.
type takeover struct {
	e              *windowEnv
	user, priv     tmuxServer
	pidA, agentA   string
	codeB, sockB   string
	colC           []string
	programsBefore string // the processes of the window's panes before the hub said that A runs ses
}

// takeOver builds the window of takeover: A's column, then ses's code,
// hidden by alt-x when hidden, and then c's column, left to right; A's
// Neovim ends with :q, and the hub then says that A's process runs ses.
func takeOver(t *testing.T, hidden bool) *takeover {
	t.Helper()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	s := withStandIn(t, e)
	app := e.folder(t, "app")
	h := serveHub(t, e, waitingSession(t, "s", "ses", session.StatusWorking, strconv.Itoa(os.Getpid()), app, 0))
	k := &takeover{e: e}
	k.user, k.priv = openWindow(t, e, tmux, takeoverWidth, takeoverHeight, "ses")
	user, priv := k.user, k.priv
	keepDeadPanes(user)
	startAgentIn(t, s, user, priv, e.folder(t, "c"))
	k.pidA = startAgentIn(t, s, user, priv, e.folder(t, "other"))
	cols := columns(t, priv)
	codeA := cols[0].panes[0]
	k.agentA = cols[0].panes[1]
	keysMapped(t, e, nvimSocket(e, codeA))

	typeKeys(user, "M-w")
	toRow(user, 0) // ses; the rows of agents follow, in the order of their names
	typeKeys(user, "C-v")
	waitUntil(t, "ses's code beside A's column", func() (bool, string) {
		cols = columns(t, priv)
		return len(cols) == 2 && len(cols[1].panes) == 1, fmt.Sprint(cols)
	})
	k.codeB, k.sockB = cols[1].panes[0], nvimSocket(e, cols[1].panes[0])
	keysMapped(t, e, k.sockB)
	mustExpr(t, e, k.sockB, "setline(1, 'edited-line')")
	focusOn(t, priv, k.codeB)
	typeKeys(user, "M-w")
	toRow(user, 1) // c
	typeKeys(user, "C-v")
	waitUntil(t, "c's column right of ses's code", func() (bool, string) {
		cols = columns(t, priv)
		return len(cols) == 3, fmt.Sprint(cols)
	})
	k.colC = cols[2].panes

	if hidden {
		priv.run("select-pane", "-t", k.codeB)
		typeKeys(user, "M-x")
		panesAre(t, priv, []string{codeA, k.agentA}, k.colC)
	}
	priv.run("select-pane", "-t", codeA)
	typeKeys(user, "-l", ":q")
	typeKeys(user, "Enter")
	if hidden {
		panesAre(t, priv, []string{k.agentA}, k.colC)
	} else {
		panesAre(t, priv, []string{k.agentA}, []string{k.codeB}, k.colC)
	}

	k.programsBefore = programs(priv)
	publish(t, h, waitingSession(t, "s", "ses", session.StatusWorking, k.pidA, app, 0))
	waitUntil(t, "A's row is ses's", func() (bool, string) {
		out := priv.run("capture-pane", "-p", "-t", listPane)
		rows := shownRows(out)
		return len(rows) == 2 && rows[0].text == "ses working" && rows[1].text == "c agent open", out
	})
	return k
}

// enterOnSes presses enter on the row of ses and waits until ses stands in
// one column, its code above A, and c in its own, the two sharing the width
// evenly, with the focus in ses's code; no program started or ended, and
// the code kept its unsaved edit (side-by-side requirements "Several
// sessions stand side by side", "A session on screen is never shown twice"
// and "The sessions on screen share the width evenly"; agents requirement
// "Each session on screen keeps its agent below its code").
func (k *takeover) enterOnSes(t *testing.T) {
	t.Helper()
	typeKeys(k.user, "M-w")
	toRow(k.user, 0)
	typeKeys(k.user, "Enter")
	panesAre(t, k.priv, []string{k.codeB, k.agentA}, k.colC)
	focusOn(t, k.priv, k.codeB)
	width, err := strconv.Atoi(takeoverWidth)
	if err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "ses and c share the width beside the list evenly", func() (bool, string) {
		cols, lw := columns(t, k.priv), paneWidth(t, k.priv, listPane)
		return len(cols) == 2 && slices.Equal(window.Widths(width, lw, 2), []int{cols[0].width, cols[1].width}), fmt.Sprint(lw, cols)
	})
	for i, c := range columns(t, k.priv) {
		if c.ids[0] != c.ids[1] {
			t.Errorf("column %d holds the code of %q above the agent of %q, want one session", i, c.ids[0], c.ids[1])
		}
	}
	if got := programs(k.priv); got != k.programsBefore {
		t.Errorf("the panes run %s, before enter %s", got, k.programsBefore)
	}
	unsavedKept(t, k.e, k.sockB)
}

// unsavedKept fails t unless the Neovim on sock still holds the unsaved
// edit that the tests make.
func unsavedKept(t *testing.T, e *windowEnv, sock string) {
	t.Helper()
	for expr, want := range map[string]string{"&modified": "1", "getline(1)": "edited-line"} {
		if got := mustExpr(t, e, sock, expr); got != want {
			t.Errorf("the Neovim on %s: %s is %q, want %q", sock, expr, got, want)
		}
	}
}

// Agent A, alone in its column, takes over ses, whose code stands in the
// column beside it: the window shows both where they were, and enter on ses
// brings its code above A in A's column, the column the code left closes,
// and c keeps its code above its agent in a column of its own. alt-g, alt-x,
// alt-z and quitting then work on that column as on any other (side-by-side
// requirements "A session on screen is never shown twice" and "alt-x hides
// the area with the focus"; agents requirements "The code of a session that
// an agent takes over keeps a row" and "alt-g stays in its column"; tui
// requirement "Quitting asks and closes everything").
func TestTakeOverCodeInAnotherColumn(t *testing.T) {
	t.Parallel()
	k := takeOver(t, false)
	panesAre(t, k.priv, []string{k.agentA}, []string{k.codeB}, k.colC)
	k.enterOnSes(t)

	typeKeys(k.user, "M-w")
	focusIs(t, k.priv, "0")
	typeKeys(k.user, "M-g")
	focusOn(t, k.priv, k.agentA)
	typeKeys(k.user, "M-x")
	panesAre(t, k.priv, []string{k.codeB}, k.colC)
	focusOn(t, k.priv, k.codeB)
	runsOutOfSight(t, k.priv, k.agentA, k.pidA)
	typeKeys(k.user, "M-z")
	panesAre(t, k.priv, []string{k.codeB, k.agentA}, k.colC)
	focusOn(t, k.priv, k.agentA)

	asksFromTerminal(t, k.user, k.priv)
	waitUntil(t, "the question names ses's agent", lineAfter(k.priv, askedAgents, "ses"))
	typeKeys(k.user, "y")
	tuiExits(t, k.user)
	k.e.nothingRuns(t)
}

// The same with ses's code hidden by alt-x before A takes over ses: enter on
// ses brings it back above A, in A's column (side-by-side requirement "A
// session on screen is never shown twice", scenario "Enter brings back what
// was hidden").
func TestTakeOverHiddenCode(t *testing.T) {
	t.Parallel()
	k := takeOver(t, true)
	panesAre(t, k.priv, []string{k.agentA}, k.colC)
	k.enterOnSes(t)
}

// Agent A, alone in its column, takes over ses, which has code and an agent
// C of the window in the column beside it: C and that code keep a row and
// their column, and enter on ses starts a new Neovim above A in A's column;
// no session is shown twice and no program ends (agents requirements "A
// session that another process runs is not the agent's" and "The code of a
// session that an agent takes over keeps a row").
func TestTakeOverSessionWithAgent(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	s := withStandIn(t, e)
	app := e.folder(t, "app")
	h := serveHub(t, e)
	user, priv := openWindow(t, e, tmux, takeoverWidth, takeoverHeight, noSessions)
	pidC := startAgentIn(t, s, user, priv, app)
	publish(t, h, waitingSession(t, "s", "ses", session.StatusWorking, pidC, app, 0))
	rowReads(t, priv, "ses", "working")
	colC := columns(t, priv)[0].panes
	sockB := nvimSocket(e, colC[0])
	keysMapped(t, e, sockB)
	mustExpr(t, e, sockB, "setline(1, 'edited-line')")
	pidA := startAgentIn(t, s, user, priv, e.folder(t, "other"))
	cols := columns(t, priv)
	codeA, agentA := cols[0].panes[0], cols[0].panes[1]
	keysMapped(t, e, nvimSocket(e, codeA))
	typeKeys(user, "M-w")
	toRow(user, 0) // ses
	typeKeys(user, "C-v")
	panesAre(t, priv, []string{codeA, agentA}, colC)
	priv.run("select-pane", "-t", codeA)
	typeKeys(user, "-l", ":q")
	typeKeys(user, "Enter")
	panesAre(t, priv, []string{agentA}, colC)
	before := programs(priv)

	publish(t, h, waitingSession(t, "s", "ses", session.StatusWorking, pidA, app, 0))
	waitUntil(t, "A's row is ses's, and C and its code keep one", func() (bool, string) {
		out := priv.run("capture-pane", "-p", "-t", listPane)
		rows := shownRows(out)
		return len(rows) == 2 && rows[0].text == "ses working" && rows[1].text == "ses agent open", out
	})
	typeKeys(user, "M-w")
	toRow(user, 0)
	typeKeys(user, "Enter")
	waitUntil(t, "a new Neovim above A, and C's column as it was", func() (bool, string) {
		cols = columns(t, priv)
		return len(cols) == 2 && len(cols[0].panes) == 2 && cols[0].panes[1] == agentA && cols[0].panes[0] != codeA &&
			slices.Equal(cols[1].panes, colC), fmt.Sprint(cols)
	})
	focusOn(t, priv, cols[0].panes[0])
	if cols[0].ids[0] != "s" || cols[0].ids[1] != "s" || cols[1].ids[0] != cols[1].ids[1] || cols[1].ids[0] == "s" {
		t.Errorf("the columns hold the sessions %q and %q, want ses's code above A, and C below its code", cols[0].ids, cols[1].ids)
	}
	after := strings.Fields(programs(priv))
	for _, pid := range strings.Fields(before) {
		if !slices.Contains(after, pid) {
			t.Errorf("process %s of the window ended; before %s, now %s", pid, before, after)
		}
	}
	unsavedKept(t, e, sockB)
}
