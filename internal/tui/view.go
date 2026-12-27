package tui

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/aphelion-labs/aphelion/internal/session"
)

// The mark of the selected row (draft ADR 0053, "Focus and selection"), and
// the separators and indents that the drawings of issue #72 draw (design.md
// of change 72, "The screen"; draft ADR 0020).
const (
	markSelected = "▌"
	markNone     = " "  // the mark's column without the mark: the list's own margin
	colGap       = "  " // between the name and status columns, and between a time and its text
	tail         = "…"  // ends a shortened field, and stands where content is hidden (draft ADR 0020)
	markHome     = "~"  // stands for the home folder
	itemIndent   = "  " // a time, or a text without one, stands two columns in (design.md, "Rules the drawings follow")
	sidePad      = " "  // after the widest status, before the details (requirement "The two sides share the width")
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
	{iconPermission + iconGap + iconQuestion + iconGap + iconWaiting + iconGap, "waits for you"},
	{iconBusy + iconGap + "word", "a status aphelion does not know, shown as the agent reported it"},
}

// View draws the whole screen in the alternate screen, with the terminal's
// cursor in the line of the folder question while it is shown.
func (m Model) View() tea.View {
	s, cur := m.frame()
	v := tea.NewView(s)
	v.AltScreen = true
	v.ReportFocus = true // the selection is quieter without the focus (blurred)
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
		head := m.header(m.stateText(), m.hint())
		if lines = m.questionOver(m.width, m.height-len(head)); lines == nil {
			lines = slices.Concat(head, m.inPlace(m.width))
		}
	default:
		lines = append(m.header(m.stateText(), m.hint()), m.onEach(surfaceDetails, m.width, m.body(m.width))...)
	}
	lines = m.filled(lines[:min(len(lines), m.height)], surfaceDetails, m.width, m.height)
	for i, l := range lines {
		lines[i] = ansi.Truncate(strings.TrimRight(l, " "), m.width, tail)
	}
	return lines
}

// hint is the key hint at the right of the header.
func (m Model) hint() string {
	return keys.help.Keys()[0] + " keys" + titleSep + keys.quit.Keys()[0] + " quit"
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
		return m.badge(lossBadge, "hub off")
	case noDaemon:
		return m.badge(lossBadge, "no daemon")
	case stopped:
		return m.badge(lossBadge, "daemon stopped")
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
			s += titleSep + m.badge(waitBadge, fmt.Sprintf("%d waiting", waiting))
		}
		return s
	}
	return ""
}

// header is the header line on the bar surface, with the title and state at
// its left and the key hint at its right (draft ADR 0020, "Layout"; draft
// ADR 0053, "Surfaces and title bars").
func (m Model) header(state, hint string) []string {
	left := titleLead + m.ink(textStrong, surfaceBar).Render(title) + titleGap + state
	gap := max(m.width-ansi.StringWidth(left)-ansi.StringWidth(hint), 1)
	return []string{m.on(surfaceBar, m.width, left+spaces(gap)+m.ink(textQuiet, surfaceBar).Render(hint))}
}

// stacked says whether the details stand below the list: below splitWidth
// columns and beside code (requirements "The list and the selected session
// sit side by side" and "On a narrow terminal the details go below the
// list").
func (m Model) stacked() bool { return m.width < splitWidth || m.code }

// room is the number of rows below the header.
func (m Model) room() int { return m.height - len(m.header("", "")) }

// listLines draws the header, the list and the details of the selected
// session, each on its surface and with no line between them, side by side
// or the details below the list (stacked), or the question alone when it
// does not fit in the place of the details (window-look requirement "Each
// part of the window has a surface of its own").
func (m Model) listLines() []string {
	head, room := m.header(m.stateText(), m.hint()), m.room()
	if m.stacked() {
		list := m.listRows(m.width, m.stackRows())
		if q := m.questionOver(m.width, room-len(list)); q != nil {
			return q
		}
		return slices.Concat(head, list, m.details(m.width, room-len(list)))
	}
	listW := m.sideWidth()
	detailsW := m.width - listW
	if q := m.questionOver(detailsW, room); q != nil {
		return q
	}
	list, details := m.filled(m.listRows(listW, max(room, 1)), surfaceList, listW, room), m.details(detailsW, room)
	lines := head
	for i := range room {
		lines = append(lines, list[i]+details[i])
	}
	return lines
}

