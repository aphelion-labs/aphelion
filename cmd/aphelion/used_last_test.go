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
	"sync"
	"syscall"
	"testing"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/session"
)

// usedWindow is a window with the sessions a, b and c, each with a stand-in
// agent of the window, and d and e, started elsewhere, listed in that order.
// All of them wait all the time, so that the details say of each how it is
// answered, and the hub sends no news that would make the list look again.
type usedWindow struct {
	*testing.T
	e          *windowEnv
	user, priv tmuxServer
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
	var evs []feed.Event
	for i, id := range strings.Split(usedOrder, "") {
		dir, pid := "", ""
		if i < len("abc") {
			dir = repo(t, e, id, "f.go", lines(2))
			writeFiles(t, dir, "f.go", lines(3))
			pid = startAgentIn(t, s, user, priv, dir)
		} else {
			dir = e.folder(t, id)
		}
		evs = append(evs, waitingSession(t, id, "s"+id, session.StatusWaitingPrefix+"question", pid, dir, i))
	}
	publish(t, h, evs...)
	for _, id := range strings.Split(usedOrder, "") {
		waitingRow(t, priv, "s"+id, "question")
	}
	return w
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
	if len(keys) > 0 {
		typeKeys(w.user, keys...)
	}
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

// The three ways to answer that the details name (tui requirement "The
// details say how a waiting session is answered").
const (
	byAltG     = "alt-g answer it"
	byEnter    = "enter show it, then alt-g answer it"
	inTerminal = "Answer it in the terminal it runs in."
)

// hints checks what the details of each row say, in the list, of how its
// session is answered: alt-g alone only for target, the session whose agent
// alt-g goes to, enter first for every other one with a running agent of the
// window, on screen or not, and its terminal for one without. It returns the
// others with an agent.
func (w *usedWindow) hints(target string) (others []string) {
	w.Helper()
	for _, id := range strings.Split(usedOrder, "") {
		want := inTerminal
		if w.runs(id) {
			want = byAltG
			if id != target {
				want, others = byEnter, append(others, id)
			}
		}
		w.inList(id)
		waitUntil(w.T, "the details of s"+id+" say "+want, func() (bool, string) {
			out := w.priv.run("capture-pane", "-p", "-t", listPane)
			_, details, _ := strings.Cut(strings.Join(strings.Fields(out), " "), " s"+id+" Waiting for your answer ")
			for _, says := range []string{byEnter, byAltG, inTerminal} { // the first ends with the second
				if strings.Contains(details, says) {
					return says == want, "alt-g goes to " + target + ", and the list shows\n" + out
				}
			}
			return false, out
		})
	}
	return others
}

// altG is the session whose agent alt-g goes to from the list: the one used
// last of those that show an agent, by the window's record, or "" (agents
// requirement "alt-g stays in its column").
func (w *usedWindow) altG() string {
	w.Helper()
	cols := columns(w.T, w.priv)
	for _, p := range strings.Fields(w.priv.run("show-options", "-sv", "@aphelion_used")) {
		for _, c := range cols {
			if slices.Contains(c.panes, p) && w.priv.format(c.panes[len(c.panes)-1], "#{?@aphelion_agent,1,}") != "" {
				return c.ids[0]
			}
		}
	}
	return ""
}

// runs says whether the agent of the window that the session id has still
// runs.
func (w *usedWindow) runs(id string) bool {
	hex := fmt.Sprintf("%x", id)
	for _, l := range strings.Split(w.priv.run("list-panes", "-s", "-t", "aphelion", "-F", "#{@aphelion_agent} #{pane_dead}"), "\n") {
		if l == hex+" 0" {
			return true
		}
	}
	return false
}

// check goes to the list with alt-w and checks that id is the session used
// last: the details of every row say how its session is answered from there,
// alt-g goes to the agent that they name with it, ctrl-v on e opens e to its
// right, and enter on e replaces it, each from the same record; at last enter
// and then alt-g go to the agent of each session of which the details say so.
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
	target := w.altG()
	others := w.hints(target)
	if target != "" {
		cols := columns(w.T, w.priv)
		i := slices.IndexFunc(cols, func(c column) bool { return c.ids[0] == target })
		typeKeys(w.user, "M-g")
		focusOn(w.T, w.priv, cols[i].panes[len(cols[i].panes)-1])
		again()
	}
	before := order(columns(w.T, w.priv))
	w.inList("e", "C-v")
	shownAre(w.T, w.priv, strings.Replace(before, id, id+" e", 1))
	w.focus("e", 0)
	typeKeys(w.user, "M-x")
	shownAre(w.T, w.priv, before)
	again()
	w.inList("e", "Enter")
	shownAre(w.T, w.priv, strings.Replace(before, id, "e", 1))
	w.focus("e", 0)
	for _, id := range others {
		w.inList(id, "Enter")
		w.focus(id, 0)
		w.press(id, 1, "M-g")
	}
}

