package main

// Tests of starting an agent in the window (issue #10), each on tmux servers
// of its own, with a real Neovim and a stand-in for the agent.

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// settingsFlag is the one flag that the stand-in for Claude Code gets
// (requirement "The adapter says how its agent starts", scenario "Only the
// hooks").
const settingsFlag = "--settings"

// agentRuns checks what the stand-in of process pid recorded: it works in
// folder, as the Neovim above it does, whose socket is sock, and got
// --settings and the hooks' JSON as its only arguments, which name neither
// the folder nor any of texts (requirements "One key asks for a folder and
// starts an agent there" and "Nothing from outside reaches the agent's
// command line").
func agentRuns(t *testing.T, e *windowEnv, priv tmuxServer, a fakeAgent, pid, folder string, texts ...string) {
	t.Helper()
	args, cwd := a.ran(t, pid)
	want, err := filepath.EvalSymlinks(folder)
	if err != nil {
		t.Fatal(err)
	}
	if cwd != want {
		t.Errorf("the stand-in works in %q, want %q", cwd, want)
	}
	if len(args) != 2 || args[0] != settingsFlag || !json.Valid([]byte(args[1])) {
		t.Errorf("the stand-in got %q, want %s and the hooks' JSON", args, settingsFlag)
	}
	for _, text := range append(texts, folder, filepath.Base(folder)) {
		if slices.ContainsFunc(args, func(a string) bool { return strings.Contains(a, text) }) {
			t.Errorf("the stand-in's command line names %q: %q", text, args)
		}
	}
	sock := filepath.Join(e.private(), "nvim-"+strings.TrimPrefix(priv.format(codePane, "#{pane_id}"), "%")+".sock")
	waitUntil(t, "Neovim answers above the agent", func() (bool, string) {
		out, err := nvimExpr(e, sock, "getcwd()")
		return err == nil && out == folder, out
	})
}

// a and enter start the stand-in in the selected session's folder, which
// is in no git repository, and a typed folder named like a command or a
// format is the stand-in's working folder and that of a new Neovim above
// it; the focus is in the agent, no file pwned appears, and the stand-in's
// command line names no folder and no session (requirements "One key asks
// for a folder and starts an agent there", scenarios "Start in a session's
// folder", "Start in another folder" and "A folder without git", and
// "Nothing from outside reaches the agent's command line", scenario "A
// folder with shell characters"; task 3.4).
func TestStartAgent(t *testing.T) {
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	a := withStandIn(t, e)
	plain := e.folder(t, "plain")
	serveHub(t, e, codeSession(t, "s1", "plain-session", plain))
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "plain-session")

	pid := startAgentIn(t, a, user, priv, "")
	agentRuns(t, e, priv, a, pid, plain, "plain-session", "s1")
	for _, word := range []string{"git", "branch", "ticket"} {
		if ok, out := priv.shows(listPane, word)(); ok {
			t.Errorf("the list names %q:\n%s", word, out)
		}
	}
	for _, name := range []string{"a;touch pwned", "#{pane_id}"} {
		folder := e.folder(t, name)
		pid := startAgentIn(t, a, user, priv, folder)
		agentRuns(t, e, priv, a, pid, folder, "plain-session")
	}
	noFileNamed(t, e.base, "pwned")
}

// The stand-in starts also when no daemon runs and when the hub lists no
// session (requirement "One key asks for a folder and starts an agent
// there"; task 3.4).
func TestStartAgentWithoutSessions(t *testing.T) {
	for _, c := range []struct {
		name, first string
		hub         bool
	}{
		{"no daemon", listShown, false},
		{"empty list", "0 sessions", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			tmux := needWindowPrograms(t)
			e := newWindowEnv(t)
			a := withStandIn(t, e)
			if c.hub {
				serveHub(t, e)
			}
			folder := e.folder(t, "here")
			user, priv := openWindow(t, e, tmux, termWidth, termHeight, c.first)
			pid := startAgentIn(t, a, user, priv, folder)
			agentRuns(t, e, priv, a, pid, folder)
		})
	}
}
