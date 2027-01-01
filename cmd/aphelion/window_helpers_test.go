package main

// Helpers for the tests of aphelion's window (issue #79): the built binary,
// an environment of the test's own, tmux servers of the test's own, and a
// wait that ends when the test run's deadline is near. Every test of the
// window runs on tmux servers of its own with its own HOME and
// XDG_RUNTIME_DIR (issue #79, definition of done).

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/aphelion-labs/aphelion/internal/daemon"
	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/hub"
	"github.com/aphelion-labs/aphelion/internal/session"
	"github.com/aphelion-labs/aphelion/internal/tickets"
)

// pollEvery is how often a test looks again at a condition it waits for.
// It changes only how soon the test notices, never whether it passes: the
// wait ends near the test run's own deadline (waitUntil).
const pollEvery = 10 * time.Millisecond

// The size of the stand-in terminal: drawing A of the change's design.md.
const termWidth, termHeight = "120", "36"

// listShown is what the list shows while no daemon runs, which every window
// test has: proof that the list runs in the window's first pane.
const listShown = "No aphelion daemon is running"

// The icons of the Nerd Fonts' Material Design set, from which every icon of
// the list comes, and those of a waiting state (ADR 0053, "Icons").
const (
	firstIcon, lastIcon = '\U000F0001', '\U000F1AF0'
	iconsOfWaiting      = "\U000F033E\U000F0186\U000F009A"
	iconList, iconCode  = "\U000F0572", "\U000F0174"
	iconAgent           = "\U000F06A9"
	iconExited          = "\U000F0156"
	iconFolder          = "\U000F024B"
)

// chipEnd is the slanted end of the chip in a title bar, for which a space
// stands without colour, as before the terminal has said how many colours it
// has; level is what a screen shows with that space in both cases, so that a
// test waits for the same words (ADR 0053, "Surfaces and title bars").
const chipEnd = "\ue0bc"

func level(screen string) string { return strings.ReplaceAll(screen, chipEnd, " ") }

// codeTitle is the start of the code's title bar of a session named name
// (level; requirement "The code's title names its session").
func codeTitle(name string) string { return iconCode + " Code   " + name }

// drawnAcross says whether the first w cells of the first line of pane have
// a background of their own: the list draws each cell of its lines on a
// surface of the scheme once it has drawn itself w cells wide.
func drawnAcross(priv tmuxServer, pane string, w int) func() (bool, string) {
	return func() (bool, string) {
		out, _ := priv.try("capture-pane", "-p", "-e", "-N", "-t", pane)
		head, _, _ := strings.Cut(out, "\n")
		return paintedCells(head) >= w, out
	}
}

// sgr matches an escape sequence that sets a style, and its parameters.
var sgr = regexp.MustCompile(`\x1b\[([0-9;]*)m`)

// paintedCells is the number of cells at the start of line, a line of
// capture-pane -e, that have a background of their own.
func paintedCells(line string) int {
	n, painted := 0, false
	for len(line) > 0 {
		if loc := sgr.FindStringSubmatchIndex(line); loc != nil && loc[0] == 0 {
			ps := strings.Split(line[loc[2]:loc[3]], ";")
			for i := 0; i < len(ps); i++ {
				switch p := ps[i]; {
				case p == "" || p == "0" || p == "49":
					painted = false
				case p == "38" || p == "48":
					painted = painted || p == "48"
					i += 2
					if i < len(ps) && ps[i-1] == "2" {
						i += 2
					}
				case len(p) == 2 && p[0] == '4', len(p) == 3 && strings.HasPrefix(p, "10"):
					painted = true
				}
			}
			line = line[loc[1]:]
			continue
		}
		if !painted {
			return n
		}
		_, size := utf8.DecodeRuneInString(line)
		line, n = line[size:], n+1
	}
	return n
}

// shownRow is a row of the list as its pane shows it: its state's icon, its
// name and status joined by one space, and whether it ends with the mark of
// a session on screen.
type shownRow struct {
	icon     rune
	text     string
	onScreen bool
}

// onScreenMark is the icon at the end of the row of a session on screen,
// after a space (side-by-side requirement "The list marks the sessions on
// screen"; draft ADR 0061, OD 13).
const onScreenMark = " \U000F0208"

