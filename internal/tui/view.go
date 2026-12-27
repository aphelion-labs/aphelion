package tui

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/aphelion-labs/aphelion/internal/session"
)

// Marks of the list (owner decision 7, issue #9, 2026-12-25), and the
// separators and indents that the drawings of issue #72 draw (design.md of
// change 72, "The screen"; draft ADR 0020).
const (
	markSelected = "▸"
	markWaiting  = "!"
	markCustom   = "? "
	markNone     = " "  // a mark column without its mark
	markGap      = " "  // between the marks and the name
	colGap       = "  " // between the name and status columns, and between a time and its text
	tail         = "…"  // ends a shortened field, and stands where content is hidden (draft ADR 0020)
	markHome     = "~"  // stands for the home folder
	itemIndent   = "  " // a time, or a text without one, stands two columns in (design.md, "Rules the drawings follow")
	lineH        = "─"  // the line under the header, and above stacked details
	lineV        = "│"  // between the list and the details side by side
	lineT        = "┬"  // where the two lines meet
	sidePad      = " "  // before the vertical line and after it (drawing A)
	textIndent   = "  " // starts each line of the help and the screens without a list
	title        = "aphelion"
	titleLead    = " "   // before the title (owner's drawing, issue #72)
	titleGap     = "  "  // between the title and the screen's state (owner's drawing, issue #72)
	titleSep     = " · " // between the parts of the state and of the key hint
)

// splitWidth is the narrowest terminal with the list and the details side by
// side; below it the details go below the list. It is the width of the
// acceptance criterion of issue #72, 80x24 (owner, OD 2, issue #72,
// 2026-12-25).
const splitWidth = 80

// halves: the list takes at most half the width side by side and half the
// rows below the header stacked, rounded down (owner, OD 1 and OD 2, issue
// #72, 2026-12-25).
const halves = 2

// Times read 15:04 on the current local day and 2 Jan 15:04 on another
// (draft ADR 0020).
const (
	timeToday = "15:04"
	timeOther = "2 Jan 15:04"
)

// Labels of the groups of the details, in their order (owner, issue #72,
// 2026-12-25; requirement "The latest action says when it has no result").
const (
	labelAction  = "Latest action"
	labelRunning = labelAction + ", no result yet"
	labelWhy     = "Why"
	labelFolder  = "Folder"
	labelBranch  = "Branch"
)

// phrases write out, in the details only, the two waiting statuses that
// aphelion itself defines (requirement "The details write out what the
// session waits for").
var phrases = map[string]string{
	session.StatusWaitingPermission: "Waiting for your permission",
	session.StatusWaitingQuestion:   "Waiting for your answer",
}

// Bodies of the screens without a list, line by line as design.md of issue
// #9 draws them; a line wider than the terminal wraps.
var bodies = map[state][]string{
	hubOff: { // drawing F
		"",
		"  XDG_RUNTIME_DIR is not set, so the aphelion daemon cannot open its hub",
		`  and this screen cannot reach it (docs/daemon.md, "The hub").`,
		"",
		"  Log in through a session that sets it, such as a systemd login, and start",
		"  this screen again.",
	},
	noDaemon: { // drawing D
		"",
		"  No aphelion daemon is running on this machine, so there are no sessions",
		"  to show.",
		"",
		"  Start one, for example in another terminal:",
		"",
		"      aphelion daemon >/dev/null",
		"",
		"  This screen shows the sessions by itself once the daemon is up.",
	},
	stopped: { // drawing E
		"",
		"  The aphelion daemon stopped, so the sessions it listed are no longer",
		"  shown.",
		"",
		"  Start it again, for example in another terminal:",
		"",
		"      aphelion daemon >/dev/null",
		"",
		"  This screen shows the sessions by itself once the daemon is up.",
	},
	listing: { // drawing H
		"",
		"  No agent sessions on this machine.",
	},
}

