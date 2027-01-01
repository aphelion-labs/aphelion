package main

// Tests that open code can always be reached, whatever happens to its
// session (issue #79), each on tmux servers of its own with a real Neovim.

import (
	"os"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/session"
)

// rowReads waits until the list has one row with name and it reads status.
func rowReads(t *testing.T, priv tmuxServer, name, status string) {
	t.Helper()
	waitUntil(t, "one row "+name+" that reads "+status, func() (bool, string) {
		out, _ := priv.try("capture-pane", "-p", "-t", listPane)
		rows := 0
		for _, r := range shownRows(out) {
			if r.text == name+" "+status {
				rows++
			}
		}
		return rows == 1, out
	})
}

// codeIs waits until the code beside the list is the process nvim, and has
// the focus when focus is set.
func codeIs(t *testing.T, priv tmuxServer, nvim string, focus bool) {
	t.Helper()
	want := nvim + " 1"
	if !focus {
		want = nvim + " 0"
	}
	waitUntil(t, "process "+nvim+" beside the list, focus "+strconv.FormatBool(focus), func() (bool, string) {
		out, _ := priv.try("display-message", "-p", "-t", codePane, "#{pane_pid} #{pane_active}")
		return out == want, out
	})
}

// titleReads waits until the code's title bar, in the first line of the
// window, names name.
func titleReads(t *testing.T, user tmuxServer, name string) {
	t.Helper()
	waitUntil(t, "the title "+name, func() (bool, string) {
		top := topLine(user)
		return strings.Contains(top, codeTitle(name)), top
	})
}

// neovims is the number of Neovims in the window.
func neovims(priv tmuxServer) int {
	return strings.Count(priv.run("list-panes", "-a", "-F", "#{?@aphelion_session,nvim,list}"), "nvim")
}

// withPID is ev of the process pid.
func withPID(ev feed.Event, pid int) feed.Event {
	ev.PID = pid
	return ev
}

// exited is ev as the hub serves it once its session has ended.
func exited(ev feed.Event) feed.Event {
	ev.Status = session.StatusExited
	return ev
}

// ctrl-l goes from the list to the code while the hub is gone, serves no
// session, shows the key help or asks before quitting (requirement "ctrl-l
// moves from the list to the code").
func TestCtrlLAlwaysReachesCode(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	h := serveHub(t, e, codeSession(t, "a", "session-a", e.folder(t, "a")))
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	keysMapped(t, e, openCode(t, e, priv))
	nvim := priv.format(codePane, "#{pane_pid}")
	for _, c := range []struct {
		name, shows string
		do          func()
	}{
		{"key help", helpShown, func() { typeKeys(user, "?") }},
		{"key help closed by ctrl-l", "session-a", func() {}},
		{"quit question", askedYes, func() { typeKeys(user, "q") }},
		{"no sessions", noSessions, func() { publish(t, h) }},
		{"no daemon", "daemon stopped", e.stopHub},
	} {
		typeKeys(user, "C-h")
		focusIs(t, priv, "0")
		c.do()
		waitUntil(t, c.name, priv.listShows(c.shows))
		typeKeys(user, "C-l")
		codeIs(t, priv, nvim, true)
	}
}

