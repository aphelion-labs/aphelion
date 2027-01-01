package main

// Tests of what alt-x hid, of the sessions on screen after the list or the
// terminal ended and in a narrower window, of :q in one of several columns,
// of the titles of each column and of the list's mark of the sessions on
// screen (issue #81, groups 7 and 8 of its tasks.md), on tmux servers of
// their own with real Neovims and the stand-in agent.

import (
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/aphelion-labs/aphelion/internal/session"
	"github.com/aphelion-labs/aphelion/internal/window"
)

// marked are the names of the rows of the list that carry the mark of a
// session on screen, in the list's order.
func marked(priv tmuxServer) (names []string, screen string) {
	out, _ := priv.try("capture-pane", "-p", "-t", listPane)
	for _, r := range shownRows(out) {
		if r.onScreen {
			name, _, _ := strings.Cut(r.text, " ")
			names = append(names, name)
		}
	}
	return names, out
}

// markedAre waits until the rows that carry the mark of a session on screen
// are those of names, in the list's order.
func markedAre(t *testing.T, priv tmuxServer, names ...string) {
	t.Helper()
	want := strings.Join(names, " ")
	waitUntil(t, "the rows marked as on screen are "+fmt.Sprint(names), func() (bool, string) {
		got, out := marked(priv)
		return strings.Join(got, " ") == want, out
	})
}

// titleOf is the title bar of pane as the user's terminal shows it, on the
// line above the pane, without styles and with the chip's end as a space
// (level).
func titleOf(t *testing.T, user, priv tmuxServer, pane string) string {
	t.Helper()
	var at [3]int // left, top, width
	for i, f := range strings.Fields(priv.format(pane, "#{pane_left} #{pane_top} #{pane_width}")) {
		at[i], _ = strconv.Atoi(f)
	}
	lines := strings.Split(user.run("capture-pane", "-p", "-t", userPane), "\n")
	if at[1] < 1 || at[1] > len(lines) {
		return ""
	}
	return level(ansi.Cut(lines[at[1]-1], at[0], at[0]+at[2]))
}

// titleNames waits until the title bar of pane holds each of want.
func titleNames(t *testing.T, user, priv tmuxServer, pane string, want ...string) {
	t.Helper()
	waitUntil(t, fmt.Sprintf("the title of %s holds %q", pane, want), func() (bool, string) {
		got := titleOf(t, user, priv, pane)
		for _, w := range want {
			if !strings.Contains(got, w) {
				return false, got
			}
		}
		return true, got
	})
}

// Session A's code, with an unsaved edit in hub.go, hidden by alt-x, runs on
// out of sight, its row loses the mark of a session on screen, and the quit
// question names A and hub.go; n keeps the edit, y ends the hidden Neovim
// with everything else (side-by-side requirements "What is hidden keeps
// running", scenario "Quitting finds unsaved edits in hidden code", and "The
// list marks the sessions on screen", scenario "Hidden"; task 7.1 of change
// 81).
func TestQuitFindsHiddenCode(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	sessionsAB(t, e)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	keepDeadPanes(user)
	sock := editSession(t, e, priv)
	code := priv.format(codePane, "#{pane_id}")
	nvim := priv.format(code, "#{pane_pid}")
	markedAre(t, priv, "session-a")

	priv.run("select-pane", "-t", code)
	typeKeys(user, "M-x")
	panesAre(t, priv)
	runsOutOfSight(t, priv, code, nvim)
	markedAre(t, priv)

	asksFromTerminal(t, user, priv)
	waitUntil(t, "the question names hub.go", lineAfter(priv, "Not saved, would be lost", "hub.go"))
	waitUntil(t, "the question names session-a", lineAfter(priv, "Not saved, would be lost", "session-a"))
	typeKeys(user, "n")
	waitUntil(t, "n closes the question", func() (bool, string) {
		ok, saw := priv.shows(listPane, askedYes)()
		return !ok, saw
	})
	runsOutOfSight(t, priv, code, nvim)
	if got := mustExpr(t, e, sock, "&modified .. getline(1)"); got != "1edited-line" {
		t.Errorf("the hidden Neovim has modified and line 1 %q, want the unsaved edit", got)
	}

	asksFromTerminal(t, user, priv)
	waitUntil(t, "the question names hub.go again", lineAfter(priv, "Not saved, would be lost", "hub.go"))
	typeKeys(user, "y")
	tuiExits(t, user)
	e.nothingRuns(t)
}

