package main

// Tests of alt-n, which goes to the next session that waits (issue #10), on
// tmux servers of its own, with a real Neovim and stand-ins for the agents.

import (
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/session"
)

// waitingSession is the session id of this machine named name in the folder
// cwd, with status and the agent's process pid, which started at the
// minute minute of the day, so that the list orders sessions of one status
// by it.
func waitingSession(t *testing.T, id, name, status, pid, cwd string, minute int) feed.Event {
	t.Helper()
	ev := codeSession(t, id, name, cwd)
	ev.Status = status
	if pid != "" {
		n, err := strconv.Atoi(pid)
		if err != nil {
			t.Fatal(err)
		}
		ev.PID = n
	}
	started := time.Date(2026, time.December, 26, 9, minute, 0, 0, time.UTC)
	ev.StartedAt = &started
	return ev
}

// agentShown waits until the agent of process pid stands below the code
// beside the list and has the focus.
func agentShown(t *testing.T, priv tmuxServer, pid string) {
	t.Helper()
	waitUntil(t, "the agent "+pid+" below the code", func() (bool, string) {
		out, _ := priv.try("display-message", "-p", "-t", agentPane, "#{pane_pid} #{window_panes}")
		return out == pid+" 3", out
	})
	focusIs(t, priv, "2")
}

// waitingRow waits until a row, marked with an icon of waiting, reads name
// and then status, the list's short words for a wait.
func waitingRow(t *testing.T, priv tmuxServer, name, status string) {
	t.Helper()
	waitUntil(t, "a waiting row "+name+" that reads "+status, func() (bool, string) {
		out, _ := priv.try("capture-pane", "-p", "-t", listPane)
		for _, r := range shownRows(out) {
			if strings.ContainsRune(iconsOfWaiting, r.icon) && r.text == name+" "+status {
				return true, out
			}
		}
		return false, out
	})
}

// lastLineShows waits until the key line shows text.
func lastLineShows(t *testing.T, user tmuxServer, text string) {
	t.Helper()
	waitUntil(t, "the last line shows "+text, func() (bool, string) {
		l := lastLine(user)
		return strings.Contains(l, text), l
	})
}

// alt-n with nobody waiting says so until the next key and changes nothing;
// then it goes, twice in a row, from the list, from an agent and from
// Neovim in normal, insert, visual and command-line mode, and from full
// screen, through the waiting agents after the selected session, wrapping
// round, and no agent and no Neovim receives it; for a session started
// elsewhere, also one named #(touch pwned)%H, it shows the code and says
// that it is answered in its own terminal, and for one of another machine
// it starts no Neovim and goes on to the next (requirements "alt-n goes to
// the next agent that waits", all scenarios, and "alt-n on a session
// started elsewhere says where it is answered", all scenarios; task 4.4).
func TestAltN(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	s := withStandIn(t, e)
	h := serveHub(t, e)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, noSessions)
	dirA, dirB, dirC := e.folder(t, "a"), e.folder(t, "b"), e.folder(t, "c")
	pidA := startAgentIn(t, s, user, priv, dirA)
	sockA := codeSocket(e, priv)
	pidB := startAgentIn(t, s, user, priv, dirB)
	sockB := codeSocket(e, priv)
	busy := waitingSession(t, "w", "busy", session.StatusWorking, "", e.folder(t, "w"), 3)

	a := waitingSession(t, "a", "agent-a", session.StatusWorking, pidA, dirA, 1)
	b := waitingSession(t, "b", "agent-b", session.StatusWorking, pidB, dirB, 2)
	publish(t, h, a, b, busy)
	rowReads(t, priv, "agent-b", "working")
	layout := priv.run("list-panes", "-t", "aphelion:0", "-F", "#{pane_pid} #{pane_width}x#{pane_height} #{pane_active}")
	keys := lastLine(user)
	typeKeys(user, "M-n")
	lastLineShows(t, user, "No session waits.")
	if got := priv.run("list-panes", "-t", "aphelion:0", "-F", "#{pane_pid} #{pane_width}x#{pane_height} #{pane_active}"); got != layout {
		t.Errorf("with nobody waiting alt-n changed the panes to\n%s\nfrom\n%s", got, layout)
	}
	typeKeys(user, "x")
	waitUntil(t, "the key line back", func() (bool, string) {
		l := lastLine(user)
		return l == keys, l
	})

	a.Status, b.Status = session.StatusWaitingPrefix+"question", session.StatusWaitingPrefix+"permission"
	publish(t, h, a, b, busy)
	waitingRow(t, priv, "agent-b", "permission")
	typeKeys(user, "M-w")
	focusIs(t, priv, "0")
	typeKeys(user, "j", "j", "j") // busy, the last row, is selected
	typeKeys(user, "M-n")
	agentShown(t, priv, pidA)
	typeKeys(user, "M-n")
	agentShown(t, priv, pidB)

	for _, m := range []struct {
		keys, mode, sock, pid string
	}{
		{"", "n", sockB, pidA},
		{"i", "i", sockA, pidB},
		{"v", "v", sockB, pidA},
		{":", "c", sockA, pidB},
	} {
		typeKeys(user, "M-g")
		focusIs(t, priv, "1")
		// Leave the mode an earlier round left. Esc in normal mode is left
		// out: tmux would take it with the next alt key for one key.
		if mustExpr(t, e, m.sock, "mode()") != "n" {
			typeKeys(user, "Escape")
			exprIs(t, e, m.sock, "mode()", "n")
		}
		if m.keys != "" {
			typeKeys(user, m.keys)
		}
		exprIs(t, e, m.sock, "mode()", m.mode)
		typeKeys(user, "M-n")
		agentShown(t, priv, m.pid)
		if got := mustExpr(t, e, m.sock, "mode() .. getline(1)"); got != m.mode {
			t.Errorf("alt-n reached Neovim: its mode and first line read %q, want %s", got, m.mode)
		}
	}

	typeKeys(user, "M-n")
	agentShown(t, priv, pidA)
	typeKeys(user, "M-g")
	focusIs(t, priv, "1")
	typeKeys(user, "M-s")
	zoomedIs(t, priv, true)
	typeKeys(user, "M-n")
	agentShown(t, priv, pidB)
	zoomedIs(t, priv, false)

	// ctrl-j ends the line each agent has read: x for B, typed while the
	// message showed, and nothing of alt-n for either.
	typeKeys(user, "C-j")
	readIs(t, s, pidB, "x")
	typeKeys(user, "M-n")
	agentShown(t, priv, pidA)
	typeKeys(user, "C-j")
	readIs(t, s, pidA, "")

	a.Status, b.Status = session.StatusWorking, session.StatusWorking
	named := waitingSession(t, "c", "#(touch pwned)%H", statusWaitingBare, "", dirC, 4)
	publish(t, h, a, b, busy, named)
	waitingRow(t, priv, "#(touch pwned)%H", "waiting")
	typeKeys(user, "M-n")
	lastLineShows(t, user, "#(touch pwned)%H is answered in its own terminal.")
	waitUntil(t, "only the code of #(touch pwned)%H beside the list", func() (bool, string) {
		out := priv.format("aphelion:0", "#{window_panes} #{pane_index} #{@aphelion_agent}")
		return out == "2 1 ", out
	})
	noFileNamed(t, e.base, "pwned")

	far := waitingSession(t, "d", "far", statusWaitingBare, "", "/nowhere", 0)
	host, err := os.Hostname()
	if err != nil {
		t.Fatal(err)
	}
	far.Machine = host + "-other"
	b.Status = session.StatusWaitingPrefix + "question"
	named.Status = session.StatusWorking
	publish(t, h, a, b, busy, named, far)
	waitingRow(t, priv, "far", "waiting")
	editors := priv.run("list-panes", "-s", "-t", "aphelion", "-F", "#{pane_pid} #{@aphelion_session}")
	typeKeys(user, "M-n")
	lastLineShows(t, user, "far is answered in its own terminal.")
	if got := priv.run("list-panes", "-s", "-t", "aphelion", "-F", "#{pane_pid} #{@aphelion_session}"); got != editors {
		t.Errorf("alt-n on a session of another machine changed the panes to\n%s\nfrom\n%s", got, editors)
	}
	typeKeys(user, "M-n")
	agentShown(t, priv, pidB)
}

