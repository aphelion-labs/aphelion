package main

// A test of every way in which the focus moves among several sessions side by
// side, each of which must leave the session with the focus as the one used
// last (issue #81), on tmux servers of its own with real Neovims and the
// stand-in agent.

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/session"
)

// usedWindow is a window with the sessions a, b and c, each with a stand-in
// agent of the window, and d and e, started elsewhere, listed in that order
// while none waits.
type usedWindow struct {
	*testing.T
	e          *windowEnv
	user, priv tmuxServer
	evs        []feed.Event
	publish    func(evs ...feed.Event)
}

// usedOrder are the ids of the sessions of usedWindow in the list's order.
const usedOrder = "abcde"

// newUsedWindow starts the window of usedWindow, wide enough for all five
// sessions side by side.
func newUsedWindow(t *testing.T, tmux string) *usedWindow {
	t.Helper()
	e := newWindowEnv(t)
	s := withStandIn(t, e)
	git, err := exec.LookPath("git") // for d
	if err == nil {
		err = os.Symlink(git, filepath.Join(e.path, "git"))
	}
	if err != nil {
		t.Fatal(err)
	}
	h := serveHub(t, e)
	user, priv := openWindow(t, e, tmux, "220", "50", noSessions)
	w := &usedWindow{T: t, e: e, user: user, priv: priv}
	w.publish = func(evs ...feed.Event) { publish(t, h, evs...) }
	for i, id := range strings.Split(usedOrder, "") {
		dir, pid := "", ""
		if i < len("abc") {
			dir = repo(t, e, id, "f.go", lines(2))
			writeFiles(t, dir, "f.go", lines(3))
			pid = startAgentIn(t, s, user, priv, dir)
		} else {
			dir = e.folder(t, id)
		}
		w.evs = append(w.evs, waitingSession(t, id, "s"+id, session.StatusWorking, pid, dir, i))
	}
	w.nothingWaits()
	return w
}

// waits makes the session id wait, or no session with "".
func (w *usedWindow) waits(id string) {
	w.Helper()
	evs := slices.Clone(w.evs)
	i := strings.Index(usedOrder, id)
	evs[i].Status = session.StatusWaitingPrefix + "question"
	w.publish(evs...)
	waitingRow(w.T, w.priv, "s"+id, "question")
}

func (w *usedWindow) nothingWaits() {
	w.Helper()
	w.publish(w.evs...)
	for _, id := range strings.Split(usedOrder, "") {
		rowReads(w.T, w.priv, "s"+id, "working")
	}
}

// inList goes to the list with alt-w and presses keys on the row of id.
func (w *usedWindow) inList(id string, keys ...string) {
	w.Helper()
	w.toList()
	var names []string
	waitUntil(w.T, "the list with one row for each session", func() (bool, string) {
		out := w.priv.run("capture-pane", "-p", "-t", listPane)
		names = nil
		for _, r := range shownRows(out) {
			name, _, _ := strings.Cut(r.text, " ")
			names = append(names, name)
		}
		for _, id := range strings.Split(usedOrder, "") { // a frame drawn half can show a row twice
			if n := len(slices.DeleteFunc(slices.Clone(names), func(s string) bool { return s != "s"+id })); n != 1 {
				return false, out
			}
		}
		return true, out
	})
	toRow(w.user, slices.Index(names, "s"+id))
	typeKeys(w.user, keys...)
}

func (w *usedWindow) toList() {
	w.Helper()
	typeKeys(w.user, "M-w")
	focusOn(w.T, w.priv, w.priv.format(listPane, "#{pane_id}"))
}

// area is the pane of id's code (0) or agent (1) on screen, or "".
func (w *usedWindow) area(id string, i int) string {
	for _, c := range columns(w.T, w.priv) {
		if c.ids[0] == id && i < len(c.panes) {
			return c.panes[i]
		}
	}
	return ""
}