// The sessions on screen, their places and widths, the hidden pane, the
// session used last and the steps outlive the terminal: aphelion tui in a
// new terminal shows the same columns with the unsaved edit, no program
// started again, and alt-z brings back what alt-x hid before (tui
// requirement "Closing the terminal closes nothing", scenario "Back after
// closing the terminal", with two columns; side-by-side requirement "The
// sessions on screen outlive the list and the terminal"; task 7.2 of change
// 81).
func TestClosingTerminalKeepsColumns(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	serveHub(t, e, sessions(t, e, "")...)
	user, priv := openWindow(t, e, tmux, "160", "40", "sd")
	typeKeys(user, "Enter") // sa
	shownAre(t, priv, "a")
	for _, want := range []string{"a b", "a b c"} {
		typeKeys(user, "M-w")
		typeKeys(user, "j", "C-v")
		shownAre(t, priv, want)
	}
	cols := columns(t, priv)
	a, b, c := cols[0].panes[0], cols[1].panes[0], cols[2].panes[0]
	sockA := nvimSocket(e, a)
	mustExpr(t, e, sockA, "setline(1, 'edited-line')")
	priv.run("select-pane", "-t", c)
	typeKeys(user, "M-x")
	panesAre(t, priv, []string{a}, []string{b})
	priv.run("select-pane", "-t", a)
	priv.run("select-pane", "-t", b) // b used last, then a
	markedAre(t, priv, "sa", "sb")
	layout := allPanes(priv)
	kept := priv.run("show-options", "-s", "@aphelion_used", ";", "show-options", "-s", "@aphelion_steps")
	pids := priv.run("list-panes", "-a", "-F", "#{pane_id} #{pane_pid}")

	closeTerminal(t, user, priv)
	user.run(append(terminal("user", "160", "40"), "--", aphelionBinary(t), "tui")...)
	waitUntil(t, "the new terminal shows A's unsaved edit", user.shows(userPane, "edited-line"))
	if got := allPanes(priv); got != layout {
		t.Errorf("the panes are\n%s\nwant\n%s", got, layout)
	}
	if got := priv.run("show-options", "-s", "@aphelion_used", ";", "show-options", "-s", "@aphelion_steps"); got != kept {
		t.Errorf("the window keeps\n%s\nwant\n%s", got, kept)
	}
	if got := priv.run("list-panes", "-a", "-F", "#{pane_id} #{pane_pid}"); got != pids {
		t.Errorf("the panes and their programs are\n%s\nwant\n%s", got, pids)
	}
	if got := mustExpr(t, e, sockA, "&modified"); got != "1" {
		t.Error("A's buffer is not modified any more")
	}
	markedAre(t, priv, "sa", "sb")
	typeKeys(user, "M-z")
	panesAre(t, priv, []string{a}, []string{b}, []string{c})
	focusOn(t, priv, c)
}

// A window made narrower hides no session: both stay side by side and share
// what the list leaves, and back at the width they had, they are as wide as
// before (side-by-side requirement "A narrower window hides nothing",
// scenario "Narrower and back"; task 7.3 of change 81).
func TestNarrowerAndBack(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	serveHub(t, e, sessions(t, e, "")...)
	user, priv := openWindow(t, e, tmux, "160", "40", "sd")
	typeKeys(user, "Enter") // sa
	shownAre(t, priv, "a")
	typeKeys(user, "M-w")
	typeKeys(user, "j", "C-v")
	before := shownAre(t, priv, "a b")
	listW := paneWidth(t, priv, listPane)

	for _, width := range []int{100, 160} {
		user.run("resize-window", "-t", "user", "-x", strconv.Itoa(width))
		waitUntil(t, fmt.Sprintf("A and B share the %d columns beside the list evenly", width), func() (bool, string) {
			cols := columns(t, priv)
			lw := paneWidth(t, priv, listPane)
			if len(cols) != 2 || !slices.Equal(cols[0].panes, before[0].panes) || !slices.Equal(cols[1].panes, before[1].panes) {
				return false, fmt.Sprint(cols)
			}
			even := cols[0].width-cols[1].width == 0 || cols[0].width-cols[1].width == 1
			return even && lw == listW && lw+cols[0].width+cols[1].width+2 == width, fmt.Sprint(lw, cols)
		})
	}
	if cols := columns(t, priv); cols[0].width != before[0].width || cols[1].width != before[1].width {
		t.Errorf("back at 160 columns A and B are %d and %d columns wide, want %d and %d", cols[0].width, cols[1].width, before[0].width, before[1].width)
	}
}

