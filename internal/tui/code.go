package tui

import (
	"slices"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/session"
	"github.com/aphelion-labs/aphelion/internal/window"
)

// statusCode stands in place of a status in the row of open code whose
// session the hub does not list: the hub says nothing about it, so no status
// is made up (requirement "The row of open code makes up no status"; ADR
// 0008; draft ADR 0024).
const statusCode = "code open"

// Why a row reads statusCode, in its details, while a daemon serves the hub.
// Without one, the text of the screen without a list says why (bodies).
const (
	noLongerListed = "The daemon no longer lists this session."
	noSession      = "The daemon lists no session for this." // its id is the window's own (window.OwnID)
	notAnswered    = "The daemon has not answered yet."
)

// matchCode brings the window's open code and agents in line with evs, the
// hub's newest list, and returns the grey rows of those whose session evs
// does not list. Code whose session is gone goes to the
// session that took over its process, and the selection goes with it; code
// of a session with a new name or process learns it (requirements "Open code
// keeps a row", "Open code follows its process to a new session" and "The
// code's title names its session"). Code with an agent of the window
// follows the agent (matchAgents).
func (m *Model) matchCode(evs []feed.Event) []row {
	if m.win == nil {
		return nil
	}
	m.bars = nil
	m.onScreen(window.Screen{})
	// The agents first: code read after an agent had ended still ran then
	// (matchAgents).
	agents, err := m.win.Agents()
	if err != nil {
		m.note = err.Error()
		return nil
	}
	eds, err := m.win.Editors()
	if err != nil {
		m.note = err.Error()
		return nil
	}
	withAgent, rows := m.matchAgents(evs, agents, eds)
	byID := make(map[string]feed.Event, len(evs))
	for _, ev := range evs {
		byID[ev.SessionID] = ev
	}
	for i, e := range eds {
		if withAgent[e.ID] {
			continue
		}
		ev, ok := byID[e.ID]
		if !ok || ev.Status == session.StatusExited {
			if next, found := m.successor(e, eds, evs); found {
				if m.selID == e.ID {
					m.selID = next.SessionID
				}
				ev, ok = next, true
			}
		}
		if !ok {
			rows = append(rows, m.codeRow(e))
			continue
		}
		ses := window.Session{ID: ev.SessionID, Name: Clean(ev.Name), Folder: e.Folder, AgentPID: ev.PID}
		if ev.Status == session.StatusExited {
			// The code keeps the name, but not the process: it ended with
			// the session, since no successor came in the same list, and
			// its number can go to another.
			ses = e.Session
			ses.AgentPID = 0
		}
		if ses == e.Session {
			continue
		}
		if err := m.win.Assign(e, ses); err != nil {
			m.note = err.Error()
			continue
		}
		eds[i].Session = ses
	}
	for _, e := range eds {
		m.bars = append(m.bars, paneBar{pane: e.Pane, name: Clean(e.Name), folder: m.shortFolder(e.Folder)})
	}
	// Read after the panes were given their sessions, as after /clear.
	sc, err := m.win.Screen()
	if err != nil {
		m.note = err.Error()
		return rows
	}
	m.onScreen(sc)
	if err := m.win.Tidy(sc); err != nil {
		m.note = err.Error()
	}
	return rows
}

// successor returns the listed session that the process of e's session now
// runs, as after /clear in Claude Code: a session of this machine that has
// not ended, with the same process and the folder of the code. With any
// doubt there is none, so that two sessions never share a Neovim: when more
// than one session matches, when that session has code of its own, or when
// other code had the same process and folder (requirement "Two sessions
// never share a Neovim").
func (m *Model) successor(e window.Editor, eds []window.Editor, evs []feed.Event) (feed.Event, bool) {
	var next []feed.Event
	for _, ev := range evs {
		if e.AgentPID != 0 && ev.PID == e.AgentPID && ev.CWD == e.Folder && ev.Machine == m.host && ev.Status != session.StatusExited {
			next = append(next, ev)
		}
	}
	if len(next) != 1 {
		return feed.Event{}, false
	}
	return next[0], !slices.ContainsFunc(eds, func(o window.Editor) bool {
		return o.Pane != e.Pane && (o.ID == next[0].SessionID || o.AgentPID == e.AgentPID && o.Folder == e.Folder)
	})
}

// codeRow is the row of open code whose session the hub does not list, with
// the name the session had.
func (m Model) codeRow(e window.Editor) row {
	return row{
		id: e.ID, name: Clean(e.Name), status: statusCode, need: needCode,
		folder: m.shortFolder(e.Folder), cwd: e.Folder, machine: m.host,
	}
}

// whyUnlisted says in the details of such a row why it has no status, w
// cells wide, after an empty line, with which each of bodies starts.
func (m Model) whyUnlisted(w int) []string {
	why := noLongerListed
	if window.OwnID(m.rows[m.sel].id) {
		why = noSession
	}
	switch m.state {
	case hubOff, noDaemon, stopped:
		return m.body(w)
	case starting:
		why = notAnswered
	}
	return append([]string{""}, wrap(why, w, "", "")...)
}

// has says whether a Neovim of the window holds the code of session id, and
// whether an agent of the window, running or ended, belongs to it.
func (m Model) has(id string) (code, agent bool, err error) {
	eds, err := m.win.Editors()
	if err != nil {
		return false, false, err
	}
	agents, err := m.win.Agents()
	return editorOf(eds, id) >= 0, hasAgent(agents, id), err
}
