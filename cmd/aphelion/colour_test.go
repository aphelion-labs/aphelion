//go:build linux

package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"golang.org/x/sys/unix"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/session"
)

// The colours of two stand-in terminals, a dark one (Nord) and a light one
// (Catppuccin Latte), as tmux's window-style.
const (
	darkStyle  = "fg=#D8DEE9,bg=#2E3440"
	lightStyle = "fg=#4C4F69,bg=#EFF1F5"
)

// looks is how a stand-in terminal shows the idle row and aphelion's key
// line: the parameters of the escape sequences that set their colours, ""
// for none, in the order the row and the line first use them.
type looks struct{ row, key string }

// How the schemes reach a terminal with 24-bit colour, as aphelion writes
// them, and one with 256 colours, as tmux rounds them (TestTmuxRoundsAsComputed
// of internal/tui checks that rounding): the idle row's icon and word in
// quiet text on the list's surface and its name in soft text, the key line
// on the bar surface with its keys in blue, their words in soft text and
// ` · ` in quiet text, in GitHub Light in its soft text, because its quiet
// text falls short on its bar (window-look requirements "The window takes its
// colours from a scheme", "Each part of the window has a surface of its
// own", "With 256 colours the scheme keeps its contrast", "Louder text where
// a colour falls short" and "The key line tells keys and words apart").
var (
	noColour       = looks{}
	moonfly24      = looks{"38;2;158;158;158 48;2;33;33;33 38;2;178;178;178", "38;2;128;160;255 48;2;46;46;46 38;2;178;178;178 38;2;158;158;158"}
	moonfly256     = looks{"38;5;247 48;5;235 38;5;249", "38;5;111 48;5;236 38;5;249 38;5;247"}
	githubLight24  = looks{"38;2;89;99;110 48;2;230;234;239 38;2;69;76;84", "38;2;5;80;174 48;2;209;217;224 38;2;69;76;84"}
	githubLight256 = looks{"38;5;241 48;5;255 38;5;239", "38;5;25 48;5;253 38;5;239"}
)

// githubLightKeys is the style of the key line's keys in GitHub Light, blue
// on its bar surface, as aphelion gives it to its tmux.
const githubLightKeys = "fg=#0550ae,bg=#d1d9e0,bold"

// What a terminal's environment says of its colours. TERM=xterm stands for
// one with fewer than 256: its terminfo entry has 8, and is one of the few
// that ncurses always installs.
var (
	with24Bit = []string{"TERM=xterm-256color", "COLORTERM=truecolor"}
	with256   = []string{"TERM=xterm-256color", "COLORTERM="}
	with16    = []string{"TERM=xterm", "COLORTERM="}
)

// hideEnv names the variable that makes the test binary hideTerminal, the
// filter of a stand-in terminal, instead of running tests; heldEnv names the
// one that holds the path of the file hideTerminal waits for.
const (
	hideEnv = "APHELION_TEST_HIDE_TERMINAL"
	heldEnv = "APHELION_TEST_HELD_UNTIL"
)

func init() {
	if os.Getenv(hideEnv) != "" {
		os.Exit(hideTerminal(os.Args[1:]))
	}
}

// identity matches a terminal's answers to the questions DA2 and XTVERSION,
// by which tmux recognises a terminal it knows, such as tmux itself, and
// then takes it for one with 24-bit colour (tty_default_features in tmux's
// tty-features.c, tty-keys.c).
var identity = regexp.MustCompile(`\x1b\[>[0-9;]*c|\x1bP>\|[^\x1b]*\x1b\\`)

