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
	"charm.land/lipgloss/v2"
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
		if got := clean(c.in); got != c.want {
			t.Errorf("%s: clean(%q) = %q, want %q", c.name, c.in, got, c.want)
		}
	}
	if w := ansi.StringWidth(clean("漢字")); w != 4 {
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

// A newline in the activity takes no extra line (scenario "Newline in an
// activity").
func TestNewlineInActivity(t *testing.T) {
	evs := drawn()
	evs[indexOf(evs, "hub-docs")].Activity.Target = "docs/\ndaemon.md"
	screen := plain(listed(smallW, smallH, evs...))
	if got := lineOf(screen, "hub-docs"); !strings.HasSuffix(got, "Edit docs/\uFFFDdaemon.md") {
		t.Errorf("hub-docs row %q, want the newline as U+FFFD", got)
	}
	lines := strings.Split(screen, "\n")
	if i := slices.Index(lines, lineOf(screen, "hub-docs")); !strings.HasPrefix(lines[i+1], "   ~/work/aphelion · main") {
		t.Errorf("the line after the hub-docs row is %q, want its folder", lines[i+1])
	}
}

// No line is wider than the terminal, whatever its width, with long and
// double-width fields (requirement "Rows fit the terminal", owner decision 4:
// no smallest size).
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
		for _, sel := range []int{0, len(evs) - 1} {
			m := listed(w, smallH, evs...)
			m = press(m, slices.Repeat([]string{"j"}, sel)...)
			for _, scr := range []string{m.screen(), press(m, "?").screen()} {
				lines := strings.Split(scr, "\n")
				if len(lines) != smallH {
					t.Fatalf("width %d: %d lines, want %d", w, len(lines), smallH)
				}
				for i, l := range lines {
					if ansi.StringWidth(l) > w {
						t.Fatalf("width %d: line %d is %d cells wide: %q", w, i+1, ansi.StringWidth(l), ansi.Strip(l))
					}
				}
			}
		}
	}
}

// At 80x24 a long branch ends in …, a long folder is shortened from the left
// before the branch is cut, and a long activity gives way before the name;
// all five fields stay shown (requirement "Each session takes two lines",
// scenarios "Two lines per session", "Activity gives way first", "Folder gives
// way first" and "Long branch at 80x24").
func TestFieldsGiveWay(t *testing.T) {
	long := strings.Repeat("deep/", 20)
	ev := feed.Event{
		SessionID: "a", Name: "the-name", Status: session.StatusWorking,
		CWD: home + "/" + long + "end", Branch: "the-branch",
		Activity: &session.Activity{Action: "Bash", Target: strings.Repeat("y", smallW)},
	}
	lines := strings.Split(plain(listed(smallW, smallH, ev)), "\n")
	if want := "▸  the-name  working  Bash yyy"; !strings.HasPrefix(lines[1], want) || !strings.HasSuffix(lines[1], tail) {
		t.Errorf("first line %q, want it to start %q and end in %q", lines[1], want, tail)
	}
	if !strings.HasPrefix(lines[2], "   "+tail) || !strings.HasSuffix(lines[2], "deep/end · the-branch") {
		t.Errorf("second line %q, want the folder shortened from the left and the branch whole", lines[2])
	}

	ev.Branch = strings.Repeat("b", 2*smallW)
	lines = strings.Split(plain(listed(smallW, smallH, ev)), "\n")
	if !strings.HasSuffix(lines[2], tail) || ansi.StringWidth(lines[2]) != smallW {
		t.Errorf("second line %q, want the branch cut with %q at %d cells", lines[2], tail, smallW)
	}

	// Narrower than the name: the activity keeps only its …, and the name
	// gives way while the marks and the status stay whole.
	const narrow = 20
	ev.Name = "a-rather-long-session-name"
	lines = strings.Split(plain(listed(narrow, smallH, ev)), "\n")
	if want := "▸  a-ra…  working  " + tail; lines[1] != want {
		t.Errorf("first line at %d columns %q, want %q", narrow, lines[1], want)
	}
}

