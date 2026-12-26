package tui

import (
	"context"
	"fmt"
	"image/color"
	"os"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/aphelion-labs/aphelion/internal/window"
)

// Window is the tmux side of aphelion's window, which the list calls when it
// runs in the window's first pane (design.md D2 of change 79). The list is
// the only program that arranges the window's panes, and it calls Window
// from Update, one call after the other, so that two keys never race.
type Window interface {
	// Layout reports the width of the window, whether code is shown beside
	// the list, and whether one pane fills the window (alt-s).
	Layout() (width int, code, zoomed bool, err error)
	// ShowCode shows the code of session id beside the list, starting its
	// Neovim in the folder cwd with the title name when none runs, sets the
	// list's pane to listW columns and moves the focus to the code.
	ShowCode(id, name, cwd string, listW int) error
	// FitList sets the list's pane to listW columns.
	FitList(listW int) error
	// FocusCode moves the focus to the code beside the list.
	FocusCode() error
	// Colours draws the key line and the lines between the panes in grey
	// and the line of the pane with the focus in teal; nil draws without
	// colour.
	Colours(grey, teal color.Color) error
	// Editors lists the window's Neovims.
	Editors() ([]window.Editor, error)
	// Unsaved asks the Neovim on sock for the names of its buffers with
	// unsaved edits, and waits for its answer until ctx ends.
	Unsaved(ctx context.Context, sock string) ([]string, error)
	// Close ends every Neovim, those in answered and the others, and then
	// the window, with the list in it.
	Close(answered, others []window.Editor) error
}

// thirds: beside code, the list's pane is at most a third of the window's
// width, rounded down (owner decision, issue #79, 2026-12-25, OD 1).
const thirds = 3

// arrange asks the window for its width and whether code is open, and while
// code is open sets the list's pane to listWidth. Update calls it on each
// list from the hub and each new size, never on a timer (requirement "The
// widths follow the list and the window"). While one pane fills the window
// it sets no width, which would show the whole window again (requirement
// "alt-s is full screen and back").
func (m *Model) arrange() {
	if m.win == nil {
		return
	}
	w, code, zoomed, err := m.win.Layout()
	if err != nil {
		m.note = err.Error()
		return
	}
	m.windowW, m.code = w, code
	if !code || zoomed || !m.hasList() {
		return
	}
	if lw := m.listWidth(); lw != m.width {
		if err := m.win.FitList(lw); err != nil {
			m.note = err.Error()
		}
	}
}

// focusCode moves the focus to the code, when code is open (requirement
// "ctrl-l moves from the list to the code").
func (m *Model) focusCode() {
	if !m.code {
		return
	}
	if err := m.win.FocusCode(); err != nil {
		m.note = err.Error()
	}
}

// paint gives the window the list's grey and teal, as the list now draws
// them, for the key line and the lines between the panes (requirement "The
// pane with the focus is marked"; draft ADR 0024).
func (m *Model) paint() {
	if m.win == nil {
		return
	}
	if err := m.win.Colours(foreground(m.grey()), foreground(m.teal())); err != nil {
		m.note = err.Error()
	}
}

// foreground is the text colour of s, or nil when s has none.
func foreground(s lipgloss.Style) color.Color {
	c := s.GetForeground()
	if _, none := c.(lipgloss.NoColor); none {
		return nil
	}
	return c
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
		m.note = fmt.Sprintf("%s runs on %s, so its code is not on this machine.", r.name, Clean(r.machine))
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
