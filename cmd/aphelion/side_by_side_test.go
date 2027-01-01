package main

// Tests of several sessions side by side in aphelion's window (issue #81,
// groups 2 to 4 of its tasks.md), each on tmux servers of its own with real
// Neovims.

import (
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/session"
)

// column is a session on screen as tmux shows it: its panes from the top,
// the session of each, its code's or its agent's, its width and the height
// of each pane.
type column struct {
	panes, ids []string
	width      int
	heights    []int
}

// columns are the sessions on screen from left to right, as tmux places
// their panes beside the list's.
func columns(t *testing.T, priv tmuxServer) []column {
	t.Helper()
	out := priv.run("list-panes", "-t", "aphelion:0", "-F",
		"#{pane_index} #{pane_left} #{pane_top} #{pane_width} #{pane_height} #{pane_id} #{@aphelion_session}#{@aphelion_agent}")
	type pane struct {
		left, top, w, h int
		id, ses         string
	}
	var ps []pane
	for line := range strings.SplitSeq(out, "\n") {
		f := strings.Fields(line)
		if f[0] == "0" { // the list's
			continue
		}
		var p pane
		for i, n := range []*int{&p.left, &p.top, &p.w, &p.h} {
			*n, _ = strconv.Atoi(f[1+i])
		}
		p.id = f[5]
		if len(f) > 6 {
			ses, err := hex.DecodeString(f[6])
			if err != nil {
				t.Fatal(err)
			}
			p.ses = string(ses)
		}
		ps = append(ps, p)
	}
	slices.SortFunc(ps, func(a, b pane) int { return a.left*10000 + a.top - b.left*10000 - b.top })
	var cols []column
	for i, p := range ps {
		if i == 0 || p.left != ps[i-1].left {
			cols = append(cols, column{width: p.w})
		}
		c := &cols[len(cols)-1]
		c.panes, c.ids, c.heights = append(c.panes, p.id), append(c.ids, p.ses), append(c.heights, p.h)
	}
	return cols
}

// order is the session of each column's upper pane, left to right.
func order(cols []column) string {
	var ids []string
	for _, c := range cols {
		ids = append(ids, c.ids[0])
	}
	return strings.Join(ids, " ")
}

// shownAre waits until the sessions on screen are ids, left to right, and
// returns their columns.
func shownAre(t *testing.T, priv tmuxServer, ids string) []column {
	t.Helper()
	var cols []column
	waitUntil(t, "the sessions on screen are "+ids, func() (bool, string) {
		cols = columns(t, priv)
		return order(cols) == ids, fmt.Sprint(cols)
	})
	return cols
}

// openFirst opens the code of sa, the first row, with enter, waits until its
// Neovim answers and returns its pane. ctrl-v asks the Neovims on screen for
// room, and finds none when the only one takes no call yet, as one that has
// just started on a busy machine (issue #159).
func openFirst(t *testing.T, e *windowEnv, user, priv tmuxServer) string {
	t.Helper()
	typeKeys(user, "Enter")
	pane := shownAre(t, priv, "a")[0].panes[0]
	keysMapped(t, e, nvimSocket(e, pane))
	return pane
}

// focused is the pane with the focus in the shown window.
func focused(priv tmuxServer) string {
	out, _ := priv.try("display-message", "-p", "-t", "aphelion:0", "#{pane_id}")
	return out
}

// focusOn waits until pane has the focus.
func focusOn(t *testing.T, priv tmuxServer, pane string) {
	t.Helper()
	waitUntil(t, "the focus in "+pane, func() (bool, string) {
		f := focused(priv)
		return f == pane, f
	})
}

// paneOfSession is a pane anywhere in the window's tmux session whose code
// or agent belongs to the session id, or "".
func paneOfSession(t *testing.T, priv tmuxServer, id string) string {
	t.Helper()
	for line := range strings.SplitSeq(priv.run("list-panes", "-s", "-t", "aphelion", "-F", "#{pane_id} #{@aphelion_session}#{@aphelion_agent}"), "\n") {
		if p, ses, _ := strings.Cut(line, " "); ses == hex.EncodeToString([]byte(id)) {
			return p
		}
	}
	return ""
}

// programs are the processes of the window's panes, the list, the Neovims and
// the agents, in the order of their numbers.
func programs(priv tmuxServer) string {
	pids := strings.Fields(priv.run("list-panes", "-s", "-t", "aphelion", "-F", "#{pane_pid}"))
	slices.Sort(pids)
	return strings.Join(pids, " ")
}