// marks are explained in the help of the list (drawing G of issue #9).
var marks = [][2]string{
	{markSelected, "the selected session"},
	{markWaiting, "waits for you"},
	{markCustom + "word", "a status aphelion does not know, shown as the agent reported it"},
}

// View draws the whole screen in the alternate screen, with the terminal's
// cursor in the line of the folder question while it is shown.
func (m Model) View() tea.View {
	s, cur := m.frame()
	v := tea.NewView(s)
	v.AltScreen = true
	v.Cursor = cur
	return v
}

// screen draws exactly height lines, none wider than width.
func (m Model) screen() string {
	s, _ := m.frame()
	return s
}

// frame is the screen, and the terminal's cursor where a line holds
// cursorMark, or nil.
func (m Model) frame() (string, *tea.Cursor) {
	lines := m.lines()
	var cur *tea.Cursor
	for y, l := range lines {
		if i := strings.Index(l, cursorMark); i >= 0 {
			lines[y] = l[:i] + l[i+len(cursorMark):]
			cur = tea.NewCursor(min(ansi.StringWidth(l[:i]), m.width-cursorW), y)
		}
	}
	return strings.Join(lines, "\n"), cur
}

// lines draws exactly height lines, none wider than width.
func (m Model) lines() []string {
	if m.width <= 0 || m.height <= 0 {
		return nil
	}
	var lines []string
	switch {
	case m.help:
		lines = m.helpLines()
	case m.hasList():
		lines = m.listLines()
	case m.asking != nil || m.folder != nil: // no list, so the question takes the body's place
		head := m.header(m.stateText(), keys.help.Keys()[0]+" keys"+titleSep+keys.quit.Keys()[0]+" quit", 0)
		if lines = m.questionOver(m.width, m.height-len(head)); lines == nil {
			lines = slices.Concat(head, m.inPlace(m.width))
		}
	default:
		lines = m.header(m.stateText(), keys.help.Keys()[0]+" keys"+titleSep+keys.quit.Keys()[0]+" quit", 0)
		lines = append(lines, m.body(m.width)...)
	}
	lines = lines[:min(len(lines), m.height)]
	for i, l := range lines {
		lines[i] = ansi.Truncate(strings.TrimRight(l, " "), m.width, tail)
	}
	for len(lines) < m.height {
		lines = append(lines, "")
	}
	return lines
}

// body is the text of the screen without a list, w cells wide.
func (m Model) body(w int) []string {
	var lines []string
	for _, l := range bodies[m.state] {
		text := strings.TrimLeft(l, " ")
		pre := l[:len(l)-len(text)]
		lines = append(lines, wrap(text, w, pre, pre)...)
	}
	return lines
}

// stateText is what the header says about the screen's state.
func (m Model) stateText() string {
	switch m.state {
	case hubOff:
		return m.word(meaningLoss, surfaceList).Render("hub off")
	case noDaemon:
		return m.word(meaningLoss, surfaceList).Render("no daemon")
	case stopped:
		return m.word(meaningLoss, surfaceList).Render("daemon stopped")
	case listing:
		s := fmt.Sprintf("%d sessions", len(m.evs))
		if len(m.evs) == 1 {
			s = strings.TrimSuffix(s, "s")
		}
		waiting := 0
		for _, r := range m.rows {
			if r.need == needWaiting {
				waiting++
			}
		}
		if waiting > 0 {
			s += titleSep + m.word(meaningWait, surfaceList).Render(fmt.Sprintf("%d waiting", waiting))
		}
		return s
	}
	return ""
}

// header is the header line, with the title and state at its left and the
// key hint at its right, and the line under it, which meets the vertical
// line at column split when split is above 0 (draft ADR 0020, "Layout").
func (m Model) header(state, hint string, split int) []string {
	left := titleLead + m.ink(textStrong, surfaceList).Render(title) + titleGap + state
	gap := max(m.width-ansi.StringWidth(left)-ansi.StringWidth(hint), 1)
	line := strings.Repeat(lineH, m.width)
	if split > 0 {
		line = strings.Repeat(lineH, split) + lineT + strings.Repeat(lineH, max(m.width-split-1, 0))
	}
	return []string{left + spaces(gap) + m.ink(textQuiet, surfaceList).Render(hint), m.ink(textQuiet, surfaceList).Render(line)}
}

