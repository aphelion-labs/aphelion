package tui

import (
	"fmt"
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
// its facts; how to answer says alt-g below the code while its agent of the
// window is shown beside the list, enter and then alt-g while it is not, and
// the terminal it runs in for a session the window did not start, with the
// keys in blue; a session that does not wait says nothing about it
// (requirement "Each row shows the session as the hub serves it", scenarios
// "Order of the details", "The key that answers", "Started elsewhere" and
// "Not waiting").
func TestDetailsAnswer(t *testing.T) {
	const pid = 4242
	shown := &fakeWindow{
		width: largeW, code: true, agents: []window.Agent{agentA(pid)},
		editors: []window.Editor{{Session: window.Session{ID: "a", Name: "session-a"}, Pane: "%1"}},
	}
	notShown := &fakeWindow{width: largeW, agents: []window.Agent{agentA(pid)}}
	for _, c := range []struct {
		name string
		m    Model
		want string
		keys []string
	}{
		{"shown", inWindow(shown, narrowW, largeH, asking(pid)), fmt.Sprintf(answerBelow, "alt-g"), []string{"alt-g"}},
		{"not shown", inWindow(notShown, largeW, largeH, asking(pid)), fmt.Sprintf(answerShow, "enter", "alt-g"), []string{"enter", "alt-g"}},
		{"started elsewhere", listed(largeW, largeH, asking(0)), answerElsewhere, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := reported(c.m, nord)
			d := detailLines(m)
			order := []string{"session-a", "Waiting for your answer", "AskUserQuestion", c.want, "~/src/app", "main", "Asked a question (hook)"}
			at := -1
			for _, text := range order {
				i := slices.IndexFunc(d, func(l string) bool { return strings.Contains(l, text) })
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
