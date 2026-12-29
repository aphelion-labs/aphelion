package tui

import (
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

// The title of an agent and of code in a pane of each width from 100 columns
// to the narrowest in which tmux draws a cell of it, for each state of an
// agent, and for names short, long, wide and full of tmux's own signs: it is
// the first of these that fits, with the focus and without: the whole bar;
// without the folder; without Agent or Code, whose icon stays; the state's
// icon without its word; the name shortened with …, from its longest to one
// character; no name; the two icons without their grounds' padding. So
// nothing is cut inside the state, and the two icons never go (agents
// requirement "In a narrow title the state keeps its icon", all its
// scenarios; tui requirement "The code's title names its session", scenario
// "A narrower bar").
func TestNarrowTitles(t *testing.T) {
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
		{"not listed yet", paneBar{}, ""},
		{"code", paneBar{}, ""},
	}
	names := []string{"x", "ab", "fix-login-redirect-of-the-shop", "a#b,c}d#{x}#[fg=red]#(e)f##g", "日本語のセッション名", "é, 界#}"}
	var bars []paneBar
	var words []string
	for _, st := range states {
		for _, n := range names {
			p := st.p
			p.agent, p.name, p.folder = st.name != "code", n, "~/src/#[a],b}"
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

// titleThatFits is the title of p, whose state's word is word, in room
// cells: the first in the order of TestNarrowTitles that fits.
func titleThatFits(p paneBar, word string, room int) string {
	area, kind, gap := iconCode, kindCode, itemGap
	if p.agent {
		area, kind = iconAgent, kindAgent
	}
	var icon, state, short string
	switch {
	case p.ended:
		icon = iconExited
	case p.state != nil:
		icon = stateIcon(*p.state)
	default:
		gap = ""
	}
	if icon != "" {
		state, short = icon+iconGap+word, icon
	}
	if !p.ended && p.state != nil && p.state.need == needWaiting {
		state, short = barGap+state+barGap, barGap+short+barGap
	}
	chip, only := " "+area+" "+kind+" "+chipEnd+" ", " "+area+" "+chipEnd+" "
	titles := []string{
		chip + p.name + gap + state + "  " + iconFolder + " " + p.folder + barGap,
		chip + p.name + gap + state + barGap,
		only + p.name + gap + state + barGap,
		only + p.name + gap + short + barGap,
	}
	for n := ansi.StringWidth(p.name) - 1; n > 0; n-- {
		if cut := ansi.Truncate(p.name, n, ""); cut != "" { // a wide character takes two cells
			titles = append(titles, only+cut+"…"+gap+short+barGap)
		}
	}
	titles = append(titles, only+short+barGap, strings.TrimSpace(area+iconGap+icon), icon)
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
