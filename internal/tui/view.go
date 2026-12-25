package tui

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Marks of the list (owner decision 7, issue #9, 2026-12-25), and the
// separators and indents that design.md draws in drawings A to H.
const (
	markSelected = "▸"
	markWaiting  = "!"
	markCustom   = "? "
	markNone     = " "   // a mark column without its mark
	markGap      = " "   // between the marks and the name
	indent       = "   " // the second line of a session starts under the name
	colGap       = "  "  // between the name, status and activity columns
	pathSep      = " · " // between the folder and the branch
	tail         = "…"   // ends a shortened field (requirement "Rows fit the terminal")
	markHome     = "~"   // stands for the home folder
	factIndent   = "  "  // starts the later lines of a wrapped fact
	ruleLead     = "── "
	rule         = "─"
	textIndent   = "  " // starts each line of the help and the screens without a list
	title        = "aphelion"
	titleSep     = " · "
)

// linesPerSession: two lines per session (owner decision 3, issue #9,
// 2026-12-25).
const linesPerSession = 2

// Bodies of the screens without a list, line by line as design.md draws
// them; a line wider than the terminal wraps.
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

// marks are explained in the help of the list (drawing G).
var marks = [][2]string{
	{markSelected, "the selected session"},
	{markWaiting, "waits for you"},
	{markCustom + "word", "a status aphelion does not know, shown as the agent reported it"},
}

// arrows names the arrow keys in the help.
var arrows = map[string]string{"down": "↓", "up": "↑"}

// View draws the whole screen in the alternate screen.
func (m Model) View() tea.View {
	v := tea.NewView(m.screen())
	v.AltScreen = true
	return v
}

// screen draws exactly height lines, none wider than width.
func (m Model) screen() string {
	if m.width <= 0 || m.height <= 0 {
		return ""
	}
	var lines []string
	switch {
	case m.help:
		lines = m.helpLines()
	case m.hasList():
		lines = m.listLines()
	default:
		lines = []string{m.header(m.title(), keys.help.Keys()[0]+" keys"+titleSep+keys.quit.Keys()[0]+" quit")}
		for _, l := range bodies[m.state] {
			text := strings.TrimLeft(l, " ")
			pre := l[:len(l)-len(text)]
			lines = append(lines, wrap(text, m.width, pre, pre)...)
		}
	}
	lines = lines[:min(len(lines), m.height)]
	for i, l := range lines {
		lines[i] = ansi.Truncate(strings.TrimRight(l, " "), m.width, tail)
	}
	for len(lines) < m.height {
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}

// title is the left of the header.
func (m Model) title() string {
	switch m.state {
	case hubOff:
		return title + titleSep + "hub off"
	case noDaemon:
		return title + titleSep + "no daemon"
	case stopped:
		return title + titleSep + "daemon stopped"
	case listing:
		s := fmt.Sprintf("%s%s%d sessions", title, titleSep, len(m.rows))
		if len(m.rows) == 1 {
			s = strings.TrimSuffix(s, "s")
		}
		waiting := 0
		for _, r := range m.rows {
			if r.need == needWaiting {
				waiting++
			}
		}
		if waiting > 0 {
			s += fmt.Sprintf("%s%d waiting", titleSep, waiting)
		}
		return s
	}
	return title
}

// header puts left at the left of the first line and right at its right.
func (m Model) header(left, right string) string {
	gap := max(m.width-ansi.StringWidth(left)-ansi.StringWidth(right), 1)
	return left + strings.Repeat(" ", gap) + right
}

// listLines draws the header, the sessions and, at the bottom, the facts of
// the selected session. The list scrolls so the selected session is shown.
func (m Model) listLines() []string {
	lines := []string{m.header(m.title(), keys.help.Keys()[0]+" keys"+titleSep+keys.quit.Keys()[0]+" quit")}
	facts := m.factLines()
	shown := max((m.height-len(lines)-len(facts))/linesPerSession, 1)
	first := max(m.sel-shown+1, 0)
	last := min(first+shown, len(m.rows))
	// The name and status columns are as wide as the longest name and status
	// on screen (design.md, drawing A).
	nameW, statusW := 0, 0
	for _, r := range m.rows[first:last] {
		nameW = max(nameW, ansi.StringWidth(r.name))
		statusW = max(statusW, ansi.StringWidth(r.status))
	}
	for i := first; i < last; i++ {
		lines = append(lines, m.sessionLines(i, nameW, statusW)...)
	}
	for len(lines)+len(facts) < m.height {
		lines = append(lines, "")
	}
	return append(lines, facts...)
}

// sessionLines draws the two lines of row i with the name and status columns
// nameW and statusW wide. On the first line the activity gives way first,
// then the name; on the second the folder is shortened from the left, then
// the branch is cut (owner decision 3, issue #9, 2026-12-25).
func (m Model) sessionLines(i, nameW, statusW int) []string {
	r := m.rows[i]
	sel, wait := markNone, markNone
	if i == m.sel {
		sel = markSelected
	}
	if r.need == needWaiting {
		wait = markWaiting
	}
	free := m.width - ansi.StringWidth(indent+colGap+colGap) - statusW
	nameW = min(nameW, max(free-ansi.StringWidth(tail), 1)) // the activity keeps its …
	name := cut(r.name, nameW)
	left := sel + wait + markGap + name + strings.Repeat(" ", nameW-ansi.StringWidth(name)) + colGap
	status, right := r.status, ""
	if r.activity != "" {
		status += strings.Repeat(" ", statusW-ansi.StringWidth(status))
		right = colGap + cut(r.activity, free-nameW)
	}

	// Bold, dim and reverse are only added on top of a mark or word: reverse
	// on the selected session, bold on a waiting one and dim on an exited one
	// and on a custom status (owner decisions 6 and 7, issue #9, 2026-12-25).
	style := lipgloss.NewStyle()
	if i == m.sel {
		style = style.Reverse(true)
	}
	switch r.need {
	case needWaiting:
		style = style.Bold(true)
	case needExited:
		style = style.Faint(true)
	}
	statusStyle := style
	if r.need == needCustom {
		statusStyle = statusStyle.Faint(true)
	}
	return []string{
		style.Render(left) + statusStyle.Render(status) + style.Render(right),
		style.Render(indent + m.place(r)),
	}
}

// place is the folder and the branch, fitted to the second line.
func (m Model) place(r row) string {
	room := m.width - ansi.StringWidth(indent)
	switch {
	case r.branch == "":
		return cutLeft(r.folder, room)
	case r.folder == "":
		return cut(r.branch, room)
	}
	folder := cutLeft(r.folder, max(room-ansi.StringWidth(pathSep+r.branch), ansi.StringWidth(tail)))
	return folder + pathSep + cut(r.branch, room-ansi.StringWidth(folder+pathSep))
}

// factLines are a rule naming the selected session and its status, then each
// of its facts, wrapped and never cut (requirement "Rows fit the terminal").
func (m Model) factLines() []string {
	r := m.rows[m.sel]
	head := cut(ruleLead+"why "+r.name+" is "+r.status+" ", m.width)
	lines := []string{head + strings.Repeat(rule, max(m.width-ansi.StringWidth(head), 0))}
	for _, f := range r.facts {
		lines = append(lines, wrap(f, m.width, "", factIndent)...)
	}
	return lines
}

// helpLines draws the keys of the screen the help was opened from, from the
// same key map that handles them, and on the list the marks (drawing G).
func (m Model) helpLines() []string {
	var entries [][2]string
	for _, b := range m.active() {
		var names []string
		for _, k := range b.Keys() {
			names = append(names, cmp.Or(arrows[k], k))
		}
		entries = append(entries, [2]string{strings.Join(names, colGap), b.Help().Desc})
	}
	labelW := 0
	for _, e := range slices.Concat(entries, marks) {
		labelW = max(labelW, ansi.StringWidth(e[0]))
	}
	draw := func(e [2]string) string {
		return textIndent + e[0] + strings.Repeat(" ", labelW-ansi.StringWidth(e[0])) + colGap + e[1]
	}
	lines := []string{m.header(title+titleSep+"keys", keys.help.Keys()[0]+" close"+titleSep+keys.quit.Keys()[0]+" quit"), ""}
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

// clean replaces every control character (Unicode category Cc) and every
// bidirectional formatting character in s with U+FFFD, so text from a session
// cannot move the cursor, change colours or break the layout (requirement
// "Text from sessions cannot control the terminal").
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			return unicode.ReplacementChar
		}
		return r
	}, s)
}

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
