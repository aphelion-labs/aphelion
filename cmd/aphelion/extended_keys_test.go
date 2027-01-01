package main

// Tests of keys in their long form, extended keys (issue #137), each on tmux
// servers of its own. The user's tmux stands in for a terminal that behaves
// like xterm: the bytes of each key go to it with send-keys -H, as xterm
// sends them in the mode of modifyOtherKeys that aphelion's tmux asked it
// for, and it records what aphelion's tmux sends the terminal (draft ADR
// 0059).

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// extendedKeys says whether aphelion's tmux passes extended keys on with
// tmux, from 3.5a on (internal/window's extendedKeysTmux; draft ADR 0059).
func extendedKeys(t *testing.T, tmux string) bool {
	t.Helper()
	v, _ := exec.Command(tmux, "-V").Output()
	return atLeast(t, tmux, 3, 5) && strings.TrimSpace(string(v)) != "tmux 3.5"
}

// The requests for keys in their long form: modes 1 and 2 of
// modifyOtherKeys, and the kitty keyboard protocol's push or set of its
// flags, CSI > flags u and CSI = flags ; mode u.
const (
	askMode1 = "\x1b[>4;1m"
	askMode2 = "\x1b[>4;2m"
)

var kittyRequest = regexp.MustCompile(`\x1b\[[>=][0-9;]*u`)

// recordTerminal makes the user's tmux record in a file what each pane's
// program sends the terminal, from the start of its session, and returns a
// function that reads that file. The hook runs before the program of
// terminal starts, so the file has the window's first requests too.
func recordTerminal(t *testing.T, e *windowEnv) func() string {
	t.Helper()
	log := filepath.Join(e.base, "terminal.log")
	e.write(t, filepath.Join("home", ".tmux.conf"), "set-hook -g after-new-session 'pipe-pane -O \"cat >> "+log+"\"'\n", 0o600)
	return func() string {
		b, _ := os.ReadFile(log)
		return string(b)
	}
}

// terminalMode waits until aphelion's tmux has asked the terminal for keys
// in their long form, mode 2 of modifyOtherKeys, when it does with tmux, and
// returns the mode in which a terminal like xterm then sends keys: 2, or 0
// when it was not asked.
func terminalMode(t *testing.T, tmux string, sent func() string) int {
	t.Helper()
	if !extendedKeys(t, tmux) {
		return 0
	}
	waitUntil(t, "aphelion's tmux asks for mode 2", func() (bool, string) {
		return strings.Contains(sent(), askMode2), fmt.Sprintf("requests %q", requests.FindAllString(sent(), -1))
	})
	return 2
}

// requests are the control sequences that ask the terminal to turn a mode on
// or off or to answer, which a test names when it fails.
var requests = regexp.MustCompile(`\x1b\[[>=?][0-9;]*[a-zA-Z]`)

// noWrongRequests fails the test when aphelion's tmux asked the terminal for
// the kitty keyboard protocol, or with tmux older than 3.5a for keys in their
// long form at all (requirement "The window passes on keys in their long
// form", scenarios "No kitty protocol" and "An older tmux").
func noWrongRequests(t *testing.T, tmux, sent string) {
	t.Helper()
	if k := kittyRequest.FindString(sent); k != "" {
		t.Errorf("aphelion's tmux asked the terminal for the kitty keyboard protocol, %q", k)
	}
	if !extendedKeys(t, tmux) {
		for _, k := range []string{askMode1, askMode2} {
			if strings.Contains(sent, k) {
				t.Errorf("aphelion's tmux older than 3.5a asked the terminal for extended keys, %q", k)
			}
		}
	}
}

// shifted are the characters that a US keyboard types with shift and that
// xterm sends in their long form in mode 2; it sends others, such as ? and :,
// as they are.
const shifted = "ABCDEFGHIJKLMNOPQRSTUVWXYZ@^_{|}~"

