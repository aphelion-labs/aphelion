package main

// Tests of the list beside the code in aphelion's window (issue #79, group 3
// of tasks.md), each on tmux servers of its own with a real Neovim.

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"golang.org/x/sys/unix"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/session"
)

// The sessions of drawing A of the change's design.md whose rows need the
// most: the longest name and the widest status, `compacting`. With the
// selection's mark, the icon, the gaps and the room for the mark of a
// session on screen the widest row needs 41 columns, and the list's pane 42
// (tui requirement "The list stands beside the code", scenarios "120 by 36"
// and "200 by 50").
const (
	nightly     = "Nightly dependency audit"
	compacting  = "compacting"
	widestPane  = 42
	longRowNeed = 70 // the long name's row in the scenarios "A long name"
)

// widths are the sessions of drawing A with the widest rows, nightly and
// squash-fix, each in a folder of its own.
func widths(t *testing.T, e *windowEnv) []feed.Event {
	t.Helper()
	squash := codeSession(t, "a", "squash-fix", e.folder(t, "squash"))
	squash.Status = compacting
	audit := codeSession(t, "b", nightly, e.folder(t, "audit"))
	audit.Status = session.StatusIdleLong
	return []feed.Event{squash, audit}
}

// paneWidth is the width of the pane target.
func paneWidth(t *testing.T, priv tmuxServer, target string) int {
	t.Helper()
	w, err := strconv.Atoi(priv.format(target, "#{pane_width}"))
	if err != nil {
		t.Fatal(err)
	}
	return w
}

// toldWidth says whether the program of pane target has been told that its
// pane is w columns wide: tmux sets the size of the pane's terminal, which
// signals the program, up to 250 ms after the pane changed
// (server_client_check_pane_resize of tmux), and until then the program
// draws for the width it had.
func toldWidth(priv tmuxServer, target string, w int) func() (bool, string) {
	return func() (bool, string) {
		tty, err := os.OpenFile(priv.format(target, "#{pane_tty}"), os.O_RDONLY|unix.O_NOCTTY, 0)
		if err != nil {
			return false, err.Error()
		}
		defer func() { _ = tty.Close() }()
		ws, err := unix.IoctlGetWinsize(int(tty.Fd()), unix.TIOCGWINSZ)
		if err != nil {
			return false, err.Error()
		}
		return int(ws.Col) == w, fmt.Sprintf("its terminal is %d columns wide", ws.Col)
	}
}

// rowOf is the row of the list that starts name with its first ten
// characters, as the list's pane shows it.
func rowOf(priv tmuxServer, name string) string {
	for l := range strings.SplitSeq(priv.run("capture-pane", "-p", "-t", listPane), "\n") {
		if strings.Contains(l, name[:10]) {
			return strings.TrimRight(l, " ")
		}
	}
	return ""
}