// press types keys and waits until the area i of id has the focus.
func (w *usedWindow) press(id string, i int, keys ...string) {
	w.Helper()
	typeKeys(w.user, keys...)
	w.focus(id, i)
}

// end ends id's agent, which has the focus, and whose last screen stays.
func (w *usedWindow) end(id string) {
	w.Helper()
	agent := w.area(id, 1)
	typeKeys(w.user, "-l", "end") // not tmux's key End
	typeKeys(w.user, "Enter")
	waitUntil(w.T, "the agent of "+id+" has ended", func() (bool, string) {
		out := w.priv.format(agent, "#{pane_dead}")
		return out == "1", out
	})
	titleNames(w.T, w.user, w.priv, agent, "ended") // the list has seen it
}

// hide types keys, alt-x first, and waits until the pane that has the focus
// now is out of sight.
func (w *usedWindow) hide(keys ...string) {
	w.Helper()
	pane := focused(w.priv)
	typeKeys(w.user, append([]string{"M-x"}, keys...)...)
	waitUntil(w.T, "the area "+pane+" out of sight", func() (bool, string) {
		cols := columns(w.T, w.priv)
		return !slices.ContainsFunc(cols, func(c column) bool { return slices.Contains(c.panes, pane) }), fmt.Sprint(cols)
	})
}

func (w *usedWindow) focus(id string, i int) {
	w.Helper()
	waitUntil(w.T, fmt.Sprintf("the focus in area %d of %s", i, id), func() (bool, string) {
		p, f := w.area(id, i), focused(w.priv)
		return p != "" && p == f, fmt.Sprint(f, columns(w.T, w.priv))
	})
}

// mapped waits until id's Neovim on screen has aphelion's keys.
func (w *usedWindow) mapped(id string) {
	w.Helper()
	keysMapped(w.T, w.e, nvimSocket(w.e, w.area(id, 0)))
}

// reset hides everything, shows a and b side by side, each its code above
// its agent, with the focus in b's code, and forgets the steps of alt-z.
func (w *usedWindow) reset() {
	w.Helper()
	w.nothingWaits()
	for cols := columns(w.T, w.priv); len(cols) > 0; cols = columns(w.T, w.priv) {
		w.priv.run("select-pane", "-t", cols[0].panes[0])
		typeKeys(w.user, "M-x")
		waitUntil(w.T, "one area less", func() (bool, string) {
			got := columns(w.T, w.priv)
			return len(got) == 0 || got[0].panes[0] != cols[0].panes[0], fmt.Sprint(got)
		})
	}
	w.inList("a", "Enter")
	w.focus("a", 0)
	w.inList("b", "C-v")
	w.focus("b", 0)
	w.mapped("a")
	w.mapped("b")
	w.priv.run("set-option", "-su", "@aphelion_steps")
}

// lastUsed is the session on screen whose pane stands first in the window's
// record of the panes that had the focus.
func (w *usedWindow) lastUsed() string {
	cols := columns(w.T, w.priv)
	for _, p := range strings.Fields(w.priv.run("show-options", "-sv", "@aphelion_used")) {
		for _, c := range cols {
			if slices.Contains(c.panes, p) {
				return c.ids[0]
			}
		}
	}
	return ""
}

// check goes to the list with alt-w and checks that id is the session used
// last: alt-g goes to its agent when it shows one, ctrl-v on e opens e to
// its right, and enter on e replaces it, each from the same record.
func (w *usedWindow) check(id string) {
	w.Helper()
	w.toList()
	if got := w.lastUsed(); got != id {
		w.Errorf("the session used last is %q, want %q; the record is %s, the sessions on screen %v",
			got, id, w.priv.run("show-options", "-sv", "@aphelion_used"), columns(w.T, w.priv))
		return
	}
	used := " " + strings.TrimSpace(w.priv.run("show-options", "-sv", "@aphelion_used")) + " "
	again := func() {
		w.toList()
		w.priv.run("set-option", "-s", "@aphelion_used", used)
	}
	if w.area(id, 1) != "" {
		w.press(id, 1, "M-g")
		again()
	}
	w.nothingWaits()
	before := order(columns(w.T, w.priv))
	w.inList("e", "C-v")
	shownAre(w.T, w.priv, strings.Replace(before, id, id+" e", 1))
	w.focus("e", 0)
	typeKeys(w.user, "M-x")
	shownAre(w.T, w.priv, before)
	again()
	w.inList("e", "Enter")
	shownAre(w.T, w.priv, strings.Replace(before, id, "e", 1))
}

