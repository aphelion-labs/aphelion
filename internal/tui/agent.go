package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/session"
	"github.com/aphelion-labs/aphelion/internal/window"
)

// What the row of an agent of the window reads in place of a status while
// the hub does not list its session: the window knows only whether its
// process runs, so no status is made up (requirement "A started agent keeps
// a row"; ADR 0008; draft ADR 0037).
const (
	statusAgentOpen  = "agent open"
	statusAgentEnded = "agent ended"
)

// startAgentFailed is the note when the window cannot start the agent.
const startAgentFailed = "Cannot start the agent in %s: %v"

// start starts the agent's program in the folder that enter in the folder
// question checked, below a new Neovim there, and shows both (requirement
// "One key asks for a folder and starts an agent there"). Until the hub
// lists its session, the agent's name is the last element of its folder
// (requirement "The agent's title names its session"). Only the adapter's
// arguments go on its command line (D7). When the agent of the session on
// which a was pressed has ended and the folder is that agent's, the new
// agent takes its place, below the same Neovim (requirement "An ended agent
// is started again in its place"; OD 8).
func (m Model) start(s startMsg) Model {
	ses := window.Session{Name: Clean(filepath.Base(s.dir)), Folder: s.dir}
	argv := append([]string{s.program}, m.agentArgs...)
	a, again := m.endedAgent(s)
	listW := m.widthWith(m.agentRow(ses, false), a.ID)
	var err error
	if again {
		err = m.win.RestartAgent(a, ses, argv, listW)
	} else {
		err = m.win.StartAgent(ses, argv, listW)
	}
	if err != nil {
		m.note = fmt.Sprintf(startAgentFailed, m.shortFolder(s.dir), err)
		return m
	}
	m.code = true
	m.setList(m.evs) // its row
	return m
}

// widthWith is the list's width once it has the row added, in place of the
// grey row of the session instead, when that has one: an agent and its
// Neovim start in panes that have their size, so the width counts the
// agent's row before the window has the agent (design.md of change 10, D2).
func (m Model) widthWith(added row, instead string) int {
	rows := slices.DeleteFunc(slices.Clone(m.rows), func(r row) bool { return r.need == needCode && r.id == instead })
	m.setRows(append(rows, added))
	return m.listWidth()
}

// endedAgent returns the ended agent of the session on which a was pressed
// for s, when s starts in its folder: the same folder on disk, also when
// one of the two names it through a symbolic link, as the folder of a
// session that the agent reports can (design.md of change 10, D1).
func (m Model) endedAgent(s startMsg) (window.Agent, bool) {
	if s.of == "" {
		return window.Agent{}, false
	}
	agents, err := m.win.Agents()
	if err != nil {
		return window.Agent{}, false
	}
	for _, a := range agents {
		if a.ID == s.of && a.Dead && sameFolder(a.Folder, s.dir) {
			return a, true
		}
	}
	return window.Agent{}, false
}

// sameFolder says whether a and b name the same folder on disk.
func sameFolder(a, b string) bool {
	fa, err := os.Stat(a)
	if err != nil {
		return false
	}
	fb, err := os.Stat(b)
	return err == nil && os.SameFile(fa, fb)
}

// What alt-n says in place of the key line (requirement "alt-n on a session
// started elsewhere says where it is answered").
const (
	noneWaits         = "No session waits."
	answeredElsewhere = "%s is answered in its own terminal."
)

// nextWaiting answers alt-n: it selects the next session whose status
// begins with waiting, in the list's order after the selected one, wrapping
// round, closes the key help, as the keyboard map draws it, brings back the
// whole window, and shows that session's agent with
// its code and the focus on the agent, or, for a session whose process is
// no agent of the window, its code as enter would, and says that it is
// answered in its own terminal, also when the window still has the ended
// agent that ran the session before. With no session waiting it says so and
// changes nothing else (requirements "alt-n goes to the next agent that
// waits", "alt-n on a session started elsewhere says where it is answered"
// and "A session that another process runs is not the agent's"; design.md
// of change 10, D4 and D10). What it changed, in the place of the session
// used last, is a step for alt-z (side-by-side requirements "alt-n replaces
// the session used last" and "alt-z goes back to what was there before
// alt-n").
func (m Model) nextWaiting() Model {
	before, err := m.win.Screen()
	if err != nil {
		m.note = err.Error()
		return m
	}
	m = m.toWaiting()
	if err := m.win.RecordJump(before); err != nil {
		m.note = err.Error()
	}
	return m
}