// hasHeir waits until the list has seen pane on screen and told tmux where
// the focus goes when its program ends (design.md of change 81, D 6). Of a
// program that ends sooner tmux knows no heir, and the focus goes where tmux
// puts it, as on a busy machine (issue #159).
func hasHeir(t *testing.T, priv tmuxServer, pane string) {
	t.Helper()
	waitUntil(t, "an heir of "+pane, func() (bool, string) {
		out, _ := priv.try("show-options", "-sv", "@aphelion_heirs")
		return strings.Contains(out, " "+pane+"="), out
	})
}

// :q in B's only window, B without an agent of the window, closes B's column
// only: A takes the whole width beside the list and its code gets the focus
// (tui requirement "An editor the user ends leaves its place", scenario ":q
// in one of two sessions"; task 7.4 of change 81).
func TestQuitOneOfTwo(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	serveHub(t, e, sessions(t, e, "")...)
	user, priv := openWindow(t, e, tmux, "160", "40", "sd")
	typeKeys(user, "Enter") // sa
	shownAre(t, priv, "a")
	typeKeys(user, "M-w")
	typeKeys(user, "j", "C-v")
	cols := shownAre(t, priv, "a b")
	a, b := cols[0].panes[0], cols[1].panes[0]
	focusOn(t, priv, b)
	keysMapped(t, e, nvimSocket(e, b))
	hasHeir(t, priv, b)

	typeKeys(user, ":q", "Enter")
	panesAre(t, priv, []string{a})
	focusOn(t, priv, a)
	if w, lw := columns(t, priv)[0].width, paneWidth(t, priv, listPane); lw+1+w != 160 {
		t.Errorf("A is %d columns wide beside the list's %d, want the rest of 160", w, lw)
	}
	markedAre(t, priv, "sa")

	typeKeys(user, "M-w")
	typeKeys(user, "C-v") // sb with a new Neovim
	shownAre(t, priv, "a b")
	typeKeys(user, "M-w")
	typeKeys(user, "j", "C-v") // sc
	cols = shownAre(t, priv, "a b c")
	b, c := cols[1].panes[0], cols[2].panes[0]
	focusOn(t, priv, c)
	priv.run("select-pane", "-t", b)
	keysMapped(t, e, nvimSocket(e, b))
	hasHeir(t, priv, b)
	typeKeys(user, ":q", "Enter")
	panesAre(t, priv, []string{a}, []string{c})
	focusOn(t, priv, a)
	waitUntil(t, "A and C share the width beside the list evenly", func() (bool, string) {
		cols, lw := columns(t, priv), paneWidth(t, priv, listPane)
		return len(cols) == 2 && slices.Equal(window.Widths(160, lw, 2), []int{cols[0].width, cols[1].width}), fmt.Sprint(lw, cols)
	})
}

// A's agent, hidden by alt-x, waits in a window of its own while A's code is
// on screen; once A leaves the screen, by alt-x on its code or by enter on
// another session in its place, the agent waits below A's code in one
// hidden window, and alt-z still brings both back one after the other
// (design.md of change 81, D 4).
func TestHiddenHalvesRejoin(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	s := withStandIn(t, e)
	serveHub(t, e, startedSession(t, "b", "sb", e.folder(t, "b"), 0))
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "sb")
	startAgentIn(t, s, user, priv, e.folder(t, "a"))
	cols := columns(t, priv)
	code, agent := cols[0].panes[0], cols[0].panes[1]
	where := func(pane string) []int {
		var at []int
		for f := range strings.FieldsSeq(priv.format(pane, "#{window_index} #{pane_top}")) {
			n, _ := strconv.Atoi(f)
			at = append(at, n)
		}
		return at
	}
	together := func() {
		t.Helper()
		waitUntil(t, "A's code and agent wait in one hidden window, the agent below", func() (bool, string) {
			c, a := where(code), where(agent)
			return len(c) == 2 && len(a) == 2 && c[0] != 0 && a[0] == c[0] && a[1] > c[1], fmt.Sprint(c, a)
		})
	}

	priv.run("select-pane", "-t", agent)
	typeKeys(user, "M-x")
	panesAre(t, priv, []string{code})
	if a := where(agent); a[0] == 0 {
		t.Errorf("the hidden agent stands in window %d", a[0])
	}
	priv.run("select-pane", "-t", code)
	typeKeys(user, "M-x")
	panesAre(t, priv)
	together()
	typeKeys(user, "M-z")
	panesAre(t, priv, []string{code})
	typeKeys(user, "M-z")
	panesAre(t, priv, []string{code, agent})

	priv.run("select-pane", "-t", agent)
	typeKeys(user, "M-x")
	panesAre(t, priv, []string{code})
	typeKeys(user, "M-w")
	toRow(user, 0)
	typeKeys(user, "Enter") // sb, in A's place
	shownAre(t, priv, "b")
	together()
}