// xterm are the bytes, in hex for send-keys -H, that xterm sends for key, a
// key as tmux names it, in mode, its mode of modifyOtherKeys. In mode 0 ctrl
// leaves five bits of a character and alt puts esc before it, so shift-enter
// and ctrl-enter are enter, as in a terminal that cannot send them. In mode 2
// a key with ctrl, alt or shift is CSI 27 ; modifiers ; code ~, but not
// shift-tab and ctrl-backspace (xterm 407, tried 2026-12-28; draft ADR
// 0059).
func xterm(mode int, key string) []string {
	const shift, alt, ctrl = 1, 2, 4 // the long form gives their sum and 1
	name, mods := key, 0
	for _, m := range []struct {
		prefix string
		mod    int
	}{{"C-", ctrl}, {"M-", alt}, {"S-", shift}} {
		if after, ok := strings.CutPrefix(name, m.prefix); ok {
			name, mods = after, mods|m.mod
		}
	}
	if strings.Contains(shifted, name) {
		mods |= shift
	}
	if c, ok := map[string]string{"Enter": "\r", "Escape": "\x1b", "BSpace": "\x7f", "Space": " "}[name]; ok {
		name = c
	}
	b := name
	switch {
	case key == "Up", key == "Down", key == "BTab":
		b = "\x1b[" + map[string]string{"Up": "A", "Down": "B", "BTab": "Z"}[key]
	case key == "C-BSpace":
		b = "\b"
	case mode == 0:
		if mods&ctrl != 0 {
			b = string(name[0] & 0x1f)
		}
		if mods&alt != 0 {
			b = "\x1b" + b
		}
	case mods != 0:
		b = fmt.Sprintf("\x1b[27;%d;%d~", mods+1, name[0])
	}
	var hex []string
	for _, c := range []byte(b) {
		hex = append(hex, fmt.Sprintf("%02x", c))
	}
	return hex
}

// pressXterm presses keys, each as tmux names it, in the terminal that shows
// the window, as xterm sends them in mode.
func pressXterm(user tmuxServer, mode int, keys ...string) {
	for _, k := range keys {
		user.run(append([]string{"send-keys", "-t", userPane, "-H"}, xterm(mode, k)...)...)
	}
}

