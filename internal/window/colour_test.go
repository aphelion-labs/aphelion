//go:build linux

package window

import (
	"fmt"
	"image/color"
	"io"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"golang.org/x/sys/unix"
)

// pollEvery is how often a test looks again at a condition it waits for. It
// changes only how soon the test notices, never whether it passes: a
// condition that never holds fails at go test's -timeout.
const pollEvery = 10 * time.Millisecond

// needTmux skips the test when tmux is not on PATH; where CI is set, which
// installs tmux, it fails instead (issue #79, definition of done).
func needTmux(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("tmux"); err != nil {
		if os.Getenv("CI") != "" {
			t.Fatalf("this test needs tmux on PATH (%v)", err)
		}
		t.Skipf("skipped: this test needs tmux on PATH (%v)", err)
	}
}

// onPty starts cmd on a new pseudo terminal of the test's own, which shows
// nothing and answers none of tmux's questions, as a terminal that tmux does
// not recognise: tmux then knows of the client only what its terminfo entry,
// COLORTERM and -2 say. It returns a function that ends the client, as when
// its terminal closes.
func onPty(t *testing.T, cmd *exec.Cmd) (closeTerminal func()) {
	t.Helper()
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := unix.IoctlSetPointerInt(int(master.Fd()), unix.TIOCSPTLCK, 0); err != nil {
		t.Fatal(err)
	}
	n, err := unix.IoctlGetUint32(int(master.Fd()), unix.TIOCGPTN)
	if err != nil {
		t.Fatal(err)
	}
	slave, err := os.OpenFile(fmt.Sprintf("/dev/pts/%d", n), os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := unix.IoctlSetWinsize(int(slave.Fd()), unix.TIOCSWINSZ, &unix.Winsize{Row: 24, Col: 80}); err != nil {
		t.Fatal(err)
	}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = slave, slave, slave
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	_ = slave.Close()
	go func() { _, _ = io.Copy(io.Discard, master) }() // what tmux draws
	closeTerminal = func() {
		_ = master.Close()
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}
	t.Cleanup(closeTerminal)
	return closeTerminal
}

// clientsAre waits until n clients show the window.
func clientsAre(t *testing.T, s Server, n int) {
	t.Helper()
	for {
		out, err := s.Command("list-clients", "-t", sessionName).Output()
		if err == nil && countLines(string(out)) == n {
			return
		}
		select {
		case <-t.Context().Done():
			t.Fatalf("not %d clients: %q, %v", n, out, err)
		case <-time.After(pollEvery):
		}
	}
}

// countLines counts the lines of out, each ended by a line end.
func countLines(out string) int {
	n := 0
	for _, c := range out {
		if c == '\n' {
			n++
		}
	}
	return n
}

// paletteIs fails the test when Palette does not say want.
func paletteIs(t *testing.T, s Server, want bool, when string) {
	t.Helper()
	got, err := s.Palette()
	if err != nil || got != want {
		t.Errorf("%s: Palette is %v, %v; want %v", when, got, err, want)
	}
}

// Each colour reaches tmux as #RRGGBB, also one the list took from the
// 256-colour palette, so that only tmux rounds it, by its own rule; a style
// without colour or bold is tmux's default (design.md of change 125, D 6).
func TestStyle(t *testing.T) {
	moonflyQuiet := color.RGBA{R: 0x9e, G: 0x9e, B: 0x9e, A: 0xff}
	for _, c := range []struct {
		st   Style
		want string
	}{
		{Style{Fg: moonflyQuiet}, "fg=#9e9e9e"},
		{Style{Fg: ansi.IndexedColor(247)}, "fg=#9e9e9e"},
		{Style{Fg: moonflyQuiet, Bg: color.RGBA{R: 0x2e, G: 0x2e, B: 0x2e, A: 0xff}, Bold: true}, "fg=#9e9e9e,bg=#2e2e2e,bold"},
		{Style{Bold: true}, "bold"},
		{Style{}, "default"},
	} {
		if got := c.st.tmux(); got != c.want {
			t.Errorf("the style of %+v is %q, want %q", c.st, got, c.want)
		}
	}
}

// The window has the palette's 256 colours only while every terminal that
// shows it has them, as its environment says, also where its terminfo entry
// has fewer. The hooks wake AwaitClients on each attach and each departure,
// and a terminal that left is no longer counted (requirement "Quiet text
// falls back to the normal text colour", scenario "Sixteen colours"; draft
// ADR 0050).
func TestPaletteOfEachTerminal(t *testing.T) {
	needTmux(t)
	dir, err := os.MkdirTemp("", "aphw") // short: a socket path has at most 108 bytes (man 7 unix)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	s := New(dir)
	t.Cleanup(func() { _ = s.run("kill-server") })

	t.Setenv("NO_COLOR", "")
	t.Setenv("COLORTERM", "")
	t.Setenv("TERM", "xterm-256color")
	first := onPty(t, s.Command(append(paletteFlag(), startArgs(MinTmux, []string{"cat"})...)...))
	clientsAre(t, s, 1)
	paletteIs(t, s, true, "one terminal with 256 colours")

	attach := func() (closeTerminal func()) {
		t.Helper()
		closeTerminal = onPty(t, s.Command(append(paletteFlag(), "attach-session", "-t", sessionName)...))
		if err := s.AwaitClients(); err != nil {
			t.Fatal(err)
		}
		return closeTerminal
	}
	t.Setenv("TERM", "xterm") // 8 colours in its terminfo entry
	second := attach()
	clientsAre(t, s, 2)
	paletteIs(t, s, false, "a second terminal with fewer colours")

	second()
	if err := s.AwaitClients(); err != nil {
		t.Fatal(err)
	}
	paletteIs(t, s, true, "once the terminal with fewer colours has left")

	first()
	if err := s.AwaitClients(); err != nil {
		t.Fatal(err)
	}
	paletteIs(t, s, false, "no terminal")

	t.Setenv("COLORTERM", "truecolor")
	attach()
	paletteIs(t, s, true, "a terminal with 24-bit colour in COLORTERM and TERM=xterm")
}
