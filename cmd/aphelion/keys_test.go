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

	"github.com/aphelion-labs/aphelion/internal/window"
)

// userPane is the pane of the user's tmux that shows the window.
const userPane = "user:0.0"

// The key line's texts with the focus in the list, the code and an agent,
// with code and an agent shown, with one of them, or with the list alone, in
// the owner's words of issue #10, and while a question is shown (change 10,
// task 4.5; draft ADR 0054), with no step left for alt-z (change 81, task
// 9.1).
const (
	listKeys       = "enter open · a new · d changes · ctrl-v beside · ctrl-l code · ? keys · q quit · alt: g agent n next s full"
	listKeys80     = "enter open · a new · d changes · ? keys · q quit · alt: g agent n next s full" // at 80 columns
	listCodeKeys   = "enter open · a new · d changes · ctrl-v beside · ctrl-l code · ? keys · q quit · alt: n next s full"
	listAloneKeys  = "enter open · a new · d changes · ? keys · q quit · alt: n next"
	listEmptyKeys  = "a new · ? keys · q quit · alt: n next" // with no session in the list
	codeKeys       = "ctrl-h ctrl-l splits, list · alt: w list g agent n next s full x hide"
	codeAloneKeys  = "ctrl-h ctrl-l splits, list · alt: w list n next s full x hide"
	agentKeys      = "alt: w list g code n next s full x hide"
	agentAloneKeys = "alt: w list n next s full x hide"
	quitKeys       = "y quit · any other key stay"
	folderKeys     = "enter start · esc cancel"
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
	exprIs(t, e, sock, "get(maparg('<C-h>', 'n', 0, 1), 'desc', '')", "splits, list")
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
// ctrl-l goes back to the code and through the splits, and stays in the
// rightmost split; in insert mode ctrl-h stays with Neovim and runs the
// user's own mapping, which aphelion's replaced only in normal mode
// (requirements "ctrl-h and ctrl-l in Neovim go through its splits first",
// scenarios "Neovim's splits first" and "Insert mode", and "ctrl-l moves
// from the list to the code", scenario "From the list to the code"; task
// 4.2).
func TestCtrlHCtrlL(t *testing.T) {
	t.Parallel()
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
	// In the rightmost split ctrl-l is Neovim's own: once the command typed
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

// userConfigCtrlL maps ctrl-l in normal mode in the test's Neovim
// configuration by the name of its folder, as a user's own configuration
// may: in lua to a Lua function that counts its presses in g:user_cl, in
// noremap to x without remapping x, which is mapped to set g:user_x, in
// remap to a <Plug> mapping that sets g:user_plug, in recursive to ctrl-l
// itself and that mapping, in expr to a Vim expression with special keys,
// and in nowait to run at once though a longer mapping starts with ctrl-l,
// for which Neovim would wait without end. In plain it leaves Neovim's
// default mapping.
const userConfigCtrlL = `local folder = vim.fn.fnamemodify(vim.fn.getcwd(), ':t')
if folder == 'lua' then
  vim.keymap.set('n', '<C-l>', function() vim.g.user_cl = (vim.g.user_cl or 0) + 1 end)
elseif folder == 'noremap' then
  vim.cmd('nmap x <Cmd>let g:user_x = 1<CR>')
  vim.cmd('nnoremap <C-l> x')
elseif folder == 'remap' then
  vim.cmd('nnoremap <Plug>(user-cl) <Cmd>let g:user_plug = 1<CR>')
  vim.cmd('nmap <C-l> <Plug>(user-cl)')
elseif folder == 'recursive' then
  vim.cmd('nnoremap <Plug>(user-cl) <Cmd>let g:user_plug = 1<CR>')
  vim.cmd('nmap <C-l> <C-l><Plug>(user-cl)')
elseif folder == 'expr' then
  vim.cmd("nnoremap <expr> <C-l> v:count < 1 ? '<Cmd>let g:user_expr = 1<CR>' : '<C-L>'")
elseif folder == 'nowait' then
  vim.cmd('nunmap <C-l>')
  vim.cmd('nnoremap <C-l>x x')
  vim.cmd('nnoremap <nowait> <C-l> <Cmd>let g:user_nowait = 1<CR>')
  vim.o.timeout = false
end
`

// In Neovim's rightmost split ctrl-l does what it does without aphelion:
// with one split and no mapping of the user's, Neovim's default clears the
// search highlighting, the focus stays in the code and the panes do not
// change; the user's own mapping runs, a Lua function, one that does not
// remap, one that does, one that starts with ctrl-l, one that is an
// expression and one that does not wait for a longer one, which
// TestCtrlLAsWithoutAphelion compares, with every other kind, with a Neovim
// without aphelion; with a split on the right ctrl-l moves there and the
// user's mapping does not run (requirements "ctrl-l in Neovim's rightmost
// split works as without aphelion" and "ctrl-h and ctrl-l in Neovim go through
// its splits first", scenario "A split on the right"; task 3.1 of change 138).
func TestCtrlLRightmost(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	e.nvimInit = userConfigCtrlL
	serveHub(t, e,
		codeSession(t, "a", "session-a", e.folder(t, "plain")), codeSession(t, "b", "session-b", e.folder(t, "lua")),
		codeSession(t, "c", "session-c", e.folder(t, "noremap")), codeSession(t, "d", "session-d", e.folder(t, "remap")),
		codeSession(t, "e", "session-e", e.folder(t, "recursive")), codeSession(t, "f", "session-f", e.folder(t, "expr")),
		codeSession(t, "g", "session-g", e.folder(t, "nowait")))
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	panes := func() string {
		return priv.run("list-panes", "-t", "aphelion:0", "-F", "#{pane_index} #{pane_width}x#{pane_height}")
	}
	next := func() string {
		t.Helper()
		priv.run("send-keys", "-t", listPane, "j")
		sock := openCode(t, e, priv)
		keysMapped(t, e, sock)
		return sock
	}

	sock := openCode(t, e, priv)
	keysMapped(t, e, sock)
	before := panes()
	mustExpr(t, e, sock, "setline(1, 'foo bar foo')")
	typeKeys(user, "/foo", "Enter")
	exprIs(t, e, sock, "v:hlsearch", "1")
	typeKeys(user, "C-l")
	exprIs(t, e, sock, "v:hlsearch", "0")
	focusIs(t, priv, "1")
	if got := panes(); got != before {
		t.Errorf("after ctrl-l the panes are\n%s\nwant\n%s", got, before)
	}

	sock = next()
	typeKeys(user, "C-l")
	exprIs(t, e, sock, "get(g:, 'user_cl', 0)", "1")
	focusIs(t, priv, "1")
	mustExpr(t, e, sock, "execute('vsplit')")
	exprIs(t, e, sock, "winnr()", "1")
	typeKeys(user, "C-l")
	exprIs(t, e, sock, "winnr()", "2")
	if got := mustExpr(t, e, sock, "get(g:, 'user_cl', 0)"); got != "1" {
		t.Errorf("ctrl-l to the split on the right ran the user's mapping: %s presses", got)
	}

	sock = next()
	mustExpr(t, e, sock, "setline(1, 'abc')")
	typeKeys(user, "C-l")
	exprIs(t, e, sock, "getline(1)", "bc")
	if got := mustExpr(t, e, sock, "get(g:, 'user_x', 0)"); got != "0" {
		t.Error("the user's nnoremap of ctrl-l was remapped")
	}

	sock = next()
	typeKeys(user, "C-l")
	exprIs(t, e, sock, "get(g:, 'user_plug', 0)", "1")
	focusIs(t, priv, "1")

	for _, v := range []string{"user_plug", "user_expr", "user_nowait"} {
		sock = next()
		typeKeys(user, "C-l")
		exprIs(t, e, sock, "get(g:, '"+v+"', 0)", "1")
		focusIs(t, priv, "1")
	}
}

// alt-s fills the window with the pane with the focus, from the list and
// from Neovim in insert mode, and alt-s again brings the window back as it
// was; ctrl-h in Neovim's leftmost split leaves full screen for the list
// (requirement "alt-s is full screen and back", scenarios "Full screen and
// back" and "Leaving full screen by moving"; task 4.3).
func TestFullScreen(t *testing.T) {
	t.Parallel()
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
	// the widths when it takes the new size, before it draws itself across
	// the whole window.
	whole, err := strconv.Atoi(priv.format(listPane, "#{window_width}"))
	if err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "the list draws itself across the window", drawnAcross(priv, listPane, whole))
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
	t.Parallel()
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
// back"; ADR 0023, "Server").
func TestEscapeThenS(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	// The window's tmux is what this test checks: held longer than the time
	// between the keys, Esc and s become alt-s, full screen and no s. Neovim
	// also takes Esc and a key within 'ttimeoutlen' for an alt key, and on a
	// busy machine the two keys reach it closer together than they were
	// typed, so its own wait is off here (issue #159). An alt-s that the
	// window's tmux passed on would still reach it as one key.
	e.nvimInit = "vim.o.ttimeoutlen = 0\n"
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

// The key line names the keys that do something in the pane with the focus,
// also in full screen, and loses whole items on a narrow window: with the list
// alone, without alt-g, alt-s and ctrl-l, and beside the code of a session
// started elsewhere without alt-g (requirements "One line shows aphelion's
// keys", scenario "In full screen", "The key line names the keys of the pane
// with the focus", scenarios "The list alone", "Focus in the list beside
// code", "Focus in the code without an agent" and "80 columns"; task 4.4 of
// change 79, task 4.5 of change 10, task 6.1 of change 125).
func TestKeyLine(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	serveHub(t, e, codeSession(t, "a", "session-a", e.folder(t, "a")))
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	keyLineIs(t, user, listAloneKeys)
	sock := openCode(t, e, priv)
	keyLineIs(t, user, codeAloneKeys)
	keysMapped(t, e, sock)
	typeKeys(user, "M-s")
	zoomedIs(t, priv, true)
	keyLineIs(t, user, codeAloneKeys)
	typeKeys(user, "C-h")
	keyLineIs(t, user, listCodeKeys)

	// At the smallest width of requirement "On a narrow terminal the details
	// go below the list" the code's line is whole, and the list's without
	// ctrl-l code (scenario "80 columns").
	const smallest = 80
	listAt80 := window.KeyLineIn(window.Keys, func(k window.Key) window.Does { return k.List }, window.Beside{Code: true}, smallest)
	user.run("resize-window", "-t", "user", "-x", strconv.Itoa(smallest))
	keyLineIs(t, user, listAt80)
	typeKeys(user, "C-l")
	keyLineIs(t, user, codeAloneKeys)
	typeKeys(user, "M-w")
	keyLineIs(t, user, listAt80)

	keysAndWords(t, user, priv)

	// Narrower, whole items leave the line (TestKeyLineByWidth).
	const narrow = 40
	keyLineFits(t, user, narrow, window.KeyLineIn(window.Keys, func(k window.Key) window.Does { return k.List }, window.Beside{Code: true}, narrow))
}

// keysAndWords checks that the list's key line draws its keys bold in the
// scheme's blue, Moonfly's or GitHub Light's, on the bar surface, and their
// words in soft text and not bold (window-look requirement "The key line
// tells keys and words apart", scenario "Keys and words").
func keysAndWords(t *testing.T, user, priv tmuxServer) {
	t.Helper()
	if got := priv.run("show-options", "-gv", "@aphelion_key_style"); got != "fg=#80a0ff,bg=#2e2e2e,bold" && got != githubLightKeys {
		t.Errorf("the key line's keys are drawn %q, want bold in the scheme's blue", got)
	}
	if got := priv.run("show-options", "-gv", "@aphelion_word_style"); got != "fg=#b2b2b2,bg=#2e2e2e" && got != "fg=#454c54,bg=#d1d9e0" {
		t.Errorf("the key line's words are drawn %q, want the scheme's soft text", got)
	}
	shown := keyLineLooks(user)
	key, word := shown["enter"], shown["open"]
	if !key.bold || key.fg == "" || word.bold || word.fg == "" || word.fg == key.fg {
		t.Errorf("enter is drawn %+v and open %+v, want enter bold in a colour and open not bold in another", key, word)
	}
	for _, k := range []string{"a", "?", "q"} {
		if shown[k] != key {
			t.Errorf("%s is drawn %+v, want %+v as enter", k, shown[k], key)
		}
	}
	for _, w := range []string{"new", "keys", "quit"} {
		if shown[w] != word {
			t.Errorf("%s is drawn %+v, want %+v as open", w, shown[w], word)
		}
	}
}

// cellLook is how the terminal draws a word: its text colour, as the SGR
// parameters that set it, "" for the default, and whether it is bold.
type cellLook struct {
	fg   string
	bold bool
}

// keyLineLooks is how the terminal draws each word of the key line, by the
// first character of its first time there.
func keyLineLooks(user tmuxServer) map[string]cellLook {
	lines := strings.Split(user.run("capture-pane", "-p", "-e", "-t", userPane), "\n")
	l := lines[len(lines)-1]
	out := map[string]cellLook{}
	var now, first cellLook // now, and how the word's first character is drawn
	word := ""
	end := func() {
		if _, ok := out[word]; word != "" && !ok {
			out[word] = first
		}
		word = ""
	}
	seqs := anySGR.FindAllStringSubmatchIndex(l, -1)
	at := 0
	for i := 0; i <= len(seqs); i++ {
		next := len(l)
		if i < len(seqs) {
			next = seqs[i][0]
		}
		for _, r := range l[at:next] {
			switch {
			case r == ' ':
				end()
			case word == "":
				word, first = string(r), now
			default:
				word += string(r)
			}
		}
		if i < len(seqs) {
			params := l[seqs[i][2]:seqs[i][3]]
			now.fg, _ = sgrColours(params, now.fg, "")
			now.bold = sgrBold(params, now.bold)
			at = seqs[i][1]
		}
	}
	end()
	return out
}

// sgrBold is whether text is bold after the SGR parameters params, from bold
// before them.
func sgrBold(params string, bold bool) bool {
	ps := strings.Split(params, ";")
	for i := 0; i < len(ps); i++ {
		switch ps[i] {
		case "", "0", "22":
			bold = false
		case "1":
			bold = true
		case "38", "48":
			if i+1 < len(ps) && ps[i+1] == "2" {
				i += 4 // 38;2;r;g;b
			} else {
				i += 2 // 38;5;n
			}
		}
	}
	return bold
}

// colourSGR matches an escape sequence that sets a colour: SGR 30 to 38,
// 40 to 48, 90 to 97 or 100 to 107, alone or among other parameters.
var colourSGR = regexp.MustCompile(`\x1b\[([0-9;]*;)?(3[0-8]|4[0-8]|9[0-7]|10[0-7])(;[0-9;]*)?m`)

// With NO_COLOR=1 the window, the list and the code beside it, the lines
// between them and the key line, holds no colour, tmux's line stands between
// the list and the code, and the key line shows where the focus is
// (window-look requirements "Without colour the icons and words carry
// everything" and "The area with the focus is marked",
// scenario "No colour"). The test's Neovim draws without colour, as the
// user's own Neovim may draw with it. The terminal reports its colours, by
// which a scheme would be chosen.
func TestNoColour(t *testing.T) {
	t.Parallel()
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
	keyLineIs(t, user, codeAloneKeys)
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
	keyLineIs(t, user, listCodeKeys)
	if got := user.run("capture-pane", "-p", "-e", "-t", userPane); colourSGR.MatchString(got) {
		t.Errorf("with NO_COLOR the window holds %q:\n%q", colourSGR.FindString(got), got)
	}
	// Bold stays: the key line's keys are bold, their words not.
	if shown := keyLineLooks(user); !shown["enter"].bold || shown["open"].bold {
		t.Errorf("with NO_COLOR enter is drawn %+v and open %+v, want only enter bold", shown["enter"], shown["open"])
	}
}

// While the list asks a question, the key line names the question's keys
// and none of the list's, and the list's own again once it closes
// (requirement "One line shows aphelion's keys", scenario "A question";
// window-look requirement "The key line tells keys and words apart",
// scenarios "The quit question" and "The folder question"; task 6.1 of
// change 125).
func TestQuestionKeyLine(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	serveHub(t, e, codeSession(t, "a", "session-a", e.folder(t, "a")))
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	openCode(t, e, priv)
	typeKeys(user, "M-w")
	keyLineIs(t, user, listCodeKeys)
	typeKeys(user, "q")
	keyLineIs(t, user, quitKeys)
	typeKeys(user, "n")
	keyLineIs(t, user, listCodeKeys)
	typeKeys(user, "a")
	folderQuestion(t, priv)
	keyLineIs(t, user, folderKeys)
	typeKeys(user, "Escape")
	keyLineIs(t, user, listCodeKeys)
}

// The line above the code shows the session's name, cut with … when it does
// not fit (requirement "The code's title names its session", scenario
// "Title"; task 4.5). Up to 3.5a, tmux draws two cells of the line between
// the panes after the title, from 3.6 on none (screen_redraw_make_pane_status
// in screen-redraw.c), so the line may go on after the ….
func TestCodeTitle(t *testing.T) {
	t.Parallel()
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
		return strings.HasSuffix(strings.TrimRight(got, " ─"), "…") && strings.Contains(got, "9-xxx") && !strings.Contains(got, long), got
	})
}

// A copy that a program in the window makes with OSC 52 reaches the
// terminal that shows the window: here the user's tmux, which takes it as a
// paste buffer (requirement "A copy in the window reaches the terminal",
// scenario "Copy from Neovim"; task 4.6). The sequence is written to the
// terminal of the code's pane, where Neovim writes.
func TestCopyReachesTerminal(t *testing.T) {
	t.Parallel()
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
