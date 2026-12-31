package main

// Tests of the keys around an agent of the window (issue #10), each on tmux
// servers of its own, with a real Neovim and a stand-in for the agent. Keys
// are typed in the terminal that shows the window (#111).

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// userConfigCtrlJ maps ctrl-j in normal mode in the test's Neovim
// configuration, as a user's own configuration may, and counts its presses
// in g:user_cj.
const userConfigCtrlJ = "vim.keymap.set('n', '<C-j>', function() vim.g.user_cj = (vim.g.user_cj or 0) + 1 end)\n"

// codeSocket is the socket of the Neovim beside the list.
func codeSocket(e *windowEnv, priv tmuxServer) string {
	return filepath.Join(e.private(), "nvim-"+strings.TrimPrefix(priv.format(codePane, "#{pane_id}"), "%")+".sock")
}

// readIs waits until the stand-in of process pid has read the lines want.
func readIs(t *testing.T, s fakeAgent, pid string, want ...string) {
	t.Helper()
	waitUntil(t, "the agent read "+strings.Join(want, ", "), func() (bool, string) {
		got := s.read(t, pid)
		return strings.Join(got, "\n") == strings.Join(want, "\n") && len(got) == len(want), strings.Join(got, "\n")
	})
}

// alt-g goes from the code to the agent and back in Neovim's normal, insert,
// visual and command-line mode, which Neovim keeps, and from the list to the
// agent; the agent receives ctrl-h, ctrl-j, ctrl-k and ctrl-l and keeps the
// focus, and the user's own ctrl-j runs in Neovim; with no code above the
// agent alt-g does nothing and sends the agent no key, and from a Neovim in
// a loop it goes to the agent (requirements "alt-g switches between the
// code and the agent", scenarios "There and back", "From the list", "A
// Neovim that hangs" and "No code", and "In an agent every other key is
// the agent's"; task 4.3); in the list, the code and the agent the key line
// names the keys that do something there, alt-g only with code and agent
// shown, or in the list with an agent alone (requirement "The key line names
// the keys of the pane with the focus", scenarios "Focus in the list",
// "Focus in the code" and "Focus in an agent"; task 4.5, task 6.1 of change
// 125).
func TestAltG(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	e.nvimInit = userConfigCtrlJ
	a := withStandIn(t, e)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, listShown)
	pid := startAgentIn(t, a, user, priv, e.folder(t, "app"))
	sock := codeSocket(e, priv)
	keysMapped(t, e, sock)

	typeKeys(user, "M-g")
	focusIs(t, priv, "1")
	keyLineIs(t, user, codeKeys)
	for _, m := range []struct{ keys, mode string }{{"", "n"}, {"i", "i"}, {"v", "v"}, {":", "c"}} {
		if m.keys != "" {
			typeKeys(user, m.keys)
		}
		exprIs(t, e, sock, "mode()", m.mode)
		typeKeys(user, "M-g")
		focusIs(t, priv, "2")
		typeKeys(user, "M-g")
		focusIs(t, priv, "1")
		exprIs(t, e, sock, "mode()", m.mode)
		typeKeys(user, "Escape")
		exprIs(t, e, sock, "mode()", "n")
	}
	if got := mustExpr(t, e, sock, "getline(1)"); got != "" {
		t.Errorf("alt-g reached Neovim, whose line reads %q", got)
	}

	typeKeys(user, "M-w")
	focusIs(t, priv, "0")
	keyLineIs(t, user, listKeys)
	typeKeys(user, "M-g")
	focusIs(t, priv, "2")
	keyLineIs(t, user, agentKeys)
	if got := a.read(t, pid); got != nil {
		t.Errorf("the agent read %q, want no key", got)
	}

	// ctrl-j ends the line that the stand-in reads, so it comes last.
	typeKeys(user, "C-h", "C-k", "C-l", "C-j")
	readIs(t, a, pid, "\b\v\f")
	focusIs(t, priv, "2")

	typeKeys(user, "M-g")
	focusIs(t, priv, "1")
	typeKeys(user, "C-j")
	exprIs(t, e, sock, "get(g:, 'user_cj', 0)", "1")
	focusIs(t, priv, "1")

	typeKeys(user, "-l", ":q")
	typeKeys(user, "Enter")
	waitUntil(t, "the agent alone beside the list", func() (bool, string) {
		out := priv.format(codePane, "#{window_panes} #{pane_pid}")
		return out == "2 "+pid, out
	})
	typeKeys(user, "M-w")
	focusIs(t, priv, "0")
	keyLineIs(t, user, listKeys)
	typeKeys(user, "M-g")
	focusIs(t, priv, "1")
	keyLineIs(t, user, agentAloneKeys)
	// ctrl-j after alt-g shows what alt-g sent the agent: nothing.
	typeKeys(user, "M-g", "C-j")
	readIs(t, a, pid, "\b\v\f", "")
	focusIs(t, priv, "1")

	typeKeys(user, "M-w")
	focusIs(t, priv, "0")
	sock = codeAboveAgent(t, e, priv, func() { typeKeys(user, "Enter") })
	keysMapped(t, e, sock)
	looping := filepath.Join(e.base, "looping")
	typeKeys(user, "-l", ":lua io.open('"+looping+"', 'w'):close() while true do end")
	typeKeys(user, "Enter")
	waitUntil(t, "Neovim runs its loop", func() (bool, string) {
		_, err := os.Stat(looping)
		return err == nil, ""
	})
	typeKeys(user, "M-g")
	focusIs(t, priv, "2")
	readIs(t, a, pid, "\b\v\f", "")
}

