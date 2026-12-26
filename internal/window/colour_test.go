//go:build linux

package window

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"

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
// COLORTERM and -T say. It returns a function that ends the client, as when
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

// trueColourIs fails the test when TrueColour does not say want.
func trueColourIs(t *testing.T, s Server, want bool, when string) {
	t.Helper()
	got, err := s.TrueColour()
	if err != nil || got != want {
		t.Errorf("%s: TrueColour is %v, %v; want %v", when, got, err, want)
	}
}

// tmux knows of each terminal whether it shows 24-bit colour, and the window
// takes it as true only while every terminal attached does: from COLORTERM,
// which aphelion tui passes on as -T RGB, also to tmux before 3.6, which does
// not read COLORTERM. The hooks wake AwaitClients on each attach and each
// departure, and a terminal that left is no longer counted (draft ADR 0050;
// issue #123).
func TestTrueColourOfEachClient(t *testing.T) {
	needTmux(t)
	dir, err := os.MkdirTemp("", "aphw") // short: a socket path has at most 108 bytes (man 7 unix)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	s := New(dir)
	t.Cleanup(func() { _ = s.run("kill-server") })

	t.Setenv("TERM", "xterm-256color") // a terminfo entry without RGB, as most terminals have
	t.Setenv("COLORTERM", "truecolor")
	first := onPty(t, s.Command(append(rgbFlag(), startArgs([]string{"cat"})...)...))
	clientsAre(t, s, 1)
	trueColourIs(t, s, true, "one terminal with COLORTERM=truecolor")

	t.Setenv("COLORTERM", "")
	second := onPty(t, s.Command(append(rgbFlag(), "attach-session", "-t", sessionName)...))
	if err := s.AwaitClients(); err != nil {
		t.Fatal(err)
	}
	clientsAre(t, s, 2)
	trueColourIs(t, s, false, "a second terminal without COLORTERM")

	second()
	if err := s.AwaitClients(); err != nil {
		t.Fatal(err)
	}
	trueColourIs(t, s, true, "once the terminal without COLORTERM has left")

	first()
	if err := s.AwaitClients(); err != nil {
		t.Fatal(err)
	}
	trueColourIs(t, s, false, "no terminal")

	t.Setenv("COLORTERM", "24BIT")
	onPty(t, s.Command(append(rgbFlag(), "attach-session", "-t", sessionName)...))
	if err := s.AwaitClients(); err != nil {
		t.Fatal(err)
	}
	trueColourIs(t, s, true, "a terminal with COLORTERM=24BIT")
}