// Code whose session is no longer listed keeps its row, which reads "code
// open", stands last and opens the same Neovim, also when the folder is
// gone, the daemon stopped, the list was started again or a daemon came
// back; the row goes with its Neovim (requirement "Open code keeps a row").
func TestOpenCodeKeepsRow(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	a, b := codeSession(t, "a", "session-a", e.folder(t, "a")), codeSession(t, "b", "session-b", e.folder(t, "b"))
	h := serveHub(t, e, a, b)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	sock := openCode(t, e, priv)
	mustExpr(t, e, sock, "setline(1, 'edited-line')")
	nvim := priv.format(codePane, "#{pane_pid}")
	priv.run("send-keys", "-t", listPane, "j")
	codeAfter(t, e, priv, func() { priv.run("send-keys", "-t", listPane, "Enter") })
	other := priv.format(codePane, "#{pane_pid}")

	publish(t, h, exited(a), b)
	rowReads(t, priv, "session-a", "exited")
	if err := os.Remove(a.CWD); err != nil {
		t.Fatal(err)
	}
	publish(t, h, b)
	rowReads(t, priv, "session-a", "code open")
	rowReads(t, priv, "session-b", "working")
	priv.run("send-keys", "-t", listPane, "j", "Enter")
	codeIs(t, priv, nvim, true)
	waitUntil(t, "the details say why", priv.shows(listPane, "The daemon no"))

	e.stopHub()
	waitUntil(t, "the daemon stopped", priv.listShows("daemon stopped"))
	rowReads(t, priv, "session-b", "code open")
	priv.run("send-keys", "-t", listPane, "j", "Enter")
	codeIs(t, priv, other, true)
	rowReads(t, priv, "session-a", "code open")
	waitUntil(t, "how to start the daemon", priv.shows(listPane, "aphelion daemon"))

	endList(t, priv, syscall.SIGKILL)
	openAgain(t, e, user)
	rowReads(t, priv, "session-a", "code open")
	rowReads(t, priv, "session-b", "code open")

	serveHub(t, e, b)
	rowReads(t, priv, "session-b", "working")
	rowReads(t, priv, "session-a", "code open")
	priv.run("send-keys", "-t", listPane, "k", "k", "j", "Enter")
	codeIs(t, priv, nvim, true)
	if got := mustExpr(t, e, sock, "getline(1)"); got != "edited-line" {
		t.Errorf("session-a's code shows %q, want its unsaved edit", got)
	}
	if n := neovims(priv); n != 2 {
		t.Errorf("the window runs %d Neovims, want the two that were opened", n)
	}
	typeKeys(user, ":q!", "Enter")
	waitUntil(t, "session-a's row goes", func() (bool, string) {
		ok, saw := priv.shows(listPane, "session-a")()
		return !ok && strings.Contains(saw, "session-b"), saw
	})
}

// After /clear the process of a session has a new session id. The code
// follows it: enter on the new session, at once or once the old one has
// left the list, shows the open files, and there is one row and one Neovim
// for each process, also for two sessions in one folder (requirement "Open
// code follows its process to a new session").
func TestClearKeepsCode(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	folder := e.folder(t, "both")
	const pidA, pidB = 4101, 4102
	a, b := withPID(codeSession(t, "a", "session-a", folder), pidA), withPID(codeSession(t, "b", "session-b", folder), pidB)
	h := serveHub(t, e, a, b)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	sockA := openCode(t, e, priv)
	mustExpr(t, e, sockA, "setline(1, 'edit-of-a')")
	nvimA := priv.format(codePane, "#{pane_pid}")
	priv.run("send-keys", "-t", listPane, "j")
	sockB := codeAfter(t, e, priv, func() { priv.run("send-keys", "-t", listPane, "Enter") })
	mustExpr(t, e, sockB, "setline(1, 'edit-of-b')")
	nvimB := priv.format(codePane, "#{pane_pid}")

	// session-b is selected and its code shown. /clear in it: the selection
	// and the title go to its new session.
	b2 := withPID(codeSession(t, "b2", "after-clear-b", folder), pidB)
	publish(t, h, a, exited(b), b2)
	rowReads(t, priv, "session-b", "exited")
	titleReads(t, user, "after-clear-b")
	priv.run("send-keys", "-t", listPane, "Enter")
	codeIs(t, priv, nvimB, true)

	// /clear in session-a, whose code is out of sight, and the old sessions
	// leave the list.
	a2 := withPID(codeSession(t, "a2", "after-clear-a", folder), pidA)
	publish(t, h, a2, b2)
	rowReads(t, priv, "after-clear-a", "working")
	rowReads(t, priv, "after-clear-b", "working")
	waitUntil(t, "only the new sessions", func() (bool, string) {
		ok, saw := priv.shows(listPane, "session-")()
		return !ok && !strings.Contains(saw, "code open"), saw
	})
	priv.run("send-keys", "-t", listPane, "k", "Enter")
	codeIs(t, priv, nvimA, true)
	titleReads(t, user, "after-clear-a")
	if got := mustExpr(t, e, sockA, "getline(1)"); got != "edit-of-a" {
		t.Errorf("the code of session-a's process shows %q", got)
	}
	if n := neovims(priv); n != 2 {
		t.Errorf("the window runs %d Neovims, want one for each process", n)
	}
}