// codeAboveAgent runs enter, which starts a new Neovim above the agent beside
// the list, waits until it answers, and returns its socket.
func codeAboveAgent(t *testing.T, e *windowEnv, priv tmuxServer, enter func()) string {
	t.Helper()
	enter()
	waitUntil(t, "new code above the agent", func() (bool, string) {
		out := priv.format(codePane, "#{window_panes} #{?@aphelion_session,code,}")
		return out == "3 code", out
	})
	sock := codeSocket(e, priv)
	waitUntil(t, "Neovim answers on "+sock, func() (bool, string) {
		out, err := nvimExpr(e, sock, "1")
		return err == nil && out == "1", out
	})
	return sock
}

// With the code of a session started elsewhere beside the list, alt-g in
// Neovim's insert mode does nothing: the focus stays in the code and Neovim
// receives no key (requirement "alt-g switches between the code and the
// agent", scenario "No agent"; task 4.3).
func TestAltGNoAgent(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	withStandIn(t, e)
	serveHub(t, e, codeSession(t, "a", "session-a", e.folder(t, "a")))
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	sock := openCode(t, e, priv)
	keysMapped(t, e, sock)
	typeKeys(user, "i")
	exprIs(t, e, sock, "mode()", "i")
	typeKeys(user, "M-g", "x")
	exprIs(t, e, sock, "getline(1)", "x")
	exprIs(t, e, sock, "mode()", "i")
	focusIs(t, priv, "1")
}

// At 80x24, the size of ADR 0011, the code beside the list is 10 lines high
// and the agent below it 11 (draft ADR 0037; agents scenario "The sizes after
// full screen" of change 138).
const (
	smallWidth, smallHeight         = "80", "24"
	smallCodeLines, smallAgentLines = 10, 11
)

