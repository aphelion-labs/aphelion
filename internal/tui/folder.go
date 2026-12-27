package tui

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"slices"
	"strings"
	"syscall"
	"unicode"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// The folder question's heading, what its keys do, and what it says
// (design.md of change 125, D 8; design.md of change 10, drawings B and C;
// requirements "The folder question is filled in" and "The folder is taken
// as written").
const (
	folderTitle   = "Start an agent in which folder?"
	folderStarts  = "start the agent"
	lineStart     = "start" // in the key line, one word as the window's keys (draft ADR 0054)
	folderCancels = "cancel"
	folderNoHome  = "The home folder is not known, so ~ cannot stand for it."
	folderWhole   = "A folder starts with / or ~/."
	folderMissing = "There is no such folder."
	folderNotDir  = "This is not a folder."
	folderShut    = "You may not enter this folder."
	folderNoAgent = "%s was not found on PATH, so no agent can start."
	folderOther   = "%s runs on %s, so the folder in which the window opened is filled in."
	folderHidden  = "%s cannot be shown, because its name holds a control character or one that turns the writing direction."
	folderOfHere  = "The folder in which the window opened"
	folderOfRow   = "The folder of %s"
)

// The folder question's keys: enter starts, and esc and, instead of
// quitting, ctrl+c close it (requirement "The folder is edited in one
// line").
var (
	folderStart  = key.NewBinding(key.WithKeys("enter"))
	folderCancel = key.NewBinding(key.WithKeys("esc", "ctrl+c"))
)

// cursorW: the terminal's cursor takes one cell, after the text when it
// stands at the end.
const cursorW = 1

// centre: a long folder whose ends are both cut shows the part around the
// cursor, the cursor in its middle (requirement "The folder is edited in one
// line": the part around the cursor).
const centre = 2

// cursorMark stands in a line of the screen where the terminal's cursor goes.
// It is an escape sequence, which takes no cell and which no text on the
// screen holds, because every text is cleaned of control characters first;
// frame takes it out again.
const cursorMark = "\x1b_aphelion-cursor\x1b\\"

// folderAsk is the folder question while it is shown: the line with the
// folder, and a line under it that says why it was filled in as it was or
// what enter found wrong (design.md of change 10, D9).
type folderAsk struct {
	line  textinput.Model
	why   string
	wrong bool   // why says what enter found wrong
	of    string // the id of the session selected when a was pressed, or ""
}

// startMsg asks to start the agent's program, found on PATH at program, in
// the folder dir, which the user may enter, for the question asked on the
// session of, or "". Only enter in the folder question sends it
// (requirement "aphelion starts no agent without a key press").
type startMsg struct{ dir, program, of string }

// askFolder shows the folder question, filled in. The line is the library's
// text field, without its ctrl-v, which would run a clipboard program, and
// without its cursor drawn on a timer, because nothing in the list redraws
// on a clock: the terminal's own cursor stands in it (D9).
func (m Model) askFolder() Model {
	line := textinput.New()
	line.Prompt = ""
	line.KeyMap.Paste.SetEnabled(false)
	line.SetVirtualCursor(false)
	_ = line.Focus() // without the drawn cursor it starts no blinking
	text, why := m.filledIn()
	line.SetValue(text)
	line.CursorEnd() // the end of a path says the most
	m.help = false
	m.folder = &folderAsk{line: line, why: why, of: m.selID}
	return m
}

// filledIn is the text the folder question starts with, and why, when it is
// not the selected session's folder as it is: the selected session's folder,
// also of a grey row, or the window's when no session is selected or the
// session runs on another machine; ~ for the home folder. A folder whose name
// holds a character that Clean replaces is left out, because the line would
// show another name (requirement "The folder question is filled in").
func (m Model) filledIn() (text, why string) {
	folder, of := m.here, folderOfHere
	if m.hasList() && m.selID != "" {
		r := m.rows[m.sel]
		if r.machine == m.host {
			folder, of = r.cwd, fmt.Sprintf(folderOfRow, r.name)
		} else {
			why = fmt.Sprintf(folderOther, r.name, Clean(r.machine))
		}
	}
	if Clean(folder) != folder {
		return "", fmt.Sprintf(folderHidden, of)
	}
	return m.shortFolder(folder), why
}