// startedSession is a working session of this machine in dir that started
// in the given minute, so that the list's order is that of the minutes.
func startedSession(t *testing.T, id, name, dir string, minute int) feed.Event {
	t.Helper()
	ev := codeSession(t, id, name, dir)
	at := time.Date(2026, time.December, 28, 9, minute, 0, 0, time.UTC)
	ev.StartedAt = &at
	return ev
}

// toRow selects the row i of the list, from the top, with k and j.
func toRow(user tmuxServer, i int) {
	for range 8 {
		typeKeys(user, "k")
	}
	for range i {
		typeKeys(user, "j")
	}
}

// The sessions on screen share what the list leaves evenly, the left one a
// column more where it does not divide, and the list keeps its width
// (side-by-side requirements "Several sessions stand side by side" and "The
// sessions on screen share the width evenly", scenarios "Two sessions" and
// "Not divided evenly"; tui requirement "The list stands beside the code",
// scenario "Two sessions keep the list's width"; task 2.1 of change 81).
func TestSideBySideWidths(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	for _, c := range []struct {
		width, height string
		want          []int
	}{
		{"160", "40", []int{59, 59}},
		{"161", "40", []int{60, 59}},
		{"120", "36", []int{39, 39}},
	} {
		t.Run(c.width+"x"+c.height, func(t *testing.T) {
			t.Parallel()
			e := newWindowEnv(t)
			evs := widths(t, e)
			evs[1].Name = nightly[:len(nightly)-len("it")] // so that the list's pane is 40 columns
			serveHub(t, e, evs...)
			user, priv := openWindow(t, e, tmux, c.width, c.height, nightly[:10])
			openCode(t, e, priv) // squash-fix, the first row
			typeKeys(user, "M-w")
			typeKeys(user, "j", "C-v")
			cols := shownAre(t, priv, "a b")
			focusOn(t, priv, cols[1].panes[0])
			waitUntil(t, "the list 40 and the sessions "+fmt.Sprint(c.want)+" columns wide", func() (bool, string) {
				cols = columns(t, priv)
				got := []int{paneWidth(t, priv, listPane)}
				for _, col := range cols {
					got = append(got, col.width)
				}
				return slices.Equal(got, append([]int{widestPane - len("it")}, c.want...)), fmt.Sprint(got)
			})
		})
	}
}

// ctrl-v shows a session beside the one used last, or as enter with nothing
// on screen, and a session on screen once; enter replaces the session used
// last, which keeps running out of sight, also after it was hidden; ctrl-v on
// a session whose folder is gone says so and starts nothing (side-by-side
// requirements "ctrl-v opens a session beside the one used last", all its
// scenarios, "A session on screen is never shown twice", scenario "ctrl-v on
// a session on screen", and "The session used last", all its scenarios; tui
// requirement "Enter opens the session's code in its own Neovim"; tasks 3.1,
// 3.2 and 3.3 of change 81).
func TestCtrlVAndEnter(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	var evs []feed.Event
	for i, id := range []string{"a", "b", "c", "d"} {
		evs = append(evs, startedSession(t, id, "s"+id, e.folder(t, id), i))
	}
	gone := startedSession(t, "e", "se", filepath.Join(e.base, "gone"), len(evs))
	serveHub(t, e, append(evs, gone)...)
	user, priv := openWindow(t, e, tmux, "160", "40", "sd")

	typeKeys(user, "C-v") // on sa, with nothing on screen: as enter
	cols := shownAre(t, priv, "a")
	focusOn(t, priv, cols[0].panes[0])
	codeA := cols[0].panes[0]
	keysMapped(t, e, nvimSocket(e, codeA)) // the pane's program is Neovim now, no longer cat (issue #159)
	pidA := priv.format(codeA, "#{pane_pid}")

	typeKeys(user, "M-w")
	typeKeys(user, "j", "C-v")
	cols = shownAre(t, priv, "a b")
	focusOn(t, priv, cols[1].panes[0])
	codeB := cols[1].panes[0]
	if pid := priv.format(codeA, "#{pane_pid}"); pid != pidA {
		t.Errorf("A's Neovim is process %s, before %s", pid, pidA)
	}

	priv.run("select-pane", "-t", codeA) // as ctrl-h from B's code would
	typeKeys(user, "M-w")
	typeKeys(user, "j", "C-v") // sc
	cols = shownAre(t, priv, "a c b")
	focusOn(t, priv, cols[1].panes[0])
	codeC := cols[1].panes[0]

	typeKeys(user, "M-w")
	toRow(user, 0)
	typeKeys(user, "C-v") // sa, on screen
	focusOn(t, priv, codeA)
	if got := order(columns(t, priv)); got != "a c b" {
		t.Errorf("after ctrl-v on A the sessions on screen are %s, want a c b", got)
	}

	priv.run("select-pane", "-t", codeB)
	typeKeys(user, "M-w")
	toRow(user, 3)
	typeKeys(user, "Enter") // sd replaces sb, used last
	cols = shownAre(t, priv, "a c d")
	focusOn(t, priv, cols[2].panes[0])
	codeD := cols[2].panes[0]
	if priv.format(codeB, "#{pane_dead} #{window_index}") == "0 0" || priv.format(codeB, "#{pane_dead}") != "0" {
		t.Errorf("B's Neovim does not run out of sight: %s", priv.format(codeB, "#{pane_dead} #{window_index}"))
	}

	priv.run("select-pane", "-t", codeA)
	priv.run("select-pane", "-t", codeC)
	typeKeys(user, "M-x") // hides C's only area, used last
	shownAre(t, priv, "a d")
	typeKeys(user, "M-w")
	toRow(user, 1)
	typeKeys(user, "Enter") // sb in A's place, C used last being hidden
	shownAre(t, priv, "b d")
	focusOn(t, priv, codeB)
	if priv.format(codeA, "#{pane_dead}") != "0" {
		t.Error("A's Neovim does not run out of sight")
	}
	if codeD == "" {
		t.Fatal("no code of D")
	}

	typeKeys(user, "M-w")
	toRow(user, 4)
	typeKeys(user, "C-v") // se, whose folder is gone
	waitUntil(t, "the list says that the folder of se is gone", func() (bool, string) { return showsWrapped(priv, "The folder of se is gone") })
	if got := order(columns(t, priv)); got != "b d" || paneOfSession(t, priv, "e") != "" {
		t.Errorf("after ctrl-v on se the sessions on screen are %s, and se's pane is %q", got, paneOfSession(t, priv, "e"))
	}
}

