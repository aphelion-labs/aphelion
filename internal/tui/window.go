package tui

import (
	"context"
	"fmt"
	"image/color"
	"os"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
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
	// same Neovim, or a new one when that has ended, in the folder of ses,
	// shows both beside the list with its pane listW columns wide, and moves
	// the focus to the agent.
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
	// AwaitAgent returns once the process of the agent a has ended, whose
	// pane stays; the error says that the window no longer answers.
	AwaitAgent(a window.Agent) error
	// HideTitle removes the line above the panes once no code is shown.
	HideTitle() error
	// FocusCode moves the focus to the code beside the list.
	FocusCode() error
	// Colours draws the key line and the lines between the panes in grey
	// and the line of the pane with the focus in teal; nil draws without
	// colour.
	Colours(grey, teal color.Color) error
	// TrueColour says whether at least one terminal is attached to the
	// window and every one shows 24-bit colour.
	TrueColour() (bool, error)
	// AwaitClients returns once a terminal has attached to the window or
	// left it; the error says that the window no longer answers.
	AwaitClients() error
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

// trueColourMsg says whether every terminal attached to the window shows
// 24-bit colour.
type trueColourMsg bool

// clientsMsg says that a terminal has attached to the window or left it.
type clientsMsg struct{}

// trueColour asks the window whether its terminals show 24-bit colour; in
// the window, tmux knows it of each terminal and the list's own TERM does
// not tell it (draft ADR 0050).
func (m Model) trueColour() tea.Msg {
	if m.win == nil {
		return nil
	}
	rgb, err := m.win.TrueColour()
	if err != nil {
		return nil
	}
	return trueColourMsg(rgb)
}

// awaitClients waits for the next clientsMsg, until the window no longer
// answers.
func (m Model) awaitClients() tea.Msg {
	if m.win == nil || m.win.AwaitClients() != nil {
		return nil
	}
	return clientsMsg{}
}

// clientsChanged forgets the colours of the terminal that showed the window
// until now and asks again for the colours and for 24-bit colour, which now
// come from the terminals attached now (draft ADR 0050).
func (m Model) clientsChanged() (Model, tea.Cmd) {
	m.text, m.background = nil, nil
	m.paint()
	return m, tea.Batch(m.trueColour, m.awaitClients, tea.RequestForegroundColor, tea.RequestBackgroundColor)
}

// setTrueColour makes the profile the list draws with in the window true
// colour when every terminal shows 24-bit colour, and else the one its own
// environment gives, as Bubble Tea detected it; never colour where that
// gives none (requirement "The screen works without colour"). The message
// changes the profile of Bubble Tea's renderer too, which otherwise turns
// the grey into one of 256 colours.
func (m Model) setTrueColour(rgb bool) (Model, tea.Cmd) {
	m.wanted = m.detected
	if rgb && m.detected > colorprofile.ASCII {
		m.wanted = colorprofile.TrueColor
	}
	if m.profile == m.wanted {
		return m, nil
	}
	return m, profile(m.wanted)
}

// profile is a command that sets the colour profile p.
func profile(p colorprofile.Profile) tea.Cmd {
	return func() tea.Msg { return tea.ColorProfileMsg{Profile: p} }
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

// noCode is why no Neovim can start for the session of row r, or "": it runs
// on another machine, or its folder is gone.
func (m Model) noCode(r row) string {
	if r.machine != m.host {
		return fmt.Sprintf("%s runs on %s, so its code is not on this machine.", r.name, Clean(r.machine))
	}
	if fi, err := os.Stat(r.cwd); err != nil || !fi.IsDir() {
		return fmt.Sprintf("The folder of %s is gone: %s", r.name, r.folder)
	}
	return ""
}

// open shows the selected session's code. Code that is open already is
// shown whatever became of its session. Else a session of another machine,
// or one whose folder is gone, gets a message in place of the details, and
// nothing starts (requirement "A session that cannot be opened says why";
// owner decision, issue #79, 2026-12-25, OD 4); an agent of the window that
// belongs to the session is then shown alone (requirement "Enter shows a
// session's agent with its code").
func (m Model) open() Model {
	r := m.rows[m.sel]
	code, agent, err := m.has(r.id)
	switch {
	case err != nil:
		m.note = err.Error()
		return m
	case code:
	case r.need == needCode && !agent: // its Neovim has ended out of sight
		m.setList(m.evs)
		return m
	default:
		if m.note = m.noCode(r); m.note != "" {
			if agent {
				return m.showAgent(r.id)
			}
			return m
		}
	}
	ses := window.Session{ID: r.id, Name: r.name, Folder: r.cwd, AgentPID: r.pid}
	if err := m.win.ShowCode(ses, m.listWidth()); err != nil {
		m.note = fmt.Sprintf("Cannot open the code of %s: %v", r.name, err)
		return m
	}
	m.code = true
	m.setList(m.evs) // an ended agent may have code above it again (matchAgents)
	return m
}
