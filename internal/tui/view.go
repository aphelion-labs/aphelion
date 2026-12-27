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
	"github.com/aphelion-labs/aphelion/internal/window"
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

// What the details say in quiet text below the latest action, and how a
// session that waits is answered, as the drafts the owner chose word it,
// with the keys that answer (design.md of change 125, D 7; requirements "The
// latest action says when it has no result" and "Each row shows the session
// as the hub serves it").
const (
	actionDone      = "latest action"
	actionRunning   = "no result yet"
	answerShown     = "%s answer it"
	answerShow      = "%s show it, then %s answer it"
	answerElsewhere = "Answer it in the terminal it runs in."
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

// helpEntry is a line of the key help: a key or a mark, what it does or says,
// and its meaning, whose colour it has there as in the rest of the window
// (window-look requirement "Each colour has one meaning").
type helpEntry struct {
	label, says string
	meaning     meaning
}

// marks are explained in the help of the list (drawing G of issue #9).
var marks = []helpEntry{
	{markSelected, "the selected session", meaningKeys},
	{iconPermission + iconGap + iconQuestion + iconGap + iconWaiting + iconGap, "waits for you", meaningWait},
	{iconBusy + iconGap + "word", "a status aphelion does not know, shown as the agent reported it", meaningBusy},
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
	case m.hasQuestion(): // no list, so the question takes the body's place
		if lines = m.questionOver(m.width, m.height); lines == nil {
			lines = m.inPlace(m.width, m.height)
		}
	default:
		lines = m.onEach(surfaceDetails, m.width, m.body(m.width))
	}
	lines = m.filled(lines[:min(len(lines), m.height)], surfaceDetails, m.width, m.height)
	for i, l := range lines {
		lines[i] = ansi.Truncate(strings.TrimRight(l, " "), m.width, tail)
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

// stacked says whether the details stand below the list: below splitWidth
// columns and beside code (requirements "The list and the selected session
// sit side by side" and "On a narrow terminal the details go below the
// list").
func (m Model) stacked() bool { return m.width < splitWidth || m.code }

// room is the number of rows of the list's pane, below its title bar, which
// tmux draws (window-look requirement "Each area has a title bar").
func (m Model) room() int { return m.height }

// listLines draws the list and the details of the selected session, each on
// its surface and with no line between them, side by side or the details
// below the list (stacked), or the question alone when it does not fit in
// the place of the details (window-look requirement "Each part of the window
// has a surface of its own").
func (m Model) listLines() []string {
	room := m.room()
	if m.stacked() {
		list := m.listRows(m.width, m.stackRows())
		if q := m.questionOver(m.width, room-len(list)); q != nil {
			return q
		}
		return slices.Concat(list, m.details(m.width, room-len(list)))
	}
	listW := m.sideWidth()
	detailsW := m.width - listW
	if q := m.questionOver(detailsW, room); q != nil {
		return q
	}
	list, details := m.filled(m.listRows(listW, max(room, 1)), surfaceList, listW, room), m.details(detailsW, room)
	lines := make([]string, 0, room)
	for i := range room {
		lines = append(lines, list[i]+details[i])
	}
	return lines
}

// stackRows is the number of rows the list takes with the details below it:
// the rows it needs, at most half of the rows below the header, and always
// one for the selected session (requirement "On a narrow terminal the
// details go below the list"). Its empty rows count as needed only when they
// fit too: all of them, else the one after its last session (visible); and
// they give way to a question that would else hide the list.
func (m Model) stackRows() int {
	room, gaps, question := m.room(), m.gaps(), 0
	most := room / halves
	if m.hasQuestion() {
		if n := len(m.inPlace(m.width, 0)); n <= room-min(len(m.rows), most) {
			question = n
		}
	}
	for _, empty := range []int{gaps + edgeRows, endRows, 0} {
		if need := len(m.rows) + empty; need <= min(most, room-question) {
			return need
		}
	}
	return max(most, 1)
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

// listRows draws the list w cells wide on its surface, in at most n rows, the
// rows as wide as the widest needs or as w allows; the names give way first
// (requirement "Each session takes one line").
func (m Model) listRows(w, n int) []string {
	list, nameW, statusW := m.visible(n)
	rowW := min(rowWidth(nameW, statusW), w)
	rows := make([]string, 0, len(list))
	for _, i := range list {
		on := surfaceList
		if i == m.sel {
			on = m.selection()
		}
		rows = append(rows, m.on(on, w, m.listRow(i, rowW, on)))
	}
	return rows
}

// hasQuestion says whether the folder question or the quit question is shown.
func (m Model) hasQuestion() bool { return m.asking != nil || m.folder != nil }

// selects says whether the keys go to the list's rows: not while another area
// has the focus or a question is shown, which takes them (window-look
// requirement "The selected row has a background and a mark").
func (m Model) selects() bool { return !m.blurred && !m.hasQuestion() }

// selection is the surface of the selected row: the selection surface while
// the keys go to the rows, else the quieter one (selects).
func (m Model) selection() surface {
	if m.selects() {
		return surfaceSelected
	}
	return surfaceSelectedOff
}

// signRow stands in the list for the sessions it hides, and gapRow between
// two of its groups, before the first session and after the last.
const (
	signRow = -1
	gapRow  = -2
)

// endRows is the empty row after the list's last session, and edgeRows are
// the empty rows around the list, that one and the one under its title bar,
// so that its surface reads as an area of its own (window-look requirement
// "Empty rows set the parts apart").
const (
	endRows  = 1
	edgeRows = endRows + 1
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
// where every session and every empty row fit, gapRow stands at the list's
// start and between its groups; at its end it stands where a row is left, so
// that an empty row never hides a session (window-look requirements "Groups
// of the list are set apart", "Empty rows set the parts apart" and "Short of
// rows, the parts stay apart longest").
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
	spaced := total+m.gaps()+edgeRows <= n // so no session is hidden, and there is no sign
	if above {
		list = append(list, signRow)
	}
	if spaced {
		list = append(list, gapRow)
	}
	for i := first; i < last; i++ {
		if spaced && i > 0 && group(m.rows[i]) != group(m.rows[i-1]) {
			list = append(list, gapRow)
		}
		list = append(list, i)
		nameW = max(nameW, ansi.StringWidth(m.rows[i].name))
		statusW = max(statusW, ansi.StringWidth(listStatus(m.rows[i])))
	}
	if total < n {
		list = append(list, gapRow)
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

// listRow draws row i of the list, w cells wide, or a sign for signRow: the
// selection's mark, the state's icon, the name and at the right the state's
// word, on surface on, as in the pictures the owner chose (issue #125). The
// name is cut only where its own status needs the room (requirement "Each
// session takes one line").
func (m Model) listRow(i, w int, on surface) string {
	switch i {
	case signRow:
		return markNone + spaces(ansi.StringWidth(iconWorking+iconGap)) + m.ink(textQuiet, on).Render(tail)
	case gapRow:
		return ""
	}
	r := m.rows[i]
	status := listStatus(r)
	nameW := w - rowWidth(0, ansi.StringWidth(status))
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
		// blue, quiet while the keys go elsewhere, and its name strong,
		// never soft (window-look requirement "The selected row has a
		// background and a mark").
		sel = m.icon(meaningKeys, on).Render(markSelected)
		if !m.selects() {
			sel = m.inkIcon(textQuiet, on).Render(markSelected)
		}
		nameStyle = m.ink(textStrong, on).Bold(r.need == needWaiting)
	}
	return sel + iconStyle.Render(stateIcon(r)) + iconGap + nameStyle.Render(name) + spaces(nameW-ansi.StringWidth(name)) +
		colGap + statusStyle.Render(status)
}

// details draws the details of the selected session w cells wide in exactly
// room lines, on their surface with a margin at each side and an empty row at
// their top, for which the facts give way but no line above them (window-look
// requirement "Short of rows, the parts stay apart longest"). Details taller
// than room end in a line … (requirement "Details cut by the height end with
// a sign").
func (m Model) details(w, room int) []string {
	if room <= 0 {
		return nil
	}
	if m.hasQuestion() { // it fits, or it has the whole pane (questionOver)
		return m.filled(m.inPlace(w, room), surfaceDetails, w, room)
	}
	lines, head := m.detailRows(w)
	if min(len(lines), head+1) < room { // the lines above the facts fit below it, with a row for the facts or the sign
		lines = append([]string{m.on(surfaceDetails, w, "")}, lines...)
	}
	if len(lines) > room {
		lines = append(lines[:room-1], m.on(surfaceDetails, w, margin+tail))
	}
	return m.filled(lines, surfaceDetails, w, room)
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

// detailRows are the lines of the details w cells wide, each drawn on its
// surface, and how many of them stand above the facts: the state's icon and
// the name, the status, the latest action, for a session that waits how it
// is answered, the folder and the branch, and the facts, each part left out
// when it has nothing to show, and no labels.
// While the session waits, its latest action stands on a surface of its own.
// Those of open code without its session say why last (requirements "Each
// row shows the session as the hub serves it", "The latest action says when
// it has no result" and "The row of open code makes up no status";
// window-look requirements "Labels, times and sources step back" and "A
// fact's source steps back with its fact"; design.md of change 125, D 7,
// OD 4 and OD 5).
func (m Model) detailRows(w int) (lines []string, head int) {
	iw, det := m.inner(w), surfaceDetails
	add := func(on surface, texts ...string) {
		lines = append(lines, m.onEach(on, w, m.inMargin(w, texts))...)
	}
	gap := func() { add(det, "") }
	if m.note != "" { // a note stands in place of the details
		add(det, wrap(m.note, iw, "", "")...)
		return lines, len(lines)
	}
	r := m.rows[m.sel]
	iconStyle, statusStyle := m.stateLook(r, det)
	icon := stateIcon(r)
	indent := spaces(ansi.StringWidth(icon + iconGap)) // under the name
	add(det, iconStyle.Render(icon)+iconGap+m.ink(textStrong, det).Bold(true).Render(cut(r.name, iw-len(indent))))
	add(det, para(cmp.Or(phrases[r.status], r.status), iw, indent, statusStyle)...)
	waits := r.need == needWaiting
	if r.activity != "" {
		on := det
		if waits { // what the agent asks for is found first
			on = surfaceList
		}
		said := actionDone
		if r.running {
			said = actionRunning
		}
		if !r.activityAt.IsZero() {
			said = m.when(r.activityAt) + colGap + said
		}
		gap()
		add(on, para(r.activity, iw, m.ink(textNormal, on).Render(iconAction)+iconGap, m.ink(textNormal, on))...)
		add(on, indent+m.ink(textQuiet, on).Render(said))
	}
	if waits {
		gap()
		add(det, m.answer(r, iw)...)
	}
	if r.folder != "" || r.branch != "" {
		gap()
		place := func(icon, text string) string {
			return m.icon(meaningPlace, det).Render(icon) + iconGap + m.word(meaningPlace, det).Render(text)
		}
		placeW := iw - len(indent)
		if r.folder != "" {
			add(det, place(iconFolder, cutLeft(r.folder, placeW)))
		}
		if r.branch != "" {
			add(det, place(iconBranch, cut(r.branch, placeW)))
		}
	}
	head = len(lines)
	if len(r.facts) > 0 {
		gap()
	}
	for _, f := range r.facts {
		first := m.ink(textQuiet, det).Render(iconFact) + iconGap
		if !f.At.IsZero() {
			first += m.ink(textQuiet, det).Render(m.when(f.At)) + colGap
		}
		add(det, para(f.Text, iw, first, m.ink(textSoft, det))...)
	}
	if r.need == needCode {
		add(det, m.whyUnlisted(iw)...)
	}
	return lines, head
}

// answer says, w cells wide, how the waiting session r is answered: with one
// key when its agent of the window is shown beside the list, after enter
// when it has one that is not shown, and else in the terminal it runs
// in, each key in blue (design.md of change 125, D 7).
func (m Model) answer(r row, w int) []string {
	open, swap := window.KeyOpen.Names[0], window.KeySwitch.Names[0]
	switch {
	case m.mine[r.id] && m.shown == r.id:
		return m.keyed(fmt.Sprintf(answerShown, swap), w, surfaceDetails, swap)
	case m.mine[r.id]:
		return m.keyed(fmt.Sprintf(answerShow, open, swap), w, surfaceDetails, open, swap)
	}
	return para(answerElsewhere, w, "", m.ink(textQuiet, surfaceDetails))
}

// keyed is text wrapped into lines of w cells, the lines after the first
// under the words after its first word, with each of keys in it bold and
// blue and the other words soft, on surface on (window-look requirement
// "Each colour has one meaning": blue for key names).
func (m Model) keyed(text string, w int, on surface, keys ...string) []string {
	first, _, _ := strings.Cut(text, " ")
	lines := wrap(text, w, "", spaces(ansi.StringWidth(first+" ")))
	for i, l := range lines {
		words := strings.Split(l, " ")
		for j, word := range words {
			switch {
			case word == "":
			case slices.Contains(keys, word):
				words[j] = m.word(meaningKeys, on).Bold(true).Render(word)
			default:
				words[j] = m.ink(textSoft, on).Render(word)
			}
		}
		lines[i] = strings.Join(words, " ")
	}
	return lines
}

// chipPad stands at each end of a chip or badge, so that its text does not
// touch the edge of its colour, as in the drafts the owner chose (issue
// #125).
const chipPad = " "

// heading is a question's heading w cells wide: the sentence it asks on a
// blue chip (window-look requirement "Questions stand on a surface of their
// own"; design.md of change 125, D 8).
func (m Model) heading(text string, w int) []string {
	lines := wrap(text, w-2*len(chipPad), "", "")
	for i, l := range lines {
		lines[i] = m.badge(keysBadge, chipPad+l+chipPad)
	}
	return lines
}

// keyGap stands between a key and what it does in a column of keys.
const keyGap = " "

// keyLines are keys w cells wide on surface on, one below the other, each
// key bold and blue and what it does soft beside it, wrapped under its
// words; the keys in a column as wide as the widest where what each does
// then fits beside it, so that no word is split (window-look requirement
// "Each colour has one meaning": blue for key names; design.md of change
// 125, D 8).
func (m Model) keyLines(w int, on surface, keys ...[2]string) []string {
	keyW := 0
	for _, k := range keys {
		keyW = max(keyW, ansi.StringWidth(k[0]))
	}
	for _, k := range keys {
		if keyW+len(keyGap)+ansi.StringWidth(k[1]) > w {
			keyW = 0 // too narrow for a column
		}
	}
	var lines []string
	for _, k := range keys {
		first := m.word(meaningKeys, on).Bold(true).Render(k[0]) + spaces(keyW-ansi.StringWidth(k[0])) + keyGap
		for _, word := range strings.Fields(k[1]) {
			if ansi.StringWidth(first+word) > w { // what it does goes below the key
				lines, first = append(lines, first), ""
				break
			}
		}
		lines = append(lines, para(k[1], w, first, m.ink(textSoft, on))...)
	}
	return lines
}

// para is text wrapped into lines of w cells in the style st, the first
// after first and the others under the text. The text is shown as written
// and never read (requirement "The selected session shows why it has its
// status").
func para(text string, w int, first string, st lipgloss.Style) []string {
	n := ansi.StringWidth(first)
	lines := wrap(text, w-n, "", "")
	for i, l := range lines {
		lead := first
		if i > 0 {
			lead = spaces(n)
		}
		lines[i] = lead + st.Render(l)
	}
	return lines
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
	var entries []helpEntry
	for _, b := range m.active() {
		entries = append(entries, helpEntry{b.Help().Key, b.Help().Desc, meaningKeys})
	}
	labelW := 0
	for _, e := range slices.Concat(entries, marks) {
		labelW = max(labelW, ansi.StringWidth(e.label))
	}
	draw := func(e helpEntry, bold bool) string {
		return textIndent + m.word(e.meaning, surfaceDetails).Bold(bold).Render(e.label) + spaces(labelW-ansi.StringWidth(e.label)) + colGap + e.says
	}
	lines := []string{""}
	for _, e := range entries {
		lines = append(lines, draw(e, true))
	}
	if m.hasList() {
		lines = append(lines, "", textIndent+m.ink(textStrong, surfaceDetails).Bold(true).Render("Marks"))
		for _, e := range marks {
			lines = append(lines, draw(e, false))
		}
	}
	return m.onEach(surfaceDetails, m.width, lines)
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
