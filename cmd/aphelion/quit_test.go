package main

// Tests of closing the terminal and quitting aphelion's window (issue #79,
// group 5 of tasks.md), each on tmux servers of its own with a real Neovim.

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/aphelion-labs/aphelion/internal/feed"
)

// The key that the quit question names only while it asks, its labels, and
// the label while the Neovims end after y, as the list draws them.
const (
	askedYes      = "any other key"
	askedNoAnswer = "Not answered yet"
	notEnded      = "Not ended yet"
)

// endsNow is the last line of the list's pane while the Neovim of session
// name is being ended after y.
func endsNow(name string) string { return "y ends " + name + " now" }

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

// asksFromTerminal types alt-w and then q in the terminal, as the user does
// with a Neovim in front that may not read keys, and waits until the
// question shows (requirement "alt-w goes to the list from anywhere").
func asksFromTerminal(t *testing.T, user, priv tmuxServer) {
	t.Helper()
	typeKeys(user, "M-w")
	focusIs(t, priv, "0")
	typeKeys(user, "q")
	waitUntil(t, "the quit question", priv.shows(listPane, askedYes))
}

// partHas says whether the part label of the quit question names each of
// in and none of out.
func partHas(priv tmuxServer, label string, in, out []string) func() (bool, string) {
	return func() (bool, string) {
		for _, name := range in {
			if ok, saw := lineAfter(priv, label, name)(); !ok {
				return false, saw
			}
		}
		for _, name := range out {
			if ok, saw := lineAfter(priv, label, name)(); ok {
				return false, saw
			}
		}
		return true, ""
	}
}

// lineAfter says whether the quit question in the list's pane shows text in
// its part label, which an empty line ends, also where a narrow pane wraps
// an item over lines.
func lineAfter(priv tmuxServer, label, text string) func() (bool, string) {
	return func() (bool, string) {
		out, _ := priv.try("capture-pane", "-p", "-t", listPane)
		after, ok := afterLabel(out, label)
		part, _, _ := strings.Cut(after, "\n\n")
		return ok && (strings.Contains(part, text) || strings.Contains(wrapped.ReplaceAllString(part, ""), text)), out
	}
}

// wrapped matches the start of a line that goes on with an item of the
// quit question: it stands further in than the item, after the margin and
// two spaces.
var wrapped = regexp.MustCompile(`\n {4,}`)

