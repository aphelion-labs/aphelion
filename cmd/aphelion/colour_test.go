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

	"golang.org/x/sys/unix"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/session"
)

// The colours of two stand-in terminals, those of the spec's scenarios "Grey
// on a dark background" (Nord) and "Grey on a light background" (Catppuccin
// Latte), as tmux's window-style, and the grey on each as the parameters of
// its escape sequence: the palette's 247 and 242 (TestGreyOf of internal/tui
// measures their contrast).
const (
	darkStyle, darkGrey   = "fg=#D8DEE9,bg=#2E3440", "38;5;247"
	lightStyle, lightGrey = "fg=#4C4F69,bg=#EFF1F5", "38;5;242"
)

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
	args := []string{
		"start-server", ";", "set-option", "-g", "window-style", style, ";",
		"new-session", "-d", "-s", "user", "-x", termWidth, "-y", termHeight, "--", "env", hideEnv + "=1",
	}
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
// that it has learned them, from 3.6 on (draft ADR 0025). Before 3.4 the
// list never learns the colours, and quiet text stays in the normal text
// colour (requirement "Quiet text falls back to the normal text colour").
func relaysColours(t *testing.T, tmux string) bool { t.Helper(); return atLeast(t, tmux, 3, 4) }
func announces(t *testing.T, tmux string) bool     { t.Helper(); return atLeast(t, tmux, 3, 6) }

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

// quietIn are the colours in which term shows the idle row and aphelion's
// key line, "" for a line without colour, and all it shows.
func quietIn(term tmuxServer) (row, key, all string) {
	all, _ = term.try("capture-pane", "-p", "-e", "-t", userPane)
	row, key = "no such line", "no such line"
	for l := range strings.SplitSeq(all, "\n") {
		colours := strings.Join(colourSGR.FindAllString(l, -1), " ")
		switch {
		case strings.Contains(l, "quiet-b"):
			row = colours
		case strings.Contains(l, listKeys):
			key = colours
		}
	}
	return row, key, all
}

// quietLooks waits until term shows the idle row and the key line in the
// colour want, the parameters of an escape sequence, and in no other, or
// without any when want is "".
func quietLooks(t *testing.T, term tmuxServer, want string) {
	t.Helper()
	is := func(colours string) bool {
		if want == "" {
			return colours == ""
		}
		return colours != "" && strings.ReplaceAll(strings.ReplaceAll(colours, "\x1b["+want+"m", ""), " ", "") == ""
	}
	waitUntil(t, fmt.Sprintf("quiet text drawn in %q", want), func() (bool, string) {
		row, key, all := quietIn(term)
		return is(row) && is(key), fmt.Sprintf("%q", all)
	})
}

// lightReported waits until the list has the answer of a terminal with a
// light background: it then gives the window the teal for one.
func lightReported(t *testing.T, priv tmuxServer) {
	t.Helper()
	waitUntil(t, "the list knows of the light background", func() (bool, string) {
		got, _ := priv.try("show-options", "-gv", "pane-active-border-style")
		return got == "fg=#167969", got
	})
}

// The grey for what is quiet, in the list and in tmux's key line, is the same
// colour of the palette in a terminal with 24-bit colour and in one with 256
// colours, on a dark and on a light background; a terminal with fewer
// colours shows the normal text colour. Closing the window's terminal and
// opening the window from another changes it to that one's (requirements
// "Grey is for what is quiet", "Quiet text falls back to the normal text
// colour" and "The colours follow the terminal that shows the window"; issue
// #123).
func TestGreyFollowsTerminal(t *testing.T) {
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	priv := quietWindow(t, e, tmux)
	knows := relaysColours(t, tmux)
	for i, c := range []struct {
		name, style string
		env         []string
		grey        string
	}{
		{"256 colours, dark", darkStyle, with256, darkGrey},
		{"24-bit colour, light", lightStyle, with24Bit, lightGrey},
		{"16 colours, light", lightStyle, with16, ""},
		{"24-bit colour, dark", darkStyle, with24Bit, darkGrey},
		{"256 colours, light", lightStyle, with256, lightGrey},
	} {
		t.Log(c.name)
		term := openTerminal(t, e, tmux, fmt.Sprint("term", i), c.style, c.env, aphelionBinary(t), "tui")
		if !knows {
			quietLooks(t, term, "")
		} else {
			if c.style == lightStyle {
				lightReported(t, priv) // also before the check that no grey follows
			}
			quietLooks(t, term, c.grey)
		}
		term.run("kill-server")
	}
}

// Inside the user's own tmux, which tells every program that it has 24-bit
// colour and rounds such a colour where its terminal has only 256, the
// terminal behind it gets the grey as the same colour of the palette, so
// its contrast is the one chosen (review of pull request #124). When the
// user's tmux moves to a terminal with another background while aphelion
// runs in it, the grey follows, from tmux 3.6 on.
func TestGreyInsideUsersTmux(t *testing.T) {
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	quietWindow(t, e, tmux)
	dark, light := "", ""
	if relaysColours(t, tmux) {
		dark, light = darkGrey, lightGrey
	}
	users := newServer(t, e, tmux, filepath.Join(e.base, "users-own.sock"))
	first := openTerminal(t, e, tmux, "first", darkStyle, with256,
		tmux, "-S", users.sock, "new-session", "-s", "own", "--", aphelionBinary(t), "tui")
	quietLooks(t, first, dark)
	first.run("kill-server")
	if announces(t, tmux) {
		moved := openTerminal(t, e, tmux, "moved", lightStyle, with256, tmux, "-S", users.sock, "attach-session")
		quietLooks(t, moved, light)
		moved.run("kill-server")
	}
	users.run("kill-server")

	second := openTerminal(t, e, tmux, "second", lightStyle, with24Bit,
		tmux, "-S", users.sock, "new-session", "-s", "own", "--", aphelionBinary(t), "tui")
	quietLooks(t, second, light)
}

// Over a slow connection the list asks for the terminal's colours before
// tmux knows them, and draws quiet text in the normal colour. Once the
// answer has come it is drawn in the grey: from tmux 3.6 on by itself, before
// with the next key press (requirement "The colours follow the terminal that
// shows the window", scenario "A slow connection"; review of pull request
// #124).
func TestGreyOverSlowConnection(t *testing.T) {
	tmux := needWindowPrograms(t)
	if !relaysColours(t, tmux) {
		t.Skip("skipped: this tmux never tells the list the terminal's colours")
	}
	e := newWindowEnv(t)
	priv := quietWindow(t, e, tmux)
	for i := range 2 { // the window starts, and it is opened again
		arrives := filepath.Join(e.base, fmt.Sprint("arrives", i))
		term := openTerminal(t, e, tmux, fmt.Sprint("slow", i), darkStyle, append(slices.Clone(with256), heldEnv+"="+arrives), aphelionBinary(t), "tui")
		quietLooks(t, term, "")
		priv.run("send-keys", "-t", listPane, "k") // the list asks again, and tmux still has no answer
		quietLooks(t, term, "")
		if err := os.WriteFile(arrives, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if !announces(t, tmux) {
			term.run("send-keys", "-t", userPane, "k") // arrives after the answer
		}
		quietLooks(t, term, darkGrey)
		term.run("kill-server")
	}
}
