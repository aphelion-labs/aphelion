package tui

import (
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/aphelion-labs/aphelion/internal/session"
	"github.com/aphelion-labs/aphelion/internal/window"
)

// While the key help is shown, esc, q and ? close it, in the order the issue
// names them, which the key line shows with the picture's word (requirement
// "The key help takes the list's keys"; design.md of change 138, D 2 and
// D 3), and ctrl+c quits as in the list (requirement "The window's own keys
// still work from the key help").
var (
	helpClose = key.NewBinding(key.WithKeys("esc", "q", "?"))
	interrupt = key.NewBinding(key.WithKeys("ctrl+c"))
)

// helpCloses is what helpClose does, in the key line.
const helpCloses = "close"

// openHelp shows the key help and fills the window with the list's pane,
// unless the list fills it already, so that no text of the help is cut
// (requirement "The key help fills the window"; design.md of change 138,
// D 1).
func (m *Model) openHelp() {
	m.help = true
	if m.win == nil {
		return
	}
	_, code, zoomed, err := m.win.Layout()
	if err == nil && code && !zoomed {
		err = m.win.ZoomList()
		m.helpZoomed = err == nil
	}
	if err != nil {
		m.note = err.Error()
	}
}

// closeHelp closes the key help and brings back the window as it was before
// it (requirement "Closing the key help brings back the window as it was").
func (m *Model) closeHelp() {
	if m.helpZoomed {
		if err := m.win.Whole(); err != nil {
			m.note = err.Error()
		}
	}
	m.help, m.helpZoomed = false, false
}

// helpKey handles key k while the key help is shown: esc, q and ? close it,
// ctrl-l closes it and moves to the code, ctrl+c closes it and quits as in
// the list, and every other key does nothing; alt-n the list handles before
// (requirements "The key help takes the list's keys" and "The window's own
// keys still work from the key help").
func (m Model) helpKey(k tea.KeyPressMsg) (Model, tea.Cmd) {
	switch {
	case key.Matches(k, helpClose):
		m.closeHelp()
	case m.win != nil && key.Matches(k, keys.code):
		m.closeHelp()
		m.focusCode()
	case key.Matches(k, interrupt):
		m.closeHelp()
		return m.quitKey()
	}
	return m, nil
}

// helpKeys are the key line's items while the key help is shown (requirement
// "One line shows aphelion's keys", scenario "The key help").
func helpKeys() []window.Item {
	return []window.Item{{Keys: strings.Join(helpClose.Keys(), " "), Does: helpCloses}}
}

// helpStates are the states of ADR 0053's table, in its order, each as a row
// of the list has it, with the help's text for it; compacting is the status
// aphelion does not know that ADR 0053 names (requirement "The key help
// explains what a session does").
var helpStates = []struct {
	r    row
	text string
}{
	{row{status: session.StatusWaitingPermission, need: needWaiting}, "wants your permission"},
	{row{status: session.StatusWaitingQuestion, need: needWaiting}, "wants your answer"},
	{row{status: session.StatusWorking, need: needWorking}, "is at work"},
	{row{status: "compacting", need: needCustom}, "a word of the agent's own"},
	{row{status: session.StatusIdleLong, need: needIdleLong}, "idle for more than a minute"},
	{row{status: session.StatusIdle, need: needIdle}, "has finished its turn"},
	{row{status: session.StatusExited, need: needExited}, "has ended"},
	{row{status: statusCode, need: needCode}, "only its code is still here"},
}

// helpStatesHeading heads the states in the key help.
const helpStatesHeading = "What a session does"

// helpLayout is what the key help shows of its parts besides the keys.
type helpLayout struct{ rule, states, empty bool }

// helpLayouts are the key help's layouts, the fullest first: short of rows it
// leaves out the empty rows, then the states, then the rule, each time
// keeping the empty rows where they then fit, and never a key (requirement
// "The key help leaves out empty rows first, then the states, then the rule";
// window-look requirement "Short of rows, the parts stay apart longest").
var helpLayouts = []helpLayout{
	{rule: true, states: true, empty: true},
	{rule: true, states: true},
	{rule: true, empty: true},
	{rule: true},
	{empty: true},
	{},
}

