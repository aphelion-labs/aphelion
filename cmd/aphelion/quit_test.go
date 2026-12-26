package main

// Tests of closing the terminal and quitting aphelion's window (issue #79,
// group 5 of tasks.md), each on tmux servers of its own with a real Neovim.

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

// The quit question's first keys and labels, and the label and keys while
// the Neovims end after y, as the list draws them.
const (
	askedYes      = "y quit"
	askedNoAnswer = "Not answered yet"
	notEnded      = "Not ended yet"
	endsNow       = "y ends them now"
)

// hubFile is the unsaved file of the scenario "An unsaved edit".
var hubFile = filepath.Join("internal", "hub", "hub.go")

// keepDeadPanes keeps each pane of the user's tmux after its program ends,
// so that the test can read how `aphelion tui` exited.
func keepDeadPanes(user tmuxServer) { user.run("set-option", "-g", "remain-on-exit", "on") }

// tuiExits waits until `aphelion tui` in the user's pane has ended, and
// fails the test unless it exited with status 0 and left the alternate
// screen (requirement "Nothing of the window runs after quitting").
func tuiExits(t *testing.T, user tmuxServer) {
	t.Helper()
	waitUntil(t, "aphelion tui ends", func() (bool, string) {
		out, _ := user.try("display-message", "-p", "-t", userPane, "#{pane_dead}")
		return out == "1", out
	})
	if ok, saw := user.shows(userPane, exitedWith+"0")(); !ok {
		t.Errorf("want %q on the terminal, which shows:\n%s", exitedWith+"0", saw)
	}
	if user.format(userPane, "#{alternate_on}") != "0" {
		t.Error("aphelion tui left the terminal on the alternate screen")
	}
}

// asks presses q in the list and waits until the question shows.
func asks(t *testing.T, priv tmuxServer) {
	t.Helper()
	priv.run("send-keys", "-t", listPane, "q")
	waitUntil(t, "the quit question", priv.shows(listPane, askedYes))
}

// lineAfter says whether the quit question in the list's pane shows text in
// its part label, which an empty line ends.
func lineAfter(priv tmuxServer, label, text string) func() (bool, string) {
	return func() (bool, string) {
		out, _ := priv.try("capture-pane", "-p", "-t", listPane)
		_, after, ok := strings.Cut(out, label)
		part, _, _ := strings.Cut(after, "\n\n")
		return ok && strings.Contains(part, text), out
	}
}

// editSession opens session-a's code, the selected session, and edits
// hubFile there without saving it; it returns the Neovim's socket.
func editSession(t *testing.T, e *windowEnv, priv tmuxServer) string {
	t.Helper()
	sock := openCode(t, e, priv)
	mustExpr(t, e, sock, "execute('edit "+hubFile+"') .. setline(1, 'edited-line')")
	return sock
}

// sessionsAB serves sessions A and B, each in a folder of its own; A's
// holds hubFile.
func sessionsAB(t *testing.T, e *windowEnv) {
	t.Helper()
	a, b := e.folder(t, "a"), e.folder(t, "b")
	e.write(t, filepath.Join("a", hubFile), "package hub\n", 0o600)
	serveHub(t, e, codeSession(t, "a", "session-a", a), codeSession(t, "b", "session-b", b))
}

// Closing the terminal, which ends `aphelion tui` and its tmux client with
// it, keeps the window's server and session-a's Neovim with its unsaved
// edit; `aphelion tui` in a new terminal shows the same Neovim, and no
// Neovim starts again (requirement "Closing the terminal closes nothing",
// scenario "Back after closing the terminal"; AC3, task 5.1).
func TestClosingTerminalKeepsWindow(t *testing.T) {
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	sessionsAB(t, e)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	sock := editSession(t, e, priv)
	panes := priv.run("list-panes", "-a", "-F", "#{pane_id} #{pane_pid}")
	nvim := priv.format(codePane, "#{pane_pid}")

	user.run("kill-session", "-t", "user")
	waitUntil(t, "the window has no client", func() (bool, string) {
		out, err := priv.try("list-clients")
		return err == nil && out == "", out
	})
	user.run("new-session", "-d", "-s", "user", "-x", termWidth, "-y", termHeight, "--", aphelionBinary(t), "tui")
	waitUntil(t, "the new terminal shows session-a's code", user.shows(userPane, "edited-line"))
	if got := priv.format(codePane, "#{pane_pid}"); got != nvim {
		t.Errorf("the code shown is process %s, want session-a's Neovim %s", got, nvim)
	}
	if got := priv.run("list-panes", "-a", "-F", "#{pane_id} #{pane_pid}"); got != panes {
		t.Errorf("the panes are\n%s\nwant\n%s", got, panes)
	}
	if got := mustExpr(t, e, sock, "&modified"); got != "1" {
		t.Errorf("session-a's buffer is not modified any more")
	}
}