// colGaps parts a row: the list puts two spaces or more between a name and
// its status and between a status and the details beside the list. Without
// colour Bubble Tea can move over them with a tab, which capture-pane of
// tmux 3.6 shows (seen 2026-12-29).
var colGaps = regexp.MustCompile(`(?: {2,}|\t)[ \t]*`)

// tabStop is the distance between tmux's tab stops in a pane, eight columns
// (screen_reset_tabs in tmux's screen.c).
const tabStop = 8

// untab is line, a line of a capture of a pane, with each tab as the blank
// cells it moved over up to the next tab stop: Bubble Tea can move over
// blank cells with a tab, which capture-pane of tmux 3.6 shows, depending on
// what the pane showed there before (issue #159).
func untab(line string) string {
	var b strings.Builder
	col := 0
	for _, r := range line {
		if r == '\t' {
			n := tabStop - col%tabStop
			b.WriteString(strings.Repeat(" ", n))
			col += n
			continue
		}
		b.WriteRune(r)
		col++
	}
	return b.String()
}

// shownRows are the rows of the list in out, a capture of its pane: each
// line whose second cell holds an icon, after the selection's mark or the
// space in its place, and a status after its name. The details' first line,
// the selected session's icon and its name alone, ends the list.
func shownRows(out string) []shownRow {
	var rows []shownRow
	for _, l := range strings.Split(out, "\n") {
		r := []rune(l)
		if len(r) < 2 || r[1] < firstIcon || r[1] > lastIcon {
			continue
		}
		parts := colGaps.Split(strings.TrimSpace(string(r[2:])), -1)
		if len(parts) < 2 {
			break
		}
		status, mark := strings.CutSuffix(parts[1], onScreenMark)
		rows = append(rows, shownRow{r[1], parts[0] + " " + status, mark})
	}
	return rows
}

// built is aphelion, built once for all tests that run the binary.
var built struct {
	once      sync.Once
	dir, path string
	err       error
}

func TestMain(m *testing.M) {
	code := m.Run()
	if built.dir != "" {
		_ = os.RemoveAll(built.dir)
	}
	os.Exit(code)
}

// aphelionBinary returns the path of aphelion built from this package, so
// that a test runs `aphelion tui` as a user does and tmux can start it.
func aphelionBinary(t *testing.T) string {
	t.Helper()
	built.once.Do(func() {
		if built.dir, built.err = os.MkdirTemp("", "aph-bin"); built.err != nil {
			return
		}
		built.path = filepath.Join(built.dir, "aphelion")
		out, err := exec.Command("go", "build", "-o", built.path, ".").CombinedOutput()
		if err != nil {
			built.err = errors.New(string(out))
		}
	})
	if built.err != nil {
		t.Fatalf("go build: %v", built.err)
	}
	return built.path
}

// needWindowPrograms returns the path of the real tmux, and skips the test
// when tmux or nvim is not on PATH: such a test needs both (issue #79,
// definition of done). CI installs both, so where CI is set, as GitHub
// Actions sets it, the test fails instead and cannot pass by skipping.
func needWindowPrograms(t *testing.T) string {
	t.Helper()
	for _, p := range []string{"nvim", "tmux"} {
		if _, err := exec.LookPath(p); err != nil {
			if os.Getenv("CI") != "" {
				t.Fatalf("this test of the window needs %s on PATH (%v)", p, err)
			}
			t.Skipf("skipped: this test of the window needs %s on PATH (%v)", p, err)
		}
	}
	tmux, _ := exec.LookPath("tmux")
	return tmux
}

// windowEnv is the environment of one test: a short folder of its own,
// because a socket path is limited to 108 bytes (man 7 unix) and the paths
// of t.TempDir() can be longer, with HOME, XDG_RUNTIME_DIR (mode 0700) and
// a folder of programs first on PATH below it.
type windowEnv struct {
	base, home, runtime, bin string
	path                     string   // PATH
	nvimInit                 string   // more Lua for the test's Neovim configuration
	tuiEnv                   []string // more variables for `aphelion tui`, such as NO_COLOR=1
	stopHub                  func()   // ends the hub that serveHub started last, as when the daemon stops
}

