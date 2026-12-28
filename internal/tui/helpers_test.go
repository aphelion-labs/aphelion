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
	"github.com/aphelion-labs/aphelion/internal/tickets"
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

// now is the made-up time the drawings of issue #72 are drawn at: the local
// date is 2026-12-25 (design.md of change 72, "The screen"), in UTC.
var now = *at("2026-12-25T15:00:00Z")

// clockAt returns a clock that always reads t, in t's zone.
func clockAt(t time.Time) func() time.Time { return func() time.Time { return t } }

// fact is a status fact with text observed at the RFC 3339 time when, or
// with no time when when is "".
func fact(text, when string) session.Fact {
	f := session.Fact{Text: text}
	if when != "" {
		f.At = *at(when)
	}
	return f
}

// drawn are the made-up sessions of drawings A, B and C in design.md of
// change 72, shaped like the golden fixtures in testdata/feed/claude-code, in
// session_id order as the hub serves them.
func drawn() []feed.Event {
	wt := home + "/work/aphelion/.worktrees/"
	return []feed.Event{
		{
			SessionID: "0c1f", Name: "squash-fix", Status: "compacting",
			CWD: wt + "58-squash", Branch: "58-squash-fix",
			Activity:    &session.Activity{Action: "Read", Target: "internal/hub/hub.go", At: *at("2026-12-25T14:01:40Z")},
			StartedAt:   at("2026-12-24T12:40:11Z"),
			StatusFacts: []session.Fact{fact("Compacting (registry)", "2026-12-25T14:01:52Z")},
		},
		{
			SessionID: "2b7e", Name: "review-53", Status: session.StatusWaitingQuestion,
			CWD: wt + "53-review", Branch: "53-review-fixes",
			Activity:  &session.Activity{Action: "AskUserQuestion", At: *at("2026-12-25T13:55:02Z"), Running: true},
			StartedAt: at("2026-12-24T11:58:30Z"),
			StatusFacts: []session.Fact{
				fact("Asked a question, no answer yet (transcript)", "2026-12-25T13:55:02Z"),
				fact("Asked a question (hook)", "2026-12-25T13:55:02Z"),
			},
		},
		{
			SessionID: "4d02", Name: "hub-docs", Status: session.StatusWorking,
			CWD: home + "/work/aphelion", Branch: "main",
			Activity:    &session.Activity{Action: "Edit", Target: "docs/daemon.md", At: *at("2026-12-25T14:00:31Z")},
			StartedAt:   at("2026-12-24T10:15:44Z"),
			StatusFacts: []session.Fact{fact("Busy (registry)", "2026-12-25T14:00:31Z")},
		},
		{
			SessionID: "5e93", Name: "9-tui-list", Status: session.StatusWaitingPermission,
			CWD: wt + "9-tui-list", Branch: "9-tui-live-list-of-the-sessions-on-this-machine",
			Activity: &session.Activity{
				Action: "Bash", Target: "go test ./internal/tui/... -run TestScreens -count=1",
				At: *at("2026-12-25T14:02:05Z"), Running: true,
			},
			StartedAt: at("2026-12-24T09:02:17Z"),
			StatusFacts: []session.Fact{
				fact("Asked to use Bash (hook)", "2026-12-25T14:02:07Z"),
				fact("Waiting for permission prompt (registry)", "2026-12-25T14:02:07Z"),
			},
		},
		{
			SessionID: "8a40", Name: "old-port-test", Status: session.StatusExited,
			CWD: wt + "56-port", Branch: "56-pin-hook-port",
			Activity:  &session.Activity{Action: "Bash", Target: "go test ./...", At: *at("2026-12-25T13:48:00Z")},
			StartedAt: at("2026-12-24T08:30:05Z"),
			StatusFacts: []session.Fact{
				fact("Process 4301 is not live (registry)", ""),
				fact("Last written (transcript)", "2026-12-25T13:48:20Z"),
			},
		},
		{
			SessionID: "c6d1", Name: "Nightly dependency audit", Status: session.StatusIdleLong,
			CWD: home + "/work/aphelion", Branch: "main",
			// The daemon caps the target at 60 runes, … included (daemon
			// requirement "Activity reports the latest action").
			Activity: &session.Activity{
				Action: "Bash", Target: `go list -m -u -json all | jq -r 'select(.Update != null) | …`,
				At: *at("2026-12-24T09:11:30Z"),
			},
			StartedAt: at("2026-12-24T03:00:01Z"),
			StatusFacts: []session.Fact{
				fact("Idle (registry)", "2026-12-24T09:12:40Z"),
				fact("Reported idle (hook)", "2026-12-24T09:13:40Z"),
			},
		},
	}
}

