package tui

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"image/color"
	"os"
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/term"

	"github.com/aphelion-labs/aphelion/internal/changes"
	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/session"
	"github.com/aphelion-labs/aphelion/internal/window"
)

// state is what the screen knows about the hub.
type state int

const (
	starting state = iota // before the first answer: only the header
	hubOff                // XDG_RUNTIME_DIR is not set (drawing F)
	noDaemon              // nothing answers on the socket (drawing D)
	stopped               // the connection ended (drawing E)
	listing               // the newest list from the hub (drawings A, B and H)
)

// statusWaiting is the bare status the daemon passes through for a registry
// wait without a reason (daemon requirement "Registry statuses without a rule
// pass through"); internal/session names only the waits with a reason.
const statusWaiting = "waiting"

// Groups of the row order, first to last (owner decision 2, issue #9,
// 2026-12-25; requirement "Rows are ordered by need").
const (
	needWaiting = iota
	needWorking
	needCustom
	needIdleLong
	needIdle
	needExited
	needCode // open code whose session the hub does not list (statusCode)
)

// need returns the group of a status word, as the hub serves it.
func need(status string) int {
	switch {
	case status == statusWaiting || strings.HasPrefix(status, session.StatusWaitingPrefix):
		return needWaiting
	case status == session.StatusWorking:
		return needWorking
	case status == session.StatusIdleLong:
		return needIdleLong
	case status == session.StatusIdle:
		return needIdle
	case status == session.StatusExited:
		return needExited
	}
	// Every other word, the daemon's "unknown" too, is custom (requirement
	// "Statuses aphelion does not know are marked as custom").
	return needCustom
}

// keyMap holds every key the TUI answers to.
type keyMap struct {
	next, prev, open, beside, agent, changes, code, list, swap, waiting, full, hide, undo, help, quit key.Binding
}

// keys are the keys of requirement "Keys", and no others (owner decision 8,
// issue #9, 2026-12-25), from the window's table of keys; enter, ctrl-l and
// alt-s only in the window (issue #79), alt-w (issue #111), a, alt-g and
// alt-n in the window (issue #10), d in the window (issue #80), and ctrl-v,
// alt-x and alt-z in the window (issue #81). tmux
// takes alt-w and alt-s before the list sees them, so their bindings match
// no key; alt-n and alt-z it hands to the list from every pane (design.md of
// change 10, D4), alt-g from the list's (design.md of change 81, OD 7), and
// alt-x from every other pane.
var keys = keyMap{
	next: binding(window.KeyNext), prev: binding(window.KeyPrev), open: binding(window.KeyOpen),
	beside: binding(window.KeyBeside), agent: binding(window.KeyAgent), changes: binding(window.KeyChanges),
	code: binding(window.KeyRight), list: binding(window.KeyList),
	swap: binding(window.KeySwitch), waiting: binding(window.KeyWaiting),
	full: binding(window.KeyFull), hide: binding(window.KeyHide), undo: binding(window.KeyUndo),
	help: binding(window.KeyHelp), quit: binding(window.KeyQuit),
}

// binding is the list's binding of k.
func binding(k window.Key) key.Binding { return key.NewBinding(key.WithKeys(k.Tea...)) }

// row is one session, or open code without its session (codeRow), with every
// string from the hub already cleaned.
type row struct {
	id                     string
	name, status, activity string
	activityAt             time.Time // zero when the hub sent none
	running                bool      // the latest action has no result yet
	folder, branch         string
	cwd, machine           string // as the hub sent them, to open the code
	pid                    int    // the process of its agent, 0 once it has ended
	facts                  []session.Fact
	need                   int
	started                time.Time
	onScreen               bool // its code or its agent is on screen
}

