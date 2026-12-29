package tui

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/session"
	"github.com/aphelion-labs/aphelion/internal/window"
)

// asking is session A, whose agent of the window runs as process pid, waiting
// for an answer, with a latest action, a folder, a branch and facts.
func asking(pid int) feed.Event {
	return feed.Event{
		SessionID: "a", Name: "session-a", Status: session.StatusWaitingQuestion, PID: pid,
		CWD: home + "/src/app", Branch: "main",
		Activity:    &session.Activity{Action: "AskUserQuestion", At: *at("2026-12-25T14:06:00Z"), Running: true},
		StatusFacts: []session.Fact{fact("Asked a question (hook)", "2026-12-25T14:06:00Z")},
	}
}

// agentA is the window's running agent of session A, process pid.
func agentA(pid int) window.Agent {
	return window.Agent{Session: window.Session{ID: "a", Name: "session-a", Folder: home + "/src/app"}, Pane: "%2", Pid: pid}
}

// The details of a waiting session read, from top to bottom, its name, its
// status, its latest action, how to answer it, its folder, its branch and
// its facts; how to answer says alt-g alone while that goes to its agent of
// the window, enter and then alt-g while its agent is not shown, and
// the terminal it runs in for a session the window did not start, with the
// keys in blue; a session that does not wait says nothing about it
// (requirements "Each row shows the session as the hub serves it", scenario
// "Order of the details", and "The details say how a waiting session is
// answered").
func TestDetailsAnswer(t *testing.T) {
	const pid = 4242
	shown := &fakeWindow{
		width: largeW, code: true, agents: []window.Agent{agentA(pid)},
		editors: []window.Editor{{Session: window.Session{ID: "a", Name: "session-a"}, Pane: "%1"}},
		front:   beside{code: "%1", agent: "%2"},
	}
	notShown := &fakeWindow{width: largeW, agents: []window.Agent{agentA(pid)}}
	for _, c := range []struct {
		name string
		m    Model
		want string
		keys []string
	}{
		{"shown", inWindow(shown, narrowW, largeH, asking(pid)), "alt-g answer it", []string{"alt-g"}},
		{"not shown", inWindow(notShown, largeW, largeH, asking(pid)), fmt.Sprintf(answerShow, "enter", "alt-g"), []string{"enter", "alt-g"}},
		{"started elsewhere", listed(largeW, largeH, asking(0)), answerElsewhere, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := reported(c.m, nord)
			d := detailLines(m)
			order := []string{"session-a", "Waiting for your answer", "AskUserQuestion", c.want, "~/src/app", "main", "Asked a question (hook)"}
			at := -1
			for _, text := range order {
				i := slices.IndexFunc(d, func(l string) bool {
					return l == text || text != c.want && strings.Contains(l, text) // how to answer is a line of its own
				})
				if i <= at {
					t.Fatalf("%q is not below what comes before it:\n%s", text, strings.Join(d, "\n"))
				}
				at = i
			}
			for _, k := range c.keys {
				if l := lookAt(t, m.screen(), k); l.fg != fgOf(moonfly.meanings[meaningKeys]) || !l.bold {
					t.Errorf("%q drawn %+v, want bold and blue", k, l)
				}
			}
		})
	}
	working := asking(0)
	working.Status = session.StatusWorking
	if d := joined(detailLines(listed(largeW, largeH, working))); strings.Contains(d, "nswer") {
		t.Errorf("the details of a working session say how to answer: %q", d)
	}
}

// With several agents on screen, alt-g alone answers only the session whose
// agent it goes to, that of the session used last that shows one; every other
// session with an agent of the window names enter first, and all follow the
// focus with no news from the hub (requirement "The details say how a waiting
// session is answered", scenarios "Another agent beside it" and "The focus
// moved since").
func TestDetailsAnswerAmongColumns(t *testing.T) {
	a, b := asking(1), asking(2)
	b.SessionID, b.Name = "b", "session-b"
	agentB := window.Agent{Session: window.Session{ID: "b", Name: "session-b"}, Pane: "%4", Pid: 2}
	f := &fakeWindow{
		width: largeW, code: true, agents: []window.Agent{agentA(1), agentB},
		cols: []window.Column{{Agent: "%2", ID: "a"}, {Agent: "%4", ID: "b"}, {Code: "%5", ID: "c"}},
	}
	m := inWindow(f, largeW, largeH, a, b)
	alone, show := fmt.Sprintf(answerShown, "alt-g"), fmt.Sprintf(answerShow, "enter", "alt-g")
	for _, c := range []struct {
		last         int // the column used last
		wantA, wantB string
	}{{0, alone, show}, {1, show, alone}, {0, alone, show}} {
		f.last = c.last
		m = update(m, focusMovedMsg{})
		for name, want := range map[string]string{"session-a": c.wantA, "session-b": c.wantB} {
			if d := detailLines(selectRow(t, m, name)); !slices.Contains(d, want) {
				t.Errorf("with column %d used last, %s is not answered with %q:\n%s", c.last, name, want, strings.Join(d, "\n"))
			}
		}
	}
}

