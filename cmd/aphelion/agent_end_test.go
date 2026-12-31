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
	"syscall"
	"testing"

	"github.com/aphelion-labs/aphelion/internal/session"
)

// standInQuestion is the question that the stand-in prints when it starts
// (withStandIn).
const standInQuestion = "Allow edit of main.go? [y/n]"

// The quit question's part with the running agents, and the item of an
// agent not ended yet, as the list draws them.
const askedAgents = "Agents that would end"

func agentNotEnded(name string) string { return name + "  agent" }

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

// lastLineSays waits until the list's pane shows text. A test waits for it:
// tmux tells a pane's program its new size at most every 250 ms
// (server-client.c, server_client_check_pane_resize), and until then the
// list draws for the width it had, which tmux wraps in the middle of a word.
func lastLineSays(t *testing.T, priv tmuxServer, text string) {
	t.Helper()
	waitUntil(t, "the list's last line says "+text, func() (bool, string) { return showsWrapped(priv, text) })
}

// Closing the terminal while the agent waits on its question keeps the
// agent's process; `aphelion tui` in a new terminal shows the question, and
// y typed there reaches the same process (requirement "Closing the terminal
// closes nothing", scenario "A waiting agent survives"; AC5, task 5.1).
func TestAgentSurvivesClosingTerminal(t *testing.T) {
	t.Parallel()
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
	user.run(append(terminal("user", termWidth, termHeight), "--", aphelionBinary(t), "tui")...)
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
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	a := withStandIn(t, e)
	onStart(t, e, endsOnTerm(a))
	h := serveHub(t, e)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, noSessions)
	keepDeadPanes(user)
	folder := e.folder(t, "app")
	pid := startAgentIn(t, a, user, priv, folder)
	waitUntil(t, "the agent asks", user.shows(userPane, standInQuestion))
	publish(t, h, waitingSession(t, "s", "agent-a", session.StatusWorking, pid, folder, 0))
	rowReads(t, priv, "agent-a", "working")

	asksFromTerminal(t, user, priv)
	waitUntil(t, "the question names the agent working", lineAfter(priv, askedAgents, "agent-a  working"))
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
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	a := withStandIn(t, e)
	onStart(t, e, endsNever(a))
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, listShown)
	keepDeadPanes(user)
	pid := startAgentIn(t, a, user, priv, e.folder(t, "app"))
	waitUntil(t, "the agent asks", user.shows(userPane, standInQuestion))

	asksFromTerminal(t, user, priv)
	waitUntil(t, "the question names the agent", lineAfter(priv, askedAgents, "app  agent open"))
	typeKeys(user, "y")
	waitUntil(t, "only the agent is not ended yet", partHas(priv, notEnded, []string{agentNotEnded("app")}, []string{"  app\n"}))
	waitUntil(t, "the agent got SIGTERM", func() (bool, string) {
		return exists(t, filepath.Join(a.records, pid+".term")), "no SIGTERM"
	})
	lastLineSays(t, priv, "y ends every agent now")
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
	t.Parallel()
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
	waitUntil(t, "the question names only session-a as not answering", priv.shows(listPane, askedNoAnswer+"\n   session-a\n\n"))
	typeKeys(user, "y")
	waitUntil(t, "session-a and the agent b are not ended yet",
		partHas(priv, notEnded, []string{"session-a", agentNotEnded("b")}, []string{"   b\n"}))
	waitUntil(t, "the agent got SIGTERM", func() (bool, string) {
		return exists(t, filepath.Join(a.records, pid+".term")), "no SIGTERM"
	})
	if out, err := priv.try("has-session", "-t", "aphelion"); err != nil {
		t.Fatalf("the window ended while session-a's Neovim hangs: %v: %s", err, out)
	}
	lastLineSays(t, priv, "y ends session-a and every agent now")
	typeKeys(user, "y")
	tuiExits(t, user)
	gone(t, pid)
	e.nothingRuns(t)
}