// afterLabel is what out shows after label, from the next line on, where a
// narrow pane may wrap label over lines.
func afterLabel(out, label string) (string, bool) {
	words := strings.Fields(label)
	for i, w := range words {
		words[i] = regexp.QuoteMeta(w)
	}
	at := regexp.MustCompile(strings.Join(words, `\s+`) + ` *\n`).FindStringIndex(out)
	if at == nil {
		return "", false
	}
	return out[at[1]:], true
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
	t.Parallel()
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
	user.run(append(terminal("user", termWidth, termHeight), "--", aphelionBinary(t), "tui")...)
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

// waitsForKey is a prompt that waits for a key and does not answer over the
// socket meanwhile, with each Neovim that aphelion accepts (ADR 0025): a
// loop of Lua that asks for a key without waiting, after it wrote the file
// waiting in its folder. Neovim 0.13.0 answers in its hit-enter prompt
// (issue #146, docs/tmux-and-neovim.md). The first key ends it, so quitKeys
// end the Neovim.
const waitsForKey = ":lua vim.fn.writefile({}, 'waiting') while vim.fn.getchar(0) == 0 do end"

// q with code open names the sessions whose code is open and A's unsaved
// hub.go; n keeps everything; B, held in a prompt that waits for a key, is
// named as not answering, and y still quits. Every key is typed in the
// terminal, with B's prompt in front (requirements "Quitting asks and closes
// everything", scenarios "An unsaved edit" and "Keep working", and "The quit
// question waits for no clock", scenario "A Neovim that does not answer";
// AC2, task 5.2 of change 79).
func TestQuitAsksAndKeeps(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	sessionsAB(t, e)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	keepDeadPanes(user)
	sockA := editSession(t, e, priv)
	priv.run("send-keys", "-t", listPane, "j")
	codeAfter(t, e, priv, func() { priv.run("send-keys", "-t", listPane, "Enter") })
	pids := priv.run("list-panes", "-a", "-F", "#{pane_id} #{pane_pid}")

	priv.run("send-keys", "-t", codePane, waitsForKey, "Enter")
	waitUntil(t, "session-b's Neovim waits in its prompt", func() (bool, string) {
		_, err := os.Stat(filepath.Join(e.base, "b", "waiting"))
		return err == nil, fmt.Sprint(err)
	})
	asksFromTerminal(t, user, priv)
	waitUntil(t, "the question names hub.go", lineAfter(priv, "Not saved, would be lost", "hub.go"))
	waitUntil(t, "the question names session-a", lineAfter(priv, "Code that would close", "session-a"))
	waitUntil(t, "the question names session-b as not answering", lineAfter(priv, askedNoAnswer, "session-b"))
	if ok, saw := lineAfter(priv, askedNoAnswer, "session-a")(); ok {
		t.Errorf("session-a, which answered, is named as not answering:\n%s", saw)
	}

	typeKeys(user, "n")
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

	asksFromTerminal(t, user, priv)
	waitUntil(t, "session-b is still not answering", lineAfter(priv, askedNoAnswer, "session-b"))
	typeKeys(user, "y")
	tuiExits(t, user)
	e.nothingRuns(t)
}

// historyMark is a word that only the command which session-a's Neovim has
// in its history holds.
const historyMark = "aphelion-history-mark"

// nvimState asks the Neovim on sock for the folder of the ShaDa file and the
// swap files of the test's Neovims: the folder of its 'directory', the swap
// folder, which stands beside the shada folder in each version that
// aphelion accepts (ADR 0025), below ~/.local/share in Neovim 0.7 and below
// ~/.local/state from 0.8 on (`:help shada-file-name`, `:help 'directory'`).
func (e *windowEnv) nvimState(t *testing.T, sock string) string {
	t.Helper()
	swap, _, _ := strings.Cut(mustExpr(t, e, sock, "&directory"), ",")
	return filepath.Dir(strings.TrimRight(swap, "/"))
}

// shada is the ShaDa file of the test's Neovims, in their folder state.
func shada(t *testing.T, state string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(state, "shada", "main.shada"))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// swapFiles are the swap files the test's Neovims keep in their folder state.
func swapFiles(t *testing.T, state string) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(state, "swap", "*"))
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// Session-a's Neovim, with a command in its history and an unsaved edit,
// waits in its hit-enter prompt, where Neovim 0.11.6 does not answer and
// 0.13.0 does (issue #145), so the test presses y once the question names
// session-a either as not answering or by its hub.go. q and y close the
// window with no second y, and the Neovim ended by itself: its ShaDa file
// holds the command, no swap file is left, and nothing of the window runs
// (requirements "Quitting lets each Neovim end by itself", scenario "A
// Neovim in a prompt ends by itself", and "Nothing of the window runs after
// quitting").
func TestQuitPromptNeovimEndsByItself(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	sessionsAB(t, e)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	keepDeadPanes(user)
	state := e.nvimState(t, editSession(t, e, priv))
	if len(swapFiles(t, state)) == 0 {
		t.Fatalf("session-a's Neovim keeps no swap file in %s", state)
	}
	priv.run("send-keys", "-t", codePane, `:echo "`+historyMark+`\nb"`, "Enter")
	waitUntil(t, "session-a's Neovim waits in its prompt", priv.shows(codePane, "Press ENTER"))

	asksFromTerminal(t, user, priv)
	waitUntil(t, "the question names session-a as not answering or its hub.go", func() (bool, string) {
		if ok, saw := lineAfter(priv, askedNoAnswer, "session-a")(); ok {
			return true, saw
		}
		return lineAfter(priv, "Not saved, would be lost", "hub.go")()
	})
	typeKeys(user, "y")
	tuiExits(t, user)
	e.nothingRuns(t)
	if !bytes.Contains(shada(t, state), []byte(historyMark)) {
		t.Error("session-a's ShaDa file does not hold its command history")
	}
	if left := swapFiles(t, state); len(left) > 0 {
		t.Errorf("swap files are left: %v", left)
	}
}

// hangs makes the Neovim with the focus run a loop of Lua that neither
// answers nor reads keys, typed in the terminal, and waits until it runs:
// it first writes the file busy in its folder dir.
func hangs(t *testing.T, user tmuxServer, dir string) {
	t.Helper()
	typeKeys(user, ":lua vim.fn.writefile({}, 'busy') while true do end", "Enter")
	waitUntil(t, "the Neovim in front is busy", func() (bool, string) {
		_, err := os.Stat(filepath.Join(dir, "busy"))
		return err == nil, fmt.Sprint(err)
	})
}