// Model is the session list. Each list from the hub replaces the one before;
// between lists it keeps only the selection, the connection state
// (design D2) and what it waits for in the window. What it shows of open
// code whose session is not listed, the window's Neovims hold (matchCode).
type Model struct {
	follow func() tea.Msg // follows the hub until the context ends
	msgs   <-chan tea.Msg // what follow tells
	home   string         // shown as ~ at the start of a folder
	// clock is read when the screen is drawn, never on a timer (owner
	// decision 5, issue #9). Times are shown in the zone of the time it
	// returns: time.Now gives time.Local (ADR 0020).
	clock func() time.Time
	// light: the terminal reported a light background, so the list draws in
	// GitHub Light. Until it reports one, it counts as dark, and the list
	// draws in Moonfly (ADR 0051, "Choosing the scheme").
	light bool
	// background: the background the terminal reported, nil until it does.
	background color.Color
	// palette: in the window, whether every terminal that shows it has 256
	// colours; false until the window has said so (ADR 0050).
	palette bool
	// profile: the colour profile Bubble Tea reports when it starts, unknown
	// until then (design D3 of change 84).
	profile colorprofile.Profile
	// noColor: NO_COLOR is set to a value that is not empty
	// (https://no-color.org). The colour profile turns colour off only for
	// a true value such as 1 (design.md of change 72, "Context").
	noColor bool
	// blurred: another area of the window has the focus, as the terminal
	// reports with focus events; tmux sends them because of focus-events
	// (window-look requirement "The selected row has a background and a
	// mark").
	blurred bool
	width   int
	height  int
	state   state
	evs     []feed.Event // the hub's newest list; none without a daemon
	rows    []row        // in the order of requirement "Rows are ordered by need"
	sel     int          // index of the selected row
	selID   string       // session_id of the selected row
	help    bool         // the key help is shown
	// helpZoomed: the help filled the window with the list's pane, which
	// closing it undoes (openHelp).
	helpZoomed bool
	err        error // why the program stopped by itself
	// win is the window the list runs in, or nil outside it; host is this
	// machine's name (requirement "Enter opens the session's code in its
	// own Neovim").
	win  Window
	host string
	// windowW and code: the width of the window and whether code is shown
	// beside the list, as the window last reported.
	windowW int
	code    bool
	// note stands in place of the details until the next key (design.md
	// of change 79, "Rules the drawings follow").
	note string
	// asking is the quit question while it is shown, in place of the
	// details; closing: the user answered it with y, and the window's
	// Neovims and agents are ending, or the window closes as the list
	// quits (requirements "Quitting asks and closes everything",
	// "Quitting lets each Neovim end by itself" and "Quitting lets each
	// agent end by itself").
	asking  *question
	closing bool
	// folder is the folder question while it is shown, in place of the
	// details (requirement "The folder is edited in one line").
	folder *folderAsk
	// here is the folder in which aphelion tui opened the window, or ""
	// (requirement "The folder question is filled in").
	here string
	// agent is the program of the agent that a, then enter, starts, looked
	// up on PATH, and agentArgs are its arguments; its adapter names both
	// (requirement "The adapter says how its agent starts").
	agent     string
	agentArgs []string
	// awaited are the panes of the agents whose end the list waits for, and
	// waits the waits that start once Update returns (awaitAgent).
	awaited []string
	waits   []tea.Cmd
	// belowCode are the panes of the ended agents that had their session's
	// Neovim above them when the list last looked (matchAgents).
	belowCode []string
	// mine are the sessions with a running agent of the window, as the list
	// last looked (matchAgents), and altG the session whose agent alt-g goes
	// to from the list, or "" (onScreen, at each move of the focus too); the
	// details say by them how a waiting session is answered (design.md of
	// change 125, D 7).
	mine map[string]bool
	altG string
	// bars are what the title bars of the code and the agents name, as the
	// list last looked (matchCode), and dressed the bars the window has from
	// the list, by pane, grounds the styles of the agents' panes, keysAsked
	// the keys of a question that the key line names, and selected whether it
	// names those of a selected row (dress).
	bars []paneBar
	// columns are the sessions on screen, as the panes of the shown window
	// said when the list last looked (matchCode; design.md of change 81,
	// D 5).
	columns   []window.Column
	dressed   map[string]window.Bar
	grounds   map[string]window.Style
	keysAsked []window.Item
	selected  bool
	// reads are the readings of changes that d started and that have not
	// come back, nil before the first; readChanges reads a folder's
	// changes, changes.Read unless a test gives another.
	reads       *reads
	readChanges func(ctx context.Context, folder string) (*changes.Page, error)
	// sizing is the ctrl-v that waits for Neovims to say how many columns
	// they need, or nil (besideKey).
	sizing *roomAsk
}