// stackRows is the number of rows the list may take with the details below
// it: the rows it needs, at most half of the rows below the header, and
// always one for the selected session (requirement "On a narrow terminal the
// details go below the list"). The empty rows between its groups count as
// needed only when they fit too (spaced).
func (m Model) stackRows() int {
	most, need := m.room()/halves, len(m.rows)+m.gaps()
	if need > most {
		need = len(m.rows)
	}
	return max(min(need, most), 1)
}

// rowWidth is the width of a row of the list with a name nameW cells wide
// and a status statusW cells wide, and the space after it.
func rowWidth(nameW, statusW int) int {
	return ansi.StringWidth(markNone+iconWorking+iconGap+colGap+sidePad) + nameW + statusW
}

// sideWidth is the width of the list side by side: as wide as its rows on
// screen need, at most half the screen (requirement "The two sides share the
// width").
func (m Model) sideWidth() int {
	_, nameW, statusW := m.visible(max(m.room(), 1))
	return min(rowWidth(nameW, statusW), m.width/halves)
}

// listRows draws the list w cells wide on its surface, in at most n rows; the
// names give way first (requirement "Each session takes one line").
func (m Model) listRows(w, n int) []string {
	list, nameW, statusW := m.visible(n)
	nameW = max(min(nameW, w-rowWidth(0, statusW)), 0)
	rows := make([]string, 0, len(list))
	for _, i := range list {
		on := surfaceList
		if i == m.sel {
			on = m.selection()
		}
		rows = append(rows, m.on(on, w, m.listRow(i, nameW, statusW, on)))
	}
	return rows
}

// selection is the surface of the selected row: the selection surface while
// the list has the focus, the quieter one while another area has it
// (window-look requirement "The selected row has a background and a mark").
func (m Model) selection() surface {
	if m.blurred {
		return surfaceSelectedOff
	}
	return surfaceSelected
}

// signRow stands in the list for the sessions it hides, and gapRow between
// two of its groups.
const (
	signRow = -1
	gapRow  = -2
)

// group is the group of row r that the list sets apart: the sessions that
// wait, those that work or are busy, and those that rest (window-look
// requirement "Groups of the list are set apart").
func group(r row) int {
	switch {
	case r.need == needWaiting:
		return needWaiting
	case quiet(r):
		return needIdle
	}
	return needWorking
}

// gaps is the number of empty rows that set the groups of the list apart.
func (m Model) gaps() int {
	n := 0
	for i := 1; i < len(m.rows); i++ {
		if group(m.rows[i]) != group(m.rows[i-1]) {
			n++
		}
	}
	return n
}