// listLines draws the header, the list and the details of the selected
// session: side by side from splitWidth columns without code beside the
// list, else the details below the list (requirements "The list and the
// selected session sit side by side" and "On a narrow terminal the details
// go below the list"), or the quit question alone when it does not fit in
// the place of the details.
func (m Model) listLines() []string {
	hint := keys.help.Keys()[0] + " keys" + titleSep + keys.quit.Keys()[0] + " quit"
	room := m.height - len(m.header("", "", 0)) // the rows below the header
	if m.width < splitWidth || m.code {
		n := max(min(len(m.rows), room/halves), 1)
		list, nameW, statusW := m.visible(n)
		if q := m.questionOver(m.width, room-len(list)-1); q != nil {
			return q
		}
		nameW = max(min(nameW, m.width-ansi.StringWidth(markNone+markNone+markGap+colGap)-statusW), 0)
		lines := m.header(m.stateText(), hint, 0)
		for _, r := range list {
			lines = append(lines, m.listRow(r, nameW))
		}
		lines = append(lines, m.ink(textQuiet, surfaceList).Render(strings.Repeat(lineH, m.width)))
		return append(lines, m.details(m.width, room-len(list)-1)...)
	}
	list, nameW, statusW := m.visible(max(room, 1))
	fixed := ansi.StringWidth(markNone+markNone+markGap+colGap+sidePad) + statusW
	listW := min(fixed+nameW, m.width/halves)
	nameW = max(min(nameW, listW-fixed), 0)
	detailsW := m.width - listW - ansi.StringWidth(lineV+sidePad)
	if q := m.questionOver(detailsW, room); q != nil {
		return q
	}
	details := m.details(detailsW, room)
	lines := m.header(m.stateText(), hint, listW)
	for i := range room {
		left := ""
		if i < len(list) {
			left = cut(m.listRow(list[i], nameW), listW-ansi.StringWidth(sidePad))
		}
		l := left + spaces(listW-ansi.StringWidth(left)) + m.ink(textQuiet, surfaceList).Render(lineV)
		if i < len(details) {
			l += sidePad + details[i]
		}
		lines = append(lines, l)
	}
	return lines
}

// signRow stands in the list for the sessions it hides.
const signRow = -1

// visible returns the rows of a list with room for n rows: the index of each
// session shown, or signRow where sessions are hidden, and the widths of the
// longest name and status among the sessions shown (requirement "Hidden
// sessions leave a sign"; design.md, "Rules the drawings follow").
func (m Model) visible(n int) (list []int, nameW, statusW int) {
	total := len(m.rows)
	one := n - 1   // sessions beside one sign
	two := one - 1 // sessions between two signs
	end := total - 1
	first, last, above, below := 0, total, false, false
	switch {
	case total <= n:
	case n == 1: // only the selected session
		first, last = m.sel, m.sel+1
	case m.sel < one: // from the first session, with a sign at the end
		last, below = one, true
	case m.sel >= max(total-one, end-1):
		// To the last session, with a sign at the start: the last session
		// takes the row of the sign that would hide only it.
		first, above = total-one, true
	case two == 0: // one sign, before the selected session
		first, last, above = m.sel, m.sel+1, true
	default: // the selected session last, between two signs
		first, last, above, below = m.sel-two+1, m.sel+1, true, true
	}
	if above {
		list = append(list, signRow)
	}
	for i := first; i < last; i++ {
		list = append(list, i)
		nameW = max(nameW, ansi.StringWidth(m.rows[i].name))
		statusW = max(statusW, ansi.StringWidth(listStatus(m.rows[i])))
	}
	if below {
		list = append(list, signRow)
	}
	return list, nameW, statusW
}

