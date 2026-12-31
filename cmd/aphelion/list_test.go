package main

// Tests of what the window does when its list ends by itself (issue #79),
// each on tmux servers of its own with a real Neovim.

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

// endList sends sig to the list's process and waits until its pane is gone:
// the window's first pane then shows code, or there is none.
func endList(t *testing.T, priv tmuxServer, sig syscall.Signal) {
	t.Helper()
	pid, err := strconv.Atoi(priv.format(listPane, "#{pane_pid}"))
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.Kill(pid, sig); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "the list's pane closes", func() (bool, string) {
		out, _ := priv.try("list-panes", "-a", "-F", "#{pane_pid}")
		return !strings.Contains("\n"+out+"\n", "\n"+strconv.Itoa(pid)+"\n"), out
	})
}

// openAgain closes the terminal that shows the window, if it is still there,
// and runs `aphelion tui` in a new one.
func openAgain(t *testing.T, e *windowEnv, user tmuxServer) {
	t.Helper()
	_, _ = user.try("kill-server")
	waitUntil(t, "the user's tmux ends", func() (bool, string) {
		out, err := user.try("has-session")
		return err != nil, out
	})
	user.run(append(append(terminal("user", termWidth, termHeight), "--"), tuiInShell(t, e.tuiEnv)...)...)
	keepDeadPanes(user)
}

// When the list cannot start, `aphelion tui` ends, says why on the terminal
// after the window has closed, exits with a status other than 0 and leaves
// nothing running (requirement "Nothing of the window runs after
// quitting"). The list cannot watch an XDG_RUNTIME_DIR it may not read.
func TestListErrorOnTerminal(t *testing.T) {
	t.Parallel()
	if os.Getuid() == 0 {
		t.Skip("skipped: root may read every folder")
	}
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	if err := os.Chmod(e.runtime, 0o300); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(e.runtime, 0o700) })
	user := startUser(t, e, tmux, "cat")
	e.privateServer(t, tmux)
	keepDeadPanes(user)
	user.run(append([]string{"respawn-pane", "-k", "-t", userPane, "--"}, tuiInShell(t, nil)...)...)
	waitUntil(t, "aphelion tui ends", func() (bool, string) {
		out, _ := user.try("display-message", "-p", "-t", userPane, "#{pane_dead}")
		return out == "1", out
	})
	screen := strings.ReplaceAll(user.run("capture-pane", "-p", "-J", "-t", userPane), "\n", " ")
	for _, want := range []string{"watch XDG_RUNTIME_DIR " + e.runtime, "permission denied", exitedWith + "1"} {
		if !strings.Contains(screen, want) {
			t.Errorf("the terminal does not show %q:\n%s", want, screen)
		}
	}
	e.nothingRuns(t)
	if _, err := os.Lstat(filepath.Join(e.private(), "tmux.sock")); err == nil {
		t.Error("the tmux socket is left")
	}
}

// When the list ends with an error while code is open, `aphelion tui` ends
// and says so, the code stays open with its unsaved edit, and the next
// `aphelion tui` shows it beside a new list (requirement "Closing the
// terminal closes nothing").
func TestListErrorKeepsCode(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	sessionsAB(t, e)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	keepDeadPanes(user)
	sock := editSession(t, e, priv)
	nvim := priv.format(codePane, "#{pane_pid}")

	endList(t, priv, syscall.SIGINT)
	waitUntil(t, "aphelion tui ends", func() (bool, string) {
		out, _ := user.try("display-message", "-p", "-t", userPane, "#{pane_dead}")
		return out == "1", out
	})
	screen := strings.ReplaceAll(user.run("capture-pane", "-p", "-J", "-t", userPane), "\n", " ")
	for _, want := range []string{"the list ended", "interrupted", "stays open", exitedWith + "1"} {
		if !strings.Contains(screen, want) {
			t.Errorf("the terminal does not show %q:\n%s", want, screen)
		}
	}
	openAgain(t, e, user)
	backWithList(t, e, user, priv, sock, nvim)
}

// A killed list takes no code with it, and the next `aphelion tui` starts
// the list again: beside the code that was shown, or alone when only code
// out of sight is left (requirements "Closing the terminal closes nothing"
// and "Each opened session keeps its Neovim").
func TestKilledListComesBack(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	for _, shown := range []bool{true, false} {
		t.Run("code shown "+strconv.FormatBool(shown), func(t *testing.T) {
			t.Parallel()
			e := newWindowEnv(t)
			sessionsAB(t, e)
			user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
			sock := editSession(t, e, priv)
			nvim := priv.format(codePane, "#{pane_pid}")
			if !shown { // session-b's code takes the place of session-a's
				priv.run("send-keys", "-t", listPane, "j")
				codeAfter(t, e, priv, func() { priv.run("send-keys", "-t", listPane, "Enter") })
			}
			endList(t, priv, syscall.SIGKILL)
			if !shown {
				priv.run("kill-pane", "-t", listPane) // session-b's code, now the first pane
			}
			openAgain(t, e, user)
			waitUntil(t, "the list shows again", priv.listShows(sessionsBar+"2"))
			if !shown {
				if got := priv.format(listPane, "#{window_panes}"); got != "1" {
					t.Errorf("the list shares its window with %s other panes, want none", got)
				}
				priv.run("send-keys", "-t", listPane, "Enter")
			}
			backWithList(t, e, user, priv, sock, nvim)
		})
	}
}

// backWithList checks that the window shows the list and beside it
// session-a's Neovim, the process nvim with its unsaved edit on sock, and
// that quitting names the edit and ends everything.
func backWithList(t *testing.T, e *windowEnv, user, priv tmuxServer, sock, nvim string) {
	t.Helper()
	waitUntil(t, "the list shows again", priv.shows(listPane, "session-b"))
	waitUntil(t, "session-a's code is beside the list", func() (bool, string) {
		out, _ := priv.try("list-panes", "-t", "aphelion:0", "-F", "#{pane_index} #{pane_pid}")
		return strings.HasSuffix(out, "\n1 "+nvim), out
	})
	waitUntil(t, "the terminal shows the edit", user.shows(userPane, "edited-line"))
	if got := mustExpr(t, e, sock, "&modified .. getline(1)"); got != "1edited-line" {
		t.Errorf("session-a's Neovim has modified and line 1 %q, want the unsaved edit", got)
	}
	// A third of 120 columns at most: the new list fits its pane as before.
	waitUntil(t, "the list's pane fits its rows", func() (bool, string) {
		w := paneWidth(t, priv, listPane)
		return w <= 40, strconv.Itoa(w)
	})
	asks(t, priv)
	waitUntil(t, "the question names hub.go", lineAfter(priv, "Not saved, would be lost", "hub.go"))
	priv.run("send-keys", "-t", listPane, "y")
	tuiExits(t, user)
	e.nothingRuns(t)
}