// Each session on screen shows its own agent below its own code, the code 18
// lines and the agent 19 at 160 by 40, also once the focus moves; ctrl-v on
// a session with an agent and a Neovim out of sight starts no process; enter
// on a session on screen brings back its hidden agent below its code
// (agents requirement "Each session on screen keeps its agent below its
// code", both scenarios; side-by-side requirements "Several sessions stand
// side by side", scenario "Each column holds its own session", "ctrl-v
// starts what enter would start", scenario "A session with an agent", and
// "A session on screen is never shown twice", scenario "Enter brings back
// what was hidden"; tasks 2.1, 3.1 and 3.3 of change 81).
func TestSideBySideAgents(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	s := withStandIn(t, e)
	serveHub(t, e)
	user, priv := openWindow(t, e, tmux, "160", "40", noSessions)
	pidA := startAgentIn(t, s, user, priv, e.folder(t, "a"))
	startAgentIn(t, s, user, priv, e.folder(t, "b"))
	before := programs(priv)

	typeKeys(user, "M-w")
	toRow(user, 0) // a, the rows of agents in the order of their names
	typeKeys(user, "C-v")
	var cols []column
	waitUntil(t, "two sessions, each its code above its agent", func() (bool, string) {
		cols = columns(t, priv)
		return len(cols) == 2 && len(cols[0].panes) == 2 && len(cols[1].panes) == 2, fmt.Sprint(cols)
	})
	agentA := cols[1].panes[1]
	if pid := priv.format(agentA, "#{pane_pid}"); pid != pidA {
		t.Errorf("the right column's agent is process %s, want A's %s", pid, pidA)
	}
	focusOn(t, priv, cols[1].panes[0])
	for _, c := range cols {
		if c.ids[0] != c.ids[1] || !slices.Equal(c.heights, []int{18, 19}) {
			t.Errorf("a column holds the code of %q above the agent of %q, %v lines high, want one session, 18 and 19", c.ids[0], c.ids[1], c.heights)
		}
	}
	if n := programs(priv); n != before || len(s.started(t)) != 2 {
		t.Errorf("ctrl-v started a process: the panes run %s, before %s; %d agents started", n, before, len(s.started(t)))
	}

	priv.run("select-pane", "-t", cols[0].panes[0]) // the focus moves to B's code
	if got := columns(t, priv); fmt.Sprint(got) != fmt.Sprint(cols) {
		t.Errorf("after the focus moved the columns are %v, before %v", got, cols)
	}

	priv.run("select-pane", "-t", agentA)
	typeKeys(user, "M-x")
	waitUntil(t, "A's agent out of sight", func() (bool, string) {
		got := columns(t, priv)
		return len(got) == 2 && len(got[1].panes) == 1, fmt.Sprint(got)
	})
	typeKeys(user, "M-w")
	toRow(user, 0)
	typeKeys(user, "Enter")
	waitUntil(t, "A's agent below A's code again", func() (bool, string) {
		got := columns(t, priv)
		return len(got) == 2 && slices.Equal(got[1].panes, cols[1].panes), fmt.Sprint(got)
	})
	focusOn(t, priv, cols[1].panes[0])
	if pid := priv.format(agentA, "#{pane_pid}"); pid != pidA {
		t.Errorf("A's agent is process %s, before %s", pid, pidA)
	}
}