// listStatus is the status in the list: a waiting status without its
// "waiting: " prefix, because the ! mark says it (requirement "Each row shows
// the session as the hub serves it").
func listStatus(r row) string {
	if r.need == needWaiting {
		return strings.TrimPrefix(r.status, session.StatusWaitingPrefix)
	}
	return r.status
}

// quiet reports whether a row rests, and is drawn in quiet text (window-look
// requirement "Each colour has one meaning").
func quiet(r row) bool {
	return r.need == needIdle || r.need == needIdleLong || r.need == needExited || r.need == needCode
}

// listRow draws row i of the list, or a sign for signRow, with the name
// column nameW wide; the name gives way first (requirement "Each session
// takes one line").
func (m Model) listRow(i, nameW int) string {
	if i == signRow {
		return markNone + markNone + markGap + tail
	}
	r := m.rows[i]
	name := cut(r.name, nameW)
	nameStyle, statusStyle := plainStyle, plainStyle
	switch {
	case r.need == needWaiting:
		// The whole row of a waiting session is bold (owner decision 7,
		// issue #9), its status in the scheme's yellow (window-look
		// requirement "Each colour has one meaning").
		nameStyle, statusStyle = bold, m.waiting(surfaceList)
	case quiet(r):
		nameStyle, statusStyle = m.ink(textQuiet, surfaceList), m.ink(textQuiet, surfaceList)
	}
	sel, wait := markNone, markNone
	if i == m.sel {
		// A selected row keeps the look of its status, but its mark is
		// blue and its name strong, never quiet (window-look requirement
		// "The selected row has a background and a mark").
		sel = m.icon(meaningKeys, surfaceList).Render(markSelected)
		nameStyle = m.ink(textStrong, surfaceList).Bold(r.need == needWaiting)
	}
	if r.need == needWaiting {
		wait = m.icon(meaningWait, surfaceList).Bold(true).Render(markWaiting)
	}
	return sel + wait + markGap + nameStyle.Render(name) + spaces(nameW-ansi.StringWidth(name)) +
		colGap + statusStyle.Render(listStatus(r))
}

// details draws the details of the selected session w cells wide in at most
// room lines: its name, its status, then its latest action, facts, folder and
// branch, each group under its label and left out when it has nothing to
// show. Those of open code without its session say why last (requirement
// "The row of open code makes up no status"). Details taller than room end
// in a line … (requirements "Each row
// shows the session as the hub serves it" and "Details cut by the height end
// with a sign").
func (m Model) details(w, room int) []string {
	if room <= 0 {
		return nil
	}
	if m.asking != nil || m.folder != nil { // it fits, or it has the whole pane (questionOver)
		return m.inPlace(w)
	}
	if m.note != "" { // a note stands in place of the details
		return wrap(m.note, w, "", "")
	}
	r := m.rows[m.sel]
	statusStyle := plainStyle
	if r.need == needWaiting {
		statusStyle = m.waiting(surfaceDetails)
	}
	lines := []string{
		m.ink(textStrong, surfaceDetails).Render(cut(r.name, w)),
		statusStyle.Render(cut(cmp.Or(phrases[r.status], r.status), w)),
	}
	group := func(label string, items []string) {
		if len(items) > 0 {
			lines = append(append(lines, "", m.ink(textQuiet, surfaceDetails).Render(label)), items...)
		}
	}
	if r.activity != "" {
		label := labelAction
		if r.running {
			label = labelRunning
		}
		group(label, m.item(r.activityAt, r.activity, w))
	}
	var why []string
	for _, f := range r.facts {
		why = append(why, m.item(f.At, f.Text, w)...)
	}
	group(labelWhy, why)
	field := func(s string) []string {
		if s == "" {
			return nil
		}
		return []string{itemIndent + m.ink(textQuiet, surfaceDetails).Render(s)}
	}
	fieldW := w - ansi.StringWidth(itemIndent)
	group(labelFolder, field(cutLeft(r.folder, fieldW)))
	group(labelBranch, field(cut(r.branch, fieldW)))
	if r.need == needCode {
		lines = append(lines, m.whyUnlisted(w)...)
	}
	if len(lines) > room {
		lines = append(lines[:room-1], tail)
	}
	return lines
}

