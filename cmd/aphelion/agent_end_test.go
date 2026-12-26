package main

// Tests of closing the terminal, quitting and ending with agents of the
// window (issue #10, group 5 of tasks.md), each on tmux servers of its own,
// with a real Neovim and a stand-in for the agent. Keys are typed in the
// terminal that shows the window (#111).

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/aphelion-labs/aphelion/internal/session"
)

// standInQuestion is the question that the stand-in prints when it starts
// (withStandIn).
const standInQuestion = "Allow edit of main.go? [y/n]"

// The quit question's part with the running agents, and the item of an
// agent not ended yet, as the list draws them.
const askedAgents = "Agents running"

func agentNotEnded(name string) string { return name + " · agent" }

// onStart makes each stand-in that starts from now on run script first in
// its own shell (withStandIn).
func onStart(t *testing.T, e *windowEnv, script string) {
	t.Helper()
	e.write(t, filepath.Join("records", "start.sh"), script, 0o600)
}

// endsOnTerm is a script for onStart: on SIGTERM the stand-in creates the
// file termed in its folder of records and ends.
func endsOnTerm(s fakeAgent) string {
	return `trap ': > "` + s.records + `/termed"; exit 0' TERM` + "\n"
}

// endsNever is a script for onStart: the stand-in records each SIGTERM it
// gets in the file <pid>.term of its folder of records and goes on, ignores
// SIGHUP, prints its question, and reads lines and records them until its
// input ends. dash's read returns 1 after a trap as at the end of the input,
// so the trap leaves a mark that the loop reads.
func endsNever(s fakeAgent) string {
	rec := `"` + s.records + `/$$`
	return `trap 'echo term >> ` + rec + `.term"; termed=1' TERM` + "\n" +
		"trap '' HUP\n" +
		"echo '" + standInQuestion + "'\n" +
		"while :; do\n" +
		"  if IFS= read -r line; then printf '%s\\n' \"$line\" >> " + rec + `.read"` + "\n" +
		`  elif [ -z "$termed" ]; then exit 0; fi` + "\n" +
		"  termed=\n" +
		"done\n"
}

// exists says whether the file p exists.
func exists(t *testing.T, p string) bool {
	t.Helper()
	_, err := os.Stat(p)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	return err == nil
}

// gone fails t when the process pid still runs.
func gone(t *testing.T, pid string) {
	t.Helper()
	n, err := strconv.Atoi(pid)
	if err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "the agent "+pid+" no longer runs", func() (bool, string) { return !alive(n), "it runs" })
}

// showsWrapped says whether the list's pane shows text, also where the
// pane wraps it into lines, and what it shows.
func showsWrapped(priv tmuxServer, text string) (bool, string) {
	out, _ := priv.try("capture-pane", "-p", "-t", listPane)
	return strings.Contains(strings.Join(strings.Fields(out), " "), text), out
}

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

// q names the running agent with its session and its status, working; n
// keeps it; q and y then ask it to end with SIGTERM, on which the stand-in
// creates a file and ends, and the window closes without another key, with
// nothing of it running (requirements "Quitting asks and closes
// everything", scenarios "A running agent" and "Keep working", and
// "Quitting lets each agent end by itself", scenario "An agent that ends";
// AC5, task 5.2).
func TestQuitAgentEndsByItself(t *testing.T) {
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	a := withStandIn(t, e)
	onStart(t, e, endsOnTerm(a))
	h := serveHub(t, e)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "0 sessions")
	keepDeadPanes(user)
	folder := e.folder(t, "app")
	pid := startAgentIn(t, a, user, priv, folder)
	waitUntil(t, "the agent asks", user.shows(userPane, standInQuestion))
	publish(t, h, waitingSession(t, "s", "agent-a", session.StatusWorking, pid, folder, 0))
	rowReads(t, priv, "agent-a", "working")

	asksFromTerminal(t, user, priv)
	waitUntil(t, "the question names the agent working", lineAfter(priv, askedAgents, "agent-a · working"))
	typeKeys(user, "n")
	waitUntil(t, "n closes the question", func() (bool, string) {
		ok, saw := priv.shows(listPane, askedYes)()
		return !ok, saw
	})
	if got := priv.format(agentPane, "#{pane_pid} #{pane_dead}"); got != pid+" 0" {
		t.Errorf("after n the agent's pane runs %q, want %s", got, pid+" 0")
	}

	asksFromTerminal(t, user, priv)
	typeKeys(user, "y")
	tuiExits(t, user)
	if !exists(t, filepath.Join(a.records, "termed")) {
		t.Error("the agent got no SIGTERM")
	}
	if got := a.read(t, pid); got != nil {
		t.Errorf("the agent read %q, want no key", got)
	}
	gone(t, pid)
	e.nothingRuns(t)
}