// What waitUntil knows of the window tests, which run at the same time
// (issue #159), each with its own programs and folder.
var waits struct {
	sync.Mutex
	started   map[string]time.Time // when each running test made its environment, by the test's name
	toEnd     time.Duration        // the longest a test took from its end until its programs had ended
	outOfTime bool                 // a wait has ended because the test run's deadline was near
}

// newWindowEnv makes the test's environment. A test of the window calls
// t.Parallel first: it shares nothing with the others (issue #159).
func newWindowEnv(t *testing.T) *windowEnv {
	t.Helper()
	started := time.Now()
	waits.Lock()
	out := waits.outOfTime
	if waits.started == nil {
		waits.started = map[string]time.Time{}
	}
	if _, ok := waits.started[t.Name()]; !ok {
		waits.started[t.Name()] = started
	}
	waits.Unlock()
	if out {
		t.Skip("skipped: an earlier test failed waiting until the test run's deadline was near")
	}
	base, err := os.MkdirTemp("", "aph")
	if err != nil {
		t.Fatal(err)
	}
	var ended time.Time // when the test ended, just before its cleanups
	context.AfterFunc(t.Context(), func() {
		waits.Lock()
		ended = time.Now()
		waits.Unlock()
	})
	t.Cleanup(func() {
		// Runs last of the test's cleanups, after its tmux servers ended:
		// the process with a Neovim's buffers, which its TUI started, can
		// outlive the server (window.Server.Close says why). The folder goes
		// once they are gone, so that none writes into it again.
		for pids := running(t, base); len(pids) > 0; pids = running(t, base) {
			for _, pid := range pids {
				_ = syscall.Kill(pid, syscall.SIGKILL)
			}
			time.Sleep(pollEvery)
		}
		_ = os.RemoveAll(base)
		waits.Lock()
		if !ended.IsZero() {
			waits.toEnd = max(waits.toEnd, time.Since(ended))
		}
		if waits.started[t.Name()].Equal(started) {
			delete(waits.started, t.Name())
		}
		waits.Unlock()
	})
	e := &windowEnv{
		base: base, home: filepath.Join(base, "home"), runtime: filepath.Join(base, "run"), bin: filepath.Join(base, "bin"),
	}
	for _, d := range []string{e.home, e.runtime, e.bin} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	e.path = e.bin + string(os.PathListSeparator) + os.Getenv("PATH")
	return e
}

// running returns the processes whose arguments name a path below dir, the
// test's folder: its tmux servers and its Neovims, each with its socket,
// including the process with the buffers that Neovim's TUI starts.
func running(t *testing.T, dir string) []int {
	t.Helper()
	out, err := exec.Command("ps", "-A", "-o", "pid=", "-o", "args=").Output()
	if err != nil {
		t.Fatalf("ps: %v", err)
	}
	var pids []int
	for line := range strings.SplitSeq(string(out), "\n") {
		pid, args, _ := strings.Cut(strings.TrimSpace(line), " ")
		if n, err := strconv.Atoi(pid); err == nil && n != os.Getpid() && strings.Contains(args, dir+string(filepath.Separator)) {
			pids = append(pids, n)
		}
	}
	return pids
}

// nothingRuns waits until no process of the test's folder runs (requirement
// "Nothing of the window runs after quitting").
func (e *windowEnv) nothingRuns(t *testing.T) {
	t.Helper()
	waitUntil(t, "no process of the window runs", func() (bool, string) {
		left := running(t, e.private())
		return len(left) == 0, fmt.Sprint("still running: ", left)
	})
}

// environ is the whole environment of the test's programs: nothing of the
// developer's, so no TMUX either. LANG says the terminal takes UTF-8.
func (e *windowEnv) environ() []string {
	return []string{
		"HOME=" + e.home, "XDG_RUNTIME_DIR=" + e.runtime, "PATH=" + e.path,
		"LANG=C.UTF-8", "TERM=xterm-256color",
	}
}

// private is the hub's folder, which holds the window's sockets.
func (e *windowEnv) private() string { return filepath.Join(e.runtime, "aphelion") }

