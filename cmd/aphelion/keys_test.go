package main

// Tests of the keys, the key line and the focus of aphelion's window (issue
// #79, group 4 of tasks.md), each on tmux servers of its own with a real
// Neovim. Keys that tmux or Neovim must see as the user types them go to
// the user's tmux, whose pane runs the window's client; send-keys straight
// to a pane of aphelion's server would pass tmux's own key bindings by.

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
)

// userPane is the pane of the user's tmux that shows the window.
const userPane = "user:0.0"

// The key line's texts with the focus in the list, the code and an agent, in
// the owner's words of issue #10 (change 10, task 4.5).
const (
	listKeys  = "enter open · a new · ctrl-l code · ? keys · q quit · alt: g agent n next s full"
	codeKeys  = "ctrl-h ctrl-l splits and list (normal mode) · alt: w list g agent n next s full"
	agentKeys = "alt: w list g code n next s full"
)

// userConfigCtrlH maps ctrl-h in normal and insert mode in the test's
// Neovim configuration, as a user's own configuration may, and counts its
// presses in g:user_ch.
const userConfigCtrlH = "vim.keymap.set({'n', 'i'}, '<C-h>', function() vim.g.user_ch = (vim.g.user_ch or 0) + 1 end)\n"

// typeKeys types keys in the terminal that shows the window.
func typeKeys(user tmuxServer, keys ...string) {
	user.run(append([]string{"send-keys", "-t", userPane}, keys...)...)
}

// focusIs waits until the pane of index i of the window's first window, 0
// the list and 1 the code, has the focus.
func focusIs(t *testing.T, priv tmuxServer, i string) {
	t.Helper()
	waitUntil(t, "the focus in pane "+i, func() (bool, string) {
		out, _ := priv.try("display-message", "-p", "-t", "aphelion:0", "#{pane_index}")
		return out == i, out
	})
}

// zoomedIs waits until one pane fills the window, or until none does.
func zoomedIs(t *testing.T, priv tmuxServer, zoomed bool) {
	t.Helper()
	want := map[bool]string{false: "0", true: "1"}[zoomed]
	waitUntil(t, "full screen "+want, func() (bool, string) {
		out, _ := priv.try("display-message", "-p", "-t", "aphelion:0", "#{window_zoomed_flag}")
		return out == want, out
	})
}

// exprIs waits until the Vim expression expr is want in the Neovim on sock.
func exprIs(t *testing.T, e *windowEnv, sock, expr, want string) {
	t.Helper()
	waitUntil(t, expr+" is "+want, func() (bool, string) {
		out, err := nvimExpr(e, sock, expr)
		return err == nil && out == want, out
	})
}

// keysMapped waits until aphelion's mapping of ctrl-h is in place, which
// Neovim makes once the user's configuration has loaded.
func keysMapped(t *testing.T, e *windowEnv, sock string) {
	t.Helper()
	exprIs(t, e, sock, "get(maparg('<C-h>', 'n', 0, 1), 'desc', '')", "splits and list (normal mode)")
}

// lastLine is the last line of the window, the key line, as the user's
// terminal shows it.
func lastLine(user tmuxServer) string {
	lines := strings.Split(user.run("capture-pane", "-p", "-t", userPane), "\n")
	return lines[len(lines)-1]
}

// keyLineIs waits until the key line reads want after one space.
func keyLineIs(t *testing.T, user tmuxServer, want string) {
	t.Helper()
	waitUntil(t, "the key line reads "+want, func() (bool, string) {
		l := lastLine(user)
		return strings.TrimRight(l, " ") == " "+want, l
	})
}