// Beside code the list's pane is as wide as its rows need and one space, at
// most a third of the window rounded down, and the code takes the rest
// beside the line between them; a list with a longer name widens the pane
// with no key pressed, up to the third, and the name gives way (requirement
// "The list stands beside the code", its four scenarios, and "The widths
// follow the list and the window", scenario "A longer name arrives"; task
// 3.2).
func TestListBesideCodeWidths(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	long := strings.Repeat("y", longRowNeed-len("   "+"  "+compacting))
	for _, c := range []struct {
		width, height string
		listW, longW  int
		nightlyCut    bool
		windowW       int
	}{
		{"120", "36", 40, 40, true, 120},
		{"200", "50", widestPane, 66, false, 200},
	} {
		t.Run(c.width+"x"+c.height, func(t *testing.T) {
			t.Parallel()
			e := newWindowEnv(t)
			evs := widths(t, e)
			h := serveHub(t, e, evs...)
			_, priv := openWindow(t, e, tmux, c.width, c.height, nightly[:10])
			openCode(t, e, priv)
			waitUntil(t, "the list's pane is "+strconv.Itoa(c.listW)+" columns", func() (bool, string) {
				w := paneWidth(t, priv, listPane)
				return w == c.listW, strconv.Itoa(w)
			})
			if got, want := paneWidth(t, priv, codePane), c.windowW-c.listW-1; got != want {
				t.Errorf("the code is %d columns, want %d", got, want)
			}
			// The selected session's name stands alone after its icon once
			// the list draws its details below itself, beside code.
			waitUntil(t, "the details below the list", priv.shows(listPane, " squash-fix\n"))
			waitUntil(t, nightly+" cut with …: "+strconv.FormatBool(c.nightlyCut), func() (bool, string) {
				row := rowOf(priv, nightly)
				return strings.HasSuffix(row, "…  idle 60s+") == c.nightlyCut && strings.Contains(row, nightly) != c.nightlyCut,
					priv.run("capture-pane", "-p", "-t", listPane)
			})

			publish(t, h, append(evs, codeSession(t, "c", long, e.folder(t, "long")))...)
			waitUntil(t, "the list's pane is "+strconv.Itoa(c.longW)+" columns", func() (bool, string) {
				w := paneWidth(t, priv, listPane)
				return w == c.longW, strconv.Itoa(w)
			})
			waitUntil(t, "the long name ends in …", func() (bool, string) {
				row := rowOf(priv, long)
				return strings.Contains(row, "…") && !strings.Contains(row, long), row
			})
		})
	}
}

// After A, B and A again, A's Neovim is the same process, its buffer still
// holds the unsaved edit and the cursor is on line 12, column 4 (AC1;
// requirement "Each opened session keeps its Neovim", scenarios "Switch and
// back" and "Out of sight keeps running"; task 3.4).
func TestSwitchKeepsEdit(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	a, b := e.folder(t, "a"), e.folder(t, "b")
	e.write(t, filepath.Join("a", "hub.go"), strings.Repeat("package hub\n", 20), 0o600)
	serveHub(t, e, codeSession(t, "a", "session-a", a), codeSession(t, "b", "session-b", b))
	_, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	sockA := openCode(t, e, priv)
	paneA, pidA := priv.format(codePane, "#{pane_id}"), priv.format(codePane, "#{pane_pid}")
	mustExpr(t, e, sockA, "execute('edit hub.go') .. setline(12, 'edited') .. cursor(12, 4)")

	priv.run("send-keys", "-t", listPane, "j", "Enter")
	waitUntil(t, "session-b's code is shown", func() (bool, string) {
		out, _ := priv.try("display-message", "-p", "-t", codePane, "#{pane_id}")
		return out != paneA, out
	})
	if out, err := priv.try("list-panes", "-a", "-F", "#{pane_id} #{pane_pid}"); !strings.Contains(out, paneA+" "+pidA) {
		t.Errorf("A's Neovim %s %s is gone while B's is shown: %v\n%s", paneA, pidA, err, out)
	}
	priv.run("send-keys", "-t", listPane, "k", "Enter")
	waitUntil(t, "session-a's code is shown again", func() (bool, string) {
		out, _ := priv.try("display-message", "-p", "-t", codePane, "#{pane_id}")
		return out == paneA, out
	})
	if got := priv.format(codePane, "#{pane_pid}"); got != pidA {
		t.Errorf("A's Neovim is process %s, want %s", got, pidA)
	}
	for expr, want := range map[string]string{
		"&modified": "1", "getline(12)": "edited", "line('.')": "12", "col('.')": "4",
	} {
		if got := mustExpr(t, e, sockA, expr); got != want {
			t.Errorf("A's Neovim: %s is %q, want %q", expr, got, want)
		}
	}
}

// socketRE matches the files of the private folder: the hub's socket, the
// tmux socket and Neovim sockets named after a pane's number.
var socketRE = regexp.MustCompile(`^(hub|tmux|nvim-[0-9]+)\.sock$`)

