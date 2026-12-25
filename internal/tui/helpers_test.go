package tui

import (
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/exp/teatest/v2"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/hub"
	"github.com/aphelion-labs/aphelion/internal/session"
)

// waitFor bounds how long a test waits for the screen to change.
const waitFor = 10 * time.Second

// The sizes the tests draw at: the ux persona's 80x24 (ADR 0011) and the
// 120x36 that PoC 01's demo was recorded at (design.md, "Tests").
const (
	smallW, smallH = 80, 24
	largeW, largeH = 120, 36
)

// home is the made-up home folder of the drawings' sessions.
const home = "/home/dev"

// at parses an RFC 3339 time.
func at(s string) *time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return &t
}

// drawn are the made-up sessions of drawings A and B in design.md, shaped
// like the golden fixtures in testdata/feed/claude-code, in session_id order
// as the hub serves them.
func drawn() []feed.Event {
	wt := home + "/work/aphelion/.worktrees/"
	return []feed.Event{
		{
			SessionID: "0c1f", Name: "squash-fix", Status: "compacting",
			CWD: wt + "58-squash", Branch: "58-squash-fix",
			Activity:    &session.Activity{Action: "Read", Target: "internal/hub/hub.go"},
			StartedAt:   at("2026-12-24T12:40:11Z"),
			StatusFacts: []session.Fact{{Text: `registry: status "compacting" since 2026-12-24T14:01:52Z`}},
		},
		{
			SessionID: "2b7e", Name: "review-53", Status: session.StatusWaitingQuestion,
			CWD: wt + "53-review", Branch: "53-review-fixes",
			Activity:  &session.Activity{Action: "AskUserQuestion"},
			StartedAt: at("2026-12-24T11:58:30Z"),
			StatusFacts: []session.Fact{
				{Text: "transcript: AskUserQuestion at 2026-12-24T13:55:02Z has no tool_result"},
				{Text: "hook: PreToolUse for AskUserQuestion at 2026-12-24T13:55:02Z"},
			},
		},
		{
			SessionID: "4d02", Name: "hub-docs", Status: session.StatusWorking,
			CWD: home + "/work/aphelion", Branch: "main",
			Activity:    &session.Activity{Action: "Edit", Target: "docs/daemon.md"},
			StartedAt:   at("2026-12-24T10:15:44Z"),
			StatusFacts: []session.Fact{{Text: `registry: status "busy" since 2026-12-24T14:00:31Z`}},
		},
		{
			SessionID: "5e93", Name: "9-tui-list", Status: session.StatusWaitingPermission,
			CWD: wt + "9-tui-list", Branch: "9-tui-live-list-of-the-sessions-on-this-machine",
			Activity:  &session.Activity{Action: "Bash", Target: "go test ./internal/tui/..."},
			StartedAt: at("2026-12-24T09:02:17Z"),
			StatusFacts: []session.Fact{
				{Text: "hook: PermissionRequest for Bash at 2026-12-24T14:02:07Z"},
				{Text: `registry: status "waiting", waitingFor "permission prompt" since 2026-12-24T14:02:07Z`},
			},
		},
		{
			SessionID: "8a40", Name: "crashed", Status: session.StatusExited,
			CWD: wt + "56-port", Branch: "56-pin-hook-port",
			Activity:  &session.Activity{Action: "Bash", Target: "go test ./..."},
			StartedAt: at("2026-12-24T08:30:05Z"),
			StatusFacts: []session.Fact{
				{Text: "registry: entry for pid 4301 has no live process"},
				{Text: "transcript: last written 2026-12-24T13:48:20Z"},
			},
		},
		{
			SessionID: "c6d1", Name: "Nightly dependency audit", Status: session.StatusIdleLong,
			CWD: home + "/work/aphelion", Branch: "main",
			Activity: &session.Activity{
				Action: "Bash",
				Target: `go list -m -u -json all | jq -r 'select(.Update != null) | .Path + " " + .Update.Version'`,
			},
			StartedAt: at("2026-12-24T03:00:01Z"),
			StatusFacts: []session.Fact{
				{Text: `registry: status "idle" since 2026-12-24T13:20:40Z`},
				{Text: "hook: Notification idle_prompt at 2026-12-24T13:21:40Z"},
			},
		},
	}
}

