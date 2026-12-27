//go:build linux

package tui

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"sync"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// sentIndexed matches a mark '#' drawn in a colour of the 256-colour palette,
// as tmux writes it with xterm-256color's setaf.
var sentIndexed = regexp.MustCompile(`\x1b\[38;5;(\d+)m#`)

// onTestPty starts cmd on a new pseudo terminal of rows lines, which answers
// none of tmux's questions, so that tmux knows of it only what TERM and
// COLORTERM say, and returns what the terminal has received so far.
func onTestPty(t *testing.T, cmd *exec.Cmd, rows uint16) (received func() []byte) {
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
	if err := unix.IoctlSetWinsize(int(slave.Fd()), unix.TIOCSWINSZ, &unix.Winsize{Row: rows, Col: 20}); err != nil {
		t.Fatal(err)
	}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = slave, slave, slave
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	_ = slave.Close()
	var mu sync.Mutex
	var out bytes.Buffer
	go func() {
		buf := make([]byte, 1<<12)
		for {
			n, err := master.Read(buf)
			mu.Lock()
			out.Write(buf[:n])
			mu.Unlock()
			if err != nil {
				return
			}
		}
	}()
	t.Cleanup(func() {
		_ = master.Close()
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})
	return func() []byte {
		mu.Lock()
		defer mu.Unlock()
		return bytes.Clone(out.Bytes())
	}
}

// For each colour of both schemes, a tmux whose terminal has 256 colours and
// no 24-bit colour sends the palette colour that tmuxIndex computes, so the
// contrast the tests measure after rounding is the one the terminal shows
// (design.md of change 125, D 6; window-look requirement "With 256 colours
// the scheme keeps its contrast"). It runs the tmux on PATH; it ran with tmux
// 3.2a and 3.6 on 2026-12-27.
func TestTmuxRoundsAsComputed(t *testing.T) {
	tmux, err := exec.LookPath("tmux")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatalf("this test needs tmux on PATH (%v)", err)
		}
		t.Skipf("skipped: this test needs tmux on PATH (%v)", err)
	}
	var colours []swatch
	for _, s := range schemes {
		for _, c := range swatches(s) {
			if !slices.ContainsFunc(colours, func(o swatch) bool { return o.hex == c.hex }) {
				colours = append(colours, c)
			}
		}
	}
	slices.SortFunc(colours, func(a, b swatch) int { return bytes.Compare([]byte(a.hex), []byte(b.hex)) })
	// One line for each colour, its mark followed by one without colour, so
	// that tmux sends the colour again where two in a row round alike; the
	// screen has room for all of them and the line of the dead pane.
	var text bytes.Buffer
	for _, c := range colours {
		rgb := c.rgba()
		fmt.Fprintf(&text, "\x1b[38;2;%d;%d;%dm#\x1b[m|\n", rgb.R, rgb.G, rgb.B)
	}
	dir, err := os.MkdirTemp("", "aphr") // short: a socket path has at most 108 bytes (man 7 unix)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	file := filepath.Join(dir, "colours")
	if err := os.WriteFile(file, text.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	sock := filepath.Join(dir, "s")
	cmd := exec.Command(tmux, "-S", sock, "-f", os.DevNull,
		"set-option", "-g", "remain-on-exit", "on", ";", "set-option", "-g", "status", "off", ";",
		"new-session", "--", "cat", file)
	cmd.Env = []string{"TERM=xterm-256color", "PATH=" + os.Getenv("PATH"), "HOME=" + dir}
	t.Cleanup(func() { _ = exec.Command(tmux, "-S", sock, "kill-server").Run() })
	received := onTestPty(t, cmd, uint16(len(colours)+3))

	var got [][]byte
	for {
		got = sentIndexed.FindAll(received(), -1)
		if len(got) >= len(colours) {
			break
		}
		select {
		case <-t.Context().Done():
			t.Fatalf("tmux sent %d colours of %d: %q", len(got), len(colours), received())
		case <-time.After(10 * time.Millisecond):
		}
	}
	for i, c := range colours {
		sent, _ := strconv.Atoi(string(sentIndexed.FindSubmatch(got[i])[1]))
		if want := tmuxIndex(c.rgba()); sent != want {
			t.Errorf("tmux sends %d for %s (%s), want %d", sent, c.hex, c.name, want)
		}
	}
}
