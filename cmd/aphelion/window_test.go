package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// tuiFails runs `aphelion tui` in the environment e, with no terminal, and
// returns what it printed; the test fails unless it exits with a status
// other than 0.
func tuiFails(t *testing.T, e *windowEnv, environ []string) string {
	t.Helper()
	cmd := exec.Command(aphelionBinary(t), "tui")
	cmd.Env = environ
	out, err := cmd.CombinedOutput()
	if ee := (*exec.ExitError)(nil); !errors.As(err, &ee) || ee.ExitCode() == 0 {
		t.Fatalf("aphelion tui ended with %v, want a status other than 0; printed:\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(e.private(), "tmux.sock")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the window's tmux socket exists (%v), want no tmux server", err)
	}
	return string(out)
}

// onlyVersionCalls fails the test unless every tmux call in the log of
// logTmux asked only for the version on aphelion's socket: no call could
// start or reach a server.
func onlyVersionCalls(t *testing.T, e *windowEnv, log string) {
	t.Helper()
	want := []string{"-S", filepath.Join(e.private(), "tmux.sock"), "-V"}
	for _, c := range tmuxCalls(t, log) {
		if !slices.Equal(c, want) {
			t.Errorf("aphelion tui ran tmux %q, want only %q", c, want)
		}
	}
}

// Without tmux or Neovim on PATH, or with a tmux older than ADR 0025
// allows, `aphelion tui` names each program that is missing or older with
// the version it needs, exits with a status other than 0 and starts no tmux
// server (requirement "The window needs tmux and Neovim", scenarios "No
// tmux", "Neither program" and "Too old"; task 2.1). Fake programs stand in
// for tmux and nvim, so the test needs neither.
func TestTUINeedsTmuxAndNeovim(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name       string
		tmux, nvim string // the version each prints; "" leaves it off PATH
		want       []string
		notWant    string
	}{
		{"neither", "", "", []string{"tmux 3.2a or newer: not found on PATH", "Neovim (nvim) 0.7.0 or newer: not found on PATH"}, ""},
		{"only nvim", "", "NVIM v0.11.6", []string{"tmux 3.2a or newer: not found on PATH"}, "Neovim"},
		{"only tmux", "tmux 3.6", "", []string{"Neovim (nvim) 0.7.0 or newer: not found on PATH"}, "tmux 3.2a"},
		{"older tmux", "tmux 3.2", "NVIM v0.11.6", []string{"tmux 3.2a or newer: found tmux 3.2"}, "Neovim"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			e := newWindowEnv(t)
			e.path = e.bin // nothing else, so the real programs are not found
			var log string
			if c.tmux != "" {
				log = e.logTmux(t, "printf '%s\\n' '"+c.tmux+"'")
			}
			if c.nvim != "" {
				e.write(t, filepath.Join("bin", "nvim"), "#!/bin/sh\nprintf '%s\\n' '"+c.nvim+"'\n", 0o700)
			}
			out := tuiFails(t, e, e.environ())
			for _, w := range append(c.want, "the window of aphelion tui needs") {
				if !strings.Contains(out, w) {
					t.Errorf("printed %q, want it to say %q", out, w)
				}
			}
			if c.notWant != "" && strings.Contains(out, c.notWant) {
				t.Errorf("printed %q, which names %q, a program that is fine", out, c.notWant)
			}
			if log != "" {
				onlyVersionCalls(t, e, log)
			}
		})
	}
}

