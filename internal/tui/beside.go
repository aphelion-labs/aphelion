package tui

import (
	"context"
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/aphelion-labs/aphelion/internal/window"
)

// What the window says about ctrl-v in place of the key line: while it waits
// for Neovims to say how many columns they need, and when one more session
// does not fit (side-by-side requirements "Without room nothing on screen
// changes" and "The room question waits for no clock").
const (
	waitsText    = "Waiting for the Neovim of %s to say how many columns it needs…"
	noRoomText   = "No room for one more: the narrowest would get %d columns, and Neovim needs %d."
	noNeovimText = "No room for one more: no Neovim on screen can say how many columns it needs."
)

// roomAsk is a ctrl-v, or an alt-z that brings back a column, that waits for
// the Neovims that would be on screen to say how many columns each needs
// (design.md of change 81, D 2). It waits with no clock: the next key and a
// move of the focus drop it (dropRoom), and an answer to an ask that was
// dropped changes nothing (OD 2).
type roomAsk struct {
	ses   window.Session
	alone bool           // its code cannot open, so its agent is shown alone (openWhat)
	undo  *window.Undone // the step of alt-z, or nil for ctrl-v
	own   string         // the pane of the new column's own Neovim out of sight, or ""
	focus string         // the pane with the focus when the key came
	list  bool           // whether that was the list's
	// waiting are the names of the sessions of the Neovims that have not
	// answered, by pane, and needs what each that answered needs.
	waiting map[string]string
	needs   map[string]int
	cancel  context.CancelFunc
}

// needMsg is what the Neovim in pane answered to ask.
type needMsg struct {
	ask  *roomAsk
	pane string
	need int
	err  error
}

// besideKey answers ctrl-v: it brings back the whole window, as alt-z does,
// also when nothing else will change; with no session on screen, or for a
// session on screen, it does what enter does; else it asks the Neovims that
// would then be on screen how many columns they need, after the checks of
// enter (side-by-side requirements "ctrl-v opens a session beside the one used
// last", "ctrl-v starts what enter would start" and "A session on screen is
// never shown twice"). ctrl-v is no step for alt-z.
func (m Model) besideKey() (Model, tea.Cmd) {
	if err := m.win.Whole(); err != nil {
		m.note = err.Error()
		return m, nil
	}
	sc, err := m.win.Screen()
	if err != nil {
		m.note = err.Error()
		return m, nil
	}
	r := m.rows[m.sel]
	if len(sc.Columns) == 0 || sc.On(r.id) >= 0 {
		return m.open(), nil
	}
	ok, alone := m.openWhat(r)
	if !ok {
		return m, nil
	}
	ses := window.Session{ID: r.id, Name: r.name, Folder: r.cwd, AgentPID: r.pid}
	return m.askRoom(&roomAsk{ses: ses, alone: alone}, sc, func(e window.Editor) bool { return !alone && e.ID == ses.ID })
}

