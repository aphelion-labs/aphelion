package main

// Tests of closing the terminal, quitting and ending with agents of the
// window (issue #10, group 5 of tasks.md), each on tmux servers of its own,
// with a real Neovim and a stand-in for the agent. Keys are typed in the
// terminal that shows the window (#111).

import (
	"testing"
)

// standInQuestion is the question that the stand-in prints when it starts
// (withStandIn).
const standInQuestion = "Allow edit of main.go? [y/n]"

// Closing the terminal while the agent waits on its question keeps the
// agent's process; `aphelion tui` in a new terminal shows the question, and
// y typed there reaches the same process (requirement "Closing the terminal
// closes nothing", scenario "A waiting agent survives"; AC5, task 5.1).
func TestAgentSurvivesClosingTerminal(t *testing.T) {
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	a := withStandIn(t, e)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, listShown)
	pid := startAgentIn(t, a, user, priv, e.folder(t, "app"))
	waitUntil(t, "the agent asks", user.shows(userPane, standInQuestion))

	user.run("kill-session", "-t", "user")
	waitUntil(t, "the window has no client", func() (bool, string) {
		out, err := priv.try("list-clients")
		return err == nil && out == "", out
	})
	user.run("new-session", "-d", "-s", "user", "-x", termWidth, "-y", termHeight, "--", aphelionBinary(t), "tui")
	waitUntil(t, "the new terminal shows the agent's question", user.shows(userPane, standInQuestion))
	if got := priv.format(agentPane, "#{pane_pid}"); got != pid {
		t.Errorf("the agent below the code is process %s, want %s", got, pid)
	}
	focusIs(t, priv, "2")
	typeKeys(user, "y", "Enter")
	readIs(t, a, pid, "y")
	if got := priv.format(agentPane, "#{pane_pid}"); got != pid {
		t.Errorf("after the answer the agent is process %s, want %s", got, pid)
	}
}