// A session renamed while its code is open has its new name in the title of
// its code and in the quit question (requirement "The code's title names
// its session").
func TestRenamedSession(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	a := codeSession(t, "a", "session-a", e.folder(t, "a"))
	h := serveHub(t, e, a)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	openCode(t, e, priv)
	titleReads(t, user, "session-a")
	a.Name = "new;name;"
	publish(t, h, a)
	titleReads(t, user, "new;name;")
	asks(t, priv)
	waitUntil(t, "the question names new;name;", lineAfter(priv, "Code that would close", "new;name;"))
}

// A list that arrives while the code is full screen sets the width of the
// list's pane once full screen ends, with alt-s as with ctrl-h, and never
// before (requirement "The widths follow the list and the window").
func TestWidthAfterFullScreen(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	for _, leave := range []string{"M-s", "C-h"} {
		t.Run(leave, func(t *testing.T) {
			t.Parallel()
			e := newWindowEnv(t)
			evs := widths(t, e)
			h := serveHub(t, e, evs...)
			user, priv := openWindow(t, e, tmux, "200", "50", nightly[:10])
			keysMapped(t, e, openCode(t, e, priv))
			waitUntil(t, "the list's first width", func() (bool, string) {
				w := paneWidth(t, priv, listPane)
				return w == widestPane, strconv.Itoa(w)
			})
			// Once the list is told that width, no size is on its way to it
			// any more.
			waitUntil(t, "the list told its width", toldWidth(priv, listPane, widestPane))
			typeKeys(user, "M-s")
			zoomedIs(t, priv, true)
			const longest = 66 // a third of 200 columns
			for _, name := range []string{strings.Repeat("y", longRowNeed), "short-name"} {
				publish(t, h, append(evs, codeSession(t, "c", name, evs[0].CWD))...)
				waitUntil(t, "the list has "+name[:10], func() (bool, string) {
					out, _ := priv.try("capture-pane", "-p", "-t", listPane)
					return strings.Contains(out, name[:10]), out
				})
				zoomedIs(t, priv, true)
			}
			publish(t, h, append(evs, codeSession(t, "c", strings.Repeat("z", longRowNeed), evs[0].CWD))...)
			waitUntil(t, "the list has the last name", priv.shows(listPane, "zzzzzzzzzz"))
			zoomedIs(t, priv, true)
			typeKeys(user, leave)
			zoomedIs(t, priv, false)
			waitUntil(t, "the list's pane is 66 columns", func() (bool, string) {
				w := paneWidth(t, priv, listPane)
				return w == longest, strconv.Itoa(w)
			})
		})
	}
}

// Without code the list's title bar is the window's first line and its pane
// takes the rest down to the key line, before code was opened and after it
// ended; beside code the first line shows the code's title too (requirement
// "Without code the list takes the whole window"; window-look requirement
// "Each area has a title bar").
func TestNoLineAboveListAlone(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	serveHub(t, e, codeSession(t, "a", "session-a", e.folder(t, "a")))
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	whole := func() {
		t.Helper()
		waitUntil(t, "the list from below its title bar to the key line", func() (bool, string) {
			out := priv.format(listPane, "#{pane_top} #{pane_width} #{e|+:#{pane_height},1}")
			return out == "1 "+priv.format(listPane, "#{window_width} #{window_height}"), out
		})
		waitUntil(t, "the list's title bar on the first line", func() (bool, string) {
			top := topLine(user)
			return strings.HasPrefix(top, "── "+iconList+" Sessions"), top
		})
	}
	whole()
	keysMapped(t, e, openCode(t, e, priv))
	titleReads(t, user, "session-a")
	typeKeys(user, ":q", "Enter")
	whole()
}
