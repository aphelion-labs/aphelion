package tui

import (
	"cmp"
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/session"
)

// Every hub string loses its control and bidirectional formatting
// characters, and widths count terminal cells (requirement "Text from
// sessions cannot control the terminal", AC7).
func TestClean(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"escape sequence", "a\x1b[2J\x1b[31mb", "a\uFFFD[2J\uFFFD[31mb"},
		{"C1 control", "a\u009b2Jb", "a\uFFFD2Jb"},
		{"newline", "a\nb", "a\uFFFDb"},
		{"tab", "a\tb", "a\uFFFDb"},
		{"right-to-left override", "a\u202Eb", "a\uFFFDb"},
		{"isolate", "a\u2067b\u2069", "a\uFFFDb\uFFFD"},
		{"double-width", "漢字", "漢字"},
		{"plain", "go test ./...", "go test ./..."},
	}
	for _, c := range cases {
		if got := Clean(c.in); got != c.want {
			t.Errorf("%s: Clean(%q) = %q, want %q", c.name, c.in, got, c.want)
		}
	}
	if w := ansi.StringWidth(Clean("漢字")); w != 4 {
		t.Errorf("width of two double-width characters %d, want 4 cells", w)
	}
	if got := cut("漢字漢字", 5); ansi.StringWidth(got) > 5 || !strings.HasSuffix(got, tail) {
		t.Errorf("cut to 5 cells %q, %d cells wide", got, ansi.StringWidth(got))
	}
}

// An escape sequence in a name is drawn with U+FFFD and changes no other row
// (scenario "Escape sequence in a name").
func TestEscapeInName(t *testing.T) {
	evil, shown := drawn(), drawn()
	i := indexOf(evil, "hub-docs")
	evil[i].Name = "x\x1b[2A\x1b[31my"
	shown[i].Name = "x\uFFFD[2A\uFFFD[31my"
	got, want := listed(smallW, smallH, evil...).screen(), listed(smallW, smallH, shown...).screen()
	if got != want {
		t.Errorf("screen with an escape in a name:\n%q\nwant\n%q", got, want)
	}
	if strings.Contains(got, "\x1b[2A") || strings.Contains(got, "\x1b[31m") {
		t.Error("the escape sequence reached the screen")
	}
}

// A newline in the activity takes no extra line: the list is the same as
// without it, and the details show it as U+FFFD (scenario "Newline in an
// activity").
func TestNewlineInActivity(t *testing.T) {
	evs := drawn()
	evs[indexOf(evs, "hub-docs")].Activity.Target = "docs/\ndaemon.md"
	got, want := listRows(listed(smallW, smallH, evs...)), listRows(listed(smallW, smallH, drawn()...))
	if !slices.Equal(got, want) {
		t.Errorf("list with a newline in an activity %q, want %q", got, want)
	}
	m := press(listed(smallW, smallH, evs...), "j", "j")
	if d := joined(detailLines(m)); !strings.Contains(d, "Edit docs/\uFFFDdaemon.md") {
		t.Errorf("details of hub-docs %q, want the newline as U+FFFD", d)
	}
}

// No line is wider than the terminal, whatever its width and height, with
// long and double-width fields, side by side and stacked (requirement "Rows
// fit the terminal", owner decision 4 of issue #9: no smallest size).
func TestNoLineWiderThanTerminal(t *testing.T) {
	evs := drawn()
	wide := strings.Repeat("漢字", 20)
	evs = append(evs, feed.Event{
		SessionID: "f00d", Name: wide, Status: session.StatusWorking,
		CWD: home + "/" + wide, Branch: strings.Repeat("long-branch-", 10),
		Activity:    &session.Activity{Action: "Read", Target: wide},
		StatusFacts: []session.Fact{{Text: wide + " " + strings.Repeat("x", 3*largeW)}},
	})
	for w := 1; w <= largeW; w++ {
		for _, h := range []int{1, 3, smallH} {
			for _, sel := range []int{0, len(evs) - 1} {
				m := listed(w, h+titleRow, evs...)
				m = press(m, slices.Repeat([]string{"j"}, sel)...)
				for _, scr := range []string{m.screen(), press(m, "?").screen()} {
					lines := strings.Split(scr, "\n")
					if len(lines) != h {
						t.Fatalf("%dx%d: %d lines, want %d", w, h, len(lines), h)
					}
					for i, l := range lines {
						if ansi.StringWidth(l) > w {
							t.Fatalf("%dx%d: line %d is %d cells wide: %q", w, h, i+1, ansi.StringWidth(l), ansi.Strip(l))
						}
					}
				}
			}
		}
	}
}