// q with code open names the sessions whose code is open and A's unsaved
// hub.go; n keeps everything; B, held in Neovim's hit-enter prompt, is named
// as not answering, and y still quits (requirements "Quitting asks and
// closes everything", scenarios "An unsaved edit" and "Keep working", and
// "The quit question waits for no clock", scenario "A Neovim that does not
// answer"; AC2, task 5.2).
func TestQuitAsksAndKeeps(t *testing.T) {
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	sessionsAB(t, e)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	keepDeadPanes(user)
	sockA := editSession(t, e, priv)
	priv.run("send-keys", "-t", listPane, "j")
	codeAfter(t, e, priv, func() { priv.run("send-keys", "-t", listPane, "Enter") })
	pids := priv.run("list-panes", "-a", "-F", "#{pane_id} #{pane_pid}")

	priv.run("send-keys", "-t", codePane, `:echo "a\nb"`, "Enter")
	waitUntil(t, "session-b's Neovim waits in its prompt", priv.shows(codePane, "Press ENTER"))
	asks(t, priv)
	waitUntil(t, "the question names hub.go", lineAfter(priv, "Unsaved", "hub.go"))
	waitUntil(t, "the question names session-a", lineAfter(priv, "Code open", "session-a"))
	waitUntil(t, "the question names session-b as not answering", lineAfter(priv, askedNoAnswer, "session-b"))
	if ok, saw := lineAfter(priv, askedNoAnswer, "session-a")(); ok {
		t.Errorf("session-a, which answered, is named as not answering:\n%s", saw)
	}

	priv.run("send-keys", "-t", listPane, "n")
	waitUntil(t, "n closes the question", func() (bool, string) {
		ok, saw := priv.shows(listPane, askedYes)()
		return !ok, saw
	})
	if got := priv.run("list-panes", "-a", "-F", "#{pane_id} #{pane_pid}"); got != pids {
		t.Errorf("after n the panes are\n%s\nwant\n%s", got, pids)
	}
	for expr, want := range map[string]string{"&modified": "1", "getline(1)": "edited-line"} {
		if got := mustExpr(t, e, sockA, expr); got != want {
			t.Errorf("after n, session-a's Neovim: %s is %q, want %q", expr, got, want)
		}
	}

	asks(t, priv)
	waitUntil(t, "session-b is still not answering", lineAfter(priv, askedNoAnswer, "session-b"))
	priv.run("send-keys", "-t", listPane, "y")
	tuiExits(t, user)
	e.nothingRuns(t)
}

// historyMark is a word that only the command which session-a's Neovim has
// in its history holds.
const historyMark = "aphelion-history-mark"

// nvimState is the folder of the ShaDa file and the swap files of the test's
// Neovims: XDG_STATE_HOME is not set, so Neovim keeps them below HOME
// (`:help xdg`, `:help shada-file-name`, `:help 'directory'`).
func (e *windowEnv) nvimState() string { return filepath.Join(e.home, ".local", "state", "nvim") }

// swapFiles are the swap files the test's Neovims keep.
func (e *windowEnv) swapFiles(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(e.nvimState(), "swap", "*"))
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// Session-a's Neovim, with a command in its history and an unsaved edit,
// waits in its hit-enter prompt and so does not answer; q and y close the
// window with no second y, and the Neovim ended by itself: its ShaDa file
// holds the command, no swap file is left, and nothing of the window runs
// (requirements "Quitting lets each Neovim end by itself", scenario "A
// Neovim in a prompt ends by itself", and "Nothing of the window runs after
// quitting").
func TestQuitPromptNeovimEndsByItself(t *testing.T) {
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	sessionsAB(t, e)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	keepDeadPanes(user)
	editSession(t, e, priv)
	if len(e.swapFiles(t)) == 0 {
		t.Fatalf("session-a's Neovim keeps no swap file in %s", e.nvimState())
	}
	priv.run("send-keys", "-t", codePane, `:echo "`+historyMark+`\nb"`, "Enter")
	waitUntil(t, "session-a's Neovim waits in its prompt", priv.shows(codePane, "Press ENTER"))

	asks(t, priv)
	waitUntil(t, "the question names session-a as not answering", lineAfter(priv, askedNoAnswer, "session-a"))
	priv.run("send-keys", "-t", listPane, "y")
	tuiExits(t, user)
	e.nothingRuns(t)
	shada, err := os.ReadFile(filepath.Join(e.nvimState(), "shada", "main.shada"))
	if err != nil || !bytes.Contains(shada, []byte(historyMark)) {
		t.Errorf("session-a's ShaDa file does not hold its command history (%v)", err)
	}
	if left := e.swapFiles(t); len(left) > 0 {
		t.Errorf("swap files are left: %v", left)
	}
}