// One more session fits only when each Neovim on screen keeps its
// 'winwidth' and its number columns; without room the key line says how
// wide the narrowest would get and what Neovim needs, nothing on screen
// changes and no Neovim starts; a Neovim that does not answer holds the
// ctrl-v with no clock until the next key, and its late answer shows nothing
// (side-by-side requirements "One more session fits when each Neovim keeps
// its need", both scenarios, "Without room nothing on screen changes" and
// "The room question waits for no clock"; tasks 4.1 and 4.2 of change 81).
func TestRoomForOneMore(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	e.nvimInit = "vim.o.winwidth = 30\nvim.o.number = true\n" // 30 and 4 columns of numbers: 34
	third := codeSession(t, "c", "cee", e.folder(t, "c"))
	third.Status = session.StatusIdle
	serveHub(t, e, append(widths(t, e), third)...)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, nightly[:10])
	sockA := openCode(t, e, priv) // squash-fix
	if need := mustExpr(t, e, sockA, "&winwidth + getwininfo(win_getid())[0].textoff"); need != "34" {
		t.Fatalf("A's Neovim needs %s columns, want 34", need)
	}

	released := filepath.Join(e.base, "released")
	if out, err := exec.Command("nvim", "--server", sockA, "--remote-send", `:lua while not vim.loop.fs_stat("`+released+`") do end<CR>`).CombinedOutput(); err != nil {
		t.Fatalf("A's Neovim takes no loop: %v: %s", err, out)
	}
	typeKeys(user, "M-w")
	focusOn(t, priv, priv.format(listPane, "#{pane_id}"))
	layout := priv.run("list-panes", "-s", "-t", "aphelion", "-F", "#{pane_id} #{window_index} #{pane_width}x#{pane_height} #{pane_active}")
	typeKeys(user, "j", "C-v") // Nightly dependency audit
	lastLineShows(t, user, "Waiting for the Neovim of squash-fix")
	typeKeys(user, "j") // cee
	waitUntil(t, "the key line without the wait", func() (bool, string) {
		l := lastLine(user)
		return !strings.Contains(l, "Waiting"), l
	})
	if err := os.WriteFile(released, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "A's Neovim answers again", func() (bool, string) {
		out, err := nvimExpr(e, sockA, "1")
		return err == nil && out == "1", out
	})
	typeKeys(user, "k") // a key after the late answer, which the list takes after it
	waitUntil(t, "the key line names the list's keys", func() (bool, string) {
		l := lastLine(user)
		return strings.Contains(l, "enter open"), l
	})
	if got := priv.run("list-panes", "-s", "-t", "aphelion", "-F", "#{pane_id} #{window_index} #{pane_width}x#{pane_height} #{pane_active}"); got != layout {
		t.Errorf("waiting for A's Neovim changed the panes to\n%s\nfrom\n%s", got, layout)
	}

	typeKeys(user, "C-v") // Nightly dependency audit
	cols := shownAre(t, priv, "a b")
	if cols[0].width != 39 || cols[1].width != 39 {
		t.Errorf("A and B are %d and %d columns wide, want 39 each", cols[0].width, cols[1].width)
	}
	keysMapped(t, e, nvimSocket(e, cols[1].panes[0])) // B's Neovim runs in place of cat

	typeKeys(user, "M-w")
	focusOn(t, priv, priv.format(listPane, "#{pane_id}"))
	layout = priv.run("list-panes", "-s", "-t", "aphelion", "-F", "#{pane_id} #{window_index} #{pane_width}x#{pane_height} #{pane_active}")
	processes := programs(priv)
	typeKeys(user, "j", "C-v") // cee
	lastLineShows(t, user, "No room for one more: the narrowest would get 25 columns, and Neovim needs 34.")
	if got := priv.run("list-panes", "-s", "-t", "aphelion", "-F", "#{pane_id} #{window_index} #{pane_width}x#{pane_height} #{pane_active}"); got != layout {
		t.Errorf("without room the panes changed to\n%s\nfrom\n%s", got, layout)
	}
	if p, n := paneOfSession(t, priv, "c"), programs(priv); p != "" || n != processes {
		t.Errorf("a pane %q started for C; the panes run %s, before %s", p, n, processes)
	}
}

