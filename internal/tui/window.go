package tui

import (
	"fmt"
	"os"

	"github.com/charmbracelet/x/ansi"
)

// Window is the tmux side of aphelion's window, which the list calls when it
// runs in the window's first pane (design.md D2 of change 79). The list is
// the only program that arranges the window's panes, and it calls Window
// from Update, one call after the other, so that two keys never race.
type Window interface {
	// Layout reports the width of the window and whether code is shown
	// beside the list.
	Layout() (width int, code bool, err error)
	// ShowCode shows the code of session id beside the list, starting its
	// Neovim in the folder cwd with the title name when none runs, sets the
	// list's pane to listW columns and moves the focus to the code.
	ShowCode(id, name, cwd string, listW int) error
	// FitList sets the list's pane to listW columns.
	FitList(listW int) error
}

// thirds: beside code, the list's pane is at most a third of the window's
// width, rounded down (owner decision, issue #79, 2026-12-25, OD 1).
const thirds = 3

// arrange asks the window for its width and whether code is open, and while
// code is open sets the list's pane to listWidth. Update calls it on each
// list from the hub and each new size, never on a timer (requirement "The
// widths follow the list and the window").
func (m *Model) arrange() {
	if m.win == nil {
		return
	}
	w, code, err := m.win.Layout()
	if err != nil {
		m.note = err.Error()
		return
	}
	m.windowW, m.code = w, code
	if !code || !m.hasList() {
		return
	}
	if lw := m.listWidth(); lw != m.width {
		if err := m.win.FitList(lw); err != nil {
			m.note = err.Error()
		}
	}
}

// listWidth is the width of the list's pane beside code: the rows on screen,
// with the details below them, and one space, at most a third of the
// window (requirement "The list stands beside the code").
func (m Model) listWidth() int {
	room := m.height - len(m.header("", "", 0))
	_, nameW, statusW := m.visible(max(min(len(m.rows), room/halves), 1))
	need := ansi.StringWidth(markNone+markNone+markGap+colGap+sidePad) + statusW + nameW
	return min(need, m.windowW/thirds)
}

// open shows the selected session's code. A session of another machine, or
// one whose folder is gone, gets a message in place of the details instead,
// and nothing starts (requirement "A session that cannot be opened says
// why"; owner decision, issue #79, 2026-12-25, OD 4).
func (m Model) open() Model {
	r := m.rows[m.sel]
	if r.machine != m.host {
		m.note = fmt.Sprintf("%s runs on %s, so its code is not on this machine.", r.name, clean(r.machine))
		return m
	}
	if fi, err := os.Stat(r.cwd); err != nil || !fi.IsDir() {
		m.note = fmt.Sprintf("The folder of %s is gone: %s", r.name, r.folder)
		return m
	}
	if err := m.win.ShowCode(r.id, r.name, r.cwd, m.listWidth()); err != nil {
		m.note = fmt.Sprintf("Cannot open the code of %s: %v", r.name, err)
		return m
	}
	m.code = true
	return m
}