// New returns the list of the hub at sock, the path of its socket, or "" when
// XDG_RUNTIME_DIR is not set. It follows the hub until ctx ends. home is the
// user's home folder, or "".
func New(ctx context.Context, sock, home string) Model {
	msgs := make(chan tea.Msg)
	return Model{
		follow:  func() tea.Msg { follow(ctx, sock, msgs); return nil },
		msgs:    msgs,
		home:    home,
		clock:   time.Now,
		noColor: os.Getenv("NO_COLOR") != "",
	}
}

// Run shows the list of the hub at sock on the terminal until the user
// leaves. win is the window the list runs in; agent says how the agents
// that the list starts start, with aphelion, the path of the aphelion
// binary, in their hooks (design.md of change 10, D1 and D7).
func Run(sock, home string, win Window, agent session.Starter, aphelion string) error {
	host, err := os.Hostname()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	m := New(ctx, sock, home)
	m.win, m.host = win, host
	m.agent, m.agentArgs = agent.StartCommand(aphelion)
	// The window's tmux server started the list in the folder in which
	// aphelion tui ran; without it, the folder question is filled in empty.
	m.here, _ = os.Getwd()
	// The list writes each colour of its scheme in 24-bit colour, whatever
	// profile its environment, tmux's, suggests, so that only tmux rounds it
	// where a terminal has 256 colours, by the rule whose contrast is tested
	// (design.md of change 125, D 6; window-look requirement "With 256
	// colours the scheme keeps its contrast").
	final, err := tea.NewProgram(m, tea.WithColorProfile(colorprofile.TrueColor), tea.WithOutput(shortKeys{os.Stdout})).Run()
	if err != nil {
		return err
	}
	m, _ = final.(Model)
	return m.finish()
}

// shortKeys is the list's terminal without Bubble Tea's request for keys in
// their long form, which Bubble Tea makes for every program and has no
// setting against. So the list is a program that did not ask: from tmux 3.5a
// on, where the window's tmux passes long forms on, it still gets shift-enter
// as enter, ctrl-[ as esc and shift-backspace as backspace (requirement
// "Other keys arrive as before", scenario "shift-enter in the list"; draft
// ADR 0059).
type shortKeys struct{ term.File }

// Write writes b, which Bubble Tea fills with whole sequences, without the
// request.
func (t shortKeys) Write(b []byte) (int, error) {
	if _, err := t.File.Write(bytes.ReplaceAll(b, []byte(ansi.SetModifyOtherKeys2), nil)); err != nil {
		return 0, err
	}
	return len(b), nil
}

// finish is what Run does once the list has quit: it ends the asks still
// waiting and every git of d, and waits until they have ended, and, after y
// or with the pane of an agent that has ended, closes the window, which
// kills each Neovim and agent not ended yet (requirements "Quitting lets
// each Neovim end by itself", "Quitting lets each agent end by itself" and
// "Nothing of the window runs after quitting"; changes requirement "A slow
// git leaves the window usable").
func (m Model) finish() error {
	if m.asking != nil {
		m.asking.stop()
	}
	m.dropRoom()
	m.reads.end(true)
	if m.closing {
		return m.win.Close()
	}
	return m.err
}

// Init starts following the hub and asks the terminal for its background,
// and in the window for what else decides its colours (askColours,
// awaitClients and reportTheme).
func (m Model) Init() tea.Cmd {
	return tea.Batch(m.follow, m.next, m.paneExit, m.focusMoves, m.askColours, m.awaitClients, m.reportTheme)
}

// paneExitMsg says that a pane of the window has gone because its program
// ended.
type paneExitMsg struct{}

// paneExit waits for the next paneExitMsg, until the window no longer
// answers.
func (m Model) paneExit() tea.Msg {
	if m.win == nil || m.win.AwaitPaneExit() != nil {
		return nil
	}
	return paneExitMsg{}
}

// focusMovedMsg says that the focus may have moved in the window.
type focusMovedMsg struct{}

// focusMoves waits for the next focusMovedMsg, until the window no longer
// answers.
func (m Model) focusMoves() tea.Msg {
	if m.win == nil || m.win.AwaitFocus() != nil {
		return nil
	}
	return focusMovedMsg{}
}