// ctrl-v in the list's full screen brings back the whole window first: while
// it waits for a Neovim that does not answer, and when one more session does
// not fit, which changes nothing else (side-by-side requirement "ctrl-v opens
// a session beside the one used last").
func TestCtrlVEndsFullScreenFirst(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	e.nvimInit = "vim.o.winwidth = 60\n"
	serveHub(t, e, sessions(t, e, "")...)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "sd")
	a := openFirst(t, e, user, priv)
	layout := func() string {
		return priv.run("list-panes", "-t", "aphelion:0", "-F", "#{pane_id} #{pane_width}x#{pane_height}")
	}
	typeKeys(user, "M-w")
	before := layout()

	typeKeys(user, "M-s")
	zoomedIs(t, priv, true)
	typeKeys(user, "j", "C-v")
	lastLineShows(t, user, "No room for one more")
	if got := priv.format(listPane, "#{window_zoomed_flag}"); got != "0" {
		t.Error("without room the list still fills the window")
	}
	if got := layout(); got != before {
		t.Errorf("without room the panes are\n%s\nwant\n%s", got, before)
	}

	released := filepath.Join(e.base, "released")
	if out, err := exec.Command("nvim", "--server", nvimSocket(e, a), "--remote-send", `:lua while not vim.loop.fs_stat("`+released+`") do end<CR>`).CombinedOutput(); err != nil {
		t.Fatalf("A's Neovim takes no loop: %v: %s", err, out)
	}
	typeKeys(user, "M-s")
	zoomedIs(t, priv, true)
	typeKeys(user, "C-v")
	lastLineShows(t, user, "Waiting for the Neovim of sa")
	if got := priv.format(listPane, "#{window_zoomed_flag}"); got != "0" {
		t.Error("while it waits for A's Neovim the list still fills the window")
	}
	if err := os.WriteFile(released, nil, 0o600); err != nil {
		t.Fatal(err)
	}
}

// A session without a Neovim needs what the Neovim on screen needs, and with
// no Neovim on screen to ask nothing fits (side-by-side requirements "A
// column without a Neovim to ask needs what the others need", scenario "A
// new session takes the largest need", and "Without room nothing on screen
// changes", scenario "No Neovim to ask"; tasks 4.1 and 4.2 of change 81).
func TestRoomWithoutNeovim(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	t.Run("the largest need", func(t *testing.T) {
		t.Parallel()
		e := newWindowEnv(t)
		e.nvimInit = "vim.o.winwidth = 36\nvim.o.number = true\n" // 40 columns
		serveHub(t, e, widths(t, e)...)
		user, priv := openWindow(t, e, tmux, termWidth, termHeight, nightly[:10])
		openCode(t, e, priv)
		typeKeys(user, "M-w")
		typeKeys(user, "j", "C-v")
		lastLineShows(t, user, "No room for one more: the narrowest would get 39 columns, and Neovim needs 40.")
		if p := paneOfSession(t, priv, "b"); p != "" || order(columns(t, priv)) != "a" {
			t.Errorf("B has pane %q, and the sessions on screen are %s", p, order(columns(t, priv)))
		}
	})
	t.Run("no Neovim to ask", func(t *testing.T) {
		t.Parallel()
		e := newWindowEnv(t)
		s := withStandIn(t, e)
		serveHub(t, e, startedSession(t, "b", "sb", e.folder(t, "b"), 0))
		user, priv := openWindow(t, e, tmux, termWidth, termHeight, "sb")
		startAgentIn(t, s, user, priv, e.folder(t, "a"))
		quitNeovim(t, e, codeSocket(e, priv), "A's")
		waitUntil(t, "only A's agent on screen", func() (bool, string) {
			cols := columns(t, priv)
			return len(cols) == 1 && len(cols[0].panes) == 1, fmt.Sprint(cols)
		})
		typeKeys(user, "M-w")
		focusOn(t, priv, priv.format(listPane, "#{pane_id}"))
		layout := priv.run("list-panes", "-s", "-t", "aphelion", "-F", "#{pane_id} #{window_index} #{pane_width}x#{pane_height} #{pane_active}")
		toRow(user, 0) // sb
		typeKeys(user, "C-v")
		lastLineShows(t, user, "No room for one more: no Neovim on screen can say how many columns it needs.")
		if got := priv.run("list-panes", "-s", "-t", "aphelion", "-F", "#{pane_id} #{window_index} #{pane_width}x#{pane_height} #{pane_active}"); got != layout {
			t.Errorf("without room the panes changed to\n%s\nfrom\n%s", got, layout)
		}
	})
}