// write writes content to the file name below base, for example a
// configuration file below home.
func (e *windowEnv) write(t *testing.T, name, content string, perm os.FileMode) string {
	t.Helper()
	p := filepath.Join(e.base, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), perm); err != nil {
		t.Fatal(err)
	}
	return p
}

// folder creates the folder name below base, a session's folder, and
// returns its path.
func (e *windowEnv) folder(t *testing.T, name string) string {
	t.Helper()
	p := filepath.Join(e.base, name)
	if err := os.Mkdir(p, 0o700); err != nil {
		t.Fatal(err)
	}
	return p
}

// logTmux puts a program named tmux first on PATH that logs each call's
// arguments, separated by tabs, each call ended by a NUL byte, because an
// argument such as Neovim's Lua can hold line ends, and then runs then, a
// shell command. It returns the log's path.
func (e *windowEnv) logTmux(t *testing.T, then string) string {
	t.Helper()
	log := filepath.Join(e.base, "tmux-calls.log")
	e.write(t, filepath.Join("bin", "tmux"), "#!/bin/sh\nIFS='\t'\nprintf '%s\\0' \"$*\" >> '"+log+"'\n"+then+"\n", 0o700)
	return log
}

// tmuxCalls reads the log of logTmux: the arguments of each call.
func tmuxCalls(t *testing.T, log string) [][]string {
	t.Helper()
	b, err := os.ReadFile(log)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var calls [][]string
	for line := range strings.SplitSeq(strings.TrimSuffix(string(b), "\x00"), "\x00") {
		calls = append(calls, strings.Split(line, "\t"))
	}
	return calls
}

// tmuxServer is a tmux server of the test's own, run with the real tmux.
type tmuxServer struct {
	t    *testing.T
	tmux string // the real tmux
	sock string
	env  []string
}

// newServer returns the tmux server on sock and ends it when the test ends,
// whoever started it.
func newServer(t *testing.T, e *windowEnv, tmux, sock string) tmuxServer {
	t.Helper()
	s := tmuxServer{t: t, tmux: tmux, sock: sock, env: e.environ()}
	t.Cleanup(func() { _, _ = s.try("kill-server") })
	return s
}

// try runs tmux with args on the server.
func (s tmuxServer) try(args ...string) (string, error) {
	cmd := exec.Command(s.tmux, append([]string{"-S", s.sock}, args...)...)
	cmd.Env = s.env
	out, err := cmd.CombinedOutput()
	return strings.TrimSuffix(string(out), "\n"), err
}

// run runs tmux with args on the server and fails the test if it fails.
func (s tmuxServer) run(args ...string) string {
	s.t.Helper()
	out, err := s.try(args...)
	if err != nil {
		s.t.Fatalf("tmux %s: %v: %s", strings.Join(args, " "), err, out)
	}
	return out
}

// noServer is what tmux says first when the server of a socket has ended, and
// then the socket's path (client.c). Where none has started yet, the path
// does not exist and tmux says something else.
const noServer = "no server running on "

// ended says whether the server has ended, and what tmux says of it. A
// server without sessions takes new clients until it has ended, and drops
// them ("server exited unexpectedly"), so a test that starts one again on the
// same socket waits for this first (issue #159).
func (s tmuxServer) ended() (bool, string) {
	out, _ := s.try("has-session")
	return strings.HasPrefix(out, noServer), out
}

// closeTerminal closes the terminal that shows the window, and waits until
// its tmux has ended and aphelion's knows that it is gone.
func closeTerminal(t *testing.T, user, priv tmuxServer) {
	t.Helper()
	user.run("kill-session", "-t", "user")
	waitUntil(t, "the terminal's tmux ends", user.ended)
	waitUntil(t, "the window has no client", func() (bool, string) {
		out, err := priv.try("list-clients")
		return err == nil && out == "", out
	})
}

// shows says whether the pane target shows text, and what it shows (level).
func (s tmuxServer) shows(target, text string) func() (bool, string) {
	return func() (bool, string) {
		out, _ := s.try("capture-pane", "-p", "-t", target)
		out = level(out)
		return strings.Contains(out, text), out
	}
}