// Each agent's title names its own session and what it does, whichever area
// has the focus; after alt-n the agent in the column of the session used
// last names the session alt-n showed, and after alt-z its own again; after
// /clear, when A's agent got the new session D, A's former code and agent
// name D, and B's agent still names B; after /clear in B's agent too, while
// B's code is hidden, alt-z brings back that code with the new session's
// name (agents requirement "Each agent's
// title names its own session", all three scenarios; side-by-side
// requirement "The list marks the sessions on screen", scenario "Two
// sessions on screen", with NO_COLOR; task 8.1 and 8.2 of change 81).
func TestTitlesInColumns(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	e.tuiEnv = []string{"NO_COLOR=1"}
	s := withStandIn(t, e)
	h := serveHub(t, e)
	user, priv := openWindow(t, e, tmux, "160", "40", noSessions)
	dirA, dirB, dirC := e.folder(t, "a"), e.folder(t, "b"), e.folder(t, "c")
	pidC := startAgentIn(t, s, user, priv, dirC)
	codeC, agentC := columns(t, priv)[0].panes[0], columns(t, priv)[0].panes[1]
	pidB := startAgentIn(t, s, user, priv, dirB)
	pidA := startAgentIn(t, s, user, priv, dirA)
	a := waitingSession(t, "a", "review-53", session.StatusWorking, pidA, dirA, 1)
	b := waitingSession(t, "b", "9-tui-list", session.StatusWorking, pidB, dirB, 2)
	c := waitingSession(t, "c", "agent-c", session.StatusWorking, pidC, dirC, 3)
	publish(t, h, a, b, c)
	rowReads(t, priv, "agent-c", "working")
	typeKeys(user, "M-w")
	toRow(user, 1) // 9-tui-list, beside review-53
	typeKeys(user, "C-v")
	var cols []column
	waitUntil(t, "two sessions, each its code above its agent", func() (bool, string) {
		cols = columns(t, priv)
		return len(cols) == 2 && len(cols[0].panes) == 2 && len(cols[1].panes) == 2, fmt.Sprint(cols)
	})
	codeA, agentA, codeB, agentB := cols[0].panes[0], cols[0].panes[1], cols[1].panes[0], cols[1].panes[1]
	b.Status = session.StatusWaitingPrefix + "question"
	publish(t, h, a, b, c)
	waitingRow(t, priv, "9-tui-list", "question")
	typeKeys(user, "M-w")
	focusOn(t, priv, priv.format(listPane, "#{pane_id}"))
	titleNames(t, user, priv, agentA, agentTitle("review-53"), "working")
	titleNames(t, user, priv, agentB, agentTitle("9-tui-list"), "question")
	titleNames(t, user, priv, codeA, codeTitle("review-53"))
	titleNames(t, user, priv, codeB, codeTitle("9-tui-list"))
	markedAre(t, priv, "9-tui-list", "review-53")

	b.Status, c.Status = session.StatusWorking, session.StatusWaitingPrefix+"question"
	publish(t, h, a, b, c)
	waitingRow(t, priv, "agent-c", "question")
	priv.run("select-pane", "-t", codeB) // B used last
	typeKeys(user, "M-n")
	panesAre(t, priv, []string{codeA, agentA}, []string{codeC, agentC})
	titleNames(t, user, priv, agentC, agentTitle("agent-c"), "question")
	titleNames(t, user, priv, agentA, agentTitle("review-53"), "working")
	markedAre(t, priv, "agent-c", "review-53")
	typeKeys(user, "M-z")
	panesAre(t, priv, []string{codeA, agentA}, []string{codeB, agentB})
	titleNames(t, user, priv, agentB, agentTitle("9-tui-list"), "working")
	titleNames(t, user, priv, agentA, agentTitle("review-53"), "working")
	markedAre(t, priv, "review-53", "9-tui-list")

	d := waitingSession(t, "d", "after-clear", session.StatusWorking, pidA, dirA, 4)
	publish(t, h, exited(a), b, c, d)
	titleNames(t, user, priv, agentA, agentTitle("after-clear"))
	titleNames(t, user, priv, codeA, codeTitle("after-clear"))
	titleNames(t, user, priv, agentB, agentTitle("9-tui-list"))
	markedAre(t, priv, "9-tui-list", "after-clear")

	// /clear in the right column's agent, with its code hidden before.
	priv.run("select-pane", "-t", codeB)
	typeKeys(user, "M-x")
	panesAre(t, priv, []string{codeA, agentA}, []string{agentB})
	f := waitingSession(t, "f", "cleared-too", session.StatusWorking, pidB, dirB, 5)
	publish(t, h, exited(a), exited(b), c, d, f)
	titleNames(t, user, priv, agentB, agentTitle("cleared-too"))
	titleNames(t, user, priv, agentA, agentTitle("after-clear"))
	typeKeys(user, "M-z")
	panesAre(t, priv, []string{codeA, agentA}, []string{codeB, agentB})
	focusOn(t, priv, codeB)
	titleNames(t, user, priv, codeB, codeTitle("cleared-too"))
	markedAre(t, priv, "after-clear", "cleared-too")
}