// How to answer follows what stands beside the list at once, with no new
// list from the hub, whatever brought it there: enter, alt-n, also from full
// screen, a Neovim or an agent that ended, or an agent shown alone because
// its folder is gone (requirement "The details say how a waiting session is
// answered").
func TestDetailsAnswerFollowsWindow(t *testing.T) {
	const pidA, pidB = 4242, 4243
	a, b, c := asking(pidA), asking(pidB), asking(0)
	b.SessionID, b.Name = "b", "session-b"
	c.SessionID, c.Name, c.Status = "c", "session-c", session.StatusWorking
	a.CWD, b.CWD, c.CWD = t.TempDir(), t.TempDir(), t.TempDir()
	agentB := window.Agent{Session: window.Session{ID: "b", Name: "session-b"}, Pane: "%4", Pid: pidB}
	f := &fakeWindow{
		width: largeW, agents: []window.Agent{agentA(pidA), agentB},
		editors: []window.Editor{{Session: window.Session{ID: "a"}, Pane: "%1"}, {Session: window.Session{ID: "b"}, Pane: "%3"}},
	}
	m := inWindow(f, largeW, largeH, a, b, c)
	enterOn := func(name string) { m = press(selectRow(t, m, name), "enter") }
	nvimEnds := func(pane string) {
		f.editors = slices.DeleteFunc(f.editors, func(e window.Editor) bool { return e.Pane == pane })
		if f.front.code == pane {
			f.front.code = ""
			f.code = f.front.agent != ""
		}
		m = update(m, paneExitMsg{})
	}
	shown, show := fmt.Sprintf(answerShown, "alt-g"), fmt.Sprintf(answerShow, "enter", "alt-g")
	for _, s := range []struct {
		what string
		do   func()
		a, b string // how A and B are answered then; "" is not looked at
	}{
		{"nothing is shown", func() {}, show, show},
		{"enter on A", func() { enterOn("session-a") }, shown, show},
		{"alt-n to B", func() { m = update(m, altN) }, show, shown},
		{"alt-n to A from full screen", func() { f.zoomed = true; m = update(m, altN) }, shown, show},
		{"enter on C, started elsewhere", func() { enterOn("session-c") }, show, show},
		{"enter on B", func() { enterOn("session-b") }, show, shown},
		{"B's Neovim ends", func() { nvimEnds("%3") }, show, shown},
		{"alt-n to A", func() { m = update(m, altN) }, shown, show},
		{"alt-n to B, which has no code", func() { m = update(m, altN) }, show, shown},
		{"B's agent ends", func() { f.agents[1].Dead = true; m = update(m, agentExitMsg{"%4"}) }, show, ""},
		{"A's Neovim ends out of sight", func() { nvimEnds("%1") }, show, ""},
		{"enter on A, whose folder is gone", func() {
			if err := os.Remove(a.CWD); err != nil {
				t.Fatal(err)
			}
			enterOn("session-a")
			m = press(m, "j") // takes away why no code opened, which stands in place of the details
		}, shown, ""},
	} {
		s.do()
		for name, want := range map[string]string{"session-a": s.a, "session-b": s.b} {
			if d := detailLines(selectRow(t, m, name)); want != "" && !slices.Contains(d, want) {
				t.Errorf("%s: the details of %s do not say %q: %q", s.what, name, want, d)
			}
		}
	}
}

