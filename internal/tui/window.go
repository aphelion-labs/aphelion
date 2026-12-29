package tui

import (
	"context"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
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
	// ShowCodeBeside is ShowCode in a new column right of the session used
	// last, and ShowAgentBeside so ShowAgent.
	ShowCodeBeside(ses window.Session, listW int) error
	ShowAgentBeside(id string, listW int) error
	// Screen reads the sessions on screen and the session used last.
	Screen() (window.Screen, error)
	// Need asks the Neovim e how many columns it needs, and waits for its
	// answer until ctx ends.
	Need(ctx context.Context, e window.Editor) (int, error)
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
	// ZoomList fills the window with the list's pane, above the key line.
	ZoomList() error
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
	// AwaitFocus returns once the focus may have moved in the window; the
	// error says that the window no longer answers.
	AwaitFocus() error
	// AwaitAgent returns once the process of the agent a has ended, whose
	// pane stays; the error says that the window no longer answers.
	AwaitAgent(a window.Agent) error
	// SetBar gives the pane with the id pane its title bar b, and
	// SetListBar the list's pane.
	SetBar(pane string, b window.Bar) error
	SetListBar(b window.Bar) error
	// SetGround gives the agent's pane with the id pane the style st for
	// the cells the agent gives no colour of its own.
	SetGround(pane string, st window.Style) error
	// ListActive says whether the list's pane has the focus in the window.
	ListActive() (bool, error)
	// FocusCode moves the focus to the code beside the list.
	FocusCode() error
	// FocusAgent moves the focus from the list to the agent of the session
	// used last, or of the one used before it that shows one.
	FocusAgent() error
	// Tidy keeps, for the window sc, which pane gets the focus when the
	// program of the pane with it ends, and joins the code and the agent of
	// each session that are both out of sight into one hidden window.
	Tidy(sc window.Screen) error
	// Hide hides each pane that alt-x left for the list, as a step for
	// alt-z, with the list's pane listW columns wide.
	Hide(listW int) error
	// RecordJump records what alt-n changed since before as a step.
	RecordJump(before window.Screen) error
	// NextStep returns the latest step that alt-z can undo, after dropping
	// those it cannot, ended saying which sessions have ended; ok is false
	// with none left.
	NextStep(ended func(id string) bool) (u window.Undone, ok bool, err error)
	// Undo undoes u with the list's pane listW columns wide.
	Undo(u window.Undone, listW int) error
	// Colours draws tmux's own parts of the window in the styles c; the
	// zero Colours draws them without colour.
	Colours(c window.Colours) error
	// AskKeys names the keys of the question the list asks on the key line
	// while the list has the focus; none names the list's own keys again.
	AskKeys(its []window.Item) error
	// SelectedRow says whether a row of the list is selected, so that the
	// key line names enter and d only then.
	SelectedRow(yes bool) error
	// Palette says whether at least one terminal shows the window and every
	// one that does has 256 colours.
	Palette() (bool, error)
	// AwaitClients returns once a terminal shows the window or has left it;
	// the error says that the window no longer answers.
	AwaitClients() error
	// Editors lists the window's Neovims.
	Editors() ([]window.Editor, error)
	// Unsaved asks the Neovim on sock for the names of its buffers with
	// unsaved edits, and waits for its answer until ctx ends.
	Unsaved(ctx context.Context, sock string) ([]string, error)
	// ShowChanges shows p in the Neovim e, in a tab of its own with the
	// focus, or replaces the page it shows, waiting for a Neovim that has
	// just started, until ctx ends; CloseChanges closes that page.
	ShowChanges(ctx context.Context, e window.Editor, p window.Page) error
	CloseChanges(ctx context.Context, e window.Editor) error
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
// the window at once, also when it is the one the list has.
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
	if m.help && code && !zoomed {
		// Something else ended the full screen of the list's pane, or moved
		// the focus out of the list, which ends it (requirement "Closing the
		// key help brings back the window as it was"; design.md of change
		// 138, D 1).
		m.help, m.helpZoomed = false, false
	}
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

// paint gives the window the styles of tmux's own parts in the scheme the
// list now draws in, or none without colour: the key line in quiet text on
// the bar surface, its keys bold in blue and their words in soft text,
// bold keys without colour (window-look requirement "The key line tells keys
// and words apart"), the lines between the panes in the bar's colour on it, so
// that no line shows, and the edge of the pane with the focus in the focus
// surface's colour on it, so that it goes on in the focused title bar
// (window-look requirements "The window takes its colours from a scheme" and
// "The area with the focus is marked"; ADR 0051; design.md of change
// 125, D 3).
func (m *Model) paint() {
	if m.win == nil {
		return
	}
	if err := m.win.Colours(m.tmuxColours()); err != nil {
		m.note = err.Error()
	}
}

// noColours are tmux's parts without colour: only the key line's keys bold,
// as bold stays without colour (window-look requirement "Without colour the
// icons and words carry everything").
var noColours = window.Colours{Key: window.Style{Bold: true}}

// tmuxColours are the styles of tmux's own parts in the scheme the list now
// draws in, or noColours without colour (paint).
func (m Model) tmuxColours() window.Colours {
	s := m.look()
	if s == nil {
		return noColours
	}
	bar, focus := s.surfaces[surfaceBar].colour(), s.surfaces[surfaceFocus].colour()
	return window.Colours{
		Status: window.Style{Fg: s.text(textQuiet, surfaceBar).colour(), Bg: bar},
		Key:    window.Style{Fg: s.word(meaningKeys, surfaceBar).colour(), Bg: bar, Bold: true},
		Word:   window.Style{Fg: s.text(textSoft, surfaceBar).colour(), Bg: bar},
		Border: window.Style{Fg: bar, Bg: bar},
		Focus:  window.Style{Fg: focus, Bg: focus},
		// What the window says stands in the key line's place, in the
		// look of its words.
		Message: window.Style{Fg: s.text(textSoft, surfaceBar).colour(), Bg: bar},
	}
}

// askColours asks the terminal for its background, which chooses the
// scheme, and the window whether its terminals have 256 colours. In the
// window tmux answers for the terminal that shows it, from 3.4 on and only
// once that terminal has answered tmux (docs/tmux-and-neovim.md, ADR 0050,
// ADR 0051).
func (m Model) askColours() tea.Msg {
	return tea.BatchMsg{m.askPalette, tea.RequestBackgroundColor}
}

// paletteMsg says whether every terminal that shows the window has 256
// colours.
type paletteMsg bool

// clientsMsg says that a terminal shows the window now or has left it.
type clientsMsg struct{}

// askPalette asks the window whether its terminals have 256 colours, which
// the list's own TERM, tmux's, does not say (window-look requirement "With
// fewer than 256 colours the window draws no colour"). Once they
// have, that holds until another terminal comes (clientsChanged).
func (m Model) askPalette() tea.Msg {
	if m.win == nil || m.palette {
		return nil
	}
	all, err := m.win.Palette()
	if err != nil {
		return nil
	}
	return paletteMsg(all)
}

// awaitClients waits for the next clientsMsg, until the window no longer
// answers.
func (m Model) awaitClients() tea.Msg {
	if m.win == nil || m.win.AwaitClients() != nil {
		return nil
	}
	return clientsMsg{}
}

// reportTheme asks tmux to say when it learns the background of the terminal
// that shows the window, as over a slow connection only after askColours
// asked, or a new one. tmux does from 3.6 on (ADR 0050); before, the
// next key press asks again (unanswered).
func (m Model) reportTheme() tea.Msg {
	if m.win == nil {
		return nil
	}
	return tea.RawMsg{Msg: ansi.SetModeLightDark}
}

// unanswered says whether the window's terminal has not reported its
// background. A key press then asks again: the terminal sent its answers to
// tmux before any key pressed on the screen tmux drew after asking, so by
// then tmux knows them, however slow the connection is (ADR 0050).
func (m Model) unanswered() bool {
	return m.win != nil && m.background == nil
}

// clientsChanged forgets what the terminals that showed the window until now
// reported and asks those that show it now (window-look requirement "The
// terminal's background chooses the scheme").
func (m Model) clientsChanged() (Model, tea.Cmd) {
	m.background, m.light, m.palette = nil, false, false
	m.paint()
	return m, tea.Batch(m.awaitClients, m.askColours)
}

// listWidth is the width of the list's pane beside code: the rows on screen,
// with the details below them, and one space, at most a third of the
// window (requirement "The list stands beside the code").
func (m Model) listWidth() int {
	_, nameW, statusW := m.visible(m.stackRows())
	// Beside code a session is on screen, also before the list has read it.
	return min(rowWidth(nameW, statusW+onScreenW), m.windowW/thirds)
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

// openWhat says what enter and ctrl-v show of the session of row r: nothing
// when ok is false, after the note says why or the list was made again; its
// agent alone, after the note says why its code cannot open; or else its
// code (open).
func (m *Model) openWhat(r row) (ok, alone bool) {
	code, agent, err := m.has(r.id)
	switch {
	case err != nil:
		m.note = err.Error()
		return false, false
	case code:
		return true, false
	case r.need == needCode && !agent: // its Neovim has ended out of sight
		m.setList(m.evs)
		return false, false
	}
	if m.note = m.noCode(r); m.note != "" {
		return agent, true
	}
	return true, false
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
	switch ok, alone := m.openWhat(r); {
	case !ok:
		return m
	case alone:
		return m.showAgent(r.id)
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
