//go:build linux

// The recorded inputs need the fake /proc, which only Linux liveness reads.

package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/aphelion-labs/aphelion/internal/daemon"
	"github.com/aphelion-labs/aphelion/internal/hubdb"
	"github.com/aphelion-labs/aphelion/internal/tui"
)

// shownScreen holds the newest screen of the list, without styles.
type shownScreen struct {
	mu  sync.Mutex
	now string
}

// probe is the list with its screen recorded after each message.
type probe struct {
	tui.Model
	shown *shownScreen
}

func (p probe) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	next, cmd := p.Model.Update(msg)
	p.Model = next.(tui.Model)
	p.shown.mu.Lock()
	defer p.shown.mu.Unlock()
	p.shown.now = ansi.Strip(p.Model.View().Content)
	return p, cmd
}

// waitText waits until the screen shows text.
func (s *shownScreen) waitText(t *testing.T, text string) {
	t.Helper()
	s.wait(t, fmt.Sprintf("show %q", text), func(now string) bool { return strings.Contains(now, text) })
}

// waitRows waits until the screen shows n rows of sessions.
func (s *shownScreen) waitRows(t *testing.T, n int) {
	t.Helper()
	s.wait(t, fmt.Sprintf("show %d rows", n), func(now string) bool { return len(shownRows(now)) == n })
}

// wait waits until the screen meets ok.
func (s *shownScreen) wait(t *testing.T, what string, ok func(string) bool) {
	t.Helper()
	deadline := time.Now().Add(waitFor)
	for {
		s.mu.Lock()
		now := s.now
		s.mu.Unlock()
		if ok(now) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("screen does not %s within %s; it shows:\n%s", what, waitFor, now)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// The list first says that no daemon runs, and shows the sessions of aphelion
// daemon with the recorded inputs, with no key pressed, once the daemon
// starts after it. The daemon's own socket code runs, so the test covers the
// real order of listen and chmod (requirement "The TUI connects by itself
// when a daemon starts", scenario "Daemon starts later"; ADR 0019,
// Confirmation).
func TestTUIShowsDaemonStartedLater(t *testing.T) {
	// A socket path is limited to 108 bytes (man 7 unix), and the paths of
	// t.TempDir() can be longer.
	runtimeDir, err := os.MkdirTemp("", "aph")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(runtimeDir) })
	sock := daemon.HubSocket(runtimeDir)

	shown := &shownScreen{}
	const width, height = 80, 24 // the ux persona's size (ADR 0011)
	p := tea.NewProgram(probe{tui.New(t.Context(), sock, ""), shown},
		tea.WithInput(nil), tea.WithOutput(io.Discard), tea.WithoutSignals(),
		tea.WithWindowSize(width, height))
	listDone := make(chan error, 1)
	go func() {
		_, err := p.Run()
		listDone <- err
	}()
	shown.waitText(t, "No aphelion daemon is running")

	claudeDir, hookDir := copyRecorded(t)
	env := recordedEnv(claudeDir, hookDir)
	env.hubSocket, env.hubDB = sock, hubdb.Path(t.TempDir(), "")
	ctx, stop := context.WithCancel(context.Background())
	daemonDone := make(chan error, 1)
	go func() { daemonDone <- runDaemon(ctx, nil, io.Discard, env) }()
	shown.waitRows(t, recordedSessions)

	p.Quit()
	stop()
	for name, done := range map[string]<-chan error{"list": listDone, "daemon": daemonDone} {
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("%s: %v", name, err)
			}
		case <-time.After(waitFor):
			t.Fatalf("%s still running %s after it was stopped", name, waitFor)
		}
	}
}