// In normal mode ctrl-h goes through Neovim's splits and then to the list,
// ctrl-l goes back to the code and through the splits, and does nothing in
// the rightmost split; in insert mode ctrl-h stays with Neovim and runs the
// user's own mapping, which aphelion's replaced only in normal mode
// (requirements "ctrl-h and ctrl-l in Neovim go through its splits first",
// scenarios "Neovim's splits first" and "Insert mode", and "ctrl-l moves
// from the list to the code", scenario "From the list to the code"; task
// 4.2).
func TestCtrlHCtrlL(t *testing.T) {
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	e.nvimInit = userConfigCtrlH
	serveHub(t, e, codeSession(t, "a", "session-a", e.folder(t, "a")))
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	sock := openCode(t, e, priv)
	keysMapped(t, e, sock)
	mustExpr(t, e, sock, "execute('rightbelow vsplit')")
	exprIs(t, e, sock, "winnr()", "2")

	typeKeys(user, "C-h")
	exprIs(t, e, sock, "winnr()", "1")
	focusIs(t, priv, "1")
	typeKeys(user, "C-h")
	focusIs(t, priv, "0")

	typeKeys(user, "C-l")
	focusIs(t, priv, "1")
	typeKeys(user, "C-l")
	exprIs(t, e, sock, "winnr()", "2")
	// In the rightmost split ctrl-l does nothing: once the command typed
	// after it ran, Neovim took ctrl-l, and the focus and the split stay.
	typeKeys(user, "C-l", ":let g:after = 1", "Enter")
	exprIs(t, e, sock, "get(g:, 'after', 0)", "1")
	if got := mustExpr(t, e, sock, "winnr()"); got != "2" {
		t.Errorf("ctrl-l in the rightmost split moved to split %s", got)
	}
	focusIs(t, priv, "1")
	if got := mustExpr(t, e, sock, "get(g:, 'user_ch', 0)"); got != "0" {
		t.Errorf("ctrl-h in normal mode ran the user's mapping %s times", got)
	}

	typeKeys(user, "i", "C-h", "Escape")
	exprIs(t, e, sock, "get(g:, 'user_ch', 0)", "1")
	exprIs(t, e, sock, "mode()", "n")
	focusIs(t, priv, "1")
}

// alt-s fills the window with the pane with the focus, from the list and
// from Neovim in insert mode, and alt-s again brings the window back as it
// was; ctrl-h in Neovim's leftmost split leaves full screen for the list
// (requirement "alt-s is full screen and back", scenarios "Full screen and
// back" and "Leaving full screen by moving"; task 4.3).
func TestFullScreen(t *testing.T) {
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	serveHub(t, e, codeSession(t, "a", "session-a", e.folder(t, "a")))
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	sock := openCode(t, e, priv)
	keysMapped(t, e, sock)
	layout := priv.run("list-panes", "-t", "aphelion:0", "-F", "#{pane_index} #{pane_width}x#{pane_height}")
	fills := func(pane string) {
		t.Helper()
		zoomedIs(t, priv, true)
		if w, ww := priv.format(pane, "#{pane_width}"), priv.format(pane, "#{window_width}"); w != ww {
			t.Errorf("in full screen %s is %s columns of %s", pane, w, ww)
		}
	}
	back := func() {
		t.Helper()
		zoomedIs(t, priv, false)
		if got := priv.run("list-panes", "-t", "aphelion:0", "-F", "#{pane_index} #{pane_width}x#{pane_height}"); got != layout {
			t.Errorf("after full screen the panes are\n%s\nwant\n%s", got, layout)
		}
	}

	typeKeys(user, "i")
	exprIs(t, e, sock, "mode()", "i")
	typeKeys(user, "M-s")
	fills(codePane)
	if got := mustExpr(t, e, sock, "mode() .. getline(1)"); got != "i" {
		t.Errorf("alt-s reached Neovim: mode and first line %q", got)
	}
	typeKeys(user, "M-s")
	back()

	typeKeys(user, "Escape", "C-h")
	focusIs(t, priv, "0")
	typeKeys(user, "M-s")
	fills(listPane)
	// The list draws itself at the new size and keeps full screen: it sets
	// the widths when it takes the new size, before it draws the line under
	// its header across the whole window.
	whole, err := strconv.Atoi(priv.format(listPane, "#{window_width}"))
	if err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "the list draws itself across the window", priv.shows(listPane, strings.Repeat("─", whole)))
	fills(listPane)
	typeKeys(user, "M-s")
	back()

	typeKeys(user, "C-l")
	focusIs(t, priv, "1")
	typeKeys(user, "M-s")
	fills(codePane)
	typeKeys(user, "C-h")
	focusIs(t, priv, "0")
	zoomedIs(t, priv, false)
}

// alt-w right after typed text, all of it arriving at once as over a slow
// connection, goes to the list, and the text to Neovim (requirement "alt-w
// goes to the list from anywhere"): tmux would take keys less than a
// millisecond apart for pasted and pass alt-w on (assumePasteTime).
func TestAltKeyTogetherWithText(t *testing.T) {
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	serveHub(t, e, codeSession(t, "a", "session-a", e.folder(t, "a")))
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	sock := openCode(t, e, priv)
	keysMapped(t, e, sock)
	typeKeys(user, "i")
	exprIs(t, e, sock, "mode()", "i")
	typeKeys(user, "a", "b", "M-w")
	focusIs(t, priv, "0")
	exprIs(t, e, sock, "getline(1)", "ab")
}

