//go:build linux

package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"golang.org/x/sys/unix"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/session"
)

// The stand-in terminal's colours, those of the spec's scenario "Grey on a
// dark background" (Nord), set as the window-style of the user's tmux,
// which answers OSC 10 and 11 with them; the grey that requirement "Grey is
// for what is quiet" makes of them (greyOf in internal/tui), and the teal on
// a dark background (draft ADR 0020), as 24-bit SGR parameters.
const (
	nordStyle = "fg=#D8DEE9,bg=#2E3440"
	nordGrey  = "38;2;150;156;167"
	tealRGB   = "38;2;38;206;180"
)

// hideEnv names the variable that makes the test binary hideTerminal, the
// filter of a stand-in terminal, instead of running tests.
const hideEnv = "APHELION_TEST_HIDE_TERMINAL"

func init() {
	if os.Getenv(hideEnv) != "" {
		os.Exit(hideTerminal(os.Args[1:]))
	}
}

// identity matches a terminal's answers to the questions DA2 and XTVERSION,
// by which tmux recognises a terminal it knows, such as tmux itself, and
// then adds RGB to what it knows of the client (tty_default_features in
// tmux's tty-features.c, tty-keys.c).
var identity = regexp.MustCompile(`\x1b\[>[0-9;]*c|\x1bP>\|[^\x1b]*\x1b\\`)

// hideTerminal runs argv on a pseudo terminal of its own between the
// terminal it runs on, a pane of the user's tmux, and the program, and
// hides the answers of that terminal that say what it is: so it stands for a
// terminal that tmux does not recognise, of which tmux knows only what
// COLORTERM, -T and the terminfo entry say. Everything else passes as it is.
// It returns the program's exit status.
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
// the socket name.sock with the colours nordStyle, hidden by hideTerminal,
// and runs `aphelion tui` in it with COLORTERM=truecolor when rgb is true and
// with an empty COLORTERM when not. It returns the terminal; closing it is
// killing its server.
func openTerminal(t *testing.T, e *windowEnv, tmux, name string, rgb bool) tmuxServer {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	colorterm := "COLORTERM="
	if rgb {
		colorterm += "truecolor"
	}
	term := newServer(t, e, tmux, filepath.Join(e.base, name+".sock"))
	// env runs self, the first word that is no variable, with aphelion tui as
	// its arguments.
	program := tuiInShell(t, []string{hideEnv + "=1", colorterm, self})
	term.run(append([]string{"new-session", "-d", "-s", "user", "-x", termWidth, "-y", termHeight, "--"}, program...)...)
	return term
}

// relaysColours says whether tmux gives a pane the colours of the terminal
// that shows it: from 3.4 on (tmux CHANGES, "FROM 3.3a TO 3.4": "Query the
// client terminal for foreground and background colours and if OSC 10 or 11
// is received but no colour has been set inside tmux, return the colour from
// the first attached client"). Before, the list never learns them, and quiet
// text keeps its fallback, the normal text colour (requirement "Quiet text
// falls back to the normal text colour").
func relaysColours(t *testing.T, tmux string) bool {
	t.Helper()
	out, err := exec.Command(tmux, "-V").Output()
	if err != nil {
		t.Fatal(err)
	}
	v := regexp.MustCompile(`(\d+)\.(\d+)`).FindStringSubmatch(string(out))
	if v == nil {
		t.Fatalf("cannot tell the version of %q", out)
	}
	major, _ := strconv.Atoi(v[1])
	minor, _ := strconv.Atoi(v[2])
	return major > 3 || major == 3 && minor >= 4
}

// screenLines are the lines the terminal shows, with their escape sequences;
// row is the line of the idle session, which is not selected, and key the
// key line.
func screenLines(term tmuxServer) (all, row, key string) {
	all, _ = term.try("capture-pane", "-p", "-e", "-t", userPane)
	lines := strings.Split(all, "\n")
	for _, l := range lines {
		if strings.Contains(l, "quiet-b") {
			row = l
		}
	}
	return all, row, lines[len(lines)-1]
}

// looksTrueColour waits until the terminal shows the window in 24-bit
// colour: the teal in 24 bits, and with grey the idle row and the key line
// in the grey; without grey both have no colour.
func looksTrueColour(t *testing.T, term tmuxServer, grey bool) {
	t.Helper()
	waitUntil(t, fmt.Sprintf("the window in 24-bit colour, grey %v", grey), func() (bool, string) {
		all, row, key := screenLines(term)
		if !strings.Contains(all, tealRGB) || !strings.Contains(key, listKeys) {
			return false, fmt.Sprintf("%q", all)
		}
		if grey {
			return strings.Contains(row, nordGrey) && strings.Contains(key, nordGrey), fmt.Sprintf("%q", all)
		}
		return row != "" && !colourSGR.MatchString(row) && !colourSGR.MatchString(key), fmt.Sprintf("%q", all)
	})
}

// looksFallback waits until the terminal shows the window as without 24-bit
// colour: no 24-bit colour at all, the selected row with colour, the teal of
// fewer colours, and the idle row and the key line without colour.
func looksFallback(t *testing.T, term tmuxServer) {
	t.Helper()
	waitUntil(t, "the window without 24-bit colour", func() (bool, string) {
		all, row, key := screenLines(term)
		selected := ""
		for l := range strings.SplitSeq(all, "\n") {
			if strings.Contains(l, "busy-a") {
				selected = l
			}
		}
		return !strings.Contains(all, "38;2;") && colourSGR.MatchString(selected) &&
			row != "" && !colourSGR.MatchString(row) &&
			strings.Contains(key, listKeys) && !colourSGR.MatchString(key), fmt.Sprintf("%q", all)
	})
}

// In a terminal with 24-bit colour, as it says in COLORTERM, the window
// shows the grey for what is quiet in the list and in tmux's key line, and
// in one without it falls back as before; closing the terminal and opening
// the window from one of the other kind changes it each way (requirement
// "Grey is for what is quiet", "Quiet text falls back to the normal text
// colour", "Closing the terminal closes nothing"; issue #123). The
// terminals hide what they are, so only COLORTERM tells tmux. Before tmux
// 3.4 the list never learns the terminal's colours (relaysColours), and the
// grey stays in its fallback in both kinds.
func TestGreyFollowsTerminal(t *testing.T) {
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	e.write(t, filepath.Join("home", ".tmux.conf"), "set -g window-style "+nordStyle+"\n", 0o600)
	busy := codeSession(t, "a", "busy-a", e.folder(t, "a"))
	quiet := codeSession(t, "b", "quiet-b", e.folder(t, "b"))
	quiet.Status = session.StatusIdle
	serveHub(t, e, []feed.Event{busy, quiet}...)
	priv := e.privateServer(t, tmux)
	grey := relaysColours(t, tmux)

	first := openTerminal(t, e, tmux, "plain1", false)
	waitUntil(t, "the list shows quiet-b", priv.shows(listPane, "quiet-b"))
	looksFallback(t, first)
	first.run("kill-server")

	second := openTerminal(t, e, tmux, "rgb1", true)
	looksTrueColour(t, second, grey)
	second.run("kill-server")

	third := openTerminal(t, e, tmux, "plain2", false)
	looksFallback(t, third)
	third.run("kill-server")

	fourth := openTerminal(t, e, tmux, "rgb2", true)
	looksTrueColour(t, fourth, grey)
}