// byeFirst is a script for onStart: the first stand-in prints nothing until
// it gets SIGUSR1, and then prints bye, the only line of its screen, and
// ends; the stand-ins after it are as withStandIn makes them.
func byeFirst(s fakeAgent) string {
	first := `"` + s.records + `/first"`
	return "if [ ! -e " + first + " ]; then\n" +
		"  : > " + first + "\n" +
		"  trap 'echo bye; exit 0' USR1\n" +
		"  while :; do IFS= read -r line; done\n" +
		"fi\n"
}

// byeNow makes the first stand-in, of process pid, print bye and end, and
// waits until the pane below the code shows that it has ended.
func byeNow(t *testing.T, priv tmuxServer, pid string) {
	t.Helper()
	n, err := strconv.Atoi(pid)
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.Kill(n, syscall.SIGUSR1); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "the agent has ended", func() (bool, string) {
		out := priv.format(agentPane, "#{pane_pid} #{pane_dead}")
		return out == pid+" 1", out
	})
}

// The agent prints bye as its only line and ends: its pane still shows bye
// and its title says ended, and its row reads what the hub says, exited,
// and then agent ended; a and enter on its session with the folder kept
// start a new stand-in in that folder in the ended agent's place, below
// the same Neovim with its unsaved edit (requirements "An agent that ended
// keeps its last screen", scenario "Ended", "The agent's title names its
// session", scenario "Ended", and "An ended agent is started again in its
// place", scenario "Started again"; AC6, task 5.3).
func TestEndedAgentStartedAgain(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	a := withStandIn(t, e)
	onStart(t, e, byeFirst(a))
	h := serveHub(t, e)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, noSessions)
	folder := e.folder(t, "app")
	pid := startAgentIn(t, a, user, priv, folder)
	place, nvim, sock := priv.format(agentPane, "#{pane_id}"), priv.format(codePane, "#{pane_pid}"), codeSocket(e, priv)
	ses := waitingSession(t, "s", "review", session.StatusWorking, pid, folder, 0)
	publish(t, h, ses)
	rowReads(t, priv, "review", "working")
	agentTitleLine(t, user, agentTitle("review"))

	byeNow(t, priv, pid)
	// tmux before 3.3 has no remain-on-exit-format, and its own line about the
	// ended pane pushes the first line out (docs/tmux-and-neovim.md).
	if _, err := priv.try("show-options", "-gw", "remain-on-exit-format"); err == nil {
		if got := strings.TrimRight(priv.run("capture-pane", "-p", "-t", agentPane), "\n"); got != "bye" {
			t.Errorf("the ended agent's pane shows %q, want only bye", got)
		}
	}
	agentTitleLine(t, user, agentTitle("review")+"  "+iconExited+" ended")
	ses.Status = session.StatusExited
	publish(t, h, ses)
	rowReads(t, priv, "review", "exited")
	publish(t, h)
	rowReads(t, priv, "review", "agent ended")

	mustExpr(t, e, sock, "setline(1, 'edited-line')")
	again := startAgentIn(t, a, user, priv, "")
	agentRuns(t, e, priv, a, again, folder)
	if got := priv.format(agentPane, "#{pane_id}"); got != place {
		t.Errorf("the new agent runs in pane %s, want the ended agent's %s", got, place)
	}
	if got := priv.format(codePane, "#{pane_pid}"); got != nvim {
		t.Errorf("above the new agent runs %s, want the same Neovim %s", got, nvim)
	}
	if got := mustExpr(t, e, sock, "&modified"); got != "1" {
		t.Error("the Neovim above the new agent lost its unsaved edit")
	}
	agentTitleLine(t, user, agentTitle("app"))
}

// listDrawn waits until the list has drawn itself across its pane, so that
// no new size that could wake it is on its way to it any more.
func listDrawn(t *testing.T, priv tmuxServer) {
	t.Helper()
	w, err := strconv.Atoi(priv.format(listPane, "#{pane_width}"))
	if err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "the list drawn across its pane", drawnAcross(priv, listPane, w))
}

