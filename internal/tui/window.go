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
	// ShowCode shows the code of ses beside the list, starting a Neovim in
	// its folder with its name as the title when none runs, sets the list's
	// pane to listW columns and moves the focus to the code.
	ShowCode(ses window.Session, listW int) error
	// Assign gives the open Neovim e to the session ses.
	Assign(e window.Editor, ses window.Session) error
	// StartAgent starts argv, a program and its arguments, in the folder of
	// ses, below a new Neovim there, shows both beside the list with its
	// pane listW columns wide, and moves the focus to the agent.
	StartAgent(ses window.Session, argv []string, listW int) error
	// RestartAgent starts argv in the pane of the ended agent a, below the
	// same Neovim, in the folder of ses, shows both beside the list with its
	// pane listW columns wide, and moves the focus to the agent.
	RestartAgent(a window.Agent, ses window.Session, argv []string, listW int) error
	// PutAway closes the pane of the ended agent a.
	PutAway(a window.Agent) error
	// Agents lists the agents that the window started.
	Agents() ([]window.Agent, error)
	// AssignAgent gives the agent a to the session ses.
	AssignAgent(a window.Agent, ses window.Session) error
	// ShowAgent shows the agent of the session id below its code beside
	// the list, with its pane listW columns wide, and moves the focus to
	// the agent.
	ShowAgent(id string, listW int) error
	// Whole brings back the whole window when one pane fills it.
	Whole() error
	// Say shows text in place of the key line until the next key.
	Say(text string) error
	// EvenAgent shares the height of the code and the agent beside the
	// list evenly.
	EvenAgent() error
	// FitList sets the list's pane to listW columns, once no pane fills the
	// window.
	FitList(listW int) error
	// AwaitPaneExit returns once a pane has gone because its program ended;
	// the error says that the window no longer answers.
	AwaitPaneExit() error
	// HideTitle removes the line above the panes once no code is shown.
	HideTitle() error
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
	// End ends the Neovim e by itself, and returns once its process has
	// ended, by itself or because Kill or Close killed it; waits says that
	// it did not answer the quit question and may wait in a prompt.
	End(e window.Editor, waits bool)
	// Kill ends the Neovim e by its process.
	Kill(e window.Editor) error
	// EndAgent asks the agent a to end with SIGTERM, and returns once its
	// process has ended, by itself or because KillAgent or Close killed it.
	EndAgent(a window.Agent)
	// KillAgent ends the agent a by its process.
	KillAgent(a window.Agent) error
	// Close kills each Neovim and each agent still there and then ends the
	// window, with the list in it.
	Close() error
}

// thirds: beside code, the list's pane is at most a third of the window's
// width, rounded down (owner decision, issue #79, 2026-12-25, OD 1).
const thirds = 3

// arrange asks the window for its width and whether code is open, and while
// code is open sets the list's pane to listWidth. Update calls it on each
// list from the hub and each new size, never on a timer (requirement "The
// widths follow the list and the window"). While one pane fills the window
// the list gets no new size when that ends, so it then hands the width to
// the window at once, also when it is the one the list has. When the code
// has closed, the line with its title goes.
func (m *Model) arrange() {
	if m.win == nil {
		return
	}
	w, code, zoomed, err := m.win.Layout()
	if err == nil && m.code && !code {
		err = m.win.HideTitle()
	}
	if err != nil {
		m.note = err.Error()
		return
	}
	m.windowW, m.code = w, code
	if !code || !m.hasList() {
		return
	}
	if lw := m.listWidth(); zoomed || lw != m.width {
		if err := m.win.FitList(lw); err != nil {
			m.note = err.Error()
		}
	}
}

// focusCode moves the focus to the code, when code is beside the list, as
// the window says now (requirement "ctrl-l moves from the list to the code").
func (m *Model) focusCode() {
	_, code, _, err := m.win.Layout()
	if err == nil && code {
		err = m.win.FocusCode()
	}
	if err != nil {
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

// open shows the selected session's code. Code that is open already is
// shown whatever became of its session. Else a session of another machine,
// or one whose folder is gone, gets a message in place of the details, and
// nothing starts (requirement "A session that cannot be opened says why";
// owner decision, issue #79, 2026-12-25, OD 4).
func (m Model) open() Model {
	r := m.rows[m.sel]
	open, err := m.isOpen(r.id)
	switch {
	case err != nil:
		m.note = err.Error()
		return m
	case open:
	case r.need == needCode: // its Neovim has ended out of sight
		m.setList(m.evs)
		return m
	case r.machine != m.host:
		m.note = fmt.Sprintf("%s runs on %s, so its code is not on this machine.", r.name, Clean(r.machine))
		return m
	default:
		if fi, err := os.Stat(r.cwd); err != nil || !fi.IsDir() {
			m.note = fmt.Sprintf("The folder of %s is gone: %s", r.name, r.folder)
			return m
		}
	}
	ses := window.Session{ID: r.id, Name: r.name, Folder: r.cwd, AgentPID: r.pid}
	if err := m.win.ShowCode(ses, m.listWidth()); err != nil {
		m.note = fmt.Sprintf("Cannot open the code of %s: %v", r.name, err)
		return m
	}
	m.code = true
	return m
}