// toWaiting is nextWaiting without the step.
func (m Model) toWaiting() Model {
	n := len(m.rows)
	for d := 1; d <= n; d++ {
		i := (m.sel + d) % n
		r := m.rows[i]
		if r.need != needWaiting {
			continue
		}
		m.sel, m.selID, m.help, m.helpZoomed = i, r.id, false, false
		if err := m.win.Whole(); err != nil {
			m.note = err.Error()
			return m
		}
		agents, err := m.win.Agents()
		if err != nil {
			m.note = err.Error()
			return m
		}
		if slices.ContainsFunc(agents, func(a window.Agent) bool { return a.ID == r.id && r.machine == m.host && r.pid == a.Pid }) {
			return m.showAgent(r.id)
		}
		m = m.open()
		m.say(fmt.Sprintf(answeredElsewhere, r.name))
		return m
	}
	m.say(noneWaits)
	return m
}

// showAgent shows the agent of the session id, below its code while its
// Neovim runs, and moves the focus to the agent.
func (m Model) showAgent(id string) Model {
	if err := m.win.ShowAgent(id, m.listWidth()); err != nil {
		m.note = err.Error()
		return m
	}
	m.code = true
	m.setList(m.evs) // another agent is beside the list (matchAgents)
	return m
}

// say shows text in place of the key line until the next key.
func (m *Model) say(text string) {
	if err := m.win.Say(text); err != nil {
		m.note = err.Error()
	}
}

// evenAgent shares the height of the code and the agent beside the list
// evenly, as the window's size changes (requirement "The agent stands below
// its code").
func (m *Model) evenAgent() {
	if m.win == nil || !m.code {
		return
	}
	if err := m.win.EvenAgent(); err != nil {
		m.note = err.Error()
	}
}

// agentExitMsg says that the process of the agent in pane has ended.
type agentExitMsg struct{ pane string }

// awaitAgent makes the list wait for the end of the running agent a, unless
// it does so already, so that its row says at once that it ended, with no
// daemon and no key press (requirement "A started agent keeps a row"). The
// wait starts when Update returns.
func (m *Model) awaitAgent(a window.Agent) {
	if slices.Contains(m.awaited, a.Pane) {
		return
	}
	m.awaited = append(slices.Clip(m.awaited), a.Pane)
	win := m.win
	m.waits = append(slices.Clip(m.waits), func() tea.Msg {
		if win.AwaitAgent(a) != nil {
			return nil
		}
		return agentExitMsg{a.Pane}
	})
}

// agentExited notes that the process of the agent in pane has ended. A quit
// question that is shown no longer names it, because it names the agents
// that run (requirement "Quitting asks and closes everything").
func (m *Model) agentExited(pane string) {
	m.awaited = slices.DeleteFunc(slices.Clone(m.awaited), func(p string) bool { return p == pane })
	if m.asking != nil && !m.closing {
		m.asking.agents = slices.DeleteFunc(m.asking.agents, func(a window.Agent) bool { return a.Pane == pane })
	}
	m.setList(m.evs)
	m.arrange()
}

// matchAgents brings agents, the window's agents, and the code above them in
// eds in line with evs, the hub's newest list (sessionFor), and puts away
// each ended agent whose Neovim has ended after it. It returns the ids of
// the sessions of the agents, whose code follows the agent and not the rules
// for open code, and the rows of those that evs does not list (requirement
// "A started agent keeps a row").
func (m *Model) matchAgents(evs []feed.Event, agents []window.Agent, eds []window.Editor) (map[string]bool, []row) {
	listed := make(map[string]feed.Event, len(evs))
	for _, ev := range evs {
		listed[ev.SessionID] = ev
	}
	ids := make(map[string]bool, len(agents))
	before := slices.Clone(eds) // whose code each was before any of it moves
	was, selected := m.belowCode, m.selID
	m.belowCode, m.mine, m.shown = nil, map[string]bool{}, ""
	var rows []row
	for _, a := range agents {
		code := editorOf(before, a.ID)
		switch {
		case !a.Dead:
			m.awaitAgent(a)
		case code >= 0:
			m.belowCode = append(m.belowCode, a.Pane)
		case slices.Contains(was, a.Pane):
			// The Neovim above the ended agent has ended after it: the agent's
			// pane goes, and its row with it. Without that Neovim when the agent
			// ended, or with any doubt, its last screen stays (requirement "An
			// agent that ended keeps its last screen"; design.md of change 10,
			// D10).
			if err := m.win.PutAway(a); err != nil {
				m.note = err.Error()
			}
			continue
		}
		ses := m.sessionFor(a, evs, agents, listed)
		if ses != a.Session {
			err := m.win.AssignAgent(a, ses)
			if err == nil && code >= 0 {
				err = m.giveCode(&eds[code], ses)
			}
			if other := editorOf(before, ses.ID); err == nil && code >= 0 && other >= 0 && ses.ID != a.ID && !hasAgent(agents, ses.ID) {
				// The session has code of its own, which then keeps a row of its
				// own (requirement "The code of a session that an agent takes over
				// keeps a row").
				err = m.giveCode(&eds[other], before[other].InPane(before[other].Pane))
			}
			if err != nil {
				m.note = err.Error()
				ses = a.Session
			}
			if selected == a.ID && !window.OwnID(ses.ID) {
				m.selID = ses.ID
			}
		}
		ids[ses.ID] = true
		if !a.Dead {
			m.mine[ses.ID] = true
			if a.Shown {
				m.shown = ses.ID
			}
		}
		b := paneBar{pane: a.Pane, agent: true, ended: a.Dead, name: Clean(ses.Name), folder: m.shortFolder(ses.Folder)}
		if ev, ok := listed[ses.ID]; ok {
			b.state = barState(ev.Status)
		} else {
			rows = append(rows, m.agentRow(ses, a.Dead))
		}
		m.bars = append(m.bars, b)
	}
	return ids, rows
}

