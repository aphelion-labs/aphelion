package main

// Tests of what aphelion's window writes (issue #79, task 5.4), each on tmux
// servers of its own.

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/aphelion-labs/aphelion/internal/feed"
)

// filesIn lists every file and folder below dir, relative to it.
func filesIn(t *testing.T, dir string) []string {
	t.Helper()
	var got []string
	err := filepath.WalkDir(dir, func(p string, _ fs.DirEntry, err error) error {
		if err != nil || p == dir {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		got = append(got, rel)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// The list runs against a hub, follows a change, opens the key help, leaves
// it and quits with q, with HOME, the XDG folders, TMPDIR and the working
// folder each an empty folder; afterwards they hold nothing new except the
// hub's own socket and its folder, which the test made, so the window's
// tmux socket is gone too (requirement "The TUI writes only its sockets",
// scenario "Nothing written"; AC4, task 5.4). HOME holds no agent file, and
// the sessions are shown all the same (requirement "The TUI reads only the
// hub", scenario "Agent files absent").
func TestTUIWritesOnlyItsSockets(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	dirs := map[string]string{"HOME": e.home, "XDG_RUNTIME_DIR": e.runtime, "working folder": e.folder(t, "cwd")}
	vars := []string{"XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME", "XDG_CACHE_HOME", "TMPDIR"}
	var env []string
	for _, v := range vars {
		dirs[v] = e.folder(t, v)
		env = append(env, v+"="+dirs[v])
	}
	a, b := e.folder(t, "a"), e.folder(t, "b")
	evs := []feed.Event{codeSession(t, "a", "session-a", a), codeSession(t, "b", "session-b", b)}
	h := serveHub(t, e, evs...)
	user := newServer(t, e, tmux, filepath.Join(e.base, "user.sock"))
	priv := e.privateServer(t, tmux)
	user.run(append(append(terminal("user", termWidth, termHeight), "-c", dirs["working folder"], "--"),
		tuiInShell(t, env)...)...)
	keepDeadPanes(user)
	waitUntil(t, "the list shows two sessions", priv.listShows(sessionsBar+"2"))
	publish(t, h, evs[1:]...)
	waitUntil(t, "the list shows one session", priv.listShows(sessionsBar+"1"))
	priv.run("send-keys", "-t", listPane, "?")
	waitUntil(t, "the key help", priv.shows(listPane, helpShown))
	priv.run("send-keys", "-t", listPane, "?")
	waitUntil(t, "the key help closes", priv.shows(listPane, "session-b"))
	priv.run("send-keys", "-t", listPane, "q")
	tuiExits(t, user)

	for name, dir := range dirs {
		var want []string
		if name == "XDG_RUNTIME_DIR" {
			want = []string{"aphelion", filepath.Join("aphelion", "hub.sock")}
		}
		if got := filesIn(t, dir); !slices.Equal(got, want) {
			t.Errorf("%s holds %q, want %q", name, got, want)
		}
	}
}

// neovimOwn says whether rel, a path below the folder of variable name,
// is one that Neovim writes itself: its own folder below the XDG folders
// for state, data and cache, and its temporary folder below TMPDIR,
// nvim.<user> (`:help xdg`, `:help tempfile`).
func neovimOwn(name, rel string) bool {
	first, _, _ := strings.Cut(rel, string(filepath.Separator))
	switch name {
	case "XDG_STATE_HOME", "XDG_DATA_HOME", "XDG_CACHE_HOME":
		return first == "nvim"
	case "TMPDIR":
		return strings.HasPrefix(first, "nvim.")
	}
	return false
}

// The list starts a stand-in agent that writes nothing in the window's
// folder, below a Neovim there, with HOME, the XDG folders, TMPDIR and the
// working folder each an empty folder; those then hold nothing new but the
// hub's socket, the window's sockets, the folder that holds them, and what
// Neovim writes itself; after q and y the window's sockets are gone too
// (requirement "The TUI writes only its sockets", scenario "Starting an
// agent writes nothing of aphelion's"; task 5.4 of change 10).
func TestStartingAgentWritesNothing(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	withStandIn(t, e)
	e.write(t, filepath.Join("path", "claude"), "#!/bin/sh\necho 'stand-in ready'\nwhile IFS= read -r line; do :; done\n", 0o700)
	dirs := map[string]string{"HOME": e.home, "XDG_RUNTIME_DIR": e.runtime, "working folder": e.folder(t, "cwd")}
	var env []string
	for _, v := range []string{"XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME", "XDG_CACHE_HOME", "TMPDIR"} {
		dirs[v] = e.folder(t, v)
		env = append(env, v+"="+dirs[v])
	}
	serveHub(t, e)
	user := newServer(t, e, tmux, filepath.Join(e.base, "user.sock"))
	priv := e.privateServer(t, tmux)
	user.run(append(append(terminal("user", termWidth, termHeight), "-c", dirs["working folder"], "--"),
		tuiInShell(t, env)...)...)
	keepDeadPanes(user)
	waitUntil(t, "the list shows no session", priv.listShows(noSessions))
	typeKeys(user, "a")
	waitUntil(t, "the folder question", priv.shows(listPane, "Start an agent in"))
	typeKeys(user, "Enter")
	waitUntil(t, "the stand-in runs below the code", priv.shows(agentPane, "stand-in ready"))
	focusIs(t, priv, "2")
	// Asked through tmux: a Neovim client of the test's own, with the
	// test's environment, would write its log below HOME.
	waitUntil(t, "Neovim in the working folder above the agent", func() (bool, string) {
		got := priv.format(codePane, "#{pane_current_command} #{pane_current_path}")
		return got == "nvim "+dirs["working folder"], got
	})

	ours := map[string]bool{"aphelion": true, filepath.Join("aphelion", "hub.sock"): true}
	written := func(window bool) {
		t.Helper()
		for name, dir := range dirs {
			for _, rel := range filesIn(t, dir) {
				socket := window && name == "XDG_RUNTIME_DIR" && socketRE.MatchString(filepath.Base(rel)) && filepath.Dir(rel) == "aphelion"
				if allowed := socket || name == "XDG_RUNTIME_DIR" && ours[rel] || neovimOwn(name, rel); !allowed {
					t.Errorf("%s holds %s", name, rel)
				}
			}
		}
	}
	written(true)
	typeKeys(user, "M-w")
	focusIs(t, priv, "0")
	typeKeys(user, "q")
	waitUntil(t, "the quit question", priv.shows(listPane, askedYes))
	// y ends a question that Neovim has not answered, and Neovim 0.9.5, which
	// puts it, then leaves its own socket in XDG_RUNTIME_DIR (issue #159).
	waitUntil(t, "Neovim answers", func() (bool, string) {
		ok, saw := priv.shows(listPane, askedNoAnswer)()
		return !ok, saw
	})
	typeKeys(user, "y")
	tuiExits(t, user)
	written(false)
}

// fileState is what a configuration file must keep: its content and its
// modification time.
type fileState struct {
	content []byte
	mtime   time.Time
}

// configState reads every file of the test's tmux and Neovim
// configuration: ~/.tmux.conf and the files below ~/.config/tmux and
// ~/.config/nvim.
func configState(t *testing.T, e *windowEnv) map[string]fileState {
	t.Helper()
	state := map[string]fileState{}
	add := func(p string) {
		fi, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if fi.IsDir() {
			return
		}
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		state[p] = fileState{b, fi.ModTime()}
	}
	add(filepath.Join(e.home, ".tmux.conf"))
	for _, d := range []string{"tmux", "nvim"} {
		dir := filepath.Join(e.home, ".config", d)
		for _, f := range filesIn(t, dir) {
			add(filepath.Join(dir, f))
		}
	}
	return state
}

// longAgo is the modification time the test gives each configuration file,
// so that a file written again, even in the same second, has another.
var longAgo = time.Date(2020, time.January, 1, 0, 0, 0, 0, time.UTC)

// Opening two sessions' code, switching between them and quitting leaves
// every file of the test's tmux and Neovim configuration with the same
// content and modification time. Neovim's own swap, undo and history files
// go to its state and data folders, as when the user runs it (requirement
// "The user's tmux and Neovim configuration stays as it is", scenario
// "Files unchanged"; AC4, task 5.4).
func TestConfigFilesUnchanged(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	e.write(t, filepath.Join("home", ".tmux.conf"), "set -g prefix C-a\n", 0o600)
	e.write(t, filepath.Join("home", ".config", "tmux", "tmux.conf"), "set -g mouse on\n", 0o600)
	e.write(t, filepath.Join("home", ".config", "nvim", "lua", "extra.lua"), "vim.opt.undofile = true\n", 0o600)
	e.nvimInit = "require('extra')\n"
	sessionsAB(t, e)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	keepDeadPanes(user)
	for p := range configState(t, e) {
		if err := os.Chtimes(p, longAgo, longAgo); err != nil {
			t.Fatal(err)
		}
	}
	before := configState(t, e)

	editSession(t, e, priv)
	priv.run("send-keys", "-t", listPane, "j")
	codeAfter(t, e, priv, func() { priv.run("send-keys", "-t", listPane, "Enter") })
	priv.run("send-keys", "-t", listPane, "k", "Enter")
	waitUntil(t, "session-a's code is shown again", user.shows(userPane, "edited-line"))
	asks(t, priv)
	priv.run("send-keys", "-t", listPane, "y")
	tuiExits(t, user)

	after := configState(t, e)
	if len(after) != len(before) {
		t.Errorf("the configuration holds %d files, want %d", len(after), len(before))
	}
	for p, b := range before {
		if a := after[p]; !bytes.Equal(a.content, b.content) || !a.mtime.Equal(b.mtime) {
			t.Errorf("%s changed: %q at %v, was %q at %v", p, a.content, a.mtime, b.content, b.mtime)
		}
	}
}