// folderKey answers key k in the folder question: enter checks the line and
// starts, esc and ctrl+c close the question, ctrl-l goes to the code and
// leaves the question as it is, and every other key goes to the line, where
// each key that types a character types it (requirement "The folder is
// edited in one line").
func (m Model) folderKey(k tea.KeyPressMsg) (Model, tea.Cmd) {
	switch {
	case key.Matches(k, folderStart):
		return m.startIn()
	case key.Matches(k, folderCancel):
		m.folder = nil
	case m.win != nil && key.Matches(k, keys.code):
		m.focusCode()
	default:
		k.Text = plainText(k.Text)
		m = m.edit(k)
	}
	return m, nil
}

// paste adds a paste to the line without its control characters, line
// breaks and tabs among them, and without bidirectional ones, so that the
// line shows what enter uses; a paste never starts (requirement "Pasted
// text starts nothing").
func (m Model) paste(p tea.PasteMsg) Model {
	p.Content = plainText(p.Content)
	return m.edit(p)
}

// edit hands msg to the line. The line has no drawn cursor and no clipboard
// key, so it returns nothing to run.
func (m Model) edit(msg tea.Msg) Model {
	f := *m.folder
	f.line, _ = f.line.Update(msg)
	m.folder = &f
	return m
}

// plainText is s without control characters and bidirectional formatting
// characters, those that Clean replaces.
func plainText(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			return -1
		}
		return r
	}, s)
}

// startIn answers enter: when the line names a folder the user may enter and
// the agent's program is on PATH, the question closes and startMsg starts the
// agent; otherwise the question says what is wrong, keeps its text and
// nothing starts (requirements "The folder is taken as written" and "The
// adapter says how its agent starts").
func (m Model) startIn() (Model, tea.Cmd) {
	dir, why := m.path(m.folder.line.Value())
	if why == "" {
		why = enterable(dir)
	}
	program := ""
	if why == "" {
		// No shell: an alias or a shell function of that name is not found
		// (design.md of change 10, D7).
		var err error
		if program, err = exec.LookPath(m.agent); err != nil {
			why = fmt.Sprintf(folderNoAgent, m.agent)
		}
	}
	if why != "" {
		f := *m.folder
		f.why, f.wrong = why, true
		m.folder = &f
		return m, nil
	}
	of := m.folder.of
	m.folder = nil
	return m, func() tea.Msg { return startMsg{dir: dir, program: program, of: of} }
}

// path is the folder that text names, or why it names none: ~ alone and ~/
// at the start are the home folder, and nothing else is expanded; a path
// that starts with neither / nor ~/ is refused, because the list shows no
// current folder to count from (D9, "Taken as written").
func (m Model) path(text string) (dir, why string) {
	switch {
	case text == markHome || strings.HasPrefix(text, markHome+"/"):
		if m.home == "" {
			return "", folderNoHome
		}
		return m.home + strings.TrimPrefix(text, markHome), ""
	case strings.HasPrefix(text, "/"):
		return text, ""
	}
	return "", folderWhole
}

// enterable says why dir is not a folder the user may enter, or "". tmux
// starts a program in the home folder when it cannot enter the one it is
// given, so this is checked before anything starts (design.md of change 10,
// "What was tried", item 5).
func enterable(dir string) string {
	fi, err := os.Stat(dir)
	switch {
	case errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR):
		return folderMissing
	case errors.Is(err, fs.ErrPermission):
		return folderShut
	case err != nil:
		return err.Error()
	case !fi.IsDir():
		return folderNotDir
	}
	// Looking up "." in it needs the right to enter it, as starting a
	// program there does.
	if _, err := os.Stat(dir + "/."); err != nil {
		return folderShut
	}
	return ""
}

// folderLines is the folder question w cells wide: its heading, the line
// with the folder, why, when there is something to say, and its keys
// (design.md of change 125, D 8; drawings B and C of change 10).
func (m Model) folderLines(w int) []string {
	var lines []string
	for _, p := range m.folderParts(w) {
		lines = append(lines, p.lines...)
	}
	return lines
}