// Rows are ordered by need, oldest first within a group (requirement "Rows
// are ordered by need").
func TestRowOrder(t *testing.T) {
	statuses := []string{
		session.StatusExited, session.StatusIdle, session.StatusIdleLong,
		"compacting", session.StatusWorking, session.StatusWaitingQuestion,
	}
	var evs []feed.Event
	for i, s := range statuses {
		evs = append(evs, feed.Event{SessionID: fmt.Sprint(i), Name: fmt.Sprint("s", i), Status: s})
	}
	got := rowStatuses(listed(smallW, smallH, evs...))
	want := []string{
		session.StatusWaitingQuestion, session.StatusWorking, "compacting",
		session.StatusIdleLong, session.StatusIdle, session.StatusExited,
	}
	if !slices.Equal(got, want) {
		t.Errorf("row order %q, want %q", got, want)
	}

	older := feed.Event{SessionID: "z", Name: "older", Status: session.StatusWorking, StartedAt: at("2026-12-24T08:00:00Z")}
	newer := feed.Event{SessionID: "a", Name: "newer", Status: session.StatusWorking, StartedAt: at("2026-12-24T09:00:00Z")}
	if got := rowNames(listed(smallW, smallH, newer, older)); !slices.Equal(got, []string{"older", "newer"}) {
		t.Errorf("working rows %q, want the oldest first", got)
	}
}

func rowStatuses(m Model) []string {
	var out []string
	for _, r := range m.rows {
		out = append(out, r.status)
	}
	return out
}

func rowNames(m Model) []string {
	var out []string
	for _, r := range m.rows {
		out = append(out, r.name)
	}
	return out
}

// selected is the name of the selected session, read from the selection's
// mark.
func selected(t *testing.T, m Model) string {
	t.Helper()
	for l := range strings.SplitSeq(plain(m), "\n") {
		if rest, ok := strings.CutPrefix(l, markSelected); ok {
			return strings.Fields(rest)[1] // after the state's icon
		}
	}
	t.Fatalf("no selected session on screen:\n%s", plain(m))
	return ""
}

// The selection stays on its session_id when rows move, moves to the same
// position when its session leaves, and to the new last row when the last
// one leaves (requirement "The selection stays on its session").
func TestSelectionFollowsSession(t *testing.T) {
	working := func(id string, start string) feed.Event {
		return feed.Event{SessionID: id, Name: id, Status: session.StatusWorking, StartedAt: at(start)}
	}
	a, b, c := working("a", "2026-12-24T08:00:00Z"), working("b", "2026-12-24T09:00:00Z"), working("c", "2026-12-24T10:00:00Z")
	m := press(listed(smallW, smallH, a, b, c), "j")
	if got := selected(t, m); got != "b" {
		t.Fatalf("selected %q after j, want b", got)
	}

	// B starts waiting and moves to the first row.
	b.Status = session.StatusWaitingQuestion
	m = update(m, listMsg{Sessions: []feed.Event{a, b, c}})
	if got := selected(t, m); got != "b" || m.sel != 0 {
		t.Errorf("selected %q on row %d, want b on the first row", got, m.sel)
	}
	if d := detailLines(m); d[0] != iconQuestion+iconGap+"b" || strings.TrimSpace(d[1]) != "Waiting for your answer" {
		t.Errorf("the details of b are not shown:\n%s", plain(m))
	}

	// B leaves: the session now at its position is selected.
	m = update(m, listMsg{Sessions: []feed.Event{a, c}})
	if got := selected(t, m); got != "a" {
		t.Errorf("selected %q after b left, want a, now on b's row", got)
	}

	// The last session leaves while selected: the new last one is selected.
	m = press(m, "j")
	m = update(m, listMsg{Sessions: []feed.Event{a}})
	if got := selected(t, m); got != "a" {
		t.Errorf("selected %q after the last session left, want a", got)
	}
}