// After every way in which the focus gets into a session, that session is the
// one used last: alt-w, and then alt-g, ctrl-v and enter act on it. The ways
// are aphelion's keys, also where tmux itself gives a pane the focus as
// aphelion exchanges or hides panes, a program that ends, and a list that is
// started again (side-by-side requirements "The session used last" and "The
// sessions on screen outlive the list and the terminal"; agents requirement
// "alt-g stays in its column"; tui requirement "An editor the user ends
// leaves its place"). The window has no mouse, so no click is among them.
func TestUsedLastAfterEveryWay(t *testing.T) {
	needGit(t)
	tmux := needWindowPrograms(t)
	w := newUsedWindow(t, tmux)
	if got := w.priv.run("show-options", "-gv", "mouse"); got != "off" {
		t.Errorf("tmux's mouse is %s, and a click is no way of this test", got)
	}
	jump := func(from, to string, area, toArea int) { // alt-n from an area to the only session that waits
		w.waits(to)
		w.priv.run("select-pane", "-t", w.area(from, area))
		w.press(to, toArea, "M-n")
	}
	for _, way := range []struct {
		name string
		do   func() // leaves the focus in the session last
		last string // "" for a session that the way itself made
	}{
		{"ctrl-v on a session out of sight", func() {}, "b"},
		{"ctrl-v on a session on screen", func() { w.inList("a", "C-v"); w.focus("a", 0) }, "a"},
		{"enter in the place of another", func() { w.inList("c", "Enter"); w.focus("c", 0) }, "c"},
		{"enter on a session on screen", func() { w.inList("a", "Enter"); w.focus("a", 0) }, "a"},
		{"ctrl-h", func() { w.press("a", 0, "C-h") }, "a"},
		{"ctrl-l", func() { w.press("a", 0, "C-h"); w.press("b", 0, "C-l") }, "b"},
		{"ctrl-l from the list", func() { w.toList(); w.press("a", 0, "C-l") }, "a"},
		{"alt-g", func() { w.press("a", 0, "C-h"); w.press("a", 1, "M-g") }, "a"},
		{"alt-g from the list", func() { w.press("a", 0, "C-h"); w.toList(); w.press("a", 1, "M-g") }, "a"},
		{"alt-g in full screen", func() {
			w.press("a", 0, "C-h")
			agent := w.area("a", 1)
			typeKeys(w.user, "M-s", "M-g")
			focusOn(w.T, w.priv, agent)
			typeKeys(w.user, "M-s")
			zoomedIs(w.T, w.priv, false)
		}, "a"},
		{"d on a session on screen", func() { w.inList("a", "d"); w.focus("a", 0) }, "a"},
		{"d on a session out of sight", func() { w.inList("c", "d"); w.focus("c", 0) }, "c"},
		{"alt-n from the list", func() { w.toList(); w.waits("c"); w.press("c", 1, "M-n") }, "c"},
		{"alt-n from code to an agent", func() { jump("b", "c", 0, 1) }, "c"},
		{"alt-n from an agent to an agent", func() { jump("b", "c", 1, 1) }, "c"},
		{"alt-n from code to code", func() { jump("b", "d", 0, 0) }, "d"},
		{"alt-n from an agent to code", func() { jump("b", "d", 1, 0) }, "d"},
		{"alt-n to a session on screen", func() { jump("a", "b", 0, 1) }, "b"},
		{"alt-z after alt-n from an agent", func() { jump("b", "c", 1, 1); w.press("b", 1, "M-z") }, "b"},
		{"alt-z after alt-n from code", func() { jump("b", "d", 0, 0); w.press("b", 0, "M-z") }, "b"},
		{"alt-x on an agent", func() { w.press("b", 1, "M-g"); w.hide(); w.focus("b", 0) }, "b"},
		{"alt-x on code above its agent", func() { w.hide(); w.focus("b", 0) }, "b"},
		{"alt-x and alt-w at once", func() { w.hide("M-w") }, "b"},
		{"alt-x on the only area", func() { w.hide(); w.focus("b", 0); w.hide(); w.focus("a", 0) }, "a"},
		{"alt-x on the only area, from another agent", func() {
			w.hide()
			w.priv.run("select-pane", "-t", w.area("a", 1))
			w.priv.run("select-pane", "-t", w.area("b", 0))
			w.hide()
			w.focus("a", 0)
		}, "a"},
		{"alt-z after alt-x", func() { w.hide(); w.focus("b", 0); w.hide(); w.focus("a", 0); w.press("b", 0, "M-z") }, "b"},
		{"a, a new agent", func() {
			w.toList()
			before := columns(w.T, w.priv)
			typeKeys(w.user, "a")
			folderQuestion(w.T, w.priv)
			typeKeys(w.user, "C-u")
			typeKeys(w.user, "-l", w.e.folder(w.T, "new"))
			typeKeys(w.user, "Enter")
			waitUntil(w.T, "the new agent in b's place, with the focus", func() (bool, string) {
				got := columns(w.T, w.priv)
				return len(got) == len(before) && got[1].ids[0] != "b" && slices.Contains(got[1].panes, focused(w.priv)), fmt.Sprint(got)
			})
		}, ""},
		{":q in code after alt-n from code", func() {
			jump("b", "d", 0, 0)
			w.mapped("d")
			typeKeys(w.user, ":q", "Enter")
			w.focus("a", 0)
		}, "a"},
		{":q in code above its agent", func() { typeKeys(w.user, ":q", "Enter"); w.focus("a", 0) }, "a"},
		{"an ended agent started again in its place", func() {
			w.press("b", 1, "M-g")
			w.end("b")
			w.inList("b", "a")
			folderQuestion(w.T, w.priv)
			typeKeys(w.user, "Enter")
			waitUntil(w.T, "a running agent in b's place, with the focus", func() (bool, string) {
				got := columns(w.T, w.priv)
				return len(got) == 2 && len(got[1].panes) == 2 && got[1].panes[1] == focused(w.priv) && w.priv.format(got[1].panes[1], "#{pane_dead}") == "0", fmt.Sprint(got)
			})
		}, ""},
		{"an ended agent put away with the focus in it", func() {
			w.inList("c", "Enter")
			w.focus("c", 0)
			w.mapped("c")
			w.press("c", 1, "M-g")
			w.end("c")
			if out, err := exec.Command("nvim", "--server", nvimSocket(w.e, w.area("c", 0)), "--remote-send", "<C-\\><C-N>:qa!<CR>").CombinedOutput(); err != nil {
				w.Fatalf("C's Neovim: %v: %s", err, out)
			}
			shownAre(w.T, w.priv, "a")
			w.focus("a", 0)
		}, "a"},
		{"the list ended and started again", func() {
			endList(w.T, w.priv, syscall.SIGKILL)
			openAgain(w.T, w.e, w.user)
			waitUntil(w.T, "the list shows again", w.priv.shows(listPane, "sb"))
			w.nothingWaits()
		}, "b"},
	} {
		t.Run(way.name, func(t *testing.T) {
			w.T = t
			w.reset()
			way.do()
			last := way.last
			if last == "" {
				for _, c := range columns(t, w.priv) {
					if slices.Contains(c.panes, focused(w.priv)) {
						last = c.ids[0]
					}
				}
			}
			w.check(last)
		})
	}
}
