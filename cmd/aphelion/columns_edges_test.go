package main

// Tests of what goes wrong easily with several sessions side by side (issue
// #81): keys typed faster than the list reads them, everything hidden and
// brought back, sessions that alt-n finds hidden or started elsewhere, full
// screen, the page of changes, a list that is started again and a window with
// no room for anything, on tmux servers of their own with real Neovims and
// the stand-in agent.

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

	"github.com/aphelion-labs/aphelion/internal/session"
)

// codesBeside shows the hub's sessions sa, sb and so on, as many as n, side
// by side with enter and ctrl-v, each its code alone, and returns their
// panes.
func codesBeside(t *testing.T, user, priv tmuxServer, n int) []string {
	t.Helper()
	typeKeys(user, "Enter")
	cols := shownAre(t, priv, "a")
	for i := 1; i < n; i++ {
		typeKeys(user, "M-w")
		toRow(user, i)
		typeKeys(user, "C-v")
		cols = shownAre(t, priv, strings.Join([]string{"a", "b", "c", "d"}[:i+1], " "))
		focusOn(t, priv, cols[i].panes[0])
	}
	var ps []string
	for _, c := range cols {
		ps = append(ps, c.panes[0])
	}
	return ps
}

// agentsBeside starts a stand-in agent in the folder a and one in b and
// shows both side by side, each its code above its agent; it returns the
// panes of a's column, then of b's, and the agents' processes.
func agentsBeside(t *testing.T, e *windowEnv, s fakeAgent, user, priv tmuxServer, row int) (a, b []string, pidA, pidB string) {
	t.Helper()
	pidB = startAgentIn(t, s, user, priv, e.folder(t, "b"))
	b = columns(t, priv)[0].panes
	pidA = startAgentIn(t, s, user, priv, e.folder(t, "a"))
	a = columns(t, priv)[0].panes
	typeKeys(user, "M-w")
	toRow(user, row)
	typeKeys(user, "C-v")
	panesAre(t, priv, a, b)
	return a, b, pidA, pidB
}

// Keys typed at once, before the list read the first: alt-x and then alt-w
// leave the focus in the list, where the user went; two alt-z bring back two
// steps, the second of which asks for room; two ctrl-v show the session once
// (side-by-side requirements "alt-x hides the area with the focus", "alt-z
// undoes the latest alt-n or alt-x", "The room question waits for no clock"
// and "A session on screen is never shown twice").
func TestQuickKeysAmongColumns(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	serveHub(t, e, sessions(t, e, "")...)
	user, priv := openWindow(t, e, tmux, "160", "40", "sd")
	list := priv.format(listPane, "#{pane_id}")
	typeKeys(user, "Enter") // sa
	a := shownAre(t, priv, "a")[0].panes[0]
	typeKeys(user, "M-w")
	typeKeys(user, "j", "C-v", "C-v")
	b := shownAre(t, priv, "a b")[1].panes[0]
	focusOn(t, priv, b)

	typeKeys(user, "M-x", "M-w")
	panesAre(t, priv, []string{a})
	typeKeys(user, "j") // the list reads it after the alt-x
	waitUntil(t, "sc is selected", func() (bool, string) {
		out, _ := priv.try("capture-pane", "-p", "-t", listPane)
		return strings.Contains(out, "▌") && strings.Contains(selectedRow(out), "sc"), out
	})
	focusOn(t, priv, list)

	priv.run("select-pane", "-t", a)
	typeKeys(user, "M-x")
	panesAre(t, priv)
	typeKeys(user, "M-z", "M-z")
	panesAre(t, priv, []string{a}, []string{b})
	focusOn(t, priv, b)
}