// waitUntil polls cond until it holds and fails the test when the test
// run's deadline (go test -timeout) is near. It has no time limit of its
// own: how long tmux and Neovim take to start depends on the machine, and
// only the run's own limit says how long is too long. At the deadline
// itself, go test ends without saying what the test waited for and without
// ending the test's programs, so the wait leaves time to end them (timeToEnd).
// cond also returns what it saw, for the failure message. A wait for what a
// terminal shows ends at once when the terminal's tmux has ended, for
// example in a crash (endedTerminal).
func waitUntil(t *testing.T, what string, cond func() (bool, string)) {
	t.Helper()
	toEnd := timeToEnd(t)
	deadline, limited := t.Deadline()
	for {
		ok, saw := cond()
		if ok {
			return
		}
		if endedTerminal.MatchString(saw) {
			t.Fatalf("%s: never, the terminal's tmux has ended; last saw:\n%s", what, saw)
		}
		if limited && time.Until(deadline) <= toEnd {
			waits.Lock()
			waits.outOfTime = true
			waits.Unlock()
			t.Fatalf("%s: not before the test run's deadline was near; last saw:\n%s", what, saw)
		}
		select {
		case <-t.Context().Done():
			t.Fatalf("%s: test ended; last saw:\n%s", what, saw)
		case <-time.After(pollEvery):
		}
	}
}

// endedTerminal matches what a condition saw when it asked a tmux server that
// has ended and whose socket lies in the test's folder itself (newWindowEnv).
// Those are the terminals, which only the test starts, so none comes back
// while it waits. aphelion's own tmux, in a folder below, can start again.
var endedTerminal = regexp.MustCompile(regexp.QuoteMeta(noServer) + `\S*/aph\d+/[^/\s]+\.sock`)

// timeToEnd is what waitUntil leaves before the deadline: the longest a test
// took from its end until its programs had ended. The tests run at the same
// time, so a test's own length says little of that (issue #159). Until a
// test has ended, it is as long as t, or the test it runs in, has run since
// it made its environment, which for the first tests includes building
// aphelion.
func timeToEnd(t *testing.T) time.Duration {
	waits.Lock()
	defer waits.Unlock()
	if waits.toEnd > 0 {
		return waits.toEnd
	}
	for name := t.Name(); ; {
		if started, ok := waits.started[name]; ok {
			return time.Since(started)
		}
		i := strings.LastIndex(name, "/")
		if i < 0 {
			return 0
		}
		name = name[:i]
	}
}

// startUser starts a tmux server standing for the user's own, on its own
// socket, with a session "user" of termWidth by termHeight whose window runs
// program. It reads ~/.tmux.conf of the test's HOME, as the user's tmux
// does.
func startUser(t *testing.T, e *windowEnv, tmux string, program ...string) tmuxServer {
	t.Helper()
	s := newServer(t, e, tmux, filepath.Join(e.base, "user.sock"))
	s.run(append(append(terminal("user", termWidth, termHeight), "--"), program...)...)
	return s
}

// terminal are the tmux commands that start a detached session name of
// width columns by height lines, which stands for a terminal of that size;
// the program to run in it follows them. tmux 3.2a, the oldest that aphelion
// accepts (ADR 0025), makes a detached session 80 by 24 despite -x and
// -y, so resize-window gives the window its size, and the program starts
// only then, in place of cat. tmux 3.6 ends its server when window-size is
// manual for every window before such a session starts (issue #133).
func terminal(name, width, height string) []string {
	return []string{
		"new-session", "-d", "-s", name, "-x", width, "-y", height, "--", "cat", ";",
		"resize-window", "-t", name, "-x", width, "-y", height, ";",
		"respawn-pane", "-k", "-t", name,
	}
}

// A terminal of the tests keeps the size it was given, with every tmux that
// aphelion accepts (issue #133).
func TestTerminalKeepsItsSize(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	s := newServer(t, e, tmux, filepath.Join(e.base, "term.sock"))
	s.run(append(terminal("term", termWidth, termHeight), "--", "cat")...)
	if got, want := s.format("term", "#{window_width} #{window_height}"), termWidth+" "+termHeight; got != want {
		t.Errorf("the terminal is %s, want %s", got, want)
	}
}