// After every way in which the focus gets into a session, that session is the
// one used last: alt-w, and then alt-g, ctrl-v and enter act on it, and the
// details of each waiting session name the keys that lead to its agent, with
// no news from the hub since. The ways
// are aphelion's keys, also where tmux itself gives a pane the focus as
// aphelion exchanges or hides panes, a program that ends, and a list that is
// started again (side-by-side requirements "The session used last" and "The
// sessions on screen outlive the list and the terminal"; agents requirement
// "alt-g stays in its column"; tui requirements "An editor the user ends
// leaves its place" and "The details say how a waiting session is
// answered"). The window has no mouse, so no click is among them. Each kind
// of way has a window of its own, so that the kinds run at the same time
// (issue #159); the ways of a kind run one after the other in it, each from
// what reset leaves, and the last kind's from what the ways before it left.
func TestUsedLastAfterEveryWay(t *testing.T) {
	t.Parallel()
	needGit(t)
	tmux := needWindowPrograms(t)
	jump := func(w *usedWindow, from, to string, area, toArea int) { // alt-n from an area, with the row before to selected
		w.inList(string(usedOrder[strings.Index(usedOrder, to)-1]))
		w.priv.run("select-pane", "-t", w.area(from, area))
		w.press(to, toArea, "M-n")
	}
	type way struct {
		name string
		do   func(w *usedWindow) // leaves the focus in the session last
		last string              // "" for a session that the way itself made
	}
	kinds := [][]way{{
		{"ctrl-v on a session out of sight", func(*usedWindow) {}, "b"},
		{"ctrl-v on a session on screen", func(w *usedWindow) { w.inList("a", "C-v"); w.focus("a", 0) }, "a"},
		{"enter in the place of another", func(w *usedWindow) { w.inList("c", "Enter"); w.focus("c", 0) }, "c"},
		{"enter on a session on screen", func(w *usedWindow) { w.inList("a", "Enter"); w.focus("a", 0) }, "a"},
		{"ctrl-h", func(w *usedWindow) { w.press("a", 0, "C-h") }, "a"},
		{"ctrl-l", func(w *usedWindow) { w.press("a", 0, "C-h"); w.press("b", 0, "C-l") }, "b"},
		{"ctrl-l from the list", func(w *usedWindow) { w.toList(); w.press("a", 0, "C-l") }, "a"},
		{"alt-g", func(w *usedWindow) { w.press("a", 0, "C-h"); w.press("a", 1, "M-g") }, "a"},
		{"alt-g from the list", func(w *usedWindow) { w.press("a", 0, "C-h"); w.toList(); w.press("a", 1, "M-g") }, "a"},
		{"alt-g in full screen", func(w *usedWindow) {
			w.press("a", 0, "C-h")
			agent := w.area("a", 1)
			typeKeys(w.user, "M-s", "M-g")
			focusOn(w.T, w.priv, agent)
			typeKeys(w.user, "M-s")
			zoomedIs(w.T, w.priv, false)
		}, "a"},
	}, {
		{"d on a session on screen", func(w *usedWindow) { w.inList("a", "d"); w.focus("a", 0) }, "a"},
		{"d on a session out of sight", func(w *usedWindow) { w.inList("c", "d"); w.focus("c", 0) }, "c"},
		{"alt-n from the list", func(w *usedWindow) { w.inList("b", "M-n"); w.focus("c", 1) }, "c"},
		{"alt-n from code to an agent", func(w *usedWindow) { jump(w, "b", "c", 0, 1) }, "c"},
		{"alt-n from an agent to an agent", func(w *usedWindow) { jump(w, "b", "c", 1, 1) }, "c"},
		{"alt-n from code to code", func(w *usedWindow) { jump(w, "b", "d", 0, 0) }, "d"},
		{"alt-n from an agent to code", func(w *usedWindow) { jump(w, "b", "d", 1, 0) }, "d"},
		{"alt-n to a session on screen", func(w *usedWindow) { jump(w, "a", "b", 0, 1) }, "b"},
		{"alt-z after alt-n from an agent", func(w *usedWindow) { jump(w, "b", "c", 1, 1); w.press("b", 1, "M-z") }, "b"},
		{"alt-z after alt-n from code", func(w *usedWindow) { jump(w, "b", "d", 0, 0); w.press("b", 0, "M-z") }, "b"},
	}, {
		{"alt-x on an agent", func(w *usedWindow) { w.press("b", 1, "M-g"); w.hide(); w.focus("b", 0) }, "b"},
		{"alt-x on code above its agent", func(w *usedWindow) { w.hide(); w.focus("b", 0) }, "b"},
		{"alt-x and alt-w at once", func(w *usedWindow) { w.hide("M-w") }, "b"},
		{"alt-x on the only area", func(w *usedWindow) { w.hide(); w.focus("b", 0); w.hide(); w.focus("a", 0) }, "a"},
		{"alt-x on the only area, from another agent", func(w *usedWindow) {
			w.hide()
			w.priv.run("select-pane", "-t", w.area("a", 1))
			w.priv.run("select-pane", "-t", w.area("b", 0))
			w.hide()
			w.focus("a", 0)
		}, "a"},
		{"alt-z after alt-x", func(w *usedWindow) { w.hide(); w.focus("b", 0); w.hide(); w.focus("a", 0); w.press("b", 0, "M-z") }, "b"},
	}, {
		{"a, a new agent", func(w *usedWindow) {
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
		{":q in code after alt-n from code", func(w *usedWindow) {
			jump(w, "b", "d", 0, 0)
			w.mapped("d")
			hasHeir(w.T, w.priv, w.area("d", 0))
			typeKeys(w.user, ":q", "Enter")
			w.focus("a", 0)
		}, "a"},
		{":q in code above its agent", func(w *usedWindow) {
			hasHeir(w.T, w.priv, w.area("b", 0))
			typeKeys(w.user, ":q", "Enter")
			w.focus("a", 0)
		}, "a"},
		{"an agent that ended, still on screen", func(w *usedWindow) { w.press("b", 1, "M-g"); w.end("b") }, "b"},
		{"that agent started again in its place", func(w *usedWindow) {
			w.inList("b", "a")
			folderQuestion(w.T, w.priv)
			typeKeys(w.user, "Enter")
			waitUntil(w.T, "a running agent in b's place, with the focus", func() (bool, string) {
				got := columns(w.T, w.priv)
				return len(got) == 2 && len(got[1].panes) == 2 && got[1].panes[1] == focused(w.priv) && w.priv.format(got[1].panes[1], "#{pane_dead}") == "0", fmt.Sprint(got)
			})
		}, ""},
		{"an ended agent put away with the focus in it", func(w *usedWindow) {
			w.inList("c", "Enter")
			w.focus("c", 0)
			w.mapped("c")
			w.press("c", 1, "M-g")
			w.end("c")
			hasHeir(w.T, w.priv, w.area("c", 1))
			quitNeovim(w.T, w.e, nvimSocket(w.e, w.area("c", 0)), "C's")
			shownAre(w.T, w.priv, "a")
			w.focus("a", 0)
		}, "a"},
		{"the list ended and started again", func(w *usedWindow) {
			endList(w.T, w.priv, syscall.SIGKILL)
			openAgain(w.T, w.e, w.user)
			waitUntil(w.T, "the list shows again", w.priv.shows(listPane, "sb"))
		}, "b"},
	}}
	windows := make([]*usedWindow, len(kinds)) // made here: a failure in them ends the test
	for i := range kinds {
		windows[i] = newUsedWindow(t, tmux)
	}
	if got := windows[0].priv.run("show-options", "-gv", "mouse"); got != "off" {
		t.Errorf("tmux's mouse is %s, and a click is no way of this test", got)
	}
	var wg sync.WaitGroup
	for i, ways := range kinds {
		w := windows[i]
		wg.Go(func() {
			for _, way := range ways {
				t.Run(way.name, func(t *testing.T) {
					w.T = t
					w.reset()
					way.do(w)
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
		})
	}
	wg.Wait()
}