// focusMoved looks where the focus is now: the details follow the session
// used last, and a ctrl-v or alt-z that waits for a Neovim is dropped when
// the focus has moved since its key (tui requirement "The details say how a
// waiting session is answered"; side-by-side requirement "The room question
// waits for no clock"). When the window does not answer, the next look says
// why.
func (m *Model) focusMoved() {
	sc, err := m.win.Screen()
	if err != nil {
		return
	}
	m.onScreen(sc)
	if m.sizing != nil && m.sizing.moves != sc.Moves {
		m.dropRoom()
	}
}

// onScreen keeps what the list shows of the window sc: the sessions on screen,
// and where alt-g goes from the list.
func (m *Model) onScreen(sc window.Screen) {
	c, _ := sc.AltG()
	m.columns, m.altG = sc.Columns, c.ID
}

// next waits for what the hub's connection tells next.
func (m Model) next() tea.Msg {
	msg, ok := <-m.msgs
	if !ok {
		return nil
	}
	return msg
}

// Update handles the hub's lists and states, keys, the terminal's size and
// what it reports about its colours. Nothing else redraws the screen; there
// is no timer (owner decision 5, issue #9, 2026-12-25).
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	next, cmd := m.handle(msg)
	next.dress()
	cmds := append(slices.Clip(next.waits), cmd)
	next.waits = nil
	if _, pressed := msg.(tea.KeyPressMsg); pressed && next.unanswered() {
		cmds = append(cmds, next.askColours)
	}
	return next, tea.Batch(cmds...)
}

// handle is Update without the waits for the agents it found (awaitAgent).
func (m Model) handle(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.setList(m.evs) // the size also changes when code opens or ends
		m.arrange()
		m.evenAgent()
	case tea.FocusMsg:
		m.blurred = false
	case tea.BlurMsg:
		m.blurred = true
	case tea.ColorProfileMsg:
		m.profile = msg.Profile
		m.paint()
	case tea.BackgroundColorMsg:
		m.light = !msg.IsDark()
		m.background = msg.Color
		m.paint()
	case paletteMsg:
		m.palette = bool(msg)
		m.paint()
	case clientsMsg:
		return m.clientsChanged()
	case uv.DarkColorSchemeEvent, uv.LightColorSchemeEvent: // tmux's answer to reportTheme
		return m, m.askColours
	case tea.KeyPressMsg:
		m.note = ""
		m.dropRoom() // the next key drops a ctrl-v that waits
		switch {
		case m.win != nil && key.Matches(msg, keys.swap): // tmux's in every other pane, which it was in the list too
			if err := m.win.FocusAgent(); err != nil {
				m.note = err.Error()
			}
		case m.win != nil && key.Matches(msg, keys.hide): // from another pane, whatever the list shows
			m = m.hide()
		case m.asking != nil:
			return m.answerKey(msg)
		case m.win != nil && key.Matches(msg, keys.waiting): // the folder question waits
			m = m.nextWaiting()
		case m.win != nil && key.Matches(msg, keys.undo):
			return m.undoKey()
		case m.folder != nil:
			return m.folderKey(msg)
		case m.help:
			return m.helpKey(msg)
		case key.Matches(msg, keys.quit):
			return m.quitKey()
		case key.Matches(msg, keys.help):
			m.openHelp()
		case m.win != nil && key.Matches(msg, keys.code): // also without a list
			m.focusCode()
		case m.win != nil && key.Matches(msg, keys.agent): // also without a list
			m = m.askFolder()
		case !m.hasList():
		case key.Matches(msg, keys.next):
			m.move(1)
		case key.Matches(msg, keys.prev):
			m.move(-1)
		case m.win != nil && key.Matches(msg, keys.open):
			m = m.open()
		case m.win != nil && key.Matches(msg, keys.beside):
			return m.besideKey()
		case m.win != nil && key.Matches(msg, keys.changes):
			return m.changesKey()
		}
	case tea.PasteMsg:
		if m.folder != nil {
			m = m.paste(msg)
		}
	case startMsg:
		m = m.start(msg)
	case listMsg:
		m.state = listing
		m.setList(msg.Sessions)
		m.arrange()
		return m, m.next
	case stateMsg:
		m.state = state(msg)
		m.setList(nil)
		m.arrange()
		return m, m.next
	case paneExitMsg:
		m.setList(m.evs)
		m.arrange()
		if m.win != nil && m.code {
			// The columns left share the width again (tui requirement "An
			// editor the user ends leaves its place").
			if err := m.win.FitList(m.listWidth()); err != nil {
				m.note = err.Error()
			}
		}
		return m, m.paneExit
	case focusMovedMsg:
		m.focusMoved()
		return m, m.focusMoves
	case agentExitMsg:
		m.agentExited(msg.pane)
	case needMsg:
		m = m.roomAnswered(msg)
	case answerMsg:
		if msg.q == m.asking && msg.err == nil {
			m.asking.answers[msg.socket] = msg.files
		}
	case readMsg:
		return m.read(msg)
	case pageMsg:
		m = m.pageShown(msg)
	case closedMsg:
		if msg.err != nil && !errors.Is(msg.err, context.Canceled) {
			m.note = msg.err.Error()
		}
	case endedMsg:
		return m.ended(msg)
	case agentEndedMsg:
		return m.agentEnded(msg)
	case errMsg:
		m.err = msg.err
		return m, tea.Quit
	}
	return m, nil
}