// twelve are the twelve sessions of drawing D: those of drawn and six more.
func twelve() []feed.Event {
	more := func(id, name, status, started string) feed.Event {
		return feed.Event{
			SessionID: id, Name: name, Status: status, CWD: home + "/work/aphelion", Branch: "main",
			StartedAt: at(started),
		}
	}
	hookPort := more("e310", "hook-port", session.StatusIdle, "2026-12-24T14:00:00Z")
	hookPort.Activity = &session.Activity{Action: "Edit", Target: "docs/daemon.md", At: *at("2026-12-25T13:40:12Z")}
	hookPort.StatusFacts = []session.Fact{
		fact("Idle (registry)", "2026-12-25T13:41:02Z"),
		fact("Reported idle (hook)", "2026-12-25T13:42:02Z"),
	}
	return append(drawn(),
		more("d1a0", "feed-schema", session.StatusWorking, "2026-12-24T11:00:00Z"),
		more("d2b0", "overlap-view", session.StatusWorking, "2026-12-24T12:00:00Z"),
		more("e200", "mcp-tools", session.StatusIdle, "2026-12-24T13:00:00Z"),
		hookPort,
		more("e420", "docs-sweep", session.StatusIdle, "2026-12-24T15:00:00Z"),
		more("f530", "spike-watch", session.StatusExited, "2026-12-24T16:00:00Z"),
	)
}

// titleRow is the row of the title bar that tmux draws above the list's
// pane, so that in a terminal h rows high the list's pane has h - titleRow
// (window-look requirement "Each area has a title bar").
const titleRow = 1

// paneOf is the size of the list's pane in a terminal w by h.
func paneOf(w, h int) tea.WindowSizeMsg { return tea.WindowSizeMsg{Width: w, Height: h - titleRow} }

// listed is the model in a terminal w by h after the hub sent evs, as one
// list.
func listed(w, h int, evs ...feed.Event) Model {
	m := Model{home: home, clock: clockAt(now)}
	m = update(m, paneOf(w, h))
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
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	}
	if c, ok := strings.CutPrefix(n, "ctrl+"); ok {
		return tea.KeyPressMsg{Code: []rune(c)[0], Mod: tea.ModCtrl}
	}
	if c, ok := strings.CutPrefix(n, "alt+"); ok {
		return tea.KeyPressMsg{Code: []rune(c)[0], Mod: tea.ModAlt}
	}
	r := []rune(n)[0]
	return tea.KeyPressMsg{Code: r, Text: n}
}

// plain is the screen of m without styles, as a terminal without colour
// shows it, with no spaces at the end of a line.
func plain(m Model) string { return chars(m.screen()) }

// chars are the characters of screen, with no spaces at the end of a line:
// a surface fills its lines with spaces, which a screen without colour
// leaves out.
func chars(screen string) string {
	lines := strings.Split(ansi.Strip(screen), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	return strings.Join(lines, "\n")
}

// sessionsBar is what the list's title bar, drawn without colour, says before
// the number of sessions: the chip's pad, a space in place of its slanted end
// and the space after it.
const sessionsBar = kindList + "   "

// screenShot holds the newest screen of a running program, without its
// styles below the text of its title bar, and with its styles.
type screenShot struct {
	mu              sync.Mutex
	now, withStyles string
}

func (s *screenShot) set(m Model) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.withStyles = m.screen()
	s.now = listBarText(m) + "\n" + chars(s.withStyles)
}

func (s *screenShot) get() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.now
}

// styled is the newest screen with its styles.
func (s *screenShot) styled() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.withStyles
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

// probe is the model with its screen recorded after each message, so a test
// can wait for what the user would see.
type probe struct {
	Model
	shot *screenShot
}

func (p probe) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	next, cmd := p.Model.Update(msg)
	p.Model = next.(Model)
	p.shot.set(p.Model)
	return p, cmd
}

// run runs the list of the hub at sock in its pane below its title bar in a
// w by h terminal with no colour (design.md, "Tests"), with its clock at
// now, until the test ends; opts are further options of the test's program.
func run(t *testing.T, sock string, w, h int, opts ...teatest.TestOption) (*teatest.TestModel, *screenShot) {
	t.Helper()
	return runIn(t, nil, sock, w, h, opts...)
}

// runIn is run with the list in the window win, or outside a window when
// win is nil.
func runIn(t *testing.T, win Window, sock string, w, h int, opts ...teatest.TestOption) (*teatest.TestModel, *screenShot) {
	t.Helper()
	shot := &screenShot{}
	m := New(t.Context(), sock, home)
	m.clock, m.win = clockAt(now), win
	pane := paneOf(w, h)
	tm := teatest.NewTestModel(t, probe{m, shot}, append(opts, teatest.WithInitialTermSize(pane.Width, pane.Height))...)
	return tm, shot
}

// quit presses q and returns the final screen without styles below the text
// of its title bar.
func quit(t *testing.T, tm *teatest.TestModel) string {
	t.Helper()
	tm.Type("q")
	final := tm.FinalModel(t, teatest.WithFinalTimeout(waitFor)).(probe).Model
	return listBarText(final) + "\n" + plain(final)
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
	h := &testHub{Hub: hub.New(tickets.New(tickets.Options{}), nil, nil), srv: &http.Server{}}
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