// rawAgent makes the stand-in agent ask for extended keys in mode 1 of
// modifyOtherKeys, as Claude Code and opencode ask for them, and then record
// every byte it reads, unchanged, in its file of records; raw returns them.
func rawAgent(t *testing.T, a fakeAgent) {
	t.Helper()
	stty, err := exec.LookPath("stty")
	if err != nil {
		t.Fatalf("this test needs stty on PATH: %v", err)
	}
	script := "printf '\\033[>4;1m'\n" + stty + " raw -echo\nexec cat > \"" + a.records + "/$$.raw\"\n"
	if err := os.WriteFile(filepath.Join(a.records, "start.sh"), []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
}

// rawIs waits until the stand-in of process pid has read exactly want. With
// "" it waits until the stand-in reads bytes as they come: its terminal turns
// an enter before that into a line feed (issue #159).
func rawIs(t *testing.T, a fakeAgent, pid, want string) {
	t.Helper()
	waitUntil(t, fmt.Sprintf("the agent read %q", want), func() (bool, string) {
		b, err := os.ReadFile(filepath.Join(a.records, pid+".raw"))
		return err == nil && string(b) == want, fmt.Sprintf("%q %v", b, err)
	})
}

// An agent that asked for extended keys receives shift-enter and ctrl-enter
// told apart from enter from tmux 3.5a on, and enter, ctrl-j, alt-enter and
// esc as those keys; with an older tmux, or from a terminal that sends
// shift-enter as enter, it receives enter as before; alt-g and alt-w still
// move the focus and reach no agent; aphelion's tmux never asks for the
// kitty keyboard protocol (requirements "The window passes on keys in their
// long form", scenarios "shift-enter in an agent", "ctrl-enter in an agent",
// "An older tmux", "A terminal that cannot send the key" and "No kitty
// protocol", and "Other
// keys arrive as before", scenarios "aphelion's keys in an agent that asked"
// and "The agent's own keys"; tasks 2.2, 2.4, 2.5, 3.1 and 3.3).
func TestExtendedKeysInAgent(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	a := withStandIn(t, e)
	rawAgent(t, a)
	sent := recordTerminal(t, e)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, listShown)
	mode := terminalMode(t, tmux, sent)
	pid := startAgentIn(t, a, user, priv, e.folder(t, "app"))
	rawIs(t, a, pid, "")

	got, want := "", map[int][]string{
		0: {"\r", "\r", "\r", "\n", "\x1b\r", "\x1b"},
		2: {"\x1b[27;2;13~", "\x1b[27;5;13~", "\r", "\n", "\x1b\r", "\x1b"},
	}[mode]
	for i, k := range []string{"S-Enter", "C-Enter", "Enter", "C-j", "M-Enter", "Escape"} {
		pressXterm(user, mode, k)
		got += want[i]
		rawIs(t, a, pid, got)
	}
	if mode == 2 {
		// A terminal that sends shift-enter as enter, as GNOME Terminal does.
		pressXterm(user, 0, "S-Enter")
		got += "\r"
		rawIs(t, a, pid, got)
	}

	pressXterm(user, mode, "M-g")
	focusIs(t, priv, "1")
	pressXterm(user, mode, "M-g")
	focusIs(t, priv, "2")
	pressXterm(user, mode, "M-w")
	focusIs(t, priv, "0")
	pressXterm(user, mode, "M-g")
	focusIs(t, priv, "2")
	pressXterm(user, mode, "Enter")
	rawIs(t, a, pid, got+"\r")
	noWrongRequests(t, tmux, sent())
}

// shift-enter in the list opens the selected session's code, as enter does,
// from a terminal that sends it in its long form, with every tmux
// (requirement "Other keys arrive as before", scenario "shift-enter in the
// list"; task 3.2).
func TestShiftEnterInList(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	sent := recordTerminal(t, e)
	serveHub(t, e, codeSession(t, "a", "session-a", e.folder(t, "a")))
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	mode := terminalMode(t, tmux, sent)
	codeAfter(t, e, priv, func() { pressXterm(user, mode, "S-Enter") })
	noWrongRequests(t, tmux, sent())
}

// Each key does in the folder question what it does with a tmux that passes
// no key on in its long form, from a terminal like xterm, with every tmux:
// the keys that delete, move and type do so, shift-tab, ctrl-i, ctrl-j and
// ctrl-space leave the line alone, ctrl-m is enter and ctrl-[ is esc
// (requirement "Other keys arrive as before"; draft ADR 0059).
func TestFolderKeysFromXterm(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	withStandIn(t, e)
	sent := recordTerminal(t, e)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, listShown)
	mode := terminalMode(t, tmux, sent)
	press := func(keys ...string) { pressXterm(user, mode, keys...) }

	press("a")
	folderQuestion(t, priv)
	for _, k := range []struct{ key, want string }{ // what the line reads after ab cd, key and z
		{"S-BSpace", "ab cz"},
		{"C-BSpace", "ab cz"},
		{"M-BSpace", "ab z"},
		{"C-h", "ab cz"},
		{"C-w", "ab z"},
		{"C-A", "zab cd"},
		{"M-b", "ab zcd"},
		{"S-Space", "ab cd z"},
		{"BTab", "ab cdz"},
		{"C-i", "ab cdz"},
		{"C-j", "ab cdz"},
		{"C-Space", "ab cdz"},
		{"A", "ab cdAz"},
		{"~", "ab cd~z"},
		{"_", "ab cd_z"},
		{"?", "ab cd?z"},
		{":", "ab cd:z"},
		{"é", "ab cdéz"},
		{"É", "ab cdÉz"},
	} {
		press("C-e", "C-u", "a", "b", "Space", "c", "d", k.key, "z")
		waitUntil(t, k.key+" in the folder question", func() (bool, string) {
			out, _ := priv.try("capture-pane", "-p", "-t", listPane)
			return slices.ContainsFunc(strings.Split(out, "\n"), func(l string) bool { return strings.TrimSpace(untab(l)) == k.want }), out
		})
	}
	press("C-m")
	waitUntil(t, "ctrl-m checks the folder", func() (bool, string) { return showsWrapped(priv, "A folder starts with") })
	press("C-[")
	waitUntil(t, "ctrl-[ closes the folder question", func() (bool, string) { ok, out := showsWrapped(priv, "Start an agent in"); return !ok, out })
	noWrongRequests(t, tmux, sent())
}