// listed is the model at w by h after the hub sent evs, as one list.
func listed(w, h int, evs ...feed.Event) Model {
	m := Model{home: home}
	m = update(m, tea.WindowSizeMsg{Width: w, Height: h})
	return update(m, listMsg(hub.List{Sessions: evs}))
}

// update hands msg to m and returns the new model.
func update(m Model, msg tea.Msg) Model {
	next, _ := m.Update(msg)
	return next.(Model)
}

// press hands m a key press for each key name, as tea.Key.String names it.
func press(m Model, names ...string) Model {
	for _, n := range names {
		m = update(m, keyPress(n))
	}
	return m
}

// keyPress is the key press that tea.Key.String names n.
func keyPress(n string) tea.KeyPressMsg {
	switch n {
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "ctrl+c":
		return tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
	}
	r := []rune(n)[0]
	return tea.KeyPressMsg{Code: r, Text: n}
}

// plain is the screen of m without styles, as a terminal without colour
// shows it.
func plain(m Model) string { return ansi.Strip(m.screen()) }

// screenShot holds the newest screen of a running program.
type screenShot struct {
	mu  sync.Mutex
	now string
}

func (s *screenShot) set(v string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.now = v
}

func (s *screenShot) get() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.now
}

// wait waits until the screen meets ok and returns it.
func (s *screenShot) wait(t *testing.T, what string, ok func(string) bool) string {
	t.Helper()
	deadline := time.Now().Add(waitFor)
	for {
		if v := s.get(); ok(v) {
			return v
		}
		if time.Now().After(deadline) {
			t.Fatalf("screen does not %s within %s; it shows:\n%s", what, waitFor, s.get())
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// waitText waits until the screen holds text.
func (s *screenShot) waitText(t *testing.T, text string) string {
	t.Helper()
	return s.wait(t, fmt.Sprintf("show %q", text), func(v string) bool { return strings.Contains(v, text) })
}

// probe is the model with its screen, without styles, recorded after each
// message, so a test can wait for what the user would see.
type probe struct {
	Model
	shot *screenShot
}

func (p probe) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	next, cmd := p.Model.Update(msg)
	p.Model = next.(Model)
	p.shot.set(plain(p.Model))
	return p, cmd
}

// run runs the list of the hub at sock on a w by h terminal with no colour
// (design.md, "Tests") until the test ends.
func run(t *testing.T, sock string, w, h int) (*teatest.TestModel, *screenShot) {
	t.Helper()
	shot := &screenShot{}
	tm := teatest.NewTestModel(t, probe{New(t.Context(), sock, home), shot},
		teatest.WithInitialTermSize(w, h))
	return tm, shot
}

// quit presses q and returns the final screen without styles.
func quit(t *testing.T, tm *teatest.TestModel) string {
	t.Helper()
	tm.Type("q")
	final := tm.FinalModel(t, teatest.WithFinalTimeout(waitFor))
	return plain(final.(probe).Model)
}

// shortDir returns a new empty folder whose path is short enough for a Unix
// socket below it, which Linux limits to 108 bytes (man 7 unix); the paths
// of t.TempDir() can be longer.
func shortDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "aph")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir
}

// sockIn is the hub's socket below runtime, as the daemon places it
// (daemon.HubSocket).
func sockIn(runtime string) string { return filepath.Join(runtime, "aphelion", "hub.sock") }

// testHub is a real internal/hub served on a Unix socket in the daemon's
// order: folder, listen, then chmod (internal/daemon/hubsocket.go).
type testHub struct {
	*hub.Hub
	srv *http.Server
}

// serve starts a hub on sock with evs as its first list.
func serve(t *testing.T, sock string, evs ...feed.Event) *testHub {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(sock), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(sock); err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(sock, 0o600); err != nil {
		t.Fatal(err)
	}
	h := &testHub{Hub: hub.New(), srv: &http.Server{}}
	h.srv.Handler = h.Handler()
	h.publish(t, evs...)
	go func() { _ = h.srv.Serve(ln) }()
	t.Cleanup(h.stop)
	return h
}

// publish makes evs the hub's newest list.
func (h *testHub) publish(t *testing.T, evs ...feed.Event) {
	t.Helper()
	if err := h.Publish(evs); err != nil {
		t.Fatal(err)
	}
}

// stop ends the hub and every connection to it, as a daemon that exits does,
// and removes its socket.
func (h *testHub) stop() { _ = h.srv.Close() }