// folderPart is a part of the folder question, and its rank: in a pane too
// small for all of them, those of the lowest rank give way first, and the
// line with the folder is the last (D9).
type folderPart struct {
	lines []string
	rank  int
}

// Ranks of the folder question's parts, the last to give way first.
const (
	rankLine = iota
	rankWhy
	rankTitle
	rankPrompt
	rankGap
)

// fieldPad stands in the folder's line before its text, so that the text
// does not touch the edge of the line's surface, as in the draft the owner
// chose (issue #125).
const fieldPad = " "

// folderParts are the parts of the folder question w cells wide, in the
// order they are drawn: the line with the folder lies on the pane surface,
// so that it looks like a field, and what enter found wrong is red after the
// icon of loss (window-look requirement "Questions stand on a surface of
// their own"; agents requirement "The folder question is asked as a
// sentence").
func (m Model) folderParts(w int) []folderPart {
	f := m.folder
	gap := folderPart{[]string{""}, rankGap}
	text := fieldPad + shown([]rune(f.line.Value()), f.line.Position(), w-len(fieldPad))
	before, after, _ := strings.Cut(text, cursorMark)
	field := m.ink(textNormal, surfacePane)
	if s := m.look(); s != nil {
		field = field.Background(s.surfaces[surfacePane].colour())
	}
	after += spaces(w - ansi.StringWidth(before+after))
	parts := []folderPart{
		gap,
		{m.heading(folderTitle, w), rankTitle},
		gap,
		{[]string{field.Render(before) + cursorMark + field.Render(after)}, rankLine},
		gap,
	}
	if f.why != "" {
		why := para(f.why, w, "", m.ink(textNormal, surfaceQuestion))
		if f.wrong {
			loss := m.word(meaningLoss, surfaceQuestion)
			why = para(f.why, w, m.icon(meaningLoss, surfaceQuestion).Render(iconLoss)+iconGap, loss)
		}
		parts = append(parts, folderPart{why, rankWhy}, gap)
	}
	keys := m.keyLines(w, surfaceQuestion, [2]string{folderStart.Keys()[0], folderStarts}, [2]string{folderCancel.Keys()[0], folderCancels})
	return append(parts, folderPart{keys, rankPrompt})
}

// folderPane is the folder question w cells wide over the list's whole
// pane, for a pane too small to show it in the place of the details: the
// parts that fit, the line with the folder first.
func (m Model) folderPane(w int) []string {
	parts := m.folderParts(w)
	order := make([]int, len(parts))
	for i := range parts {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return parts[a].rank - parts[b].rank })
	keep, room := make([]bool, len(parts)), m.height
	for _, i := range order {
		if n := len(parts[i].lines); n <= room {
			keep[i], room = true, room-n
		}
	}
	var lines []string
	for i, p := range parts {
		if keep[i] {
			lines = append(lines, p.lines...)
		}
	}
	return lines
}

// shown is the part of the line v that fits in w cells with the cursor at
// pos: all of it when it fits, else the end, the start or the part around
// the cursor that holds the cursor, with … at each end that is cut, and
// cursorMark where the cursor stands (requirement "The folder is edited in
// one line").
func shown(v []rune, pos, w int) string {
	cells := func(rs []rune) int { return ansi.StringWidth(string(rs)) }
	tw := ansi.StringWidth(tail)
	draw := func(a, b int) string {
		s := string(v[a:pos]) + cursorMark + string(v[pos:b])
		if a > 0 {
			s = tail + s
		}
		if b < len(v) {
			s += tail
		}
		return s
	}
	if cells(v)+cursorW <= w {
		return draw(0, len(v))
	}
	a := len(v)
	for a > 0 && tw+cells(v[a-1:])+cursorW <= w {
		a--
	}
	if pos >= a {
		return draw(a, len(v))
	}
	b := 0
	for b < len(v) && cells(v[:b+1])+tw <= w {
		b++
	}
	if pos < b {
		return draw(0, b)
	}
	room := w - tw - tw
	a, b = pos, pos
	for a > 0 && cells(v[a-1:pos]) <= room/centre {
		a--
	}
	for b < len(v) && cells(v[a:b+1]) <= room {
		b++
	}
	return draw(a, b)
}