// hasList reports whether the screen shows sessions or open code.
func (m Model) hasList() bool { return len(m.rows) > 0 }

// move moves the selection by d rows, stopping at either end.
func (m *Model) move(d int) {
	m.sel = min(max(m.sel+d, 0), len(m.rows)-1)
	m.selID = m.rows[m.sel].id
}

// setList replaces the rows with evs and the open code and agents whose
// session evs does not list.
func (m *Model) setList(evs []feed.Event) {
	m.evs = evs
	gone := m.matchCode(evs)
	rows := make([]row, 0, len(evs)+len(gone))
	for _, ev := range evs {
		rows = append(rows, m.newRow(ev))
	}
	rows = append(rows, gone...)
	for i := range rows {
		rows[i].onScreen = slices.ContainsFunc(m.columns, func(c window.Column) bool { return c.ID == rows[i].id })
	}
	m.setRows(rows)
}

// setRows sorts rows and makes them the list's; the grey rows of open code
// and agents, needCode, come last, by name, because the order of the panes
// changes with each enter. The selection stays on its session; if that
// session left, it moves to the row now at the same position, or to the last
// row (requirement "The selection stays on its session"). Until the daemon
// has answered, a row counts as selected only once a key moved to it.
func (m *Model) setRows(rows []row) {
	// Stable, so sessions that tie stay in the hub's session_id order.
	slices.SortStableFunc(rows, func(a, b row) int {
		order := cmp.Or(cmp.Compare(a.need, b.need), a.started.Compare(b.started))
		if order == 0 && a.need == needCode {
			order = cmp.Or(cmp.Compare(a.name, b.name), cmp.Compare(a.id, b.id))
		}
		return order
	})
	m.rows = rows
	i := slices.IndexFunc(rows, func(r row) bool { return r.id == m.selID })
	found := i >= 0
	if !found {
		i = min(m.sel, len(rows)-1)
	}
	m.sel, m.selID = max(i, 0), ""
	if len(rows) > 0 && (found || m.state != starting) {
		m.selID = rows[m.sel].id
	}
}

// shortFolder is the folder cwd, cleaned, with ~ for the home folder.
func (m Model) shortFolder(cwd string) string {
	if m.home != "" && (cwd == m.home || strings.HasPrefix(cwd, m.home+"/")) {
		return markHome + Clean(strings.TrimPrefix(cwd, m.home))
	}
	return Clean(cwd)
}

// newRow cleans every string of ev that the screen shows.
func (m Model) newRow(ev feed.Event) row {
	r := row{
		id: ev.SessionID, name: Clean(ev.Name), status: Clean(ev.Status),
		folder: m.shortFolder(ev.CWD), branch: Clean(ev.Branch), need: need(ev.Status),
		cwd: ev.CWD, machine: ev.Machine,
	}
	if r.need != needExited {
		r.pid = ev.PID
	}
	if ev.Activity != nil {
		r.activity = ev.Activity.Action
		if ev.Activity.Target != "" {
			r.activity += " " + ev.Activity.Target
		}
		r.activity = Clean(r.activity)
		r.activityAt, r.running = ev.Activity.At, ev.Activity.Running
	}
	for _, f := range ev.StatusFacts {
		r.facts = append(r.facts, session.Fact{Text: Clean(f.Text), At: f.At})
	}
	if ev.StartedAt != nil {
		r.started = *ev.StartedAt
	}
	return r
}