// Each row starts with the icon of its state, followed by a space, without
// colour: the waiting statuses with theirs and every status aphelion does not
// know with its own; no row shows ! or ? ; and the list's title bar counts
// the waiting ones (requirements "Sessions waiting for the user stand out without
// colour" and "Statuses aphelion does not know are marked as custom";
// window-look requirements "Each state has an icon beside its word",
// scenarios "States without colour" and "A status aphelion does not know").
func TestMarks(t *testing.T) {
	cases := []struct{ status, icon string }{
		{session.StatusWaitingPermission, iconPermission},
		{"waiting: input needed", iconWaiting},
		{"waiting", iconWaiting},
		{session.StatusWaitingQuestion, iconQuestion},
		{"compacting", iconBusy},
		{"unknown", iconBusy},
		{session.StatusWorking, iconWorking},
		{session.StatusIdle, iconIdle},
		{session.StatusIdleLong, iconIdleLong},
		{session.StatusExited, iconExited},
	}
	var evs []feed.Event
	for i, c := range cases {
		evs = append(evs, feed.Event{SessionID: fmt.Sprint(i), Name: fmt.Sprint("s", i), Status: c.status})
	}
	m := listed(smallW, smallH*2, evs...)
	m.noColor = true
	if b := listBarText(m); !strings.Contains(b, sessionsBar+"10   4 waiting ") {
		t.Errorf("the list's title bar %q, want it to count 4 waiting", b)
	}
	rows := listRows(m)
	for i, c := range cases {
		row := rows[slices.IndexFunc(m.rows, func(r row) bool { return r.name == fmt.Sprint("s", i) })]
		// The icon is the second cell, after the selection's mark.
		if got := string([]rune(row)[1:3]); got != c.icon+iconGap {
			t.Errorf("%q row %q: icon %q, want %q and a space", c.status, row, got, c.icon)
		}
		if strings.ContainsAny(row, "!?▸") {
			t.Errorf("%q row %q shows a mark of before", c.status, row)
		}
		if !strings.Contains(row, strings.TrimPrefix(c.status, session.StatusWaitingPrefix)) {
			t.Errorf("%q row %q does not show the status", c.status, row)
		}
	}
}

// j shows the facts of the next session and not those of the one before
// (requirement "The selected session shows why it has its status", scenario
// "Move the selection"; requirement "The list and the selected session sit
// side by side", scenario "Details follow the selection").
func TestFacts(t *testing.T) {
	m := press(listed(smallW, smallH, drawn()...), "j")
	d := joined(detailLines(m))
	for _, f := range drawn()[indexOf(drawn(), "review-53")].StatusFacts {
		if !strings.Contains(d, f.Text) {
			t.Errorf("after j the fact %q of review-53 is not shown", f.Text)
		}
	}
	if strings.Contains(d, "9-tui-list") || strings.Contains(d, "Asked to use Bash") {
		t.Errorf("after j the details still show 9-tui-list: %q", d)
	}
}

// With more sessions than fit, the list scrolls so the selected session
// stays in view.
func TestScroll(t *testing.T) {
	var evs []feed.Event
	const n = 30
	for i := range n {
		evs = append(evs, feed.Event{
			SessionID: fmt.Sprintf("%02d", i), Name: fmt.Sprintf("s%02d", i), Status: session.StatusWorking,
			StartedAt: at(time.Date(2026, 12, 24, 0, i, 0, 0, time.UTC).Format(time.RFC3339)),
		})
	}
	m := listed(smallW, smallH, evs...)
	for i := range n {
		if got := selected(t, m); got != fmt.Sprintf("s%02d", i) {
			t.Fatalf("selected %q after %d presses of j, want s%02d", got, i, i)
		}
		m = press(m, "down")
	}
	if got := selected(t, m); got != fmt.Sprintf("s%02d", n-1) {
		t.Errorf("selected %q after j on the last session, want it to stay", got)
	}
	m = press(m, "k", "up")
	if got := selected(t, m); got != fmt.Sprintf("s%02d", n-3) {
		t.Errorf("selected %q after k and up, want s%02d", got, n-3)
	}
}