// editorOf is the place in eds of the code of session id, or -1.
func editorOf(eds []window.Editor, id string) int {
	return slices.IndexFunc(eds, func(e window.Editor) bool { return e.ID == id })
}

// hasAgent says whether one of agents has the session id.
func hasAgent(agents []window.Agent, id string) bool {
	return slices.ContainsFunc(agents, func(a window.Agent) bool { return a.ID == id })
}

// giveCode gives the code e to the session ses. The code keeps its folder,
// and no process, because it follows the agent above which it stands.
func (m *Model) giveCode(e *window.Editor, ses window.Session) error {
	ses.Folder, ses.AgentPID = e.Folder, 0
	if err := m.win.Assign(*e, ses); err != nil {
		return err
	}
	e.Session = ses
	return nil
}

// sessionFor is the session that the agent a, and its code with it, has once
// the hub sent evs, listed by session id: that of its process while it runs
// (requirement "An agent is the session of its process"), and else the one
// it had, with the name it has now. When another process runs that one, a
// running agent has none that the hub lists, and an ended one only when that
// process is another agent of the window, which then has the session
// (requirement "A session that another process runs is not the agent's";
// design.md of change 10, D10).
func (m Model) sessionFor(a window.Agent, evs []feed.Event, agents []window.Agent, listed map[string]feed.Event) window.Session {
	if ev, ok := m.agentSession(a, evs); ok {
		return window.Session{ID: ev.SessionID, Name: Clean(ev.Name), Folder: a.Folder}
	}
	ev, ok := listed[a.ID]
	if !ok || ev.Status == session.StatusExited {
		return a.Session
	}
	runs := func(b window.Agent) bool { return ev.Machine == m.host && ev.PID == b.Pid && !b.Dead }
	elsewhere := ev.Machine != m.host || ev.PID != 0 && ev.PID != a.Pid
	if !a.Dead && elsewhere || a.Dead && slices.ContainsFunc(agents, runs) {
		return a.InPane(a.Pane)
	}
	ses := a.Session
	ses.Name = Clean(ev.Name)
	return ses
}

// agentSession returns the session that the running agent a's process runs:
// the one session of this machine that has not ended and has its process.
// After the process has ended, its number can go to another, so an ended
// agent has none. The folder is not compared, because one typed through a
// symbolic link differs from the one the agent reports (design.md of change
// 10, D1).
func (m Model) agentSession(a window.Agent, evs []feed.Event) (feed.Event, bool) {
	if a.Dead || a.Pid == 0 {
		return feed.Event{}, false
	}
	var found []feed.Event
	for _, ev := range evs {
		if ev.PID == a.Pid && ev.Machine == m.host && ev.Status != session.StatusExited {
			found = append(found, ev)
		}
	}
	if len(found) != 1 {
		return feed.Event{}, false
	}
	return found[0], true
}

// agentRow is the row of an agent of the window whose session the hub does
// not list, with its code: one grey row after every session, with the name
// its session had, or the last element of its folder (requirement "A
// started agent keeps a row").
func (m Model) agentRow(ses window.Session, dead bool) row {
	status := statusAgentOpen
	if dead {
		status = statusAgentEnded
	}
	return row{
		id: ses.ID, name: Clean(ses.Name), status: status, need: needCode,
		folder: m.shortFolder(ses.Folder), cwd: ses.Folder, machine: m.host,
	}
}