// userExtendedKeys are the two settings of the user's own tmux under "Inside
// your own tmux" in docs/tui.md: extended keys on, and every terminal taken
// to have them.
const userExtendedKeys = "set-option -s extended-keys on\nset-option -as terminal-features '*:extkeys'\n"

// Inside the user's tmux, set up as the documentation says, an agent that
// asked receives shift-enter and ctrl-enter told apart from enter
// (requirement "The window passes on keys in their long form", scenario
// "Inside the user's tmux"; task 2.3). The keys go to the user's tmux by
// their names, as from a terminal that sends them in their long form.
func TestExtendedKeysInsideUserTmux(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	if !extendedKeys(t, tmux) {
		t.Skip("skipped: aphelion's tmux passes extended keys on from tmux 3.5a on, and the user's tmux 3.2a to 3.4 with extended-keys on drops ctrl-enter for aphelion's older tmux, which does not ask for it (draft ADR 0059)")
	}
	e := newWindowEnv(t)
	a := withStandIn(t, e)
	rawAgent(t, a)
	e.write(t, filepath.Join("home", ".tmux.conf"), userExtendedKeys, 0o600)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, listShown)
	pid := startAgentIn(t, a, user, priv, e.folder(t, "app"))
	rawIs(t, a, pid, "")
	typeKeys(user, "S-Enter")
	rawIs(t, a, pid, "\x1b[27;2;13~")
	typeKeys(user, "C-Enter")
	rawIs(t, a, pid, "\x1b[27;2;13~\x1b[27;5;13~")
}

// In Neovim's insert mode ctrl-j and enter each begin a new line and esc
// leaves insert mode, from a terminal like xterm (requirement "Other keys
// arrive as before", scenario "Neovim's keys"; task 3.4).
func TestNeovimKeysFromXterm(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	sent := recordTerminal(t, e)
	serveHub(t, e, codeSession(t, "a", "session-a", e.folder(t, "a")))
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	mode := terminalMode(t, tmux, sent)
	sock := openCode(t, e, priv)
	keysMapped(t, e, sock)
	pressXterm(user, mode, "i", "x", "C-j", "y", "Enter", "z", "Escape")
	exprIs(t, e, sock, "mode()", "n")
	exprIs(t, e, sock, "join(getline(1, '$'), '|')", "x|y|z")
	noWrongRequests(t, tmux, sent())
}

// hexA and hexB are the session ids a and b as the code's pane option holds
// them, in hex.
const hexA, hexB = "61", "62"

// codeOf waits until the code beside the list is that of the session whose
// id is id in hex, with no agent.
func codeOf(t *testing.T, priv tmuxServer, id string) {
	t.Helper()
	waitUntil(t, "the code of "+id+" beside the list", func() (bool, string) {
		out, _ := priv.try("display-message", "-p", "-t", codePane, "#{window_panes} #{@aphelion_session}")
		return out == "2 "+id, out
	})
}