// With the agent of session app ended, a and another folder start a new
// agent below a new Neovim there, and the ended agent stays as it was:
// enter on app shows its last screen. Then :q in app's Neovim closes the
// ended agent's pane too, and the list takes the whole window (requirements
// "An ended agent is started again in its place", scenario "Another
// folder", and "An agent that ended keeps its last screen", scenario "Put
// away"; AC6, task 5.3). A hub runs and lists nothing, so that the list
// hears of a Neovim out of sight that ends only through tmux: without a
// daemon, it also looks again when a file in the hub's folder, such as that
// Neovim's socket, goes.
func TestEndedAgentElsewhereAndPutAway(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	a := withStandIn(t, e)
	onStart(t, e, byeFirst(a))
	serveHub(t, e)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, noSessions)
	pid := startAgentIn(t, a, user, priv, e.folder(t, "app"))
	place, nvim := priv.format(agentPane, "#{pane_id}"), priv.format(codePane, "#{pane_pid}")
	byeNow(t, priv, pid)

	other := e.folder(t, "other")
	agentRuns(t, e, priv, a, startAgentIn(t, a, user, priv, other), other)
	if got := priv.format(codePane, "#{pane_pid}"); got == nvim {
		t.Error("the agent in another folder runs below the ended agent's Neovim")
	}
	if got := priv.format(place, "#{pane_dead}"); got != "1" {
		t.Errorf("the ended agent's pane is dead %q, want 1", got)
	}

	typeKeys(user, "M-w")
	focusIs(t, priv, "0")
	typeKeys(user, "k", "k", "Enter") // app is the first row
	waitUntil(t, "the ended agent below app's code", func() (bool, string) {
		out := priv.format(agentPane, "#{pane_id}") + " " + priv.format(codePane, "#{pane_pid}")
		return out == place+" "+nvim, out
	})
	if ok, saw := priv.shows(agentPane, "bye")(); !ok {
		t.Errorf("the ended agent's pane shows\n%s\nwant bye", saw)
	}
	focusIs(t, priv, "1")
	listDrawn(t, priv)
	typeKeys(user, "-l", ":q")
	typeKeys(user, "Enter")
	waitUntil(t, "the ended agent's pane closes and the list takes the whole window", func() (bool, string) {
		out := priv.run("list-panes", "-a", "-F", "#{pane_id}") + "\n" + priv.format("aphelion:0", "#{window_panes}")
		return !strings.Contains(out+"\n", place+"\n") && strings.HasSuffix(out, "\n1"), out
	})

	// Out of sight: the agent of third ends, other is shown, and third's
	// Neovim ends; its agent's pane closes too.
	startAgentIn(t, a, user, priv, e.folder(t, "third"))
	place, sock := priv.format(agentPane, "#{pane_id}"), codeSocket(e, priv)
	typeKeys(user, "-l", "end")
	typeKeys(user, "Enter")
	waitUntil(t, "the agent of third has ended", func() (bool, string) {
		out := priv.format(place, "#{pane_dead}")
		return out == "1", out
	})
	typeKeys(user, "M-w")
	focusIs(t, priv, "0")
	typeKeys(user, "k", "k", "Enter") // other is the first row
	waitUntil(t, "third out of sight", func() (bool, string) {
		out := priv.format(place, "#{window_index}")
		return out != "0", out
	})
	listDrawn(t, priv)
	if out, err := nvimExpr(e, sock, "execute('qa!')"); err == nil {
		t.Logf("third's Neovim answered %q as it quit", out)
	}
	waitUntil(t, "the ended agent of third closes out of sight", func() (bool, string) {
		out := priv.run("list-panes", "-a", "-F", "#{pane_id}")
		return !strings.Contains(out+"\n", place+"\n"), out
	})
}