// An alt-z that waits for a Neovim is dropped when the focus moves between
// other areas, also when it comes back to where the key was typed without
// having been in the list: the key line stops waiting, the late answer changes
// nothing, and the step is kept for the next alt-z (side-by-side requirement
// "The room question waits for no clock").
func TestFocusAwayAndBackDropsAltZ(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	serveHub(t, e, sessions(t, e, "")...)
	user, priv := openWindow(t, e, tmux, "160", "40", "sd")
	ps := codesBeside(t, user, priv, 3)
	typeKeys(user, "M-x") // sc's column
	panesAre(t, priv, ps[:1], ps[1:2])
	released := filepath.Join(e.base, "released")
	if out, err := exec.Command("nvim", "--server", nvimSocket(e, ps[0]), "--remote-send", `:lua while not vim.loop.fs_stat("`+released+`") do end<CR>`).CombinedOutput(); err != nil {
		t.Fatalf("A's Neovim takes no loop: %v: %s", err, out)
	}
	focusOn(t, priv, ps[1])
	typeKeys(user, "M-z")
	listWaits := func(waits bool) {
		t.Helper()
		waitUntil(t, fmt.Sprintf("the list waits for A's Neovim: %v", waits), func() (bool, string) {
			out := priv.format(listPane, "#{?@aphelion_keys_asked,#{@aphelion_asked_does_0},}")
			return strings.Contains(out, "Waiting for the Neovim of sa") == waits, out
		})
	}
	listWaits(true)
	priv.run("select-pane", "-t", ps[0], ";", "select-pane", "-t", ps[1]) // as ctrl-h and ctrl-l do
	listWaits(false)
	if err := os.WriteFile(released, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	exprIs(t, e, nvimSocket(e, ps[0]), "1", "1")
	typeKeys(user, "M-w", "j") // the list reads it after the late answer
	waitUntil(t, "the list has read the key", func() (bool, string) {
		out := priv.run("capture-pane", "-p", "-t", listPane)
		return strings.Contains(selectedRow(out), "sd"), out
	})
	panesAre(t, priv, ps[:1], ps[1:2])
	typeKeys(user, "M-z")
	panesAre(t, priv, ps[:1], ps[1:2], ps[2:3])
}

// selectedRow is the line of the list's screen out with the mark of the
// selected row.
func selectedRow(out string) string {
	for l := range strings.SplitSeq(out, "\n") {
		if strings.Contains(l, "▌") {
			return l
		}
	}
	return ""
}

// Every area hidden one after the other until only the list is left, and
// everything back with as many alt-z, each area in its place at its size; the
// only area hidden from full screen leaves the whole list, and comes back
// (side-by-side requirements "After alt-x the rest of the window closes the
// gap" and "alt-z brings back what alt-x hid in its place").
func TestHideAllAndBack(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	s := withStandIn(t, e)
	serveHub(t, e)
	user, priv := openWindow(t, e, tmux, "160", "40", noSessions)
	a, b, _, _ := agentsBeside(t, e, s, user, priv, 1)
	list := priv.format(listPane, "#{pane_id}")
	priv.run("select-pane", "-t", b[1])
	sizes := func() string {
		return priv.run("list-panes", "-t", "aphelion:0", "-F", "#{pane_id} #{pane_left},#{pane_top} #{pane_width}x#{pane_height}")
	}
	before := sizes()
	for _, want := range []struct {
		panes [][]string
		focus string
	}{{[][]string{a, b[:1]}, b[0]}, {[][]string{a}, a[0]}, {[][]string{a[1:]}, a[1]}, {nil, list}} {
		typeKeys(user, "M-x")
		panesAre(t, priv, want.panes...)
		focusOn(t, priv, want.focus)
	}
	if w := paneWidth(t, priv, listPane); w != 160 {
		t.Errorf("the list alone is %d columns wide, want the window's 160", w)
	}
	keyLineIs(t, user, "enter open · a new · d changes · ? keys · q quit · alt: n next z back")
	for _, want := range []struct {
		panes [][]string
		focus string
	}{{[][]string{a[1:]}, a[1]}, {[][]string{a}, a[0]}, {[][]string{a, b[:1]}, b[0]}, {[][]string{a, b}, b[1]}} {
		typeKeys(user, "M-z")
		panesAre(t, priv, want.panes...)
		focusOn(t, priv, want.focus)
	}
	waitUntil(t, "every area has its place and size again", func() (bool, string) {
		got := sizes()
		return got == before, got + "\nwant\n" + before
	})

	for range 3 {
		typeKeys(user, "M-x")
	}
	panesAre(t, priv, a[1:])
	typeKeys(user, "M-s")
	zoomedIs(t, priv, true)
	typeKeys(user, "M-x")
	panesAre(t, priv)
	focusOn(t, priv, list)
	zoomedIs(t, priv, false)
	typeKeys(user, "M-z")
	panesAre(t, priv, a[1:])
	focusOn(t, priv, a[1])
}

// A step of hidden code is skipped once its Neovim or its session has ended,
// and the step before it is undone in the same press (side-by-side
// requirement "alt-z skips what it cannot bring back exactly").
func TestAltZAfterCodeOrSessionEnded(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	evs := sessions(t, e, "")
	h := serveHub(t, e, evs...)
	user, priv := openWindow(t, e, tmux, "160", "40", "sd")
	ps := codesBeside(t, user, priv, 4)
	for i := 3; i > 0; i-- { // sd, then sc, then sb
		priv.run("select-pane", "-t", ps[i])
		typeKeys(user, "M-x")
		waitUntil(t, "one less on screen", func() (bool, string) { got := columns(t, priv); return len(got) == i, fmt.Sprint(got) })
	}
	if out, err := exec.Command("nvim", "--server", nvimSocket(e, ps[1]), "--remote-send", "<C-\\><C-N>:qa!<CR>").CombinedOutput(); err != nil {
		t.Fatalf("B's Neovim: %v: %s", err, out)
	}
	waitUntil(t, "B's Neovim has ended", func() (bool, string) {
		out := priv.run("list-panes", "-s", "-t", "aphelion", "-F", "#{pane_id}")
		return !slices.Contains(strings.Fields(out), ps[1]), out
	})
	evs[2] = exited(evs[2])
	publish(t, h, evs...)
	rowReads(t, priv, "sc", "exited")
	typeKeys(user, "M-z")
	panesAre(t, priv, []string{ps[0]}, []string{ps[3]})
	focusOn(t, priv, ps[3])
	typeKeys(user, "M-w")
	typeKeys(user, "M-z")
	keyLineSays(t, user, priv, nothingBack, allPanes(priv))
}

// alt-n shows a waiting session whose code and agent alt-x hid, whole, and
// alt-z takes it away again and then brings back each area; from full screen
// alt-n ends it and goes to the agent beside; of a session started elsewhere
// it shows the code, in the place of the session used last or, on screen,
// with the focus only, and says where it is answered; with nothing on screen
// it shows it alone; alt-z goes back each time (side-by-side requirements "alt-n replaces the session used last" and
// "alt-z goes back to what was there before alt-n"; agents requirement
// "alt-n on a session started elsewhere says where it is answered").
func TestAltNHiddenElsewhereFullScreen(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	s := withStandIn(t, e)
	h := serveHub(t, e)
	user, priv := openWindow(t, e, tmux, "160", "40", noSessions)
	paneA, paneB, pidA, pidB := agentsBeside(t, e, s, user, priv, 1)
	const work = session.StatusWorking
	a := waitingSession(t, "a", "agent-a", work, pidA, filepath.Join(e.base, "a"), 1)
	b := waitingSession(t, "b", "agent-b", work, pidB, filepath.Join(e.base, "b"), 2)
	d := waitingSession(t, "d", "code-d", work, "", e.folder(t, "d"), 3)
	waits := session.StatusWaitingPrefix + "question"
	b.Status = waits
	publish(t, h, a, b, d)
	waitingRow(t, priv, "agent-b", "question")

	priv.run("select-pane", "-t", paneA[0])
	typeKeys(user, "M-s")
	zoomedIs(t, priv, true)
	typeKeys(user, "M-n")
	zoomedIs(t, priv, false)
	focusOn(t, priv, paneB[1])
	panesAre(t, priv, paneA, paneB)
	typeKeys(user, "M-z")
	focusOn(t, priv, paneA[0])

	priv.run("select-pane", "-t", paneB[0])
	typeKeys(user, "M-x")
	panesAre(t, priv, paneA, paneB[1:])
	typeKeys(user, "M-x")
	panesAre(t, priv, paneA)
	focusOn(t, priv, paneA[0])
	typeKeys(user, "M-n")
	panesAre(t, priv, paneB)
	focusOn(t, priv, paneB[1])
	typeKeys(user, "M-z")
	panesAre(t, priv, paneA)
	focusOn(t, priv, paneA[0])
	typeKeys(user, "M-z")
	panesAre(t, priv, paneA, paneB[1:])
	typeKeys(user, "M-z")
	panesAre(t, priv, paneA, paneB)
	focusOn(t, priv, paneB[0])

	b.Status, d.Status = work, waits
	publish(t, h, a, b, d)
	waitingRow(t, priv, "code-d", "question")
	typeKeys(user, "M-n")
	waitUntil(t, "code-d in agent-b's place", func() (bool, string) {
		got := columns(t, priv)
		return len(got) == 2 && slices.Equal(got[0].panes, paneA) && got[1].ids[0] == "d" && len(got[1].panes) == 1, fmt.Sprint(got)
	})
	lastLineShows(t, user, "code-d is answered in its own terminal")
	paneD := columns(t, priv)[1].panes
	focusOn(t, priv, paneD[0])
	priv.run("select-pane", "-t", paneA[1])
	typeKeys(user, "M-n")
	focusOn(t, priv, paneD[0])
	lastLineShows(t, user, "code-d is answered in its own terminal")
	panesAre(t, priv, paneA, paneD)
	typeKeys(user, "M-z")
	focusOn(t, priv, paneA[1])
	typeKeys(user, "M-z")
	panesAre(t, priv, paneA, paneB)
	focusOn(t, priv, paneB[0])

	for i := range len(paneA) + len(paneB) {
		typeKeys(user, "M-x")
		waitUntil(t, "one area less", func() (bool, string) {
			out := priv.run("display-message", "-p", "-t", "aphelion:0", "#{window_panes}")
			return out == strconv.Itoa(len(paneA)+len(paneB)-i), out
		})
	}
	typeKeys(user, "M-n")
	panesAre(t, priv, paneD)
	focusOn(t, priv, paneD[0])
	typeKeys(user, "M-z")
	panesAre(t, priv)
	focusOn(t, priv, priv.format(listPane, "#{pane_id}"))
}

// With one of two sessions in full screen, alt-g goes to the other area of
// its column and keeps it, alt-x brings back the window without that area,
// and the key help opened after alt-w brings back both columns as they were
// (side-by-side requirement "alt-x hides the area with the focus", scenario
// "In full screen"; agents requirement "alt-g between the code and the agent
// keeps the full screen"; tui requirement "Closing the key help brings back
// the window as it was").
func TestFullScreenAmongColumns(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	s := withStandIn(t, e)
	serveHub(t, e)
	user, priv := openWindow(t, e, tmux, "160", "40", noSessions)
	a, b, _, _ := agentsBeside(t, e, s, user, priv, 1)
	layout := priv.run("list-panes", "-t", "aphelion:0", "-F", "#{pane_id} #{pane_left},#{pane_top} #{pane_width}x#{pane_height}")
	sameSizes := func() {
		t.Helper()
		waitUntil(t, "both columns as they were", func() (bool, string) {
			got := priv.run("list-panes", "-t", "aphelion:0", "-F", "#{pane_id} #{pane_left},#{pane_top} #{pane_width}x#{pane_height}")
			return got == layout, got + "\nwant\n" + layout
		})
	}
	priv.run("select-pane", "-t", b[0])
	typeKeys(user, "M-s")
	zoomedIs(t, priv, true)
	typeKeys(user, "M-g")
	focusOn(t, priv, b[1])
	zoomedIs(t, priv, true)

	typeKeys(user, "M-w")
	zoomedIs(t, priv, false)
	typeKeys(user, "?")
	zoomedIs(t, priv, true)
	waitUntil(t, "the key help", priv.shows(listPane, "undo the latest alt-n or alt-x"))
	typeKeys(user, "?")
	zoomedIs(t, priv, false)
	sameSizes()

	typeKeys(user, "?")
	zoomedIs(t, priv, true)
	typeKeys(user, "M-g") // out of the key help, to the agent used last
	focusOn(t, priv, b[1])
	zoomedIs(t, priv, false)
	sameSizes()

	typeKeys(user, "M-s")
	zoomedIs(t, priv, true)
	typeKeys(user, "M-x")
	zoomedIs(t, priv, false)
	panesAre(t, priv, a, b[:1])
	typeKeys(user, "M-s")
	zoomedIs(t, priv, true)
	typeKeys(user, "M-z")
	zoomedIs(t, priv, false)
	panesAre(t, priv, a, b)
	focusOn(t, priv, b[1])
	sameSizes()

	typeKeys(user, "M-w")
	typeKeys(user, "M-s") // the list
	zoomedIs(t, priv, true)
	toRow(user, 1)
	typeKeys(user, "C-v") // b, on screen
	zoomedIs(t, priv, false)
	focusOn(t, priv, b[0])
	sameSizes()
}

// d in the second of two columns shows the page of changes there, in a tab of
// its own, and :q closes the page only; :q in the code, in full screen, then
// closes that column (changes requirement "d shows what changed in a session's folder";
// tui requirement "An editor the user ends leaves its place").
func TestChangesInOneOfTwo(t *testing.T) {
	t.Parallel()
	needGit(t)
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	evs := sessions(t, e, "")
	evs[1].CWD = repo(t, e, "changed", "kept.go", lines(3))
	writeFiles(t, evs[1].CWD, "kept.go", lines(4))
	serveHub(t, e, evs...)
	user, priv := openWindow(t, e, tmux, "160", "40", "sd")
	ps := codesBeside(t, user, priv, 2)
	sock := nvimSocket(e, ps[1])
	keysMapped(t, e, sock)
	priv.run("select-pane", "-t", ps[0]) // sa used last
	typeKeys(user, "M-w")
	toRow(user, 1)
	typeKeys(user, "d")
	stateIs(t, e, sock, "the page in sb's Neovim", onPage)
	panesAre(t, priv, ps[:1], ps[1:])
	focusOn(t, priv, ps[1])

	typeKeys(user, ":q", "Enter")
	stateIs(t, e, sock, "the page closed", func(s nvimState) bool { return s.Tabs == 1 })
	panesAre(t, priv, ps[:1], ps[1:])
	focusOn(t, priv, ps[1])
	typeKeys(user, "M-s")
	zoomedIs(t, priv, true)
	typeKeys(user, ":q", "Enter")
	panesAre(t, priv, ps[:1])
	focusOn(t, priv, ps[0])
	zoomedIs(t, priv, false)
}

// The list killed with three sessions on screen and one hidden, after an
// alt-n that came from the list: started again it stands left of all three at
// its width, marks them, and alt-z undoes the alt-n, back to the new list,
// and then brings back the hidden one (side-by-side requirement "The sessions
// on screen outlive the list and the terminal").
func TestListAgainWithThreeAndOneHidden(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	evs := sessions(t, e, "")
	h := serveHub(t, e, evs...)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "sd")
	ps := codesBeside(t, user, priv, 4)
	priv.run("select-pane", "-t", ps[1])
	typeKeys(user, "M-x")
	panesAre(t, priv, ps[:1], ps[2:3], ps[3:])
	evs[3].Status = session.StatusWaitingPrefix + "question"
	publish(t, h, evs...)
	waitingRow(t, priv, "sd", "question")
	typeKeys(user, "M-w")
	focusOn(t, priv, priv.format(listPane, "#{pane_id}"))
	typeKeys(user, "M-n") // sd is on screen: only the focus moves
	focusOn(t, priv, ps[3])
	waitUntil(t, "the alt-n is a step", func() (bool, string) {
		out := priv.run("show-options", "-sv", "@aphelion_steps")
		return strings.Contains(out, ",n "), out
	})
	widths := priv.run("list-panes", "-t", "aphelion:0", "-F", "#{pane_index} #{pane_left} #{pane_width}")

	endList(t, priv, syscall.SIGKILL)
	openAgain(t, e, user)
	waitUntil(t, "the list shows again", priv.shows(listPane, "sb"))
	panesAre(t, priv, ps[:1], ps[2:3], ps[3:])
	waitUntil(t, "the three share the width as before", func() (bool, string) {
		got := priv.run("list-panes", "-t", "aphelion:0", "-F", "#{pane_index} #{pane_left} #{pane_width}")
		return got == widths, got + "\nwant\n" + widths
	})
	markedAre(t, priv, "sd", "sa", "sc") // the one that waits stands first
	priv.run("select-pane", "-t", ps[3])
	typeKeys(user, "M-z")
	focusOn(t, priv, priv.format(listPane, "#{pane_id}"))
	panesAre(t, priv, ps[:1], ps[2:3], ps[3:])
	typeKeys(user, "M-z")
	panesAre(t, priv, ps[:1], ps[1:2], ps[2:3], ps[3:])
	focusOn(t, priv, ps[1])
}