// privateServer returns aphelion's tmux server of the test, which `aphelion tui`
// starts, and ends it when the test ends.
func (e *windowEnv) privateServer(t *testing.T, tmux string) tmuxServer {
	t.Helper()
	return newServer(t, e, tmux, filepath.Join(e.private(), "tmux.sock"))
}

// serveHub serves evs on the hub's socket of e, as the daemon would, until
// the test or e.stopHub ends it, and returns the hub for later lists.
func serveHub(t *testing.T, e *windowEnv, evs ...feed.Event) *hub.Hub {
	t.Helper()
	if err := os.MkdirAll(e.private(), 0o700); err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("unix", daemon.HubSocket(e.runtime))
	if err != nil {
		t.Fatal(err)
	}
	// As the daemon does once it listens: the list looks again on this
	// change, when it was refused between the socket's file and the listener.
	if err := os.Chmod(daemon.HubSocket(e.runtime), 0o600); err != nil {
		t.Fatal(err)
	}
	h := hub.New(tickets.New(tickets.Options{}), nil, nil) // no database: the list makes no project or knowledge call
	publish(t, h, evs...)
	srv := &http.Server{Handler: h.Handler()}
	go func() { _ = srv.Serve(ln) }()
	e.stopHub = func() { _ = srv.Close() }
	t.Cleanup(e.stopHub)
	return h
}

// publish makes evs the hub's newest list.
func publish(t *testing.T, h *hub.Hub, evs ...feed.Event) {
	t.Helper()
	if err := h.Publish(evs); err != nil {
		t.Fatal(err)
	}
}

// codeSession is a working session of this machine named name, in the
// folder cwd.
func codeSession(t *testing.T, id, name, cwd string) feed.Event {
	t.Helper()
	host, err := os.Hostname()
	if err != nil {
		t.Fatal(err)
	}
	return feed.Event{SessionID: id, Name: name, Status: session.StatusWorking, CWD: cwd, Machine: host}
}

// testNvimVar is a global variable that the test's Neovim configuration
// sets, to show that the user's own configuration loads.
const testNvimVar = "aphelion_test_config"

// exitedWith stands before the exit status that tuiInShell prints.
const exitedWith = "aphelion tui exited with status "

// tuiInShell is a program for the user's tmux: a shell that runs `aphelion tui`
// with the variables env, each NAME=value, and then prints its exit status
// on the terminal, for tuiExits. The user's tmux is not asked for it: up to
// 3.5a, a tmux built with utempter, as Ubuntu 24.04's 3.4 is, can miss that
// a program has ended and then never knows its status (tmux 3.6 sends
// itself SIGCHLD after utempter_remove_record in server-fn.c).
func tuiInShell(t *testing.T, env []string) []string {
	t.Helper()
	program := append([]string{"sh", "-c", `"$@"; echo "` + exitedWith + `$?"`, "sh", "env"}, env...)
	return append(program, aphelionBinary(t), "tui")
}

// openWindow runs `aphelion tui`, with the variables of e.tuiEnv, in a
// session of the user's tmux of width by height, with a Neovim
// configuration under the test's HOME, and waits until the list shows the
// session first, the name of a session the hub serves. It returns the
// user's tmux and aphelion's.
func openWindow(t *testing.T, e *windowEnv, tmux, width, height, first string) (user, priv tmuxServer) {
	t.Helper()
	e.write(t, filepath.Join("home", ".config", "nvim", "init.lua"), "vim.g."+testNvimVar+" = 1\n"+e.nvimInit, 0o600)
	user = newServer(t, e, tmux, filepath.Join(e.base, "user.sock"))
	priv = e.privateServer(t, tmux)
	user.run(append(append(terminal("user", width, height), "--"), tuiInShell(t, e.tuiEnv)...)...)
	waitUntil(t, "the list shows "+first, priv.listShows(first))
	return user, priv
}

// tmuxStyle matches a style of tmux in a format, such as #[fg=#e3c78a].
var tmuxStyle = regexp.MustCompile(`#\[[^\]]*\]`)