// The status word is drawn as the hub serves it, and a session without
// activity shows none (requirement "Each row shows the session as the hub
// serves it").
func TestStatusVerbatimAndNoActivity(t *testing.T) {
	ev := feed.Event{SessionID: "a", Name: "asks", Status: "waiting: input needed"}
	lines := strings.Split(plain(listed(smallW, smallH, ev)), "\n")
	if want := "▸! asks  waiting: input needed"; lines[1] != want {
		t.Errorf("row %q, want %q, with the status unchanged and no activity", lines[1], want)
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
		session.StatusWaitingQuestion, session.StatusWorking, markCustom + "compacting",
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

// selected is the name of the selected session, read from the ▸ mark.
func selected(t *testing.T, m Model) string {
	t.Helper()
	for l := range strings.SplitSeq(plain(m), "\n") {
		if rest, ok := strings.CutPrefix(l, markSelected); ok {
			return strings.Fields(rest[len(markNone):])[0]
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
	if !strings.Contains(plain(m), "why b is waiting: question") {
		t.Errorf("the facts of b are not shown:\n%s", plain(m))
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

// Waiting sessions carry ! and custom statuses ? , both without colour, and
// the header counts the waiting ones (requirements "Sessions waiting for the
// user stand out without colour" and "Statuses aphelion does not know are
// marked as custom", AC4, AC5).
func TestMarks(t *testing.T) {
	cases := []struct {
		status          string
		waiting, custom bool
	}{
		{session.StatusWaitingPermission, true, false},
		{"waiting: input needed", true, false},
		{"waiting", true, false},
		{session.StatusWaitingQuestion, true, false},
		{"compacting", false, true},
		{"unknown", false, true},
		{session.StatusWorking, false, false},
		{session.StatusIdle, false, false},
		{session.StatusIdleLong, false, false},
		{session.StatusExited, false, false},
	}
	var evs []feed.Event
	for i, c := range cases {
		evs = append(evs, feed.Event{SessionID: fmt.Sprint(i), Name: fmt.Sprint("s", i), Status: c.status})
	}
	screen := plain(listed(smallW, smallH*2, evs...))
	if !strings.HasPrefix(screen, "aphelion · 10 sessions · 4 waiting ") {
		t.Errorf("header %q, want it to count 4 waiting", lineOf(screen, "aphelion"))
	}
	for i, c := range cases {
		row := lineOf(screen, fmt.Sprint("s", i, " "))
		// The waiting mark is the second cell, after the selection mark.
		if got := []rune(row)[1] == []rune(markWaiting)[0]; got != c.waiting {
			t.Errorf("%q row %q: waiting mark %t, want %t", c.status, row, got, c.waiting)
		}
		if got := strings.Contains(row, markCustom+c.status); got != c.custom {
			t.Errorf("%q row %q: custom mark %t, want %t", c.status, row, got, c.custom)
		}
		if !strings.Contains(row, c.status) {
			t.Errorf("%q row %q does not show the status", c.status, row)
		}
	}
}

// Styles only add to the marks and words: a waiting row is bold, an exited
// row dim, a custom status dim and the selected row reversed (owner
// decisions 6 and 7, issue #9, 2026-12-25).
func TestStyles(t *testing.T) {
	m := listed(smallW, smallH, drawn()...)
	lines := strings.Split(m.screen(), "\n")
	bold, faint, reverse := lipgloss.NewStyle().Bold(true), lipgloss.NewStyle().Faint(true), lipgloss.NewStyle().Reverse(true)
	cases := []struct {
		name  string
		line  string
		style lipgloss.Style
		text  string
	}{
		{"waiting", lines[3], bold, " ! review-53"},
		{"exited", lines[11], faint, "   crashed"},
		{"exited folder", lines[12], faint, "   ~/work/aphelion/.worktrees/56-port"},
		{"custom", lines[7], faint, "? compacting"},
		{"selected", lines[1], reverse.Bold(true), "▸! 9-tui-list"},
	}
	for _, c := range cases {
		if want := c.style.Render(""); !strings.Contains(c.line, strings.TrimSuffix(want, ansi.ResetStyle)) {
			t.Errorf("%s line %q lacks the style %q", c.name, c.line, want)
		}
		if !strings.Contains(ansi.Strip(c.line), c.text) {
			t.Errorf("%s line %q lacks %q", c.name, ansi.Strip(c.line), c.text)
		}
	}
	for _, i := range []int{5, 6} { // hub-docs, working: no style at all
		if lines[i] != ansi.Strip(lines[i]) {
			t.Errorf("working line %q is styled", lines[i])
		}
	}
}

// j shows the facts of the next session and not those of the one before,
// and a fact wider than the terminal is shown whole over more lines
// (requirement "The selected session shows why it has its status", scenarios
// "Move the selection" and "Long fact at 80x24").
func TestFacts(t *testing.T) {
	m := listed(smallW, smallH, drawn()...)
	long := `registry: status "waiting", waitingFor "permission prompt" since 2026-12-24T14:02:07Z`
	if ansi.StringWidth(long) <= smallW {
		t.Fatalf("the fact is %d cells, want it wider than %d", ansi.StringWidth(long), smallW)
	}
	screen := plain(m)
	if !strings.Contains(strings.ReplaceAll(screen, "\n"+factIndent, " "), long) {
		t.Errorf("the long fact is not shown whole:\n%s", screen)
	}

	m = press(m, "j")
	screen = plain(m)
	for _, f := range drawn()[indexOf(drawn(), "review-53")].StatusFacts {
		if !strings.Contains(screen, f.Text) {
			t.Errorf("after j the fact %q of review-53 is not shown", f)
		}
	}
	if strings.Contains(screen, "PermissionRequest") {
		t.Errorf("after j a fact of 9-tui-list is still shown:\n%s", screen)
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
		{"no list", noList, []string{"?", "q  ctrl+c"}},
	} {
		got := helpLabels(press(c.m, "?"))
		if !slices.Equal(got, c.labels) {
			t.Errorf("%s: help lists %q, want %q", c.name, got, c.labels)
		}
		if c.name == "list" && len(got) != reflect.TypeFor[keyMap]().NumField() {
			t.Errorf("help lists %d keys, the key map has %d", len(got), reflect.TypeFor[keyMap]().NumField())
		}
		// Every listed key does something on the screen the help came
		// from; on the list the second session is selected, so both j and
		// k can move.
		base := c.m
		if c.name == "list" {
			base = press(base, "j")
		}
		for _, label := range got {
			for _, name := range strings.Split(label, colGap) {
				name = cmp.Or(map[string]string{"↓": "down", "↑": "up"}[name], name)
				next, cmd := base.Update(keyPress(name))
				quits := cmd != nil && reflect.DeepEqual(cmd(), tea.Quit())
				if !quits && next.(Model).screen() == base.screen() {
					t.Errorf("%s: key %q is in the help but does nothing", c.name, name)
				}
			}
		}
	}
	for _, other := range []string{"g", "G", "/", "enter", "l", "h", " "} {
		next, cmd := list.Update(keyPress(other))
		if next.(Model).screen() != list.screen() || cmd != nil {
			t.Errorf("key %q changed the screen or did something", other)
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
	for _, l := range strings.Split(plain(m), "\n")[1:] {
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