// Every key of internal/window/keys.go does in the list, in Neovim and in an
// agent that asked for extended keys what it did before, from a terminal
// like xterm in the mode that aphelion's tmux asked it for, and esc and
// enter too; the agent receives none of aphelion's keys (requirement "Other
// keys arrive as before", scenarios "aphelion's keys in an agent that
// asked" and "The oldest and the newest tmux"; task 3.1).
func TestKeysFromXterm(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	a := withStandIn(t, e)
	rawAgent(t, a)
	sent := recordTerminal(t, e)
	serveHub(t, e, codeSession(t, "a", "session-a", e.folder(t, "a")), codeSession(t, "b", "session-b", e.folder(t, "b")))
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	waitUntil(t, "the list shows session-b", priv.listShows("session-b"))
	mode := terminalMode(t, tmux, sent)
	press := func(keys ...string) { pressXterm(user, mode, keys...) }

	press("?")
	waitUntil(t, "the key help", priv.listShows(helpShown))
	press("?")
	waitUntil(t, "the key help closed", func() (bool, string) { ok, out := priv.listShows(helpShown)(); return !ok, out })

	// enter opens the first session's code; j, k, ↓ and ↑ select another.
	press("Enter")
	var first string
	waitUntil(t, "code beside the list", func() (bool, string) {
		out, _ := priv.try("display-message", "-p", "-t", codePane, "#{window_panes} #{@aphelion_session}")
		panes, id, _ := strings.Cut(out, " ")
		first = id
		return panes == "2" && id != "", out
	})
	other := map[string]string{hexA: hexB, hexB: hexA}[first]
	sock := codeSocket(e, priv)
	keysMapped(t, e, sock)
	for _, k := range []struct{ key, id string }{{"j", other}, {"k", first}, {"Down", other}, {"Up", first}} {
		press("M-w")
		focusIs(t, priv, "0")
		press(k.key, "Enter")
		codeOf(t, priv, k.id)
	}

	// ctrl-h in Neovim's normal mode goes to the list, ctrl-l back, alt-w to
	// the list from the code, alt-s fills the window and back, alt-n says
	// that nobody waits.
	focusIs(t, priv, "1")
	keysMapped(t, e, codeSocket(e, priv))
	press("C-h")
	focusIs(t, priv, "0")
	press("C-l")
	focusIs(t, priv, "1")
	press("M-s")
	zoomedIs(t, priv, true)
	press("M-s")
	zoomedIs(t, priv, false)
	press("M-w")
	focusIs(t, priv, "0")
	press("M-n")
	lastLineShows(t, user, "No session waits.")

	// a asks for a folder, esc cancels; a again, and enter starts the agent.
	press("a")
	folderQuestion(t, priv)
	press("Escape")
	waitUntil(t, "the folder question closed", func() (bool, string) { ok, out := showsWrapped(priv, "Start an agent in"); return !ok, out })
	before := len(a.started(t))
	press("a")
	folderQuestion(t, priv)
	press("C-u")
	typeKeys(user, "-l", e.folder(t, "app"))
	press("Enter")
	pid := agentStarted(t, a, priv, before)
	rawIs(t, a, pid, "")

	// In the agent: alt-g to the code and back, alt-w to the list and alt-g
	// to the agent, alt-s, alt-n; the agent receives only the enter after.
	press("M-g")
	focusIs(t, priv, "1")
	press("M-g")
	focusIs(t, priv, "2")
	press("M-w")
	focusIs(t, priv, "0")
	press("M-g")
	focusIs(t, priv, "2")
	press("M-s")
	zoomedIs(t, priv, true)
	press("M-s")
	zoomedIs(t, priv, false)
	press("M-n")
	lastLineShows(t, user, "No session waits.")
	press("Enter")
	rawIs(t, a, pid, "\r")

	// q and ctrl-c ask whether to quit, and esc stays.
	press("M-w")
	focusIs(t, priv, "0")
	for _, k := range []string{"q", "C-c"} {
		press(k)
		keyLineIs(t, user, quitKeys)
		press("Escape")
		keyLineIs(t, user, listKeys)
	}
	noWrongRequests(t, tmux, sent())
}