// In a window with no room for anything the keys still work and nothing is
// lost: alt-x, alt-n, enter and alt-z change what is on screen, and once the
// window is wide again every column has the width it had (side-by-side
// requirement "A narrower window hides nothing").
func TestNoRoomForAnything(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	s := withStandIn(t, e)
	serveHub(t, e)
	user, priv := openWindow(t, e, tmux, "160", "40", noSessions)
	a, b, _, _ := agentsBeside(t, e, s, user, priv, 1)
	sizes := func() string {
		return priv.run("list-panes", "-t", "aphelion:0", "-F", "#{pane_id} #{pane_left},#{pane_top} #{pane_width}x#{pane_height}")
	}
	before := sizes()
	resize := func(w, h int) {
		user.run("resize-window", "-t", "user", "-x", strconv.Itoa(w), "-y", strconv.Itoa(h))
		waitUntil(t, fmt.Sprint("the window's terminal is ", w, " by ", h), func() (bool, string) {
			out, _ := priv.try("list-clients", "-F", "#{client_width} #{client_height}")
			return out == fmt.Sprint(w, " ", h), out
		})
	}
	priv.run("select-pane", "-t", b[1])
	for _, size := range [][2]int{{20, 10}, {6, 4}, {3, 3}} {
		resize(size[0], size[1])
		panesAre(t, priv, a, b)
		typeKeys(user, "M-x")
		panesAre(t, priv, a, b[:1])
		focusOn(t, priv, b[0])
		typeKeys(user, "M-x")
		panesAre(t, priv, a)
		typeKeys(user, "M-w")
		toRow(user, 1)
		typeKeys(user, "Enter") // b in a's place
		panesAre(t, priv, b)
		typeKeys(user, "M-w")
		toRow(user, 0)
		typeKeys(user, "Enter") // a in b's place
		panesAre(t, priv, a)
		resize(160, 40)
		typeKeys(user, "M-w")
		toRow(user, 1)
		typeKeys(user, "C-v")
		panesAre(t, priv, a, b)
		priv.run("select-pane", "-t", b[1])
		waitUntil(t, fmt.Sprint("wide again after ", size, " every area has its place and size"), func() (bool, string) {
			got := sizes()
			return got == before, got + "\nwant\n" + before
		})
	}
}