// item is a text with its time, if it has one, before it, wrapped into lines
// of w cells that start under the text. The text is shown as written and
// never read (requirement "The selected session shows why it has its
// status").
func (m Model) item(at time.Time, text string, w int) []string {
	first := itemIndent
	if !at.IsZero() {
		first += m.when(at) + colGap
	}
	return wrap(text, w, first, spaces(ansi.StringWidth(first)))
}

// when is t in the zone of the clock, as 15:04 on the clock's day and as
// 2 Jan 15:04 on another (requirement "Times are local").
func (m Model) when(t time.Time) string {
	now := m.clock()
	t = t.In(now.Location())
	y, mo, d := t.Date()
	if ny, nmo, nd := now.Date(); y == ny && mo == nmo && d == nd {
		return t.Format(timeToday)
	}
	return t.Format(timeOther)
}

// helpLines draws the keys of the screen the help was opened from, from the
// same key map that handles them, and on the list the marks (drawing G of
// issue #9).
func (m Model) helpLines() []string {
	var entries [][2]string
	for _, b := range m.active() {
		entries = append(entries, [2]string{b.Help().Key, b.Help().Desc})
	}
	labelW := 0
	for _, e := range slices.Concat(entries, marks) {
		labelW = max(labelW, ansi.StringWidth(e[0]))
	}
	draw := func(e [2]string) string {
		return textIndent + e[0] + spaces(labelW-ansi.StringWidth(e[0])) + colGap + e[1]
	}
	lines := append(m.header("keys", keys.help.Keys()[0]+" close"+titleSep+keys.quit.Keys()[0]+" quit", 0), "")
	for _, e := range entries {
		lines = append(lines, draw(e))
	}
	if m.hasList() {
		lines = append(lines, "", textIndent+"Marks")
		for _, e := range marks {
			lines = append(lines, draw(e))
		}
	}
	return lines
}

// Clean replaces every control character (Unicode category Cc) and every
// bidirectional formatting character in s with U+FFFD, so text from a session
// or the name of a folder cannot move the cursor, change colours or break the layout (requirement
// "Text from sessions cannot control the terminal").
func Clean(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			return unicode.ReplacementChar
		}
		return r
	}, s)
}

// spaces is n spaces, or none when n is not above 0.
func spaces(n int) string { return strings.Repeat(" ", max(n, 0)) }

// cut shortens s to w terminal cells, ending it in … when it is cut.
func cut(s string, w int) string { return ansi.Truncate(s, max(w, 0), tail) }

// cutLeft shortens s to w terminal cells from the left, starting it with …
// when it is cut.
func cutLeft(s string, w int) string {
	over := ansi.StringWidth(s) - max(w, 0)
	if over <= 0 {
		return s
	}
	return ansi.TruncateLeft(s, over+ansi.StringWidth(tail), tail)
}

// wrap breaks text at spaces into lines of at most w terminal cells. The
// first line starts with first and the others with cont. A word longer than
// a line is split across lines, so nothing is hidden.
func wrap(text string, w int, first, cont string) []string {
	var lines []string
	line, empty := first, true
	for _, word := range strings.Split(text, " ") {
		for {
			sep := " "
			if empty {
				sep = ""
			}
			if ansi.StringWidth(line+sep+word) <= w {
				line, empty = line+sep+word, false
				break
			}
			if !empty {
				lines = append(lines, line)
				line, empty = cont, true
				continue
			}
			part := ansi.Truncate(word, w-ansi.StringWidth(line), "")
			if part == "" { // not even one character fits: take one anyway
				part = string([]rune(word)[:1])
			}
			lines = append(lines, line+part)
			line, word = cont, strings.TrimPrefix(word, part)
			if word == "" {
				break
			}
		}
	}
	if !empty || len(lines) == 0 {
		lines = append(lines, line)
	}
	return lines
}