// listBar is the text of the list's title bar without the focus, as the list
// gave it to its pane: without styles, each ## one # (level).
func (s tmuxServer) listBar() string {
	out, _ := s.try("display-message", "-p", "-t", listPane, "#{@aphelion_bar_off}")
	const hash = "\x00" // a doubled #, which starts no style
	return level(strings.ReplaceAll(tmuxStyle.ReplaceAllString(strings.ReplaceAll(out, "##", hash), ""), hash, "#"))
}

// listShows says whether the list's pane or its title bar shows text, and
// what they show.
func (s tmuxServer) listShows(text string) func() (bool, string) {
	return func() (bool, string) {
		ok, out := s.shows(listPane, text)()
		bar := s.listBar()
		return ok || strings.Contains(bar, text), bar + "\n" + out
	}
}

// sessionsBar is what the list's title bar says before the number of
// sessions, and noSessions what it says while the hub serves none (level).
const (
	sessionsBar = "Sessions   "
	noSessions  = sessionsBar + "0"
)

// listPane and codePane are the list's pane and the code's pane of
// aphelion's window.
const listPane, codePane = "aphelion:0.0", "aphelion:0.1"

// format is the tmux format f for target.
func (s tmuxServer) format(target, f string) string {
	s.t.Helper()
	return s.run("display-message", "-p", "-t", target, f)
}

// openCode presses enter in the list and returns what codeAfter returns.
func openCode(t *testing.T, e *windowEnv, priv tmuxServer) string {
	t.Helper()
	return codeAfter(t, e, priv, func() { priv.run("send-keys", "-t", listPane, "Enter") })
}

// codeAfter runs enter, which presses enter in the list, waits until the
// code's pane shows another Neovim than before, one that answers, and
// returns its socket.
func codeAfter(t *testing.T, e *windowEnv, priv tmuxServer, enter func()) string {
	t.Helper()
	shown := func() string {
		out, _ := priv.try("display-message", "-p", "-t", "aphelion:0", "#{window_panes} #{pane_id}")
		return out
	}
	before := shown()
	enter()
	waitUntil(t, "new code beside the list", func() (bool, string) {
		now := shown()
		return strings.HasPrefix(now, "2 ") && now != before, now
	})
	sock := filepath.Join(e.private(), "nvim-"+strings.TrimPrefix(priv.format(codePane, "#{pane_id}"), "%")+".sock")
	waitUntil(t, "Neovim answers on "+sock, func() (bool, string) {
		out, err := nvimExpr(e, sock, "1")
		return err == nil && out == "1", out
	})
	return sock
}

// nvimExpr evaluates the Vim expression expr in the Neovim on sock. The nvim
// that asks logs nowhere: where it cannot make its log folder, it leaves a
// file .nvimlog in the folder of the test (`:help $NVIM_LOG_FILE`).
func nvimExpr(e *windowEnv, sock, expr string) (string, error) {
	cmd := exec.Command("nvim", "--server", sock, "--remote-expr", expr)
	cmd.Env = append(e.environ(), "NVIM_LOG_FILE="+os.DevNull)
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// quitNeovim ends the Neovim on sock, whose it names, with :qa! once it
// answers, which one that has just started does not yet; the caller waits
// until it has ended. That Neovim takes the keys before it answers them, and
// when it has ended before its answer is sent, as on a busy machine, nvim
// --remote-send says "Invalid channel" (issue #159).
func quitNeovim(t *testing.T, e *windowEnv, sock, whose string) {
	t.Helper()
	waitUntil(t, whose+" Neovim answers", func() (bool, string) {
		out, err := nvimExpr(e, sock, "1")
		return err == nil && out == "1", out
	})
	out, err := exec.Command("nvim", "--server", sock, "--remote-send", "<C-\\><C-N>:qa!<CR>").CombinedOutput()
	if err != nil && !strings.Contains(string(out), "Invalid channel") {
		t.Fatalf("%s Neovim: %v: %s", whose, err, out)
	}
}

// mustExpr is nvimExpr that fails the test when Neovim does not answer.
func mustExpr(t *testing.T, e *windowEnv, sock, expr string) string {
	t.Helper()
	out, err := nvimExpr(e, sock, expr)
	if err != nil {
		t.Fatalf("Neovim on %s: %s: %v: %s", sock, expr, err, out)
	}
	return out
}
