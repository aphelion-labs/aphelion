package tui

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
	_ "time/tzdata" // Europe/Berlin on machines without a zone database

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/session"
)

// below are the lines of m's screen without styles.
func below(m Model) []string { return strings.Split(plain(m), "\n") }

// trimEnd drops the empty lines at the end of lines.
func trimEnd(lines []string) []string {
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// listCount is the number of rows the list takes with the details below it.
func listCount(m Model) int { return len(m.listRows(m.width, m.stackRows())) }

// listRows are the rows of the list on m's screen, without styles, trailing
// spaces and the empty rows around it and between its groups.
func listRows(m Model) []string {
	lines := below(m)
	if m.stacked() {
		lines = lines[:listCount(m)]
	}
	var rows []string
	for _, l := range lines {
		if !m.stacked() {
			l = ansi.Cut(l, 0, m.sideWidth())
		}
		if l = strings.TrimRight(l, " "); l != "" {
			rows = append(rows, l)
		}
	}
	return rows
}

// detailLines are the lines of the details on m's screen, without styles,
// their margin at the left, trailing spaces and the empty row at their top.
func detailLines(m Model) []string {
	lines := below(m)
	if m.stacked() {
		lines = lines[listCount(m):]
	}
	var out []string
	for _, l := range lines {
		if !m.stacked() {
			l = ansi.Cut(l, m.sideWidth(), m.width)
		}
		out = append(out, strings.TrimRight(strings.TrimPrefix(l, margin), " "))
	}
	if len(out) > 0 && out[0] == "" {
		out = out[1:]
	}
	return trimEnd(out)
}

// joined is lines as one text, with each run of spaces and line ends as one
// space, so a wrapped text can be found whole.
func joined(lines []string) string {
	return strings.Join(strings.Fields(strings.Join(lines, " ")), " ")
}

// At 80x24, one long name and five short ones: the list side is 40 columns
// wide, only the long name ends in …, and every other row shows its name and
// status whole (requirements "The two sides share the width" and "Each
// session takes one line", AC1, AC3).
func TestListWidth(t *testing.T) {
	long := "a-session-name-far-longer-than-any-other-one"
	evs := []feed.Event{{SessionID: "0", Name: long, Status: session.StatusWorking}}
	statuses := []string{session.StatusWaitingQuestion, session.StatusWorking, "compacting", session.StatusIdle, session.StatusExited}
	for i, s := range statuses {
		evs = append(evs, feed.Event{SessionID: fmt.Sprint(i + 1), Name: fmt.Sprint("short-", i+1), Status: s})
	}
	m := listed(smallW, smallH, evs...)
	if half := smallW / 2; m.sideWidth() != half || detailLines(m)[0] != iconQuestion+iconGap+"short-1" {
		t.Errorf("list side %d columns wide with the details %q, want %d and the details after it", m.sideWidth(), detailLines(m), half)
	}
	for i, r := range m.rows {
		row := listRows(m)[i]
		if !strings.HasSuffix(row, listStatus(r)) {
			t.Errorf("row %q, want its status %q whole", row, listStatus(r))
		}
		if r.name == long {
			if strings.Contains(row, long) || !strings.Contains(row, tail) {
				t.Errorf("row %q, want the long name cut with %s", row, tail)
			}
			continue
		}
		if !strings.Contains(row, r.name) || strings.Contains(row, tail) {
			t.Errorf("row %q, want its name %q whole", row, r.name)
		}
	}

	// A waiting status reads without its prefix after the icon of waiting.
	asks := listed(smallW, smallH, feed.Event{SessionID: "a", Name: "asks", Status: "waiting: input needed"})
	if got, want := listRows(asks)[0], markSelected+iconWaiting+iconGap+"asks  input needed"; got != want {
		t.Errorf("row %q, want %q", got, want)
	}

	// Short names on a wide terminal: the details' surface begins one space
	// after the widest status (scenario "Short names on a wide terminal").
	wide := reported(listed(largeW, largeH, drawn()...), nord)
	widest := 0
	for _, r := range listRows(wide) {
		widest = max(widest, ansi.StringWidth(r))
	}
	if got := ansi.StringWidth(ansi.Strip(surfaceRuns(wide.screen(), 1)[0])); got != widest+ansi.StringWidth(sidePad) {
		t.Errorf("the details' surface begins at column %d, want %d", got, widest+1)
	}
}

// In a list too narrow for its widest row, a name is cut only where its own
// status needs the room: beside a wide status of another session it stays
// whole, and every status ends in the same column (requirement "Each session
// takes one line": a name is cut only in its own row).
func TestNameCutForItsOwnStatus(t *testing.T) {
	fits := feed.Event{SessionID: "a", Name: "holiday-banner", Status: session.StatusExited}
	w := rowWidth(ansi.StringWidth(fits.Name), ansi.StringWidth(fits.Status))
	m := listed(w, narrowH, fits, feed.Event{SessionID: "b", Name: "fix-login-redirect", Status: session.StatusWaitingPermission})
	rows := listRows(m)
	if want := markNone + iconExited + iconGap + "holiday-banner" + colGap + "exited"; rows[1] != want {
		t.Errorf("row %q, want %q", rows[1], want)
	}
	if !strings.Contains(rows[0], tail) || !strings.HasSuffix(rows[0], "permission") || ansi.StringWidth(rows[0]) != ansi.StringWidth(rows[1]) {
		t.Errorf("row %q, want its name cut and its status whole, ending where that of %q ends", rows[0], rows[1])
	}
}

// surfaceRuns are the parts of line i of screen, each drawn on one
// background, in order.
func surfaceRuns(screen string, i int) []string {
	line := strings.Split(screen, "\n")[i]
	var runs []string
	bg, text := "", ""
	for _, part := range splitSGR(line) {
		if part.sgr {
			if b := lookOf(part.text).bg; b != "" && b != bg {
				if text != "" {
					runs = append(runs, text)
				}
				bg, text = b, ""
			}
			continue
		}
		text += part.text
	}
	return append(runs, text)
}

// The details show, with no labels, the name, the status, the latest action,
// the folder and the branch and then the facts, the action's and the facts'
// local time: 15:04 today, 2 Jan 15:04 on another day, none for a fact
// without one; the line below the action says when it has no result; a text
// is shown as written, even when it looks like a time (requirements "Times
// are local", "The latest action says when it has no result", "Each row
// shows the session as the hub serves it" and "The selected session shows
// why it has its status").
func TestDetails(t *testing.T) {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	asWritten := `registry: status "busy" since 2026-12-24T14:00:31Z`
	ev := feed.Event{
		SessionID: "a", Name: "one", Status: session.StatusWorking, CWD: home, Branch: "main",
		Activity: &session.Activity{Action: "Bash", Target: "go test ./...", At: *at("2026-12-25T14:10:00Z"), Running: true},
		StatusFacts: []session.Fact{
			fact("Busy (registry)", "2026-12-25T14:17:40Z"),
			fact("Idle (registry)", "2026-12-24T09:12:00Z"),
			fact(asWritten, ""),
		},
	}
	cases := []struct {
		zone *time.Location
		want []string
	}{
		{berlin, []string{
			iconWorking + " one", "  working", "", iconAction + " Bash go test ./...", "  15:10  no result yet", "",
			iconFolder + " ~", iconBranch + " main", "",
			iconFact + " 15:17  Busy (registry)", iconFact + " 24 Dec 10:12  Idle (registry)", iconFact + " " + asWritten,
		}},
		{time.UTC, []string{
			iconWorking + " one", "  working", "", iconAction + " Bash go test ./...", "  14:10  no result yet", "",
			iconFolder + " ~", iconBranch + " main", "",
			iconFact + " 14:17  Busy (registry)", iconFact + " 24 Dec 09:12  Idle (registry)", iconFact + " " + asWritten,
		}},
	}
	for _, c := range cases {
		m := listed(largeW, largeH, ev)
		m.clock = clockAt(now.In(c.zone))
		if got := detailLines(m); !slices.Equal(got, c.want) {
			t.Errorf("details in %s:\n%s\nwant\n%s", c.zone, strings.Join(got, "\n"), strings.Join(c.want, "\n"))
		}
	}

	ev.Activity.Running = false
	if d := detailLines(listed(largeW, largeH, ev)); d[4] != "  14:10  "+actionDone {
		t.Errorf("below a finished action %q, want %q", d[4], "  14:10  "+actionDone)
	}

	// No activity yet: no action and nothing in its place (scenario "No
	// activity yet").
	ev.Activity = nil
	if d := detailLines(listed(largeW, largeH, ev)); d[3] != iconFolder+" ~" || strings.Contains(strings.Join(d, "\n"), iconAction) {
		t.Errorf("details without activity:\n%s", strings.Join(d, "\n"))
	}
}

// At 80x24 a long branch ends in …, a long folder is shortened from the left,
// and a latest action or a fact wider than the details is shown whole over
// more lines that start under its text (requirement "Rows fit the terminal",
// scenarios "Long branch at 80x24", "Long fact at 80x24" and "Long latest
// action at 80x24").
func TestLongFields(t *testing.T) {
	long := strings.TrimSpace(strings.Repeat("word ", smallW/len("word ")))
	ev := feed.Event{
		SessionID: "a", Name: "the-name", Status: session.StatusWorking,
		CWD: home + "/" + strings.Repeat("deep/", 20) + "end", Branch: strings.Repeat("b", smallW),
		Activity:    &session.Activity{Action: "Bash", Target: long, At: *at("2026-12-25T14:10:00Z")},
		StatusFacts: []session.Fact{fact(long, "2026-12-25T14:11:00Z")},
	}
	m := listed(smallW, smallH, ev)
	d := detailLines(m)
	starts := func(icon string) int {
		return slices.IndexFunc(d, func(l string) bool { return strings.HasPrefix(l, icon) })
	}
	if f := d[starts(iconFolder)]; !strings.HasPrefix(f, iconFolder+" "+tail) || !strings.HasSuffix(f, "deep/end") {
		t.Errorf("folder %q, want it shortened from the left", f)
	}
	if b := d[starts(iconBranch)]; !strings.HasSuffix(b, tail) {
		t.Errorf("branch %q, want it cut with %s", b, tail)
	}
	for icon, lead := range map[string]string{iconAction: iconAction + " ", iconFact: iconFact + " 14:11  "} {
		i := starts(icon)
		if !strings.HasPrefix(d[i+1], spaces(ansi.StringWidth(lead))+"word") {
			t.Errorf("%U does not wrap under its text: %q", []rune(icon)[0], d[i:i+2])
		}
		end := i + 1
		for end < len(d) && strings.HasPrefix(d[end], spaces(ansi.StringWidth(lead))) {
			end++
		}
		if text := joined(d[i:end]); !strings.Contains(text, long) {
			t.Errorf("%U %q, want %q whole", []rune(icon)[0], text, long)
		}
	}
	for _, l := range strings.Split(plain(m), "\n") {
		if ansi.StringWidth(l) > smallW {
			t.Errorf("line %q is wider than %d", l, smallW)
		}
	}
}

// The details write out the waiting statuses aphelion defines and show every
// other status as served; the list drops the waiting prefix (requirements
// "The details write out what the session waits for", "Each row shows the
// session as the hub serves it" and "Statuses aphelion does not know are
// marked as custom").
func TestStatusInWords(t *testing.T) {
	cases := []struct{ status, list, details string }{
		{session.StatusWaitingPermission, iconPermission + " s  permission", "Waiting for your permission"},
		{session.StatusWaitingQuestion, iconQuestion + " s  question", "Waiting for your answer"},
		{"waiting: input needed", iconWaiting + " s  input needed", "waiting: input needed"},
		{"waiting", iconWaiting + " s  waiting", "waiting"},
		{session.StatusWorking, iconWorking + " s  working", "working"},
		{"compacting", iconBusy + " s  compacting", "compacting"},
	}
	for _, c := range cases {
		m := listed(smallW, smallH, feed.Event{SessionID: "a", Name: "s", Status: c.status})
		if got := listRows(m)[0]; got != markSelected+c.list {
			t.Errorf("%q: row %q, want %q", c.status, got, markSelected+c.list)
		}
		if got := detailLines(m)[1]; got != spaces(ansi.StringWidth(stateIcon(m.rows[0])+iconGap))+c.details {
			t.Errorf("%q: details read %q, want %q", c.status, got, c.details)
		}
	}
}

// Details taller than their room end in a line …, after their first lines,
// so the facts go first; side by side and stacked (requirement "Details cut
// by the height end with a sign"; design.md of change 125, OD 4).
func TestDetailsCut(t *testing.T) {
	cases := []struct {
		name string
		w, h int
		tall int // a height at which the details fit
	}{
		{"side by side", smallW, 14, largeH},
		{"stacked", narrowW, smallH - 1, narrowH},
	}
	for _, c := range cases {
		whole := detailLines(listed(c.w, c.tall, drawn()...))
		got := detailLines(listed(c.w, c.h, drawn()...))
		if len(got) >= len(whole) || got[len(got)-1] != tail || !slices.Equal(got[:len(got)-1], whole[:len(got)-1]) {
			t.Errorf("%s at %dx%d:\n%s\nwant the first lines of\n%s\nand then %s", c.name, c.w, c.h,
				strings.Join(got, "\n"), strings.Join(whole, "\n"), tail)
		}
		if !strings.Contains(strings.Join(got, "\n"), iconBranch) {
			t.Errorf("%s: the branch is gone, want the facts gone first:\n%s", c.name, strings.Join(got, "\n"))
		}
	}

	// Details that fit at 80x24 show every field and no sign (scenario
	// "Details that fit at 80x24").
	d := detailLines(listed(smallW, smallH, drawn()...))
	if d[len(d)-1] == tail || !strings.Contains(strings.Join(d, "\n"), iconBranch) || !strings.HasSuffix(joined(d), "Waiting for permission prompt (registry)") {
		t.Errorf("details at 80x24:\n%s\nwant all of them and no %s", strings.Join(d, "\n"), tail)
	}
}

// From 80 columns the details are beside the list and below that under it,
// with no key pressed; stacked, the list takes its rows but at most half of
// the rows below the header (requirement "On a narrow terminal the details
// go below the list", scenarios "79 columns against 80", "A short list takes
// only its rows" and "A long list stops at half").
func TestStacked(t *testing.T) {
	m := listed(splitWidth, smallH, drawn()...)
	if !besideList(m) {
		t.Errorf("at %d columns the first session's row %q does not hold the details' first line", splitWidth, below(m)[1])
	}
	m = update(m, tea.WindowSizeMsg{Width: splitWidth - 1, Height: smallH})
	if besideList(m) || detailLines(m)[0] != iconPermission+iconGap+"9-tui-list" {
		t.Errorf("at %d columns the details are not below the list:\n%s", splitWidth-1, plain(m))
	}

	var six []feed.Event // six sessions of one group
	for i := range len(drawn()) {
		six = append(six, feed.Event{SessionID: fmt.Sprint(i), Name: fmt.Sprint("s", i), Status: session.StatusWorking})
	}
	for _, c := range []struct {
		h    int
		evs  []feed.Event
		rows int
	}{
		{narrowH, six, len(six) + edgeRows},             // scenario "A short list takes only its rows"
		{narrowH, drawn(), len(drawn()) + 2 + edgeRows}, // drawing C, with an empty row between each two of its three groups
		{shortH, twelve(), (shortH - 1) / 2},            // drawing D: half of the 19 rows below the header
	} {
		m := listed(narrowW, c.h, c.evs...)
		if got := listCount(m); got != c.rows || detailLines(m)[0] != stateIcon(m.rows[m.sel])+iconGap+m.rows[m.sel].name {
			t.Errorf("%d sessions at %dx%d: %d list rows, want %d, then the details:\n%s",
				len(c.evs), narrowW, c.h, got, c.rows, plain(m))
		}
	}
}

// A list longer than its room shows … where sessions are hidden and always
// the selected session, side by side and stacked (requirement "Hidden
// sessions leave a sign", AC4).
func TestHiddenSessions(t *testing.T) {
	names := rowNames(listed(smallW, largeH, twelve()...))
	sign := markNone + spaces(ansi.StringWidth(iconWorking+iconGap)) + tail
	// shown is the list of n rows: the sessions first to last, with a sign
	// before them when above and after them when after.
	shown := func(above bool, first, last int, after bool) []string {
		var rows []string
		if above {
			rows = append(rows, sign)
		}
		rows = append(rows, names[first:last]...)
		if after {
			rows = append(rows, sign)
		}
		return rows
	}
	const nine = 9 // the list rows of drawing D
	cases := []struct {
		sel  int
		want []string
	}{
		{0, shown(false, 0, nine-1, true)},                             // scenario "Sessions hidden below"
		{nine - 1, shown(true, 2, nine, true)},                         // scenario "Sessions hidden on both sides"
		{len(names) - 2, shown(true, len(names)-8, len(names), false)}, // the last session takes the sign's row
		{len(names) - 1, shown(true, len(names)-8, len(names), false)}, // scenario "Sessions hidden above"
	}
	for _, size := range [][2]int{{smallW, nine + 1}, {narrowW, shortH}} {
		for _, c := range cases {
			m := press(listed(size[0], size[1], twelve()...), slices.Repeat([]string{"j"}, c.sel)...)
			if got := rowLabels(m); !slices.Equal(got, c.want) {
				t.Errorf("%dx%d, session %d selected: rows %q, want %q", size[0], size[1], c.sel+1, got, c.want)
			}
		}
	}

	// Room for one row shows the selected session, and two rows one sign
	// beside it (scenario "Room for one row").
	three := drawn()[:3]
	for _, c := range []struct {
		w, h int
		want []string
	}{
		{smallW, 2, []string{"hub-docs"}},
		{narrowW, 4, []string{"hub-docs"}},
		{smallW, 3, []string{sign, "hub-docs"}},
		{narrowW, 6, []string{sign, "hub-docs"}},
	} {
		m := press(listed(c.w, c.h, three...), "j")
		if got := rowLabels(m); !slices.Equal(got, c.want) {
			t.Errorf("%dx%d, the middle of three selected: rows %q, want %q", c.w, c.h, got, c.want)
		}
	}
}

// rowLabels are the list rows of m as the whole name of each session, also
// where the row cuts it, or the sign row as drawn.
func rowLabels(m Model) []string {
	var out []string
	for _, r := range listRows(m) {
		name, _, _ := strings.Cut(strings.TrimLeft(string([]rune(r)[len([]rune(markNone+iconWorking)):]), " "), colGap)
		label := r
		for _, s := range m.rows {
			if name != tail && strings.HasPrefix(s.name, strings.TrimSuffix(name, tail)) {
				label = s.name
			}
		}
		out = append(out, label)
	}
	return out
}