// A session whose session_id is a path opens its code, and no file appears
// outside the private folder, which holds only sockets named by aphelion
// and tmux (AC7; requirement "Socket names never come from sessions"; task
// 3.6).
func TestSocketNotFromSession(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	serveHub(t, e, codeSession(t, "../../x", "dots", e.folder(t, "dots")))
	_, priv := openWindow(t, e, tmux, termWidth, termHeight, "dots")
	openCode(t, e, priv)
	runtime, err := os.ReadDir(e.runtime)
	if err != nil {
		t.Fatal(err)
	}
	if len(runtime) != 1 || runtime[0].Name() != "aphelion" {
		t.Errorf("XDG_RUNTIME_DIR holds %v, want only aphelion", runtime)
	}
	private, err := os.ReadDir(e.private())
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range private {
		if !socketRE.MatchString(f.Name()) {
			t.Errorf("the private folder holds %s", f.Name())
		}
	}
	err = filepath.WalkDir(e.base, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.Name() == "x" {
			t.Errorf("file %s appeared", p)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

// pwned is the file that a name of the scenario "A command in a name" would
// create if tmux ran it.
const pwned = "/tmp/aphelion-pwned"

// A name with a command or a style, shown in the code's title, is only text,
// and a folder named like a format is the Neovim's working folder (AC6;
// requirement "Text from sessions is only text to tmux", its three
// scenarios; task 3.7).
//
// It does not run beside the other tests of the window: it removes pwned,
// which the specs name, and TestDNamesAreOnlyText looks for the same file.
func TestSessionTextOnlyText(t *testing.T) {
	tmux := needWindowPrograms(t)
	if err := os.Remove(pwned); err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	e := newWindowEnv(t)
	format := e.folder(t, "#{pane_id}")
	serveHub(t, e,
		codeSession(t, "a", "#(touch "+pwned+")x", e.folder(t, "command")),
		codeSession(t, "b", "#[fg=red]x", e.folder(t, "style")),
		codeSession(t, "c", "format-folder", format))
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "format-folder")
	for i, name := range []string{"#(touch " + pwned + ")x", "#[fg=red]x"} {
		if i > 0 {
			priv.run("send-keys", "-t", listPane, "j")
		}
		openCode(t, e, priv)
		// The line above the panes is the first line of the window. Where a
		// long folder does not fit it, the name ends the line, whose last
		// spaces tmux 3.6's capture-pane leaves out.
		waitUntil(t, "the title shows "+name, func() (bool, string) {
			top, _, _ := strings.Cut(user.run("capture-pane", "-p", "-t", "user:0.0"), "\n")
			return strings.Contains(top+" ", " "+name+" "), top
		})
		top, _, _ := strings.Cut(user.run("capture-pane", "-p", "-e", "-t", "user:0.0"), "\n")
		if strings.Contains(top, "\x1b[31m") {
			t.Errorf("the title is drawn red: %q", top)
		}
	}
	if _, err := os.Stat(pwned); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("%s exists (%v): tmux ran the name", pwned, err)
	}
	priv.run("send-keys", "-t", listPane, "j")
	sock := openCode(t, e, priv)
	if got := mustExpr(t, e, sock, "getcwd()"); got != format {
		t.Errorf("Neovim works in %q, want %q", got, format)
	}
}

// :q in the shown Neovim closes its pane, the list takes the whole window
// and has the focus, and enter starts a new Neovim (requirement "An editor
// the user ends leaves its place", scenario ":q"; task 3.8).
func TestQuitEditorThenEnter(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	serveHub(t, e, codeSession(t, "a", "session-a", e.folder(t, "a")))
	_, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	openCode(t, e, priv)
	pid := priv.format(codePane, "#{pane_pid}")
	priv.run("send-keys", "-t", codePane, ":q", "Enter")
	waitUntil(t, "the list takes the whole window", func() (bool, string) {
		out, _ := priv.try("display-message", "-p", "-t", listPane, "#{window_panes} #{pane_width} #{window_width} #{pane_active}")
		f := strings.Fields(out)
		return len(f) == 4 && f[0] == "1" && f[1] == f[2] && f[3] == "1", out
	})
	openCode(t, e, priv)
	if got := priv.format(codePane, "#{pane_pid}"); got == pid {
		t.Errorf("enter after :q shows process %s again, want a new Neovim", pid)
	}
}

// oddTexts are names, and names of folders, whose first or last characters
// mean something to tmux: a last ; ends a command, also in an argument of
// its own, unless a \ stands before it (cmd_parse_from_arguments in
// cmd-parse.y). tmux 3.4 also prints $ before a letter as \$.
var oddTexts = []string{
	"proj;", `x\;`, ";", `\;`, `x\\;`, `x\`, "x;y;", "-g", "--", "~", "$HOME", "{x}", "}", "%H", "a,b", "#", "x#;", "'q", `"q`, "漢;",
	"a#[b", "a##[b", "###[b", "a##b", "#[", "#{b}#[", "#[a#b]", "#[a##b]#",
	"50%done", "%H:%M", "100%", "%%", "#{pane_id}", "#[fg=red]x", "#(touch pwned)", "a,b}c", "##",
}

// busyNvim keeps the Neovim on sock busy, so that it answers nothing, until
// release.
func busyNvim(t *testing.T, e *windowEnv, sock string) (release func()) {
	t.Helper()
	released := filepath.Join(e.base, "released-"+filepath.Base(sock))
	if out, err := exec.Command("nvim", "--server", sock, "--remote-send", `:lua while not vim.loop.fs_stat("`+released+`") do end<CR>`).CombinedOutput(); err != nil {
		t.Fatalf("the Neovim on %s takes no loop: %v: %s", sock, err, out)
	}
	return func() {
		if err := os.WriteFile(released, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// Each of oddTexts, as the name of a session and of its folder, is exactly
// that text: both in the code's title, the folder as the Neovim's working
// folder, and the name in the key line while a ctrl-v waits for that Neovim
// and in the quit question, which names every session whose code is open
// (requirement "Text from sessions is only text to tmux").
func TestSessionTextEndsNoCommand(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	folders := e.folder(t, "odd")
	var evs []feed.Event
	for i, text := range oddTexts {
		evs = append(evs, codeSession(t, fmt.Sprintf("%02d", i), text, e.folder(t, filepath.Join("odd", text))))
	}
	evs = append(evs, codeSession(t, "last", "last", e.folder(t, "last"))) // for the last ctrl-v
	serveHub(t, e, evs...)
	const wide, high = "200", "100" // room for each session in the list and in the quit question
	user, priv := openWindow(t, e, tmux, wide, high, oddTexts[0])
	for i, text := range oddTexts {
		sock := codeAfter(t, e, priv, func() {
			if i > 0 {
				priv.run("send-keys", "-t", listPane, "j")
			}
			priv.run("send-keys", "-t", listPane, "Enter")
		})
		if got, want := mustExpr(t, e, sock, "getcwd()"), filepath.Join(folders, text); got != want {
			t.Errorf("the code of %q is in %q, want %q", text, got, want)
		}
		waitUntil(t, fmt.Sprintf("the title shows %q", text), func() (bool, string) {
			top := topLine(user)
			// tmux 3.6's capture-pane leaves out the spaces at its end.
			return strings.Contains(top+" ", codeTitle(text)+"  "+iconFolder+" "+filepath.Join(folders, text)+" "), top
		})
		release := busyNvim(t, e, sock)
		typeKeys(user, "M-w")
		focusIs(t, priv, "0")
		priv.run("send-keys", "-t", listPane, "j", "C-v")
		keyLineIs(t, user, "Waiting for the Neovim of "+text+" to say how many columns it needs…")
		priv.run("send-keys", "-t", listPane, "k") // drops the ctrl-v
		waitUntil(t, "the key line without the wait", func() (bool, string) {
			l := lastLine(user)
			return !strings.Contains(l, "Waiting"), l
		})
		release()
	}
	noFileNamed(t, e.base, "pwned")
	asks(t, priv)
	open, _ := afterLabel(priv.run("capture-pane", "-p", "-t", listPane), "Code that would close")
	for _, text := range oddTexts {
		// Each item stands after the question's margin and two spaces.
		if !strings.Contains(open, "\n   "+text+"\n") && !strings.HasPrefix(open, "   "+text+"\n") {
			t.Errorf("the quit question does not name %q:\n%s", text, open)
		}
	}
	priv.run("send-keys", "-t", listPane, "y")
	e.nothingRuns(t)
}

// Each of oddTexts, as the name of an agent's session and as what it waits
// for, is exactly that text in the agent's title as the terminal shows it:
// the whole one, the one without Agent, whose name and state tmux puts in,
// and the one with a shortened name; and so is the name in the code's title
// and in what alt-n says of a session started elsewhere (requirement "Text
// from sessions is only text to tmux"; agents requirement "In a narrow title
// the state keeps its icon").
func TestSessionTextInTitlesAndMessage(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	s := withStandIn(t, e)
	h := serveHub(t, e)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, noSessions)
	dir, other := e.folder(t, "a"), e.folder(t, "b")
	pid := startAgentIn(t, s, user, priv, dir)
	shows := func(what string, wants ...string) {
		t.Helper()
		waitUntil(t, what, func() (bool, string) {
			// tmux 3.6's capture-pane leaves out the spaces at a line's end.
			out := strings.ReplaceAll(level(user.run("capture-pane", "-p", "-t", userPane)), "\n", "  \n")
			for _, w := range wants {
				if !strings.Contains(out, w) {
					return false, "without " + w + "\n" + out
				}
			}
			return true, out
		})
	}
	edges, err := strconv.Atoi(priv.run("show-options", "-gv", "@aphelion_edges"))
	if err != nil {
		t.Fatal(err)
	}
	cells, err := strconv.Atoi(termWidth)
	if err != nil {
		t.Fatal(err)
	}
	waits := func(name, text string) {
		publish(t, h, waitingSession(t, "a", name, session.StatusWaitingPrefix+text, pid, dir, 1))
	}
	const icon = "   \U000F009A " // that of a wait for something else, as a badge after the name
	for _, text := range oddTexts {
		waits(text, text)
		shows(fmt.Sprintf("whole titles with %q", text), codeTitle(text)+" ", agentTitle(text)+icon+text+"  ")
	}
	long := func(text string, n int) string { return text + strings.Repeat("-", n) + text }
	waits(long("", cells), "")
	waitUntil(t, "the list at its widest, as for every long name", func() (bool, string) {
		w := paneWidth(t, priv, listPane)
		return w == cells/3, strconv.Itoa(w)
	})
	room := paneWidth(t, priv, agentPane) - edges
	for _, text := range oddTexts {
		waits(long(text, cells), text)
		shows(fmt.Sprintf("the shortened name of %q", text), iconAgent+"   "+text+"-----", "-…"+icon)
		state := icon + text + "  "
		name := long(text, room+1-ansi.StringWidth(" "+agentTitle(long(text, 0))+state)) // a cell too wide with Agent
		waits(name, text)
		shows(fmt.Sprintf("the title without Agent with %q", name), codeTitle(name)+" ", iconAgent+"   "+name+state)
	}

	b := func(name string) feed.Event { return waitingSession(t, "b", name, statusWaitingBare, "", other, 2) }
	publish(t, h, b("plain"))
	waitingRow(t, priv, "plain", "waiting")
	typeKeys(user, "M-n")
	shows("the code of plain", codeTitle("plain"))
	for _, text := range oddTexts {
		publish(t, h, b(text))
		shows(fmt.Sprintf("the title with %q", text), codeTitle(text)+" ")
		typeKeys(user, "M-n")
		waitUntil(t, fmt.Sprintf("the message with %q", text), func() (bool, string) {
			l := lastLine(user)
			return strings.TrimRight(l, " ") == text+" is answered in its own terminal.", l
		})
	}
	noFileNamed(t, e.base, "pwned")
}

// enter starts the selected session's Neovim in its folder, a folder outside
// any git repository, for a session with no branch, with no file, with the
// user's configuration and aphelion's Lua, its socket in the private
// folder; it has the focus, and a second enter starts no process
// (requirements "Enter opens the session's code in its own Neovim" and "A
// session's Neovim starts in its folder with no file"; task 3.3).
func TestEnterOpensCode(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	cwd := e.folder(t, "plain") // the list may show it, so it must not name git
	serveHub(t, e, codeSession(t, "a", "plain-folder", cwd))
	_, priv := openWindow(t, e, tmux, termWidth, termHeight, "plain-folder")
	sock := openCode(t, e, priv)

	for expr, want := range map[string]string{
		"getcwd()":                          cwd,
		"argc()":                            "0",
		"get(g:, '" + testNvimVar + "', 0)": "1",
		"luaeval('Aphelion ~= nil')":        "true",
	} {
		if got := mustExpr(t, e, sock, expr); got != want {
			t.Errorf("Neovim: %s is %q, want %q", expr, got, want)
		}
	}
	if got := priv.format(codePane, "#{pane_active}"); got != "1" {
		t.Errorf("the code's pane is not the one with the focus")
	}
	if got := priv.run("capture-pane", "-p", "-t", listPane); strings.Contains(got, "git") ||
		strings.Contains(got, "repository") || strings.Contains(got, "ticket") {
		t.Errorf("the list names git, a repository or a ticket:\n%s", got)
	}
	panes := priv.run("list-panes", "-a", "-F", "#{pane_id} #{pane_pid}")
	enterAgain(t, priv)
	if got := priv.run("list-panes", "-a", "-F", "#{pane_id} #{pane_pid}"); got != panes {
		t.Errorf("a second enter changed the panes from\n%s\nto\n%s", panes, got)
	}
}

// Neovim starts in a pane that has its place beside the list and its size
// already, the first code as well as the next: a Neovim whose terminal
// changes its size while it starts can miss that, as 0.7.0 does, and then
// draws for the size it saw first. A program named nvim, first on PATH,
// notes the size and then runs the real one.
func TestNeovimStartsAtItsSize(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	nvim, err := exec.LookPath("nvim")
	if err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(e.base, "sizes")
	e.write(t, filepath.Join("bin", "nvim"), "#!/bin/sh\ncase \"$*\" in *--listen*) stty size >>'"+log+"' ;; esac\nexec '"+nvim+"' \"$@\"\n", 0o700)
	sessionsAB(t, e)
	_, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	want := ""
	for _, keys := range [][]string{{"Enter"}, {"j", "Enter"}} {
		codeAfter(t, e, priv, func() { priv.run(append([]string{"send-keys", "-t", listPane}, keys...)...) })
		want += priv.format(codePane, "#{pane_height} #{pane_width}") + "\n"
		b, err := os.ReadFile(log)
		if err != nil {
			t.Fatal(err)
		}
		if got := string(b); got != want {
			t.Errorf("Neovims started at the sizes\n%swant\n%s", got, want)
		}
	}
}

// enterAgain presses enter in the list and waits until the list has taken
// it: the list takes keys in order, so once the help that ? opens after it
// shows, enter is done. ? then closes the help.
func enterAgain(t *testing.T, priv tmuxServer) {
	t.Helper()
	priv.run("send-keys", "-t", listPane, "Enter", "?")
	waitUntil(t, "the list shows its help", priv.shows(listPane, helpShown))
	priv.run("send-keys", "-t", listPane, "?")
	waitUntil(t, "the list closes its help", func() (bool, string) {
		ok, saw := priv.shows(listPane, helpShown)()
		return !ok, saw
	})
}