// visible returns the rows of a list with room for n rows: the index of each
// session shown, or signRow where sessions are hidden, and the widths of the
// longest name and status among the sessions shown (requirement "Hidden
// sessions leave a sign"; design.md, "Rules the drawings follow"). Only
// where every session and every empty row between the groups fit, gapRow
// stands between the groups, so that an empty row never hides a session
// (window-look requirement "Groups of the list are set apart").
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
	spaced := total+m.gaps() <= n
	for i := first; i < last; i++ {
		if spaced && i > 0 && group(m.rows[i]) != group(m.rows[i-1]) {
			list = append(list, gapRow)
		}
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
// "waiting: " prefix, because the icon of waiting says it (requirement "Each row shows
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

// stateLook is how row r's state is drawn on surface on: its icon and its
// word in the colour of their meaning, bold when it waits, and quiet when it
// rests (window-look requirements "Each colour has one meaning" and "Each
// state has an icon beside its word").
func (m Model) stateLook(r row, on surface) (icon, word lipgloss.Style) {
	switch r.need {
	case needWaiting:
		return m.icon(meaningWait, on).Bold(true), m.waiting(on)
	case needWorking:
		return m.icon(meaningWork, on), m.word(meaningWork, on)
	case needCustom:
		return m.icon(meaningBusy, on), m.word(meaningBusy, on)
	}
	return m.ink(textQuiet, on), m.ink(textQuiet, on)
}

// listRow draws row i of the list, or a sign for signRow, with the name
// column nameW wide and the status at the right of a column statusW wide, as
// in the pictures the owner chose (issue #125): the selection's mark, the
// state's icon, the name and the state's word, on surface on.
func (m Model) listRow(i, nameW, statusW int, on surface) string {
	switch i {
	case signRow:
		return markNone + spaces(ansi.StringWidth(iconWorking+iconGap)) + m.ink(textQuiet, on).Render(tail)
	case gapRow:
		return ""
	}
	r := m.rows[i]
	name := cut(r.name, nameW)
	nameStyle := m.ink(textNormal, on)
	switch {
	case r.need == needWaiting:
		// The whole row of a waiting session is bold (owner decision 7,
		// issue #9).
		nameStyle = nameStyle.Bold(true)
	case quiet(r):
		nameStyle = m.ink(textSoft, on)
	}
	iconStyle, statusStyle := m.stateLook(r, on)
	sel := markNone
	if i == m.sel {
		// A selected row keeps the look of its status, but its mark is
		// blue, quiet without the focus, and its name strong, never soft
		// (window-look requirement "The selected row has a background and a
		// mark").
		sel = m.icon(meaningKeys, on).Render(markSelected)
		if m.blurred {
			sel = m.inkIcon(textQuiet, on).Render(markSelected)
		}
		nameStyle = m.ink(textStrong, on).Bold(r.need == needWaiting)
	}
	status := listStatus(r)
	return sel + iconStyle.Render(stateIcon(r)) + iconGap + nameStyle.Render(name) + spaces(nameW-ansi.StringWidth(name)) +
		colGap + spaces(statusW-ansi.StringWidth(status)) + statusStyle.Render(status)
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
		return m.filled(m.inPlace(w), surfaceDetails, w, room)
	}
	return m.filled(m.onEach(surfaceDetails, w, m.inMargin(w, m.detailText(m.inner(w), room))), surfaceDetails, w, room)
}

// margin stands at the left and the right of the details and the questions:
// as wide as the list's own margin, the column of the selection mark, so that
// the details and the list line up (window-look requirement "The details
// line up with the list"; owner, OD 8 of change 125's design.md).
var margin = spaces(ansi.StringWidth(markNone))

// inner is the width of the text of a part w cells wide, inside its margins.
func (m Model) inner(w int) int { return max(w-2*ansi.StringWidth(margin), 0) }

// inMargin is each of lines after the margin at the left.
func (m Model) inMargin(w int, lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = margin + cut(l, m.inner(w))
	}
	return out
}

// detailText is the text of the details, w cells wide, in at most room
// lines.
func (m Model) detailText(w, room int) []string {
	if m.note != "" { // a note stands in place of the details
		return wrap(m.note, w, "", "")
	}
	r := m.rows[m.sel]
	iconStyle, statusStyle := m.stateLook(r, surfaceDetails)
	lines := []string{
		iconStyle.Render(stateIcon(r)) + iconGap + m.ink(textStrong, surfaceDetails).Render(cut(r.name, w-ansi.StringWidth(stateIcon(r)+iconGap))),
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
	lines := []string{""}
	for _, e := range entries {
		lines = append(lines, draw(e))
	}
	if m.hasList() {
		lines = append(lines, "", textIndent+"Marks")
		for _, e := range marks {
			lines = append(lines, draw(e))
		}
	}
	return append(m.header("keys", keys.help.Keys()[0]+" close"+titleSep+keys.quit.Keys()[0]+" quit"),
		m.onEach(surfaceDetails, m.width, lines)...)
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