// helpLines draws the key help over the list's pane: the rule, the groups of
// the window's one table of keys, and what a session does, beside the keys
// where both fit unwrapped and else below them, as many of them as the rows
// allow; keys that do not fit end in … (requirements "The key help starts
// with the rule of its groups", "The key help lists every active key", "The
// key help explains what a session does", "The states stand beside the keys
// where there is room" and "A key help cut by the height ends with a sign").
func (m Model) helpLines() []string {
	on, w, room := surfaceDetails, m.width, m.room()
	groups, keysW := m.helpGroupLines(w)
	states, statesW := m.helpStateLines(w - ansi.StringWidth(textIndent))
	beside := keysW+ansi.StringWidth(colGap)+statesW <= w
	compose := func(l helpLayout) []string {
		var lines []string
		gap := func() {
			if l.empty {
				lines = append(lines, "")
			}
		}
		gap()
		if l.rule {
			lines = append(lines, m.helpRule(w)...)
			gap()
		}
		var keyRows []string
		for i, g := range groups {
			if i > 0 && l.empty {
				keyRows = append(keyRows, "")
			}
			keyRows = append(keyRows, g...)
		}
		switch {
		case !l.states:
			lines = append(lines, keyRows...)
		case beside:
			for i := range max(len(keyRows), len(states)) {
				row := ""
				if i < len(keyRows) {
					row = keyRows[i]
				}
				if i < len(states) {
					row += spaces(keysW-ansi.StringWidth(row)) + colGap + states[i]
				}
				lines = append(lines, row)
			}
		default:
			lines = append(lines, keyRows...)
			gap()
			for _, s := range states {
				lines = append(lines, textIndent+s)
			}
		}
		return lines
	}
	var lines []string
	for _, l := range helpLayouts {
		if lines = compose(l); len(lines) <= room {
			return m.onEach(on, w, lines)
		}
	}
	lines = lines[:room]
	lines[room-1] = cut(lines[room-1]+" "+m.ink(textQuiet, on).Render(tail), w)
	return m.onEach(on, w, lines)
}

// helpRule is the help's rule w cells wide, its first word a key's name, bold
// in blue, and the rest in the normal text (window-look requirement "Each
// colour has one meaning").
func (m Model) helpRule(w int) []string {
	on := surfaceDetails
	lines := wrap(window.HelpRule, w, textIndent, textIndent)
	for i, l := range lines {
		text := strings.TrimPrefix(l, textIndent)
		if i == 0 {
			first, rest, _ := strings.Cut(text, " ")
			lines[i] = textIndent + m.word(meaningKeys, on).Bold(true).Render(first) + " " + m.ink(textNormal, on).Render(rest)
			continue
		}
		lines[i] = textIndent + m.ink(textNormal, on).Render(text)
	}
	return lines
}

// helpGroupLines are the key help's groups w cells wide, each its heading
// bold in the strong text and its keys, their names bold in blue in a column
// as wide as the widest names and colGap, and their texts in the normal text,
// wrapped under the texts where w is too narrow; and the width of the widest
// line.
func (m Model) helpGroupLines(w int) (groups [][]string, width int) {
	on := surfaceDetails
	all := window.HelpGroups(window.Keys)
	namesW := 0
	for _, g := range all {
		for _, k := range g.Keys {
			namesW = max(namesW, ansi.StringWidth(strings.Join(k.Names, colGap)))
		}
	}
	for _, g := range all {
		lines := []string{textIndent + m.ink(textStrong, on).Bold(true).Render(g.Heading)}
		for _, k := range g.Keys {
			names := strings.Join(k.Names, colGap)
			first := textIndent + m.word(meaningKeys, on).Bold(true).Render(names) + spaces(namesW-ansi.StringWidth(names)) + colGap
			lines = append(lines, para(k.Text, w, first, m.ink(textNormal, on))...)
		}
		for _, l := range lines {
			width = max(width, ansi.StringWidth(l))
		}
		groups = append(groups, lines)
	}
	return groups, width
}

// helpStateLines are the help's states w cells wide, under their heading:
// each state's icon and word in the colours the list gives them, in a column
// as wide as the widest word and colGap, and its text in the normal text
// (window-look requirements "Each colour has one meaning" and "Each state has
// an icon beside its word"); and the width of the widest line.
func (m Model) helpStateLines(w int) (lines []string, width int) {
	on := surfaceDetails
	wordW := 0
	for _, s := range helpStates {
		wordW = max(wordW, ansi.StringWidth(listStatus(s.r)))
	}
	lines = []string{m.ink(textStrong, on).Bold(true).Render(helpStatesHeading)}
	for _, s := range helpStates {
		icon, word := m.stateLook(s.r, on)
		status := listStatus(s.r)
		first := icon.Render(stateIcon(s.r)) + iconGap + word.Render(status) + spaces(wordW-ansi.StringWidth(status)) + colGap
		lines = append(lines, para(s.text, w, first, m.ink(textNormal, on))...)
	}
	for _, l := range lines {
		width = max(width, ansi.StringWidth(l))
	}
	return lines, width
}