// A stand-in that ignores SIGTERM and SIGHUP is named as not ended yet
// after q and y, and the window stays; a second y ends its process, and the
// window closes (requirement "Quitting lets each agent end by itself",
// scenario "An agent that does not end"; task 5.2).
func TestQuitAgentThatDoesNotEnd(t *testing.T) {
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	a := withStandIn(t, e)
	onStart(t, e, endsNever(a))
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, listShown)
	keepDeadPanes(user)
	pid := startAgentIn(t, a, user, priv, e.folder(t, "app"))
	waitUntil(t, "the agent asks", user.shows(userPane, standInQuestion))

	asksFromTerminal(t, user, priv)
	waitUntil(t, "the question names the agent", lineAfter(priv, askedAgents, "app · agent open"))
	typeKeys(user, "y")
	waitUntil(t, "only the agent is not ended yet", partHas(priv, notEnded, []string{agentNotEnded("app")}, []string{"  app\n"}))
	waitUntil(t, "the agent got SIGTERM", func() (bool, string) {
		return exists(t, filepath.Join(a.records, pid+".term")), "no SIGTERM"
	})
	if ok, saw := showsWrapped(priv, "y ends every agent now"); !ok {
		t.Errorf("the list's last line does not say that y ends the agent:\n%s", saw)
	}
	if out, err := priv.try("has-session", "-t", "aphelion"); err != nil {
		t.Fatalf("the window ended without a second y: %v: %s", err, out)
	}
	typeKeys(user, "y")
	tuiExits(t, user)
	gone(t, pid)
	e.nothingRuns(t)
}

// Session A's Neovim runs a loop that reads no key and the agent b ignores
// SIGTERM and SIGHUP; after q and y the agent gets SIGTERM while A's
// Neovim is being ended, and the list names both as not ended yet; a second
// y ends both, and nothing of the window runs (requirement "Quitting lets
// each agent end by itself", scenario "An agent and a hanging Neovim"; task
// 5.2).
func TestQuitAgentAndHangingNeovim(t *testing.T) {
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	a := withStandIn(t, e)
	onStart(t, e, endsNever(a))
	dirA := e.folder(t, "a")
	serveHub(t, e, codeSession(t, "a", "session-a", dirA))
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	keepDeadPanes(user)
	pid := startAgentIn(t, a, user, priv, e.folder(t, "b"))
	waitUntil(t, "the agent asks", user.shows(userPane, standInQuestion))
	typeKeys(user, "M-w")
	focusIs(t, priv, "0")
	typeKeys(user, "k") // session-a is the first row
	codeAfter(t, e, priv, func() { typeKeys(user, "Enter") })
	hangs(t, user, dirA)

	asksFromTerminal(t, user, priv)
	waitUntil(t, "the question names session-a as not answering", lineAfter(priv, askedNoAnswer, "session-a"))
	typeKeys(user, "y")
	waitUntil(t, "session-a and the agent b are not ended yet",
		partHas(priv, notEnded, []string{"session-a", agentNotEnded("b")}, []string{"  b\n"}))
	waitUntil(t, "the agent got SIGTERM", func() (bool, string) {
		return exists(t, filepath.Join(a.records, pid+".term")), "no SIGTERM"
	})
	if out, err := priv.try("has-session", "-t", "aphelion"); err != nil {
		t.Fatalf("the window ended while session-a's Neovim hangs: %v: %s", err, out)
	}
	if ok, saw := showsWrapped(priv, "y ends session-a and every agent now"); !ok {
		t.Errorf("the list's last line does not say that y ends session-a and the agent:\n%s", saw)
	}
	typeKeys(user, "y")
	tuiExits(t, user)
	gone(t, pid)
	e.nothingRuns(t)
}