// A Neovim busy in a loop of Lua, which neither answers nor reads keys, does
// not end after y: the list names its session as not ended yet and the
// window stays; another y ends it, and nothing of the window runs
// afterwards, not even the process with its buffers that its TUI started,
// and no socket of the window is left (requirements "Quitting lets each
// Neovim end by itself", scenario "A Neovim that hangs", "The quit question
// waits for no clock" and "Nothing of the window runs after quitting").
func TestQuitHangingNeovim(t *testing.T) {
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	sessionsAB(t, e)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	keepDeadPanes(user)
	openCode(t, e, priv)
	busy := filepath.Join(e.base, "a", "busy")
	priv.run("send-keys", "-t", codePane, ":lua vim.fn.writefile({}, 'busy') while true do end", "Enter")
	waitUntil(t, "session-a's Neovim is busy", func() (bool, string) {
		_, err := os.Stat(busy)
		return err == nil, fmt.Sprint(err)
	})

	asks(t, priv)
	waitUntil(t, "the question names session-a as not answering", lineAfter(priv, askedNoAnswer, "session-a"))
	priv.run("send-keys", "-t", listPane, "y")
	waitUntil(t, "the list names session-a as not ended yet", lineAfter(priv, notEnded, "session-a"))
	if ok, saw := priv.shows(listPane, endsNow)(); !ok {
		t.Errorf("the list does not show %q:\n%s", endsNow, saw)
	}
	if out, err := priv.try("has-session", "-t", "aphelion"); err != nil {
		t.Fatalf("the window ended without a second y: %v: %s", err, out)
	}
	priv.run("send-keys", "-t", listPane, "y")
	tuiExits(t, user)
	e.nothingRuns(t)
	if files, err := os.ReadDir(e.private()); err != nil || len(files) != 1 || files[0].Name() != "hub.sock" {
		t.Errorf("the private folder holds %v (%v), want only hub.sock", files, err)
	}
}

// windowProcesses are those of the window with two sessions' code open: the
// list, two Neovims and the tmux server.
const windowProcesses = 4

// alive says whether the process pid runs.
func alive(pid int) bool { return !errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) }

// After two sessions' code was opened, q and y end aphelion tui with status
// 0; no process of the window's tmux server or its Neovims runs afterwards,
// and the private folder holds no socket but the hub's (requirement
// "Nothing of the window runs after quitting", scenario "Nothing left after
// quitting"; AC9, task 5.3).
func TestQuitEndsEverything(t *testing.T) {
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	sessionsAB(t, e)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	keepDeadPanes(user)
	editSession(t, e, priv)
	priv.run("send-keys", "-t", listPane, "j")
	codeAfter(t, e, priv, func() { priv.run("send-keys", "-t", listPane, "Enter") })
	var pids []int
	for f := range strings.FieldsSeq(priv.run("list-panes", "-a", "-F", "#{pane_pid}") + " " + priv.format(listPane, "#{pid}")) {
		pid, err := strconv.Atoi(f)
		if err != nil {
			t.Fatal(err)
		}
		pids = append(pids, pid)
	}
	if len(pids) != windowProcesses {
		t.Fatalf("the window runs %v, want the list, two Neovims and the server", pids)
	}

	asks(t, priv)
	waitUntil(t, "both Neovims answer", func() (bool, string) {
		ok, saw := priv.shows(listPane, askedNoAnswer)()
		return !ok, saw
	})
	priv.run("send-keys", "-t", listPane, "y")
	tuiExits(t, user)
	if files, err := os.ReadDir(e.private()); err != nil || len(files) != 1 || files[0].Name() != "hub.sock" {
		t.Errorf("the private folder holds %v (%v), want only hub.sock", files, err)
	}
	waitUntil(t, "no process of the window runs", func() (bool, string) {
		left := slices.DeleteFunc(slices.Clone(pids), func(p int) bool { return !alive(p) })
		return len(left) == 0, fmt.Sprint("still running: ", left)
	})
	e.nothingRuns(t)
}