// alt-g between the code and the agent keeps the full screen, there and
// back, and the pane it moves to fills the window and has the focus; alt-s
// then brings back the list as wide as before and the code and the agent as
// high as before; from the list in full screen alt-g brings back the whole
// window, as alt-w does from the code (agents requirement "alt-g between the
// code and the agent keeps the full screen", scenarios "Full screen there and
// back", "The sizes after full screen" and "From the list in full screen"; tui
// requirements "alt-s is full screen and back", scenario "Switching in full
// screen", and "alt-w goes to the list from anywhere", scenario "From full
// screen"; tasks 4.1 and 4.2 of change 138).
func TestAltGFullScreen(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	a := withStandIn(t, e)
	user, priv := openWindow(t, e, tmux, smallWidth, smallHeight, listShown)
	startAgentIn(t, a, user, priv, e.folder(t, "app"))
	heightsAre(t, priv, smallCodeLines, smallAgentLines)
	layout := priv.run("list-panes", "-t", "aphelion:0", "-F", "#{pane_index} #{pane_width}x#{pane_height}")
	fills := func(pane, i string) {
		t.Helper()
		zoomedIs(t, priv, true)
		focusIs(t, priv, i)
		// Below its title line, which stays (pane-border-status top).
		if got, want := priv.format(pane, "#{pane_width}x#{e|+:#{pane_height},1}"), priv.format(pane, "#{window_width}x#{window_height}"); got != want {
			t.Errorf("in full screen %s and its title are %s, want the window's %s", pane, got, want)
		}
	}
	back := func(i string) {
		t.Helper()
		zoomedIs(t, priv, false)
		focusIs(t, priv, i)
		if got := priv.run("list-panes", "-t", "aphelion:0", "-F", "#{pane_index} #{pane_width}x#{pane_height}"); got != layout {
			t.Errorf("after full screen the panes are\n%s\nwant\n%s", got, layout)
		}
	}

	typeKeys(user, "M-g")
	focusIs(t, priv, "1")
	typeKeys(user, "M-s")
	fills(codePane, "1")
	typeKeys(user, "M-g")
	fills(agentPane, "2")
	typeKeys(user, "M-g")
	fills(codePane, "1")
	typeKeys(user, "M-g")
	fills(agentPane, "2")
	typeKeys(user, "M-s")
	back("2")
	heightsAre(t, priv, smallCodeLines, smallAgentLines)

	typeKeys(user, "M-w")
	focusIs(t, priv, "0")
	typeKeys(user, "M-s")
	fills(listPane, "0")
	// The list has taken the whole window's size before alt-g, as in
	// TestFullScreen.
	whole, err := strconv.Atoi(priv.format(listPane, "#{window_width}"))
	if err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "the list draws itself across the window", drawnAcross(priv, listPane, whole))
	typeKeys(user, "M-g")
	back("2")

	typeKeys(user, "M-g")
	focusIs(t, priv, "1")
	typeKeys(user, "M-s")
	fills(codePane, "1")
	typeKeys(user, "M-w")
	back("0")
}

// alt-s in the agent fills the window above the key line with the agent,
// which receives no key, and alt-s again brings back the list, the code and
// the agent as they were (requirement "alt-s is full screen and back",
// scenario "The agent in full screen"; task 4.6).
func TestAgentFullScreen(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	a := withStandIn(t, e)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, listShown)
	pid := startAgentIn(t, a, user, priv, e.folder(t, "app"))
	heightsAre(t, priv, codeLines, agentLines)
	layout := priv.run("list-panes", "-t", "aphelion:0", "-F", "#{pane_index} #{pane_width}x#{pane_height}")

	typeKeys(user, "M-s")
	zoomedIs(t, priv, true)
	// Below its title line, which stays (pane-border-status top).
	if got, want := priv.format(agentPane, "#{pane_width}x#{e|+:#{pane_height},1}"), priv.format(agentPane, "#{window_width}x#{window_height}"); got != want {
		t.Errorf("in full screen the agent and its title are %s, want the window's %s", got, want)
	}
	focusIs(t, priv, "2")
	// ctrl-j ends the line the agent has read: nothing of alt-s.
	typeKeys(user, "C-j")
	readIs(t, a, pid, "")

	typeKeys(user, "M-s")
	zoomedIs(t, priv, false)
	focusIs(t, priv, "2")
	if got := priv.run("list-panes", "-t", "aphelion:0", "-F", "#{pane_index} #{pane_width}x#{pane_height}"); got != layout {
		t.Errorf("after full screen the panes are\n%s\nwant\n%s", got, layout)
	}
}
