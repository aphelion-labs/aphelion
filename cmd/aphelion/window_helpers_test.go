package main

// Helpers for the tests of aphelion's window (issue #79): the built binary,
// an environment of the test's own, tmux servers of the test's own, and a
// wait that ends at the test's deadline. Every test of the window runs on
// tmux servers of its own with its own HOME and XDG_RUNTIME_DIR (issue #79,
// definition of done).

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// pollEvery is how often a test looks again at a condition it waits for.
// It changes only how soon the test notices, never whether it passes: the
// wait ends at the test's own deadline (waitUntil).
const pollEvery = 10 * time.Millisecond

// The size of the stand-in terminal: drawing A of the change's design.md.
const termWidth, termHeight = "120", "36"

// listShown is what the list shows while no daemon runs, which every window
// test has: proof that the list runs in the window's first pane.
const listShown = "No aphelion daemon is running"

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
// definition of done; CI installs both).
func needWindowPrograms(t *testing.T) string {
	t.Helper()
	for _, p := range []string{"nvim", "tmux"} {
		if _, err := exec.LookPath(p); err != nil {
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
	path                     string // PATH
}

func newWindowEnv(t *testing.T) *windowEnv {
	t.Helper()
	base, err := os.MkdirTemp("", "aph")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(base) })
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

// logTmux puts a program named tmux first on PATH that logs each call's
// arguments, separated by tabs, one call to a line, and then runs then, a
// shell command. It returns the log's path.
func (e *windowEnv) logTmux(t *testing.T, then string) string {
	t.Helper()
	log := filepath.Join(e.base, "tmux-calls.log")
	e.write(t, filepath.Join("bin", "tmux"), "#!/bin/sh\nIFS='\t'\nprintf '%s\\n' \"$*\" >> '"+log+"'\n"+then+"\n", 0o700)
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
	for line := range strings.SplitSeq(strings.TrimSuffix(string(b), "\n"), "\n") {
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

// shows says whether the pane target shows text, and what it shows.
func (s tmuxServer) shows(target, text string) func() (bool, string) {
	return func() (bool, string) {
		out, _ := s.try("capture-pane", "-p", "-t", target)
		return strings.Contains(out, text), out
	}
}

// waitUntil polls cond until it holds and fails the test when the test's
// deadline (go test -timeout) comes first. It has no time limit of its own:
// how long tmux and Neovim take to start depends on the machine, and only
// the test's own limit says how long is too long. cond also returns what it
// saw, for the failure message.
func waitUntil(t *testing.T, what string, cond func() (bool, string)) {
	t.Helper()
	deadline, limited := t.Deadline()
	for {
		ok, saw := cond()
		if ok {
			return
		}
		if limited && time.Now().After(deadline) {
			t.Fatalf("%s: not by the test's deadline; last saw:\n%s", what, saw)
		}
		select {
		case <-t.Context().Done():
			t.Fatalf("%s: test ended; last saw:\n%s", what, saw)
		case <-time.After(pollEvery):
		}
	}
}

// startUser starts a tmux server standing for the user's own, on its own
// socket, with a session "user" of termWidth by termHeight whose window runs
// program. It reads ~/.tmux.conf of the test's HOME, as the user's tmux
// does.
func startUser(t *testing.T, e *windowEnv, tmux string, program ...string) tmuxServer {
	t.Helper()
	s := newServer(t, e, tmux, filepath.Join(e.base, "user.sock"))
	s.run(append([]string{"new-session", "-d", "-s", "user", "-x", termWidth, "-y", termHeight, "--"}, program...)...)
	return s
}

// privateServer returns aphelion's tmux server of the test, which `aphelion tui`
// starts, and ends it when the test ends.
func (e *windowEnv) privateServer(t *testing.T, tmux string) tmuxServer {
	t.Helper()
	return newServer(t, e, tmux, filepath.Join(e.private(), "tmux.sock"))
}