// With session-a's Neovim in front busy in a loop, alt-w typed in the
// terminal goes to the list; from the code in full screen it brings back the
// whole window, and in the list it changes nothing, also in full screen.
// From the list, q asks and y ends session-b's Neovim, which answered,
// before session-a's, which did not: b's history is kept, and the list names
// only session-a as not ended yet, and the window stays. Another y ends it,
// and nothing of the window runs afterwards, not even the process with its
// buffers that its TUI started, and no socket of the window is left
// (requirements "alt-w goes to the list from anywhere", "Quitting lets each
// Neovim end by itself", scenario "A Neovim that hangs", "Neovims end one
// after another", "The quit question waits for no clock" and "Nothing of the
// window runs after quitting"; issue #111, acceptance criteria).
func TestHangingNeovimAltWAndQuit(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	sessionsAB(t, e)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	keepDeadPanes(user)
	priv.run("send-keys", "-t", listPane, "j")
	sockB := openCode(t, e, priv)
	mustExpr(t, e, sockB, "histadd(':', '"+historyMark+"-b')")
	state := e.nvimState(t, sockB)
	typeKeys(user, "M-w")
	focusIs(t, priv, "0")
	typeKeys(user, "k")
	codeAfter(t, e, priv, func() { typeKeys(user, "Enter") })
	hangs(t, user, filepath.Join(e.base, "a"))

	typeKeys(user, "M-w")
	focusIs(t, priv, "0")
	typeKeys(user, "C-l")
	focusIs(t, priv, "1")
	typeKeys(user, "M-s")
	zoomedIs(t, priv, true)
	typeKeys(user, "M-w")
	focusIs(t, priv, "0")
	zoomedIs(t, priv, false)
	// In the list: tmux runs alt-w before the ? typed after it, so once the
	// key help has opened, alt-w has run. The help fills the window, and ?
	// brings back the window as it was (tui requirement "Closing the key
	// help brings back the window as it was").
	typeKeys(user, "M-w", "?")
	waitUntil(t, "the key help", priv.shows(listPane, helpShown))
	focusIs(t, priv, "0")
	typeKeys(user, "?")
	helpGone(t, priv)
	zoomedIs(t, priv, false)
	typeKeys(user, "M-s")
	zoomedIs(t, priv, true)
	typeKeys(user, "M-w", "?")
	waitUntil(t, "the key help", priv.shows(listPane, helpShown))
	focusIs(t, priv, "0")
	zoomedIs(t, priv, true)
	typeKeys(user, "?")
	helpGone(t, priv)
	zoomedIs(t, priv, true)

	typeKeys(user, "q")
	waitUntil(t, "the quit question", priv.shows(listPane, askedYes))
	waitUntil(t, "only session-a does not answer", partHas(priv, askedNoAnswer, []string{"session-a"}, []string{"session-b"}))
	typeKeys(user, "y")
	waitUntil(t, "session-b's Neovim ends and session-a's not", partHas(priv, notEnded, []string{"session-a"}, []string{"session-b"}))
	if ok, saw := priv.shows(listPane, endsNow("session-a"))(); !ok {
		t.Errorf("the list does not show %q:\n%s", endsNow("session-a"), saw)
	}
	if !bytes.Contains(shada(t, state), []byte(historyMark+"-b")) {
		t.Error("session-b's ShaDa file does not hold its command history")
	}
	if out, err := priv.try("has-session", "-t", "aphelion"); err != nil {
		t.Fatalf("the window ended without a second y: %v: %s", err, out)
	}
	typeKeys(user, "y")
	tuiExits(t, user)
	e.nothingRuns(t)
	if files, err := os.ReadDir(e.private()); err != nil || len(files) != 1 || files[0].Name() != "hub.sock" {
		t.Errorf("the private folder holds %v (%v), want only hub.sock", files, err)
	}
}

// quitters is how many Neovims quit together in TestQuitKeepsEveryHistory:
// four, as in the owner's measurement on issue #111 (2026-12-26), in which
// four Neovims quitting at once lost 8 of 40 history entries.
const quitters = 4

// entriesEach is how many history entries each of those Neovims adds, ten as
// in that measurement.
const entriesEach = 10