// Without XDG_RUNTIME_DIR `aphelion tui` says that the hub is off and why,
// and runs no tmux at all (requirement "Without a daemon the screen says
// how to start one", scenario "No runtime folder"; task 2.3).
func TestTUIWithoutRuntimeDir(t *testing.T) {
	t.Parallel()
	e := newWindowEnv(t)
	log := e.logTmux(t, "printf 'tmux 3.6\\n'")
	var environ []string
	for _, kv := range e.environ() {
		if !strings.HasPrefix(kv, "XDG_RUNTIME_DIR=") {
			environ = append(environ, kv)
		}
	}
	out := tuiFails(t, e, environ)
	if want := "the hub is off because XDG_RUNTIME_DIR is not set"; !strings.Contains(out, want) {
		t.Errorf("printed %q, want it to say %q", out, want)
	}
	if calls := tmuxCalls(t, log); calls != nil {
		t.Errorf("aphelion tui ran tmux %q, want no call", calls)
	}
}

// When the hub's folder is open to other accounts, `aphelion tui` names the
// folder, says so and starts no window (requirement "The sockets are in a
// folder only the user can read", scenario "Folder open to others"; task
// 2.3).
func TestTUIRefusesOpenFolder(t *testing.T) {
	t.Parallel()
	e := newWindowEnv(t)
	log := e.logTmux(t, "printf 'tmux 3.6\\n'")
	e.write(t, filepath.Join("bin", "nvim"), "#!/bin/sh\nprintf 'NVIM v0.11.6\\n'\n", 0o700)
	if err := os.Mkdir(e.private(), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(e.private(), 0o755); err != nil {
		t.Fatal(err)
	}
	out := tuiFails(t, e, e.environ())
	for _, w := range []string{e.private(), "other accounts can read"} {
		if !strings.Contains(out, w) {
			t.Errorf("printed %q, want it to say %q", out, w)
		}
	}
	onlyVersionCalls(t, e, log)
}

// `aphelion tui` creates the hub's folder with mode 0700 and starts its own
// tmux server there with the list in the first pane, no prefix key and no
// key bound but alt-w, alt-g, alt-n and alt-s, not one that the test's ~/.tmux.conf binds
// (requirements "The window runs on a tmux server of aphelion's own",
// scenario "No prefix key", and "The user's tmux and Neovim configuration
// stays as it is", scenario "The user's tmux keys are not read"; tasks 2.3,
// 2.4). It runs inside the user's tmux, with TMUX set, which tmux refuses
// unless aphelion removes TMUX.
func TestTUIStartsItsOwnServer(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	e.write(t, filepath.Join("home", ".tmux.conf"), "set -g prefix C-a\nbind-key -n F7 display-message user-key\n", 0o600)
	user := startUser(t, e, tmux, "sh")
	if keys := user.run("list-keys", "-T", "root"); !strings.Contains(keys, "F7") {
		t.Fatalf("the user's tmux does not bind F7 from ~/.tmux.conf; its root keys:\n%s", keys)
	}
	priv := e.privateServer(t, tmux)
	user.run("new-window", "-d", "--", aphelionBinary(t), "tui")
	waitUntil(t, "the list shows in the window's first pane", priv.shows("aphelion:0.0", listShown))

	fi, err := os.Stat(e.private())
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o700 {
		t.Errorf("the hub's folder has mode %v, want 0700", fi.Mode().Perm())
	}
	if got := priv.run("show-options", "-gv", "prefix"); got != "None" {
		t.Errorf("prefix is %q, want None", got)
	}
	var keys []string
	for l := range strings.SplitSeq(priv.run("list-keys"), "\n") {
		f := strings.Fields(l)
		if len(f) < 4 || f[1] != "-T" || f[2] != "root" {
			t.Fatalf("aphelion's tmux binds %q", l)
		}
		keys = append(keys, f[3])
	}
	if want := []string{"M-g", "M-n", "M-s", "M-w", "M-x", "M-z"}; !slices.Equal(keys, want) {
		t.Errorf("aphelion's tmux binds %q, want only alt-g, alt-n, alt-s, alt-w, alt-x and alt-z, the window's tmux keys", keys)
	}
}

// A second `aphelion tui` attaches to the same window: one session, one
// window, one list, two clients (requirement "One command opens the session
// list"; task 2.4).
func TestSecondTUIAttaches(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	user := startUser(t, e, tmux, "sh")
	priv := e.privateServer(t, tmux)
	user.run("new-window", "-d", "--", aphelionBinary(t), "tui")
	waitUntil(t, "the list shows", priv.shows("aphelion:0.0", listShown))
	user.run("new-window", "-d", "--", aphelionBinary(t), "tui")
	waitUntil(t, "two clients on the window", func() (bool, string) {
		out, _ := priv.try("list-clients", "-F", "#{client_session}")
		return out == "aphelion\naphelion", out
	})
	if got := priv.run("list-panes", "-s", "-t", "aphelion", "-F", "#{window_index}.#{pane_index}"); got != "0.0" {
		t.Errorf("aphelion's session has panes %q, want only the list, 0.0", got)
	}
	if got := priv.run("list-sessions", "-F", "#{session_name}"); got != "aphelion" {
		t.Errorf("aphelion's server has sessions %q, want one", got)
	}
}

// `aphelion tui` in a terminal inside the window, whose TMUX names the
// window's own server, as in a :terminal of its Neovim, says so and exits
// with a status other than 0; the window keeps its sessions, panes and
// clients, and gets no new one (requirement "The window does not open
// inside itself"). TMUX of the user's tmux still opens the window
// (TestTUIStartsItsOwnServer).
func TestTUIRefusesInsideItsWindow(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	_, priv := openWindow(t, e, tmux, termWidth, termHeight, listShown)
	// tmux names the window after the list's program some time after the
	// list has started, later on a busy machine (issue #159).
	waitUntil(t, "the window named after the list's program", func() (bool, string) {
		out := priv.format(listPane, "#{window_name} #{pane_current_command}")
		name, command, _ := strings.Cut(out, " ")
		return name == command, out
	})
	before := userState(priv)

	cmd := exec.Command(aphelionBinary(t), "tui")
	cmd.Env = append(e.environ(), "TMUX="+priv.sock+",1,0")
	out, err := cmd.CombinedOutput()
	if ee := (*exec.ExitError)(nil); !errors.As(err, &ee) || ee.ExitCode() == 0 {
		t.Errorf("aphelion tui ended with %v, want a status other than 0; printed:\n%s", err, out)
	}
	if want := "this terminal is inside its window"; !strings.Contains(string(out), want) {
		t.Errorf("aphelion tui printed %q, want it to say %q", out, want)
	}
	if after := userState(priv); after != before {
		t.Errorf("the window changed from\n%s\nto\n%s", before, after)
	}
}

// userState is what the user's tmux holds that aphelion must not change:
// its sessions, windows, panes, options and buffers, and its clients.
func userState(user tmuxServer) string {
	var b strings.Builder
	for _, args := range [][]string{
		{"list-sessions", "-F", "#{session_name} #{session_windows} #{session_attached}"},
		{"list-windows", "-a", "-F", "#{session_name}:#{window_index} #{window_name} #{window_layout}"},
		{"list-panes", "-a", "-F", "#{pane_id} #{pane_index} #{pane_width}x#{pane_height} #{pane_pid} #{pane_current_command}"},
		{"show-options", "-s"},
		{"show-options", "-g"},
		{"show-options", "-gw"},
		{"show-options", "-t", "user"},
		{"show-options", "-w", "-t", "user:0"},
		{"show-options", "-p", "-t", "user:0.0"},
		{"list-buffers"},
		{"list-clients", "-F", "#{client_pid} #{client_session}"},
	} {
		out, err := user.try(args...)
		b.WriteString(strings.Join(args, " ") + "\n" + out + "\n")
		if err != nil {
			b.WriteString(err.Error() + "\n")
		}
	}
	return b.String()
}

// `aphelion tui` typed into a shell in the user's tmux, with a terminal
// attached to it, runs the window, opens a session's code with enter, ends
// that Neovim with :q and quits with q, and the user's tmux is as it was:
// the same sessions, windows, panes, options and buffers, no client but the
// test's own (its client-attached hook logs each one), and every tmux call
// of aphelion tui and its children carried -S with aphelion's socket
// (requirement "The window runs on a tmux server of aphelion's own",
// scenario "Inside the user's tmux"; task 2.5).
func TestTUIInsideUsersTmux(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	serveHub(t, e, codeSession(t, "a", "session-a", e.folder(t, "a")))
	calls := e.logTmux(t, "exec '"+tmux+"' \"$@\"")
	attached := filepath.Join(e.base, "attached.log")
	// The user's tmux would rename its window after the program in it by itself.
	e.write(t, filepath.Join("home", ".tmux.conf"), "set-option -g automatic-rename off\n"+
		"set-hook -g client-attached \"run-shell 'echo #{client_pid} >> "+attached+"'\"\n", 0o600)
	user := startUser(t, e, tmux, "sh")
	priv := e.privateServer(t, tmux)
	// The terminal: a pane of a third server that runs the test's own client
	// of the user's tmux.
	term := newServer(t, e, tmux, filepath.Join(e.base, "term.sock"))
	term.run(slices.Concat([]string{"-f", os.DevNull}, terminal("term", termWidth, termHeight),
		[]string{"--", "env", "-u", "TMUX", tmux, "-S", user.sock, "attach-session", "-t", "user"})...)
	ownClient := term.run("display-message", "-p", "-t", "term:0.0", "#{pane_pid}")
	logged := func() (bool, string) {
		b, _ := os.ReadFile(attached)
		return strings.TrimSpace(string(b)) == ownClient, string(b)
	}
	waitUntil(t, "the user's tmux logs the test's client "+ownClient, logged)
	waitUntil(t, "the shell waits in the user's tmux", func() (bool, string) {
		out, _ := user.try("display-message", "-p", "-t", "user:0.0", "#{pane_current_command}")
		return out == "sh", out
	})
	before := userState(user)

	term.run("send-keys", "-t", "term:0.0", "-l", aphelionBinary(t)+" tui")
	term.run("send-keys", "-t", "term:0.0", "Enter")
	waitUntil(t, "the list shows in aphelion's window", priv.shows(listPane, "session-a"))
	waitUntil(t, "the terminal shows the list", term.shows("term:0.0", "session-a"))
	nvim := codeAfter(t, e, priv, func() { term.run("send-keys", "-t", "term:0.0", "Enter") })
	if got := mustExpr(t, e, nvim, "getcwd()"); got != filepath.Join(e.base, "a") {
		t.Errorf("Neovim works in %q, want session-a's folder", got)
	}
	term.run("send-keys", "-t", "term:0.0", ":q", "Enter")
	waitUntil(t, "the list takes the whole window", func() (bool, string) {
		out, _ := priv.try("display-message", "-p", "-t", listPane, "#{window_panes}")
		return out == "1", out
	})
	term.run("send-keys", "-t", "term:0.0", "q")
	waitUntil(t, "aphelion's tmux server ends", func() (bool, string) {
		out, err := priv.try("has-session")
		return err != nil, out
	})
	waitUntil(t, "the user's tmux is as before", func() (bool, string) {
		now := userState(user)
		return now == before, "before:\n" + before + "\nnow:\n" + now
	})
	if ok, saw := logged(); !ok {
		t.Errorf("the user's tmux saw clients %q, want only the test's own %s", saw, ownClient)
	}

	got := tmuxCalls(t, calls)
	if got == nil {
		t.Fatal("aphelion tui ran no tmux through the logging tmux on PATH")
	}
	sock := filepath.Join(e.private(), "tmux.sock")
	for _, c := range got {
		if len(c) < 2 || c[0] != "-S" || c[1] != sock {
			t.Errorf("aphelion ran tmux %q, want -S %s first", c, sock)
		}
	}
}