// The details keep a margin at their left and right as wide as the column of
// the selection's mark, on their surface and with no text in it, beside the
// list at 80x24 with a long folder and long facts, and below it at 43x36,
// where their state icon stands in the column of the list's state icons
// (window-look requirement "The details line up with the list", scenarios
// "Details beside the list" and "Details below the list"; owner, OD 8 of
// change 125's design.md).
func TestDetailsMargin(t *testing.T) {
	long := strings.TrimSpace(strings.Repeat("word ", smallW/len("word ")))
	ev := feed.Event{
		SessionID: "a", Name: "the-name", Status: session.StatusWaitingPermission,
		CWD: home + "/" + strings.Repeat("deep/", 20) + "end", Branch: strings.Repeat("b", smallW),
		Activity:    &session.Activity{Action: "Bash", Target: long, At: *at("2026-12-25T14:10:00Z"), Running: true},
		StatusFacts: []session.Fact{fact(long+" (hook)", "2026-12-25T14:11:00Z")},
	}
	markW := ansi.StringWidth(markSelected)
	for _, s := range schemes {
		th := nord
		if s.light {
			th = latte
		}
		side := reported(listed(smallW, smallH, append(drawn(), ev)...), th)
		side = press(side, slices.Repeat([]string{"j"}, slices.IndexFunc(side.rows, func(r row) bool { return r.id == "a" }))...)
		raw := strings.Split(side.screen(), "\n")
		for i, l := range below(side) {
			d := []rune(ansi.Cut(l+spaces(smallW), side.sideWidth(), smallW))
			if strings.TrimSpace(string(d[:markW])) != "" || strings.TrimSpace(string(d[len(d)-markW:])) != "" {
				t.Errorf("%s: details line %d %q has text in its margin", s.name, i, string(d))
			}
			if runs := surfaceBackgrounds(raw[i], 0); runs[len(runs)-1] != bgOf(s.surfaces[surfaceDetails]) && runs[len(runs)-1] != bgOf(s.surfaces[surfaceList]) {
				t.Errorf("%s: details line %d ends on %q, not on a surface of the details", s.name, i, runs)
			}
		}
	}
	stacked := listed(narrowW, narrowH, drawn()...)
	name := stacked.rows[stacked.sel].name
	icon := func(lines []string) int { // the cell the selected session's icon stands in before its name
		before, _, _ := strings.Cut(lineWith(t, lines, name), stateIcon(stacked.rows[stacked.sel]))
		return ansi.StringWidth(before)
	}
	lines, rows := below(stacked), listCount(stacked)
	if row, details := icon(lines[:rows]), icon(lines[rows:]); details != row || details != markW {
		t.Errorf("at 43x36 the details' icon stands at %d and the list's at %d, want both at %d:\n%s", details, row, markW, plain(stacked))
	}
}

// While the session waits its latest action stands on a surface of its own,
// with its time and what it says quiet below it; a fact's whole text is soft,
// its source in brackets with it, and its time quiet; the folder and the
// branch and their icons are cyan and nothing else in the details is
// (requirement "The latest action says when it has no result", scenario
// "Latest action still running"; window-look requirements "A fact's source
// steps back with its fact", scenario "A fact with a time", and "Each colour
// has one meaning", scenario "Cyan is only the place").
func TestDetailsLook(t *testing.T) {
	for _, s := range schemes {
		th := nord
		if s.light {
			th = latte
		}
		m := reported(listed(largeW, largeH, asking(0)), th)
		scr := strings.Split(m.screen(), "\n")
		lineWith := func(text string) string {
			return scr[slices.IndexFunc(scr, func(l string) bool { return strings.Contains(l, text) })]
		}
		for _, text := range []string{"AskUserQuestion", "14:06  " + actionRunning} {
			if got := surfaceBackgrounds(lineWith(text), 0); got[len(got)-1] != bgOf(s.surfaces[surfaceList]) {
				t.Errorf("%s: %q lies on %q, want the list's surface %s", s.name, text, got, s.surfaces[surfaceList].name)
			}
			if got := surfaceBackgrounds(lineWith("Waiting for your answer"), 0); got[len(got)-1] != bgOf(s.surfaces[surfaceDetails]) {
				t.Errorf("%s: the status lies on %q, want the details' surface", s.name, got)
			}
		}
		fact := lineWith("Asked a question (hook)")
		for _, c := range []struct {
			line, text string
			want       swatch
		}{
			{lineWith("14:06  " + actionRunning), "14:06  " + actionRunning, s.text(textQuiet, surfaceList)},
			{fact, "Asked a question (hook)", s.text(textSoft, surfaceDetails)},
			{fact, "14:06", s.text(textQuiet, surfaceDetails)},
		} {
			if got := lookAt(t, c.line, c.text).fg; got != fgOf(c.want) {
				t.Errorf("%s: %q drawn in %s, want %s", s.name, c.text, got, c.want.name)
			}
		}
		cyan := s.word(meaningPlace, surfaceDetails)
		if got := drawnIn(m.screen(), fgOf(cyan)); !slices.Equal(got, slices.Sorted(slices.Values([]string{iconFolder, iconBranch, "main", "~/src/app"}))) {
			t.Errorf("%s: cyan %q, want only the folder, the branch and their icons", s.name, got)
		}
	}
}