// Several Neovims, each with history entries of its own, quit together with
// q and y; every entry is in the ShaDa file afterwards, and no temporary
// ShaDa file is left beside it (requirement "Neovims end one after another",
// scenario "History of every Neovim kept").
func TestQuitKeepsEveryHistory(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	var evs []feed.Event
	var marks []string
	var state string
	for i := range quitters {
		name := fmt.Sprintf("s%d", i)
		evs = append(evs, codeSession(t, name, "session-"+name, e.folder(t, name)))
	}
	serveHub(t, e, evs...)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-s0")
	keepDeadPanes(user)
	for i := range quitters {
		if i > 0 {
			priv.run("send-keys", "-t", listPane, "j")
		}
		mark := fmt.Sprintf("%s-%d-", historyMark, i)
		sock := openCode(t, e, priv)
		mustExpr(t, e, sock, fmt.Sprintf("map(range(%d), {_, n -> histadd(':', '%s' .. n)})", entriesEach, mark))
		state = e.nvimState(t, sock)
		for n := range entriesEach {
			marks = append(marks, mark+strconv.Itoa(n))
		}
	}

	asksFromTerminal(t, user, priv)
	waitUntil(t, "every Neovim answers", func() (bool, string) {
		ok, saw := priv.shows(listPane, askedNoAnswer)()
		return !ok, saw
	})
	typeKeys(user, "y")
	tuiExits(t, user)
	e.nothingRuns(t)
	kept := shada(t, state)
	for _, m := range marks {
		if !bytes.Contains(kept, []byte(m)) {
			t.Errorf("the ShaDa file does not hold %s", m)
		}
	}
	if tmp, err := filepath.Glob(filepath.Join(state, "shada", "*.tmp.*")); err != nil || len(tmp) > 0 {
		t.Errorf("temporary ShaDa files are left: %v (%v)", tmp, err)
	}
}

// refuseQuit is Lua for the test's Neovim configuration: in the folder a, a
// QuitPre autocommand counts in g:quit_tries and closes the window that
// :qa! would quit from, so that Neovim refuses to quit
// (before_quit_autocmds in Neovim's ex_docmd.c).
const refuseQuit = `if vim.fn.fnamemodify(vim.fn.getcwd(), ':t') == 'a' then
  vim.api.nvim_create_autocmd('QuitPre', {callback = function()
    vim.g.quit_tries = (vim.g.quit_tries or 0) + 1
    local w = vim.api.nvim_get_current_win()
    vim.cmd('split')
    vim.api.nvim_win_close(w, true)
  end})
end
`

// Session-a's Neovim refuses :qa!; after q and y it has not ended, so the
// list names it first as not ended yet and session-b's after it, and the
// window stays, although its quit returned. A second y ends only session-a's
// Neovim; session-b's then ends by itself and keeps its history, and the
// window closes (requirements "Quitting lets each Neovim end by itself",
// scenario "A Neovim that refuses to quit", and "Neovims end one after
// another").
func TestQuitRefusedNeovim(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	e.nvimInit = refuseQuit
	sessionsAB(t, e)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	keepDeadPanes(user)
	priv.run("send-keys", "-t", listPane, "j")
	sockB := openCode(t, e, priv)
	mustExpr(t, e, sockB, "histadd(':', '"+historyMark+"-b')")
	state := e.nvimState(t, sockB)
	priv.run("send-keys", "-t", listPane, "k")
	sockA := openCode(t, e, priv) // beside the list, so the question names it first

	asksFromTerminal(t, user, priv)
	waitUntil(t, "every Neovim answers", func() (bool, string) {
		ok, saw := priv.shows(listPane, askedNoAnswer)()
		return !ok, saw
	})
	typeKeys(user, "y")
	exprIs(t, e, sockA, "get(g:, 'quit_tries', 0)", "1") // it refused, and still answers
	waitUntil(t, "the list names session-a and session-b as not ended yet", partHas(priv, notEnded, []string{"session-a", "session-b"}, nil))
	out := priv.run("capture-pane", "-p", "-t", listPane)
	if a, b := strings.Index(out, "  session-a"), strings.Index(out, "  session-b"); a < 0 || b < a || !strings.Contains(out, endsNow("session-a")) {
		t.Errorf("the list does not name session-a first and end with %q:\n%s", endsNow("session-a"), out)
	}
	if got := mustExpr(t, e, sockB, "1"); got != "1" {
		t.Errorf("session-b's Neovim answers %q while session-a's is being ended", got)
	}
	if out, err := priv.try("has-session", "-t", "aphelion"); err != nil {
		t.Fatalf("the window ended without a second y: %v: %s", err, out)
	}
	typeKeys(user, "y")
	tuiExits(t, user)
	e.nothingRuns(t)
	if !bytes.Contains(shada(t, state), []byte(historyMark+"-b")) {
		t.Error("session-b's ShaDa file does not hold its command history")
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