// betweenKeys is the time between two keys of a fast typist: 120 words a
// minute, at five keys a word, are ten keys a second.
const betweenKeys = time.Second / 10

// Esc and then s, typed fast in insert mode, are two keys: Neovim leaves
// insert mode and s replaces a character, and the window does not go to
// full screen, which alt-s still does (requirement "alt-s is full screen and
// back"; draft ADR 0023, "Server").
func TestEscapeThenS(t *testing.T) {
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	// The terminal tells its colours when asked, as a user's does: until it
	// has, tmux 3.6 waits longer after Esc (tty_keys_next in tty-keys.c).
	e.write(t, filepath.Join("home", ".tmux.conf"), "set-option -g window-style fg=#ffffff,bg=#000000\n", 0o600)
	serveHub(t, e, codeSession(t, "a", "session-a", e.folder(t, "a")))
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	sock := openCode(t, e, priv)
	keysMapped(t, e, sock)
	typeKeys(user, "i", "ab")
	exprIs(t, e, sock, "getline(1)", "ab")
	typeKeys(user, "Escape")
	time.Sleep(betweenKeys)
	typeKeys(user, "s")
	typeKeys(user, "X")
	waitUntil(t, "Neovim takes the X typed last", func() (bool, string) {
		out, err := nvimExpr(e, sock, "getline(1)")
		return err == nil && strings.Contains(out, "X"), out
	})
	if got := mustExpr(t, e, sock, "getline(1)"); got != "aX" {
		t.Errorf("after ab, Esc, s and X the line is %q, want aX", got)
	}
	zoomedIs(t, priv, false)
	typeKeys(user, "M-s")
	zoomedIs(t, priv, true)
}

// The key line names the keys of the pane with the focus, also in full
// screen, and is cut with … on a narrow window; the line of the pane with
// the focus is teal (requirements "One line shows aphelion's keys",
// scenario "In full screen", "The key line names the keys of the pane with
// the focus", scenarios "Focus in the list", "Focus in the code" and "80
// columns", and "Colours follow the style guide", scenario "Teal marks the
// focus"; task 4.4 of change 79, task 4.5 of change 10).
func TestKeyLine(t *testing.T) {
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	serveHub(t, e, codeSession(t, "a", "session-a", e.folder(t, "a")))
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	keyLineIs(t, user, listKeys)
	sock := openCode(t, e, priv)
	keyLineIs(t, user, codeKeys)
	keysMapped(t, e, sock)
	typeKeys(user, "M-s")
	zoomedIs(t, priv, true)
	keyLineIs(t, user, codeKeys)
	typeKeys(user, "C-h")
	keyLineIs(t, user, listKeys)

	// At the smallest width of requirement "On a narrow terminal the details
	// go below the list" both long lines are whole (scenario "80 columns").
	const smallest = 80
	user.run("resize-window", "-t", "user", "-x", strconv.Itoa(smallest))
	keyLineIs(t, user, listKeys)
	typeKeys(user, "C-l")
	keyLineIs(t, user, codeKeys)
	typeKeys(user, "M-w")
	keyLineIs(t, user, listKeys)

	// The scheme's blue: Moonfly's or GitHub Light's, by the background.
	if got := priv.run("show-options", "-gv", "pane-active-border-style"); got != "fg=#80a0ff" && got != githubLightBlue {
		t.Errorf("the line of the pane with the focus is drawn %q, want the scheme's blue", got)
	}

	const narrow = 40
	user.run("resize-window", "-t", "user", "-x", strconv.Itoa(narrow))
	waitUntil(t, "the key line cut with …", func() (bool, string) {
		l := lastLine(user)
		shown, cut := strings.CutSuffix(l, "…")
		whole := " " + listKeys
		return cut && ansi.StringWidth(l) == narrow && strings.HasPrefix(whole, shown), l
	})
}

// colourSGR matches an escape sequence that sets a colour: SGR 30 to 38,
// 40 to 48, 90 to 97 or 100 to 107, alone or among other parameters.
var colourSGR = regexp.MustCompile(`\x1b\[([0-9;]*;)?(3[0-8]|4[0-8]|9[0-7]|10[0-7])(;[0-9;]*)?m`)