// In a window made narrower, with two agents side by side, the items of each
// title leave one after the other: Agent, whose icon stays, then the state's
// word, whose icon stays, and then the name is shortened; the code's title
// does the same, and all are whole again in the wide window (agents
// requirement "In a narrow title the state keeps its icon", scenarios "Two
// agents side by side" and "Narrower still"; tui requirement "The code's title
// names its session", scenario "A narrower bar"). TestNarrowTitles has every
// width.
func TestTitlesInNarrowColumns(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	s := withStandIn(t, e)
	h := serveHub(t, e)
	user, priv := openWindow(t, e, tmux, "160", "40", noSessions)
	paneA, paneB, pidA, pidB := agentsBeside(t, e, s, user, priv, 1)
	a := waitingSession(t, "a", "gift-cards", session.StatusWaitingPrefix+"question", pidA, filepath.Join(e.base, "a"), 1)
	b := waitingSession(t, "b", "fix-login-redirect", session.StatusWaitingPrefix+"permission", pidB, filepath.Join(e.base, "b"), 2)
	publish(t, h, a, b)
	waitingRow(t, priv, "gift-cards", "question")
	const question, permission = iconQuestion, "\U000F033E"
	// tmux 3.6 has two cells more for a title than the versions before it.
	cutAgent, cutCode := "fix-login-…", "fix-login-redir…"
	if priv.run("show-options", "-gv", "@aphelion_edges") == "2" {
		cutAgent, cutCode = "fix-login-re…", "fix-login-redirect"
	}
	const short = "   " // after an icon without its word: the chip's padding and end, and the space after it
	whole := []string{
		agentTitle("gift-cards") + "   " + question + " question", agentTitle("fix-login-redirect") + "   " + permission + " permission", codeTitle("fix-login-redirect"),
	}
	for _, c := range []struct {
		width int
		want  []string // of a's agent, b's agent and b's code
	}{
		{160, whole},
		{110, []string{
			iconAgent + short + "gift-cards   " + question + " question", iconAgent + short + "fix-login-redirect   " + permission, codeTitle("fix-login-redirect"),
		}},
		{80, []string{iconAgent + short + "gift-cards   " + question, iconAgent + short + cutAgent + "   " + permission, iconCode + short + cutCode}},
		{160, whole},
	} {
		widthIs(user, c.width)
		for i, pane := range []string{paneA[1], paneB[1], paneB[0]} {
			waitUntil(t, fmt.Sprintf("at %d columns a title that ends with %q", c.width, c.want[i]), func() (bool, string) {
				got := titleOf(t, user, priv, pane)
				title, _, _ := strings.Cut(got, "  "+iconFolder) // where the bar has room
				return strings.HasSuffix(strings.TrimRight(title, " ─"), c.want[i]), got
			})
		}
	}
}
