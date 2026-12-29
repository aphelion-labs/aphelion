package tui

import (
	"errors"
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/aphelion-labs/aphelion/internal/window"
)

// nothingBack is what alt-z says in place of the key line when no step is
// left that it can undo (side-by-side requirement "alt-z undoes the latest
// alt-n or alt-x", scenario "Nothing to bring back").
const nothingBack = "Nothing to bring back."

// hide answers alt-x, which tmux hands to the list from the pane to hide
// (side-by-side requirement "alt-x hides the area with the focus").
func (m Model) hide() Model {
	if err := m.win.Hide(m.listWidth()); err != nil {
		m.note = err.Error()
		return m
	}
	m.setList(m.evs)
	return m
}

// undoKey answers alt-z: it brings back the whole window, as alt-n does, and
// undoes the latest step that can be undone exactly; one that brings back a
// column beside others first asks for room as ctrl-v does, and without room
// keeps the step (side-by-side requirements "alt-z undoes the latest alt-n
// or alt-x", "alt-z brings back what alt-x hid in its place" and "alt-z
// skips what it cannot bring back exactly"; design.md of change 81, OD 9 and
// OD 10).
func (m Model) undoKey() (Model, tea.Cmd) {
	m.help, m.helpZoomed = false, false
	if err := m.win.Whole(); err != nil {
		m.note = err.Error()
		return m, nil
	}
	u, ok, err := m.win.NextStep(m.exited)
	switch {
	case err != nil:
		m.note = err.Error()
		return m, nil
	case !ok:
		m.say(nothingBack)
		return m, nil
	case !u.Adds:
		return m.undo(u), nil
	}
	sc, err := m.win.Screen()
	if err != nil {
		m.note = err.Error()
		return m, nil
	}
	return m.askRoom(&roomAsk{undo: &u}, sc, func(e window.Editor) bool { return e.Pane == u.Before.Code })
}

// undo undoes u.
func (m Model) undo(u window.Undone) Model {
	switch err := m.win.Undo(u, m.listWidth()); {
	case errors.Is(err, window.ErrStale):
		m.say(nothingBack)
	case err != nil:
		m.note = err.Error()
	default:
		m.code = true
		m.setList(m.evs)
	}
	return m
}

// exited says whether the hub lists the session id as exited, so that alt-z
// skips a step that would bring back what belongs to it.
func (m Model) exited(id string) bool {
	i := slices.IndexFunc(m.rows, func(r row) bool { return r.id == id })
	return i >= 0 && m.rows[i].need == needExited
}
