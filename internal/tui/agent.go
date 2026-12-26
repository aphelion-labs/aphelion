package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"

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
// its code and the focus on the agent, or, for a session without an agent
// of the window, its code as enter would, and says that it is answered in
// its own terminal. With no session waiting it says so and changes nothing
// else (requirements "alt-n goes to the next agent that waits" and "alt-n on
// a session started elsewhere says where it is answered"; design.md of
// change 10, D4).
func (m Model) nextWaiting() Model {
	n := len(m.rows)
	for d := 1; d <= n; d++ {
		i := (m.sel + d) % n
		r := m.rows[i]
		if r.need != needWaiting {
			continue
		}
		m.sel, m.selID, m.help = i, r.id, false
		if err := m.win.Whole(); err != nil {
			m.note = err.Error()
			return m
		}
		agents, err := m.win.Agents()
		if err != nil {
			m.note = err.Error()
			return m
		}
		for _, a := range agents {
			if a.ID != r.id {
				continue
			}
			if err := m.win.ShowAgent(r.id, m.listWidth()); err != nil {
				m.note = err.Error()
				return m
			}
			m.code = true
			return m
		}
		m = m.open()
		m.say(fmt.Sprintf(answeredElsewhere, r.name))
		return m
	}
	m.say(noneWaits)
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

// matchAgents brings the window's agents in line with evs, the hub's
// newest list: while its process runs, an agent's session, and its code's,
// is the session of this machine that has not ended and has its process;
// the selection goes with it (requirement "An agent is the session of its
// process"). It returns the ids of the sessions of the agents, whose code
// follows the agent and not the rules for open code, and the rows of those
// that evs does not list (requirement "A started agent keeps a row").
func (m *Model) matchAgents(evs []feed.Event, eds []window.Editor) (map[string]bool, []row) {
	agents, err := m.win.Agents()
	if err != nil {
		m.note = err.Error()
		return nil, nil
	}
	listed := make(map[string]bool, len(evs))
	for _, ev := range evs {
		listed[ev.SessionID] = true
	}
	ids := make(map[string]bool, len(agents))
	var rows []row
	for _, a := range agents {
		if a.Dead && !slices.ContainsFunc(eds, func(e window.Editor) bool { return e.ID == a.ID }) {
			// The Neovim above the ended agent has ended: the agent's pane
			// goes, and its row with it (requirement "An agent that ended
			// keeps its last screen", scenario "Put away").
			if err := m.win.PutAway(a); err != nil {
				m.note = err.Error()
			}
			continue
		}
		ses := a.Session
		if ev, ok := m.agentSession(a, evs); ok {
			ses = window.Session{ID: ev.SessionID, Name: Clean(ev.Name), Folder: a.Folder}
		}
		if ses != a.Session {
			if err := m.assignAgent(a, ses, eds); err != nil {
				m.note = err.Error()
				ses = a.Session
			}
		}
		ids[ses.ID] = true
		if !listed[ses.ID] {
			rows = append(rows, m.agentRow(ses, a.Dead))
		}
	}
	return ids, rows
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

// assignAgent gives the agent a, and the code above it in eds, which shares
// its session, to the session ses, and moves the selection with them.
func (m *Model) assignAgent(a window.Agent, ses window.Session, eds []window.Editor) error {
	if err := m.win.AssignAgent(a, ses); err != nil {
		return err
	}
	for i, e := range eds {
		if e.ID != a.ID {
			continue
		}
		code := ses
		code.Folder = e.Folder
		if err := m.win.Assign(e, code); err != nil {
			return err
		}
		eds[i].Session = code
	}
	if m.selID == a.ID {
		m.selID = ses.ID
	}
	return nil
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