// hideTerminal runs argv on a pseudo terminal of its own between the terminal it
// runs on, a pane of a tmux of the test's own, and the program, and hides
// the answers that say what that terminal is: so it stands for a terminal
// that tmux does not recognise, of which tmux knows only what TERM,
// COLORTERM and -2 say. With heldEnv set, the terminal's answers and keys
// stay on the way until that file exists, as over a slow connection.
// Everything else passes as it is. It returns the program's exit status.
func hideTerminal(argv []string) int {
	fail := func(err error) int { fmt.Fprintln(os.Stderr, "hideTerminal:", err); return 1 }
	old, err := unix.IoctlGetTermios(0, unix.TCGETS)
	if err != nil {
		return fail(err)
	}
	raw := *old
	raw.Iflag &^= unix.IGNBRK | unix.BRKINT | unix.PARMRK | unix.ISTRIP | unix.INLCR | unix.IGNCR | unix.ICRNL | unix.IXON
	raw.Oflag &^= unix.OPOST
	raw.Lflag &^= unix.ECHO | unix.ECHONL | unix.ICANON | unix.ISIG | unix.IEXTEN
	raw.Cflag &^= unix.CSIZE | unix.PARENB
	raw.Cflag |= unix.CS8
	raw.Cc[unix.VMIN], raw.Cc[unix.VTIME] = 1, 0
	if err := unix.IoctlSetTermios(0, unix.TCSETS, &raw); err != nil {
		return fail(err)
	}
	defer func() { _ = unix.IoctlSetTermios(0, unix.TCSETS, old) }()
	master, slave, err := openPty()
	if err != nil {
		return fail(err)
	}
	if ws, err := unix.IoctlGetWinsize(0, unix.TIOCGWINSZ); err == nil {
		_ = unix.IoctlSetWinsize(int(slave.Fd()), unix.TIOCSWINSZ, ws)
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = slave, slave, slave
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
	if err := cmd.Start(); err != nil {
		return fail(err)
	}
	_ = slave.Close()
	shown := make(chan struct{})
	go func() { _, _ = io.Copy(os.Stdout, master); close(shown) }()
	go func() {
		for held := os.Getenv(heldEnv); held != ""; time.Sleep(pollEvery) {
			if _, err := os.Stat(held); err == nil {
				break
			}
		}
		buf := make([]byte, 1<<15)
		for {
			n, err := os.Stdin.Read(buf)
			if err != nil {
				return
			}
			if _, err := master.Write(identity.ReplaceAll(buf[:n], nil)); err != nil {
				return
			}
		}
	}()
	err = cmd.Wait()
	<-shown
	if err != nil {
		return cmd.ProcessState.ExitCode()
	}
	return 0
}

// openPty opens a new pseudo terminal and returns both of its ends.
func openPty() (master, slave *os.File, err error) {
	master, err = os.OpenFile("/dev/ptmx", os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		return nil, nil, err
	}
	if err := unix.IoctlSetPointerInt(int(master.Fd()), unix.TIOCSPTLCK, 0); err != nil {
		return nil, nil, err
	}
	n, err := unix.IoctlGetUint32(int(master.Fd()), unix.TIOCGPTN)
	if err != nil {
		return nil, nil, err
	}
	slave, err = os.OpenFile(fmt.Sprintf("/dev/pts/%d", n), os.O_RDWR|unix.O_NOCTTY, 0)
	return master, slave, err
}

// openTerminal opens a stand-in terminal, a tmux server of the test's own on
// the socket name.sock, with the colours style, which it gives as its answer
// to OSC 10 and 11, and runs program in it, behind hideTerminal, with the
// variables env. It returns the terminal; closing it is killing its server.
func openTerminal(t *testing.T, e *windowEnv, tmux, name, style string, env []string, program ...string) tmuxServer {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	term := newServer(t, e, tmux, filepath.Join(e.base, name+".sock"))
	args := slices.Concat([]string{"start-server", ";", "set-option", "-g", "window-style", style, ";"},
		terminal("user", termWidth, termHeight), []string{"--", "env", hideEnv + "=1"})
	term.run(slices.Concat(args, env, []string{self}, program)...)
	return term
}

// atLeast says whether tmux is version major.minor or newer.
func atLeast(t *testing.T, tmux string, major, minor int) bool {
	t.Helper()
	out, err := exec.Command(tmux, "-V").Output()
	if err != nil {
		t.Fatal(err)
	}
	v := regexp.MustCompile(`(\d+)\.(\d+)`).FindStringSubmatch(string(out))
	if v == nil {
		t.Fatalf("cannot tell the version of %q", out)
	}
	ma, _ := strconv.Atoi(v[1])
	mi, _ := strconv.Atoi(v[2])
	return ma > major || ma == major && mi >= minor
}

// relaysColours says whether tmux gives a pane the colours of the terminal
// that shows it, from 3.4 on, and announces says whether it reports to a pane
// that it has learned them, from 3.6 on (docs/tmux-and-neovim.md). Before 3.4 the
// list never learns the background, and draws in Moonfly (window-look
// requirement "Until the background is known the window is drawn in
// Moonfly").
func relaysColours(t *testing.T, tmux string) bool { t.Helper(); return atLeast(t, tmux, 3, 4) }
func announces(t *testing.T, tmux string) bool     { t.Helper(); return atLeast(t, tmux, 3, 6) }

// expected is how a stand-in terminal with the variables env and a light or
// dark background shows the window with tmux: without colour with fewer
// than 256 colours; else GitHub Light on a light one once tmux tells the list
// the background, Moonfly otherwise; in 24-bit colour where COLORTERM says
// the terminal has it, which tmux reads from 3.6 on ("Set and check
// COLORTERM as a hint for RGB colour", tmux's CHANGES), else as tmux rounds
// it to 256 colours.
func expected(t *testing.T, tmux string, env []string, light bool) looks {
	t.Helper()
	full := slices.Equal(env, with24Bit) && atLeast(t, tmux, 3, 6)
	switch {
	case slices.Equal(env, with16):
		return noColour
	case light && relaysColours(t, tmux) && full:
		return githubLight24
	case light && relaysColours(t, tmux):
		return githubLight256
	case full:
		return moonfly24
	}
	return moonfly256
}

// quietWindow serves an idle and a working session, so that the idle row,
// quiet-b, is not the selected one, and returns aphelion's tmux.
func quietWindow(t *testing.T, e *windowEnv, tmux string) tmuxServer {
	t.Helper()
	busy := codeSession(t, "a", "busy-a", e.folder(t, "a"))
	quiet := codeSession(t, "b", "quiet-b", e.folder(t, "b"))
	quiet.Status = session.StatusIdle
	serveHub(t, e, []feed.Event{busy, quiet}...)
	return e.privateServer(t, tmux)
}

// anySGR matches an SGR sequence and its parameters.
var anySGR = regexp.MustCompile(`\x1b\[([0-9;]*)m`)

// basicFg and basicBg match an SGR parameter that sets one of the
// terminal's own 16 colours as the text colour and as the background.
var (
	basicFg = regexp.MustCompile(`^(3|9)[0-7]$`)
	basicBg = regexp.MustCompile(`^(4[0-7]|10[0-7])$`)
)

// sgrColours is the text colour and background in effect after the SGR
// parameters params, from fg and bg before them, each as the parameters
// that set it, "" for the default.
func sgrColours(params, fg, bg string) (string, string) {
	ps := strings.Split(params, ";")
	for i := 0; i < len(ps); i++ {
		switch p := ps[i]; {
		case p == "" || p == "0":
			fg, bg = "", ""
		case p == "39":
			fg = ""
		case p == "49":
			bg = ""
		case (p == "38" || p == "48") && i+2 < len(ps):
			n := 3 // 38;5;n
			if ps[i+1] == "2" {
				n = 5 // 38;2;r;g;b
			}
			n = min(n, len(ps)-i)
			if p == "38" {
				fg = strings.Join(ps[i:i+n], ";")
			} else {
				bg = strings.Join(ps[i:i+n], ";")
			}
			i += n - 1
		case basicFg.MatchString(p):
			fg = p
		case basicBg.MatchString(p):
			bg = p
		}
	}
	return fg, bg
}

// shownIn is how term shows the idle row and aphelion's key line, and all it
// shows: the colours in effect where each prints something other than
// spaces, which capture-pane may have set on a line before (tmux 3.3a does).
func shownIn(term tmuxServer) (shown looks, all string) {
	all, _ = term.try("capture-pane", "-p", "-e", "-t", userPane)
	shown = looks{"no such line", "no such line"}
	fg, bg := "", ""
	for l := range strings.SplitSeq(all, "\n") {
		var colours []string
		seqs := anySGR.FindAllStringSubmatchIndex(l, -1)
		for i := 0; i <= len(seqs); i++ {
			start, end := 0, len(l)
			if i > 0 {
				start = seqs[i-1][1]
			}
			if i < len(seqs) {
				end = seqs[i][0]
			}
			if strings.TrimSpace(l[start:end]) != "" {
				for _, c := range []string{fg, bg} {
					if c != "" && !slices.Contains(colours, c) {
						colours = append(colours, c)
					}
				}
			}
			if i < len(seqs) {
				fg, bg = sgrColours(l[seqs[i][2]:seqs[i][3]], fg, bg)
			}
		}
		switch {
		case strings.Contains(l, "quiet-b"):
			shown.row = strings.Join(colours, " ")
		case strings.Contains(ansi.Strip(l), listAloneKeys):
			shown.key = strings.Join(colours, " ")
		}
	}
	return shown, all
}

// looksLike waits until term shows the idle row and the key line as want.
func looksLike(t *testing.T, term tmuxServer, want looks) {
	t.Helper()
	waitUntil(t, fmt.Sprintf("the idle row and the key line drawn %q", want), func() (bool, string) {
		shown, all := shownIn(term)
		return shown == want, fmt.Sprintf("%q in %q", shown, all)
	})
}

// hearAgain tells the list of its new terminal term once more, by the
// window's own hook and with no key pressed in the list, when aphelion's tmux
// surely has the terminal's answers. Before 3.6 tmux does not say when they
// come, so a list that asked first, as on a busy machine, stays in Moonfly
// until the next key press in it (TestSchemeOverSlowConnection; issue #159).
// A terminal's key comes after its answers, and F12 is tmux's own here.
func hearAgain(t *testing.T, tmux string, term, priv tmuxServer) {
	t.Helper()
	if announces(t, tmux) {
		return
	}
	waitUntil(t, "the window in its new terminal", term.shows(userPane, "quiet-b"))
	priv.run("bind-key", "-n", "F12", "set-hook", "-R", "client-attached")
	typeKeys(term, "F12")
}

// lightReported waits until the list has the answer of term, a new terminal
// with a light background: it then gives the window GitHub Light's blue for
// the keys of the key line.
func lightReported(t *testing.T, tmux string, term, priv tmuxServer) {
	t.Helper()
	hearAgain(t, tmux, term, priv)
	waitUntil(t, "the list knows of the light background", func() (bool, string) {
		got, _ := priv.try("show-options", "-gv", "@aphelion_key_style")
		return got == githubLightKeys, got
	})
}

// The scheme follows the terminal that shows the window: Moonfly on a dark
// one, GitHub Light on a light one once tmux tells the list its background,
// and Moonfly while it does not, as tmux 3.2a to 3.3a never do; in 24-bit
// colour where the terminal has it, else as tmux rounds it to 256 colours; no
// colour where the terminal has fewer, and the scheme again in the next one.
// Closing the window's terminal and opening the window from another changes
// it to that one's (window-look requirements "The terminal's background
// chooses the scheme", scenario "Opened in another terminal", "Until the
// background is known the window is drawn in Moonfly", "With 256 colours the
// scheme keeps its contrast" and "With fewer than 256 colours the window
// draws no colour", scenario "Back to 256").
func TestSchemeFollowsTerminal(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	priv := quietWindow(t, e, tmux)
	for i, c := range []struct {
		name  string
		env   []string
		light bool
	}{
		{"256 colours, dark", with256, false},
		{"24-bit colour, light", with24Bit, true},
		{"16 colours, light", with16, true},
		{"24-bit colour, dark", with24Bit, false},
		{"256 colours, light", with256, true},
	} {
		t.Log(c.name)
		style := darkStyle
		if c.light {
			style = lightStyle
		}
		term := openTerminal(t, e, tmux, fmt.Sprint("term", i), style, c.env, aphelionBinary(t), "tui")
		want := expected(t, tmux, c.env, c.light)
		if want == githubLight24 || want == githubLight256 {
			lightReported(t, tmux, term, priv) // also before the check that Moonfly is gone
		}
		looksLike(t, term, want)
		if all := term.run("capture-pane", "-p", "-e", "-t", userPane); want == noColour && colourSGR.MatchString(all) {
			t.Errorf("with fewer than 256 colours the window holds %q:\n%q", colourSGR.FindString(all), all)
		}
		term.run("kill-server")
	}
}

// Inside the user's own tmux, which tells every program that it has 24-bit
// colour and rounds such a colour where its terminal has only 256, the
// terminal behind it gets the scheme's colours as tmux rounds them, so their
// contrast is the one tested. When the user's tmux moves to a terminal with
// another background while aphelion runs in it, the scheme follows, from tmux
// 3.6 on (window-look requirements "With 256 colours the scheme keeps its
// contrast", scenario "Inside the user's own tmux", and "The terminal's
// background chooses the scheme", scenario "The user's tmux moves").
func TestSchemeInsideUsersTmux(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	priv := quietWindow(t, e, tmux)
	users := newServer(t, e, tmux, filepath.Join(e.base, "users-own.sock"))
	first := openTerminal(t, e, tmux, "first", darkStyle, with256,
		tmux, "-S", users.sock, "new-session", "-s", "own", "--", aphelionBinary(t), "tui")
	looksLike(t, first, expected(t, tmux, with256, false))
	first.run("kill-server")
	if announces(t, tmux) {
		moved := openTerminal(t, e, tmux, "moved", lightStyle, with256, tmux, "-S", users.sock, "attach-session")
		looksLike(t, moved, expected(t, tmux, with256, true))
		moved.run("kill-server")
	}
	users.run("kill-server")

	// The user starts aphelion with a key, so the user's tmux has its
	// terminal's answers by then. Before 3.6 it tells aphelion's tmux nothing
	// that it learns later.
	second := openTerminal(t, e, tmux, "second", lightStyle, with24Bit,
		tmux, "-S", users.sock, "new-session", "-s", "own", "--", "sh", "-c", `echo prompt; read -r _; exec "$0" tui`, aphelionBinary(t))
	waitUntil(t, "the user's shell", second.shows(userPane, "prompt"))
	typeKeys(second, "Enter")
	if relaysColours(t, tmux) {
		hearAgain(t, tmux, second, priv)
	}
	looksLike(t, second, expected(t, tmux, with24Bit, true))
}

// Over a slow connection the list asks for the terminal's background before
// tmux knows it, and draws in Moonfly. Once the answer has come it draws in
// GitHub Light: from tmux 3.6 on by itself, before with the next key press
// (window-look requirement "The terminal's background chooses the scheme",
// scenario "A slow connection"; review of pull request #124).
func TestSchemeOverSlowConnection(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	if !relaysColours(t, tmux) {
		t.Skip("skipped: this tmux never tells the list the terminal's background")
	}
	e := newWindowEnv(t)
	priv := quietWindow(t, e, tmux)
	for i := range 2 { // the window starts, and it is opened again
		arrives := filepath.Join(e.base, fmt.Sprint("arrives", i))
		term := openTerminal(t, e, tmux, fmt.Sprint("slow", i), lightStyle, append(slices.Clone(with256), heldEnv+"="+arrives), aphelionBinary(t), "tui")
		looksLike(t, term, moonfly256)
		priv.run("send-keys", "-t", listPane, "k") // the list asks again, and tmux still has no answer
		looksLike(t, term, moonfly256)
		if err := os.WriteFile(arrives, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if !announces(t, tmux) {
			term.run("send-keys", "-t", userPane, "k") // arrives after the answer
		}
		looksLike(t, term, githubLight256)
		term.run("kill-server")
	}
}

// ownColours is a script for onStart: the stand-in prints, before its
// question, a word in its own red and one on its own blue background.
const ownColours = `printf '\033[31mown-red\033[0m \033[44mown-ground\033[0m\n'` + "\n"

// The ground of an agent's pane as a terminal with 256 colours gets it, as
// tmux rounds the scheme's pane surface and normal text: the background, then
// the text colour, each as SGR parameters (design.md of change 125, D 6).
var (
	moonflyGround256     = [2]string{"48;5;232", "38;5;251"}
	githubLightGround256 = [2]string{"48;5;231", "38;5;235"}
)

// firstCell is the cell where text starts on screen, and whether it is there.
func firstCell(screen [][]cell, text string) (cell, bool) {
	for y, line := range screen {
		for x := range line {
			if strings.HasPrefix(string(runes(screen, x, len(line), y)), text) {
				return line[x], true
			}
		}
	}
	return cell{}, false
}

// agentGround says whether term shows the stand-in's question, which has no
// colour of its own, on the background and in the text colour of ground,
// and its own red and its own background as it wrote them.
func agentGround(term tmuxServer, ground [2]string) (bool, string) {
	screen := screenCells(term)
	question, ok := firstCell(screen, standInQuestion)
	red, _ := firstCell(screen, "own-red")
	own, _ := firstCell(screen, "own-ground")
	got := fmt.Sprintf("the question in %q on %q, own-red in %q, own-ground on %q", question.fg, question.bg, red.fg, own.bg)
	return ok && question.bg == ground[0] && question.fg == ground[1] && red.fg == "31" && own.bg == "44", got
}

// The agent's pane has the scheme's pane surface and normal text where the
// agent gives no colour of its own, and the agent's own red and background
// reach the terminal as it wrote them: Moonfly on a dark terminal, and on a
// light one GitHub Light once tmux tells the list the background, Moonfly
// while it does not, as tmux 3.2a to 3.3a never do (window-look requirements
// "The agent's pane takes the scheme's background" and "Until the background
// is known the window is drawn in Moonfly"; AC4).
func TestAgentPaneGround(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	a := withStandIn(t, e)
	onStart(t, e, ownColours)
	priv := quietWindow(t, e, tmux)
	dark := openTerminal(t, e, tmux, "dark", darkStyle, with256, aphelionBinary(t), "tui")
	waitUntil(t, "the list", dark.shows(userPane, "quiet-b"))
	startAgentIn(t, a, dark, priv, e.folder(t, "app"))
	waitUntil(t, "the agent on Moonfly's ground", func() (bool, string) { return agentGround(dark, moonflyGround256) })
	dark.run("kill-server")

	light := openTerminal(t, e, tmux, "light", lightStyle, with256, aphelionBinary(t), "tui")
	want := moonflyGround256
	if relaysColours(t, tmux) {
		lightReported(t, tmux, light, priv)
		want = githubLightGround256
	}
	waitUntil(t, "the agent on the light terminal's ground", func() (bool, string) { return agentGround(light, want) })
}

// With NO_COLOR the agent's pane has no style, and what the agent gives no
// colour of its own has none (window-look requirement "The agent's pane
// takes the scheme's background", scenario "No colour").
func TestAgentPaneWithoutColour(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	e.tuiEnv = []string{"NO_COLOR=1"}
	a := withStandIn(t, e)
	onStart(t, e, ownColours)
	serveHub(t, e)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, noSessions)
	startAgentIn(t, a, user, priv, e.folder(t, "app"))
	waitUntil(t, "the agent without a ground", func() (bool, string) { return agentGround(user, [2]string{"", ""}) })
	if got, _ := priv.try("show-options", "-pqv", "-t", agentPane, "window-style"); got != "" && got != "default" {
		t.Errorf("with NO_COLOR the agent's pane has the style %q, want none", got)
	}
}

// usersColours is a colour scheme of the user's own Neovim configuration:
// line numbers and the ~ of lines after the end in colours of its own, and
// the background left to the terminal, where a style of the pane would show;
// without the intro, whose last line Neovim before 0.10 picks at random.
const usersColours = "vim.o.termguicolors = true\nvim.o.number = true\nvim.opt.shortmess:append('I')\n" +
	"vim.api.nvim_set_hl(0, 'Normal', {})\n" +
	"vim.api.nvim_set_hl(0, 'LineNr', { fg = '#d75f00' })\n" +
	"vim.api.nvim_set_hl(0, 'NonText', { fg = '#5f87af' })\n"

// codeAsShown is the code's pane as the user's terminal shows it, as lines of
// cells, once its Neovim has drawn the ~ of its configuration's colours and
// the pane looks the same twice in a row, so that Neovim has done drawing.
func codeAsShown(t *testing.T, user, priv tmuxServer) [][]cell {
	t.Helper()
	var shown [][]cell
	waitUntil(t, "the code drawn in its own colours", func() (bool, string) {
		left, right, top, bottom, _, err := place(priv, codePane)
		if err != nil {
			return false, err.Error()
		}
		screen, before := screenCells(user), shown
		shown = nil
		for y := top; y <= bottom; y++ {
			var line []cell
			for x := left; x <= right; x++ {
				line = append(line, at(screen, x, y))
			}
			shown = append(shown, line)
		}
		tilde, ok := firstCell(shown, "~")
		same := slices.EqualFunc(before, shown, slices.Equal)
		return ok && tilde.fg != "" && same, user.run("capture-pane", "-p", "-t", userPane)
	})
	return shown
}

// A Neovim with a colour scheme of the user's configuration draws the same
// cells with the scheme's styles of the window as without them, with
// NO_COLOR: the window sets no style on its pane (window-look requirement
// "The insides of Neovim and the agent stay as they are"; AC4).
func TestNeovimUnstyled(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	var shown [2][][]cell
	for i, env := range [][]string{nil, {"NO_COLOR=1"}} {
		e := newWindowEnv(t)
		e.tuiEnv, e.nvimInit = env, usersColours
		serveHub(t, e, codeSession(t, "a", "session-a", e.folder(t, "a")))
		user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
		keysMapped(t, e, openCode(t, e, priv))
		shown[i] = codeAsShown(t, user, priv)
		if got, _ := priv.try("show-options", "-pqv", "-t", codePane, "window-style"); got != "" && got != "default" {
			t.Errorf("with %q the code's pane has the style %q, want none", env, got)
		}
	}
	for y := range max(len(shown[0]), len(shown[1])) {
		a, b := shown[0][min(y, len(shown[0])-1)], shown[1][min(y, len(shown[1])-1)]
		if !slices.Equal(a, b) || len(shown[0]) != len(shown[1]) {
			t.Fatalf("line %d of the code differs with the window's styles and without:\n%v\n%v", y, a, b)
		}
	}
}