// With NO_COLOR=1 the window, the list and the code beside it, the lines
// between them and the key line, holds no colour, tmux's line stands between
// the list and the code, and the key line shows where the focus is
// (window-look requirements "Without colour the icons and words carry
// everything" and "The area with the focus is marked over its whole length",
// scenario "No colour"). The test's Neovim draws without colour, as the
// user's own Neovim may draw with it. The terminal reports its colours, by
// which a scheme would be chosen.
func TestNoColour(t *testing.T) {
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	e.write(t, filepath.Join("home", ".tmux.conf"), "set -g window-style "+darkStyle+"\n", 0o600)
	e.tuiEnv = []string{"NO_COLOR=1"}
	e.nvimInit = "vim.cmd('syntax off')\n" +
		"for _, g in ipairs(vim.fn.getcompletion('', 'highlight')) do vim.api.nvim_set_hl(0, g, {}) end\n"
	serveHub(t, e, codeSession(t, "a", "session-a", e.folder(t, "a")))
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	sock := openCode(t, e, priv)
	keysMapped(t, e, sock)
	keyLineIs(t, user, codeKeys)
	if got := user.run("capture-pane", "-p", "-e", "-t", userPane); colourSGR.MatchString(got) {
		t.Errorf("with NO_COLOR the window holds %q:\n%q", colourSGR.FindString(got), got)
	}
	// tmux's line stands between the list and the code, below the code's
	// title and above the key line (window-look requirement "Without colour
	// the icons and words carry everything").
	lines := strings.Split(user.run("capture-pane", "-p", "-t", userPane), "\n")
	for i, l := range lines[1 : len(lines)-1] {
		if !strings.Contains(l, "│") {
			t.Errorf("with NO_COLOR line %d has no line between the list and the code: %q", i, l)
		}
	}
	typeKeys(user, "C-h")
	keyLineIs(t, user, listKeys)
	if got := user.run("capture-pane", "-p", "-e", "-t", userPane); colourSGR.MatchString(got) {
		t.Errorf("with NO_COLOR the window holds %q:\n%q", colourSGR.FindString(got), got)
	}
}

// The line above the code shows the session's name, cut with … when it does
// not fit (requirement "The code's title names its session", scenario
// "Title"; task 4.5). Up to 3.5a, tmux draws two cells of the line between
// the panes after the title, from 3.6 on none (screen_redraw_make_pane_status
// in screen-redraw.c), so the line may go on after the ….
func TestCodeTitle(t *testing.T) {
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	long := "9-" + strings.Repeat("x", 100)
	serveHub(t, e, codeSession(t, "a", "9-tui-list", e.folder(t, "a")), codeSession(t, "b", long, e.folder(t, "b")))
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "9-tui-list")
	title := func() string {
		top, _, _ := strings.Cut(user.run("capture-pane", "-p", "-t", userPane), "\n")
		return strings.TrimRight(top, " ")
	}
	openCode(t, e, priv)
	waitUntil(t, "the title shows 9-tui-list", func() (bool, string) {
		return strings.Contains(title(), " 9-tui-list "), title()
	})
	priv.run("send-keys", "-t", listPane, "j")
	openCode(t, e, priv)
	waitUntil(t, "the long title is cut with …", func() (bool, string) {
		got := title()
		return strings.HasSuffix(strings.TrimRight(got, "─"), "…") && strings.Contains(got, "9-xxx") && !strings.Contains(got, long), got
	})
}

// A copy that a program in the window makes with OSC 52 reaches the
// terminal that shows the window: here the user's tmux, which takes it as a
// paste buffer (requirement "A copy in the window reaches the terminal",
// scenario "Copy from Neovim"; task 4.6). The sequence is written to the
// terminal of the code's pane, where Neovim writes.
func TestCopyReachesTerminal(t *testing.T) {
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	serveHub(t, e, codeSession(t, "a", "session-a", e.folder(t, "a")))
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	user.run("set-option", "-s", "set-clipboard", "on")
	openCode(t, e, priv)
	tty, err := os.OpenFile(priv.format(codePane, "#{pane_tty}"), os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tty.Close() }()
	if _, err := tty.WriteString("\x1b]52;c;aGVsbG8=\a"); err != nil { // "hello" in base64
		t.Fatal(err)
	}
	waitUntil(t, "the terminal receives the copy of hello", func() (bool, string) {
		out, _ := user.try("show-buffer")
		return out == "hello", out
	})
}