// askRoom asks each Neovim that would be on screen with the new column of
// ask how many columns it needs: those of the sessions on screen and the new
// column's own, the one out of sight for which own holds. With none to ask,
// nothing fits (side-by-side requirement "A column without a Neovim to ask
// needs what the others need"; OD 1).
func (m Model) askRoom(ask *roomAsk, sc window.Screen, own func(window.Editor) bool) (Model, tea.Cmd) {
	eds, err := m.win.Editors()
	if err != nil {
		m.note = err.Error()
		return m, nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	ask.focus, ask.list, ask.waiting, ask.needs, ask.cancel = sc.Focus, sc.Focus == sc.List, map[string]string{}, map[string]int{}, cancel
	var cmds []tea.Cmd
	win := m.win
	for _, e := range eds {
		shown := slices.ContainsFunc(sc.Columns, func(c window.Column) bool { return c.Code == e.Pane })
		if !shown && !own(e) {
			continue
		}
		if !shown {
			ask.own = e.Pane
		}
		ask.waiting[e.Pane] = Clean(e.Name)
		cmds = append(cmds, func() tea.Msg {
			n, err := win.Need(ctx, e)
			return needMsg{ask: ask, pane: e.Pane, need: n, err: err}
		})
	}
	if cmds == nil {
		cancel()
		m.say(noNeovimText)
		return m, nil
	}
	m.sizing = ask
	return m, tea.Batch(cmds...)
}

// dropRoom drops the ctrl-v that waits for Neovims, so that an answer that
// comes after changes nothing (side-by-side requirement "The room question
// waits for no clock").
func (m *Model) dropRoom() {
	if m.sizing != nil {
		m.sizing.cancel()
		m.sizing = nil
	}
}

// listFocus drops the ctrl-v or alt-z that waits when the list got the focus
// (true) or lost it (false) since the key came: tmux tells the list so after
// the keys, so an alt-z typed in the code right after a key that moved the
// focus there is not dropped by the list's losing it before.
func (m *Model) listFocus(got bool) {
	if m.sizing != nil && m.sizing.list != got {
		m.dropRoom()
	}
}

// roomAnswered takes a Neovim's answer. Once every Neovim asked has
// answered, it shows the session beside the session used last, or undoes
// the step of alt-z, when each column would then be at least as wide as its
// Neovim needs, a column without a Neovim that answered needing the most
// that one needs, and else says so and changes nothing, so that alt-z keeps
// its step (side-by-side requirements "One more session fits when each
// Neovim keeps its need", "Without room nothing on screen changes" and
// "alt-z brings back what alt-x hid in its place"). A Neovim that cannot
// answer, as one that has ended, is a column without one. While the user is
// elsewhere than where the key came from it changes nothing, so that no key
// typed there ends in another area; a question or the key help opened since
// is a key of the list, which has dropped ask.
func (m Model) roomAnswered(msg needMsg) Model {
	ask := msg.ask
	if ask != m.sizing {
		return m
	}
	delete(ask.waiting, msg.pane)
	if msg.err == nil {
		ask.needs[msg.pane] = msg.need
	}
	if len(ask.waiting) > 0 {
		return m
	}
	m.dropRoom()
	sc, err := m.win.Screen()
	if err != nil {
		m.note = err.Error()
		return m
	}
	if sc.Focus != ask.focus {
		return m
	}
	if len(ask.needs) == 0 {
		m.say(noNeovimText)
		return m
	}
	most := 0
	for _, n := range ask.needs {
		most = max(most, n)
	}
	at := sc.Last + 1
	if ask.undo != nil {
		at = min(ask.undo.Col, len(sc.Columns))
	}
	cols := slices.Insert(slices.Clone(sc.Columns), at, window.Column{Code: ask.own})
	ws := window.Widths(sc.Width, m.listWidth(), len(cols))
	for i, c := range cols {
		need, ok := ask.needs[c.Code]
		if !ok || c.Code == "" {
			need = most
		}
		if ws[i] < need {
			m.say(fmt.Sprintf(noRoomText, slices.Min(ws), most))
			return m
		}
	}
	switch {
	case ask.undo != nil:
		return m.undo(*ask.undo)
	case ask.alone:
		err = m.win.ShowAgentBeside(ask.ses.ID, m.listWidth())
	default:
		err = m.win.ShowCodeBeside(ask.ses, m.listWidth())
	}
	if err != nil {
		m.note = fmt.Sprintf("Cannot open the code of %s: %v", ask.ses.Name, err)
		return m
	}
	m.code = true
	m.setList(m.evs)
	return m
}

// roomKeys is what the key line says in place of the list's keys while a
// ctrl-v waits: whose Neovims it waits for, in the order of their names.
func (m Model) roomKeys() []window.Item {
	names := make([]string, 0, len(m.sizing.waiting))
	for _, n := range m.sizing.waiting {
		names = append(names, window.Literal(n))
	}
	slices.Sort(names)
	return []window.Item{{Does: fmt.Sprintf(waitsText, strings.Join(names, ", "))}}
}