// The help lists exactly the keys of the key map that the screen answers
// to, every key it lists does something, and other keys do nothing
// (requirements "Keys" and "The key help lists every active key", AC8).
func TestKeyHelp(t *testing.T) {
	list := listed(smallW, smallH, drawn()...)
	noList := update(Model{}, tea.WindowSizeMsg{Width: smallW, Height: smallH})
	noList = update(noList, stateMsg(noDaemon))
	for _, c := range []struct {
		name   string
		m      Model
		labels []string
	}{
		{"list", list, []string{"j  ↓", "k  ↑", "?", "q  ctrl+c"}},
		{
			"in the window", inWindow(&fakeWindow{width: smallW, code: true}, smallW, smallH, drawn()...),
			[]string{"j  ↓", "k  ↑", "enter", "a", "ctrl-l", "alt-w", "alt-g", "alt-n", "alt-s", "?", "q  ctrl+c"},
		},
		{"no list", noList, []string{"?", "q  ctrl+c"}},
		{"empty list in the window", inWindow(&fakeWindow{width: smallW}, smallW, smallH), []string{"a", "alt-n", "?", "q  ctrl+c"}},
	} {
		got := helpLabels(press(c.m, "?"))
		if !slices.Equal(got, c.labels) {
			t.Errorf("%s: help lists %q, want %q", c.name, got, c.labels)
		}
		if c.name == "in the window" && len(got) != reflect.TypeFor[keyMap]().NumField() {
			t.Errorf("help lists %d keys, the key map has %d", len(got), reflect.TypeFor[keyMap]().NumField())
		}
		// Every listed key does something on the screen the help came
		// from; on the list the second session is selected, so both j and
		// k can move.
		base := c.m
		if c.name != "no list" {
			base = press(base, "j")
		}
		// tmux takes alt-s, alt-w and alt-g before the list
		// (TestFullScreen, TestHangingNeovimAltWAndQuit and TestAltG of
		// cmd/aphelion), alt-w doing nothing in the list, ctrl-l moves the
		// focus out of the list, and alt-n says something in place of the
		// key line.
		for _, label := range got {
			for _, name := range strings.Split(label, colGap) {
				name = cmp.Or(map[string]string{"↓": "down", "↑": "up", "ctrl-l": "ctrl+l", "alt-n": "alt+n"}[name], name)
				if name == "alt-s" || name == "alt-w" || name == "alt-g" {
					continue
				}
				f, _ := base.win.(*fakeWindow)
				focused, said := 0, 0
				if f != nil {
					focused, said = f.focused, len(f.said)
				}
				next, cmd := base.Update(keyPress(name))
				quits := cmd != nil && reflect.DeepEqual(cmd(), tea.Quit())
				moved := f != nil && (f.focused > focused || len(f.said) > said)
				if !quits && !moved && next.(Model).screen() == base.screen() {
					t.Errorf("%s: key %q is in the help but does nothing", c.name, name)
				}
			}
		}
	}
	for _, other := range []string{"g", "G", "/", "enter", "l", "h", " ", "ctrl+l", "ctrl+h"} {
		next, cmd := list.Update(keyPress(other))
		if next.(Model).screen() != list.screen() || cmd != nil {
			t.Errorf("key %q changed the screen or did something", other)
		}
	}
}

// The key help draws its keys' names bold in blue in both schemes, as the
// key line and the details do, and each mark in the colour of its meaning,
// as the list does (draft ADR 0053, "One meaning for each colour"; design.md
// of change 125, D 2).
func TestKeyHelpColours(t *testing.T) {
	for _, s := range schemes {
		th := nord
		if s.light {
			th = latte
		}
		help := press(reported(inWindow(&fakeWindow{width: smallW, code: true}, smallW, smallH, drawn()...), th), "?")
		screen := help.screen()
		for _, k := range helpLabels(help) {
			if l := lookAt(t, screen, k); l.fg != fgOf(s.meanings[meaningKeys]) || !l.bold {
				t.Errorf("%s: key %q drawn %+v, want bold and blue", s.name, k, l)
			}
		}
		for i, want := range []meaning{meaningKeys, meaningWait, meaningBusy} {
			if got := lookAt(t, screen, marks[i].label).fg; got != fgOf(s.meanings[want]) {
				t.Errorf("%s: mark %q drawn in %s, want %s", s.name, marks[i].label, got, s.meanings[want].name)
			}
		}
	}
}

// q and ctrl+c quit, and the program draws in the alternate screen, which
// the terminal leaves when it quits (scenario "Leave").
func TestQuit(t *testing.T) {
	m := listed(smallW, smallH, drawn()...)
	if !m.View().AltScreen {
		t.Error("the list is not drawn in the alternate screen")
	}
	for _, k := range []string{"q", "ctrl+c"} {
		_, cmd := m.Update(keyPress(k))
		if cmd == nil || !reflect.DeepEqual(cmd(), tea.Quit()) {
			t.Errorf("%s does not quit", k)
		}
	}
}

// helpLabels are the key labels of the help screen of m, without the marks:
// each line up to the gap before its description.
func helpLabels(m Model) []string {
	var out []string
	for _, l := range below(m) {
		if strings.TrimSpace(l) == "Marks" {
			break
		}
		if l == "" {
			continue
		}
		fields := regexp.MustCompile(` {2,}`).Split(strings.TrimPrefix(l, textIndent), -1)
		out = append(out, strings.Join(fields[:len(fields)-1], colGap))
	}
	return out
}
