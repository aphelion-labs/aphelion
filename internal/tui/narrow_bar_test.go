package tui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/aphelion-labs/aphelion/internal/session"
	"github.com/aphelion-labs/aphelion/internal/window"
)

// barServer is a tmux server of its own, without a terminal, with a window of
// one pane for each of n title bars: tmux says what the format of the bars is
// in a pane of each width.
func barServer(t *testing.T, n int) (s window.Server, run func(args ...string) string, panes []string) {
	t.Helper()
	if _, err := exec.LookPath("tmux"); err != nil {
		if os.Getenv("CI") != "" {
			t.Fatalf("this test needs tmux on PATH (%v)", err)
		}
		t.Skipf("skipped: this test needs tmux on PATH (%v)", err)
	}
	dir, err := os.MkdirTemp("", "aph") // short: a socket's path has at most 107 characters
	if err != nil {
		t.Fatal(err)
	}
	s = window.Server{Socket: filepath.Join(dir, "s")}
	run = func(args ...string) string {
		t.Helper()
		cmd := s.Command(args...)
		cmd.Args = append([]string{cmd.Args[0], "-u", "-f", "/dev/null"}, cmd.Args[1:]...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("tmux %q: %v: %s", args, err, out)
		}
		return strings.TrimRight(string(out), "\n")
	}
	t.Cleanup(func() {
		run("kill-server")
		_ = os.RemoveAll(dir)
	})
	run("new-session", "-d", "-x", "100", "cat", ";", "set-option", "-g", "@aphelion_edges", strconv.Itoa(titleEdges))
	for range n - 1 {
		run("new-window", "-d", "cat")
	}
	return s, run, strings.Fields(run("list-panes", "-s", "-F", "#{pane_id}"))
}

// An agent's title in a pane of each width from 100 columns to the narrowest
// in which tmux draws a cell of it, for each state and for names short, long,
// wide and full of tmux's own signs: it is the first of these that fits, with
// the focus and without: the whole bar; without the folder; the state's icon
// without its word; the name shortened with …, from its longest to one
// character; no name; the agent's icon without Agent; the state's icon alone,
// at last without its padding. So nothing is cut inside the state, and its
// icon never goes (agents requirement "In a narrow title the state keeps its
// icon", all its scenarios).
func TestNarrowAgentTitle(t *testing.T) {
	m := reported(listed(smallW, smallH), nord)
	ended := &row{}
	states := []struct {
		name string
		p    paneBar
		word string // as the bar shows it
	}{
		{"permission", paneBar{state: barState(session.StatusWaitingPermission)}, "permission"},
		{"question", paneBar{state: barState(session.StatusWaitingQuestion)}, "question"},
		{"working", paneBar{state: barState(session.StatusWorking)}, "working"},
		{"compacting", paneBar{state: barState("compacting")}, "compacting"},
		{"the agent's own", paneBar{state: barState("waiting: a,b}#[x")}, "a,b}#[x"},
		{"idle", paneBar{state: barState(session.StatusIdle)}, "idle"},
		{"idle 60s+", paneBar{state: barState(session.StatusIdleLong)}, "idle 60s+"},
		{"ended", paneBar{ended: true, state: ended}, agentGone},
	}
	names := []string{"x", "ab", "fix-login-redirect-of-the-shop", "a#b,c}d#{x}#[fg=red]#(e)f##g", "日本語のセッション名", "é, 界#}"}
	var bars []paneBar
	var words []string
	for _, st := range states {
		for _, n := range names {
			p := st.p
			p.agent, p.name, p.folder = true, n, "~/src/#[a],b}"
			bars, words = append(bars, p), append(words, st.word)
		}
	}
	s, run, panes := barServer(t, len(bars))
	for i, p := range bars {
		if err := s.SetBar(panes[i], m.bar(p)); err != nil {
			t.Fatal(err)
		}
	}
	for w := 100; w > titleEdges && !t.Failed(); w-- {
		var resize []string
		for _, p := range panes {
			resize = append(resize, "resize-window", "-t", p, "-x", strconv.Itoa(w), ";")
		}
		run(resize[:len(resize)-1]...)
		for _, on := range []bool{false, true} {
			for i, line := range strings.Split(run("list-panes", "-s", "-F", "#{pane_width} "+window.BarFormat(on)), "\n") {
				width, bar, _ := strings.Cut(line, " ")
				if width != strconv.Itoa(w) {
					t.Fatalf("a pane is %s columns wide, want %d", width, w)
				}
				got, want := barPlain(bar), titleThatFits(bars[i], words[i], w-titleEdges)
				if got != want && !shorterByHashes(bars[i].name, got, want) {
					t.Errorf("%d columns, focus %v, %q, %s: the title is\n%q, want\n%q", w, on, bars[i].name, words[i], got, want)
				}
			}
		}
	}
}

// titleThatFits is the agent's title of p, whose state's word is word, in
// room cells: the first in the order of TestNarrowAgentTitle that fits.
func titleThatFits(p paneBar, word string, room int) string {
	icon := iconExited
	if !p.ended {
		icon = stateIcon(*p.state)
	}
	padded := func(s string) string { return s + barGap }
	state, short := icon+iconGap+word, icon
	if !p.ended && p.state.need == needWaiting {
		state, short = barGap+state+barGap, barGap+short+barGap
	}
	chip, only := " "+iconAgent+" Agent "+chipEnd+" ", " "+iconAgent+" "+chipEnd+" "
	titles := []string{
		padded(chip+p.name+itemGap+state) + " " + iconFolder + " " + p.folder + barGap,
		padded(chip + p.name + itemGap + state),
		padded(chip + p.name + itemGap + short),
	}
	for n := ansi.StringWidth(p.name) - 1; n > 0; n-- {
		if cut := ansi.Truncate(p.name, n, ""); cut != "" { // a wide character takes two cells
			titles = append(titles, padded(chip+cut+"…"+itemGap+short))
		}
	}
	titles = append(titles, padded(chip+short), padded(only+short), padded(short), icon)
	for _, s := range titles {
		if ansi.StringWidth(s) <= room {
			return s
		}
	}
	return ""
}

// shorterByHashes says whether got is want with the name shortened by up to
// as many cells as it has signs #: tmux 3.2a counts each as two where it
// shortens a text (format_trim_left in tmux's format-draw.c).
func shorterByHashes(name, got, want string) bool {
	before, after, ok := strings.Cut(want, "…")
	head, tail, cut := strings.Cut(got, "…")
	return ok && cut && after == tail && strings.HasPrefix(before, head) &&
		ansi.StringWidth(before)-ansi.StringWidth(head) <= strings.Count(name, "#")
}

// The bars of the code and of the list have no state, and stay as they are at
// every width: tmux cuts the code's with …, and the list shortens its own.
func TestOnlyAgentsHaveAShortTitle(t *testing.T) {
	m := reported(listed(smallW, smallH), nord)
	for _, p := range []paneBar{{name: "review-53", folder: "~/src"}, {agent: true, name: "not-listed-yet", folder: "~/src"}} {
		if b := m.bar(p); b.Short != 0 || b.ShortOn != "" || b.ShortOff != "" {
			t.Errorf("%s: a title without a state has a short form: %s", p.name, fmt.Sprint(b))
		}
	}
}
