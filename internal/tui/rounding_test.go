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
// as tmux writes it with xterm-256color's setaf, and the number after it
// without colour. Where tmux draws the whole screen at once, it moves the
// cursor between the colour and the mark.
var sentIndexed = regexp.MustCompile(`\x1b\[38;5;(\d+)m(?:\r|\n|\x1b\[[\d;]*H)*#(?:\x1b\(B|\x1b\[[\d;]*m)+(\d+)\|`)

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
	// One line for each colour, its mark followed by the colour's number
	// without colour, so that tmux sends the colour again where two in a row
	// round alike, and a mark is known however often tmux draws it; the
	// screen has room for all of them and the line of the cursor. cat then
	// waits on the terminal, because tmux scrolls the pane of a program that
	// has ended, and the first mark could be gone before it is drawn.
	var text bytes.Buffer
	for i, c := range colours {
		rgb := c.rgba()
		fmt.Fprintf(&text, "\x1b[38;2;%d;%d;%dm#\x1b[m%d|\n", rgb.R, rgb.G, rgb.B, i)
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
		"set-option", "-g", "status", "off", ";", "new-session", "--", "cat", file, "-")
	cmd.Env = []string{"TERM=xterm-256color", "PATH=" + os.Getenv("PATH"), "HOME=" + dir}
	t.Cleanup(func() { _ = exec.Command(tmux, "-S", sock, "kill-server").Run() })
	received := onTestPty(t, cmd, uint16(len(colours)+1))

	got := map[string]string{} // the palette colour sent for each colour, by its number
	for {
		for _, m := range sentIndexed.FindAllStringSubmatch(string(received()), -1) {
			got[m[2]] = m[1]
		}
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
		if sent, want := got[strconv.Itoa(i)], strconv.Itoa(tmuxIndex(c.rgba())); sent != want {
			t.Errorf("tmux sends %q for %s (%s), want %s", sent, c.hex, c.name, want)
		}
	}
}