// statusWaitingBare is a registry wait without a reason, which the daemon
// passes through (daemon requirement "Registry statuses without a rule
// pass through").
const statusWaitingBare = "waiting"

// Lines that the test's Neovim writes into its buffer: firstLine before
// its first screen, which it draws only after slowStart, as a Neovim whose
// user's configuration takes long would, and laterLine laterBy after that.
// Both waits are longer than the window takes to show the message, so that
// each line comes while the message stands.
const (
	firstLine = "drawn-at-once"
	laterLine = "drawn-later"
	slowStart = "1000" // milliseconds
	laterBy   = "1000" // milliseconds
)

// alt-n on a session started elsewhere draws the first screen of its new
// Neovim in the terminal while the message stands in place of the key line,
// before any other key, and from tmux 3.6 on also what Neovim draws after
// it (requirement "alt-n on a session started elsewhere says where it is
// answered", scenario "Started elsewhere"; ADR 0057; issue #132).
func TestAltNDrawsCodeWhileItSays(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	e.nvimInit = "(vim.uv or vim.loop).sleep(" + slowStart + ")\n" +
		"vim.api.nvim_buf_set_lines(0, 0, -1, false, {'" + firstLine + "'})\n" +
		"vim.api.nvim_create_autocmd('VimEnter', {callback = function() vim.defer_fn(function()\n" +
		"  vim.api.nvim_buf_set_lines(0, -1, -1, false, {'" + laterLine + "'})\n" +
		"  vim.bo.modified = false\n" +
		"end, " + laterBy + ") end})\n"
	h := serveHub(t, e)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, noSessions)
	c := waitingSession(t, "c", "elsewhere-c", statusWaitingBare, "", e.folder(t, "c"), 1)
	publish(t, h, c)
	waitingRow(t, priv, "elsewhere-c", "waiting")
	typeKeys(user, "M-n")
	said := "elsewhere-c is answered in its own terminal."
	lastLineShows(t, user, said)
	lines := []string{firstLine}
	if atLeast(t, tmux, 3, 6) {
		lines = append(lines, laterLine)
	}
	for _, l := range lines {
		waitUntil(t, "Neovim drew "+l+" in its pane", priv.shows("aphelion:0.1", l))
		waitUntil(t, "the terminal shows "+l, user.shows(userPane, l))
	}
	if l := lastLine(user); !strings.Contains(l, said) {
		t.Errorf("the key line reads %q once the code is drawn, want the message of alt-n", l)
	}
}
