package tui

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	tea "charm.land/bubbletea/v2"

	"github.com/aphelion-labs/aphelion/internal/changes"
	"github.com/aphelion-labs/aphelion/internal/session"
	"github.com/aphelion-labs/aphelion/internal/window"
)

// What the list says about d: while it reads a session's changes, when it
// has read them but the user was elsewhere (Model.elsewhere), when the
// session runs on another machine or has no folder, when there is no page,
// and when the page cannot be shown (changes requirements "A slow git
// leaves the window usable" and "d says why it shows no page").
const (
	readingText      = "Reading the changes of %s…"
	readText         = "The changes of %s are read: d shows them."
	changesElsewhere = "%s runs on %s, so its folder is not on this machine."
	changesNoFolder  = "%s has no folder."
	noPageText       = "%s: %s"
	pageFailed       = "Cannot show the changes of %s: %v"
)

// The page's line that names the sessions in its folder (changes requirement
// "The page of several sessions' folder says so"; OD 11).
const (
	workersOne  = "The changes in %s, where %s works"
	workersMany = "The changes in %s, where %s and %s work"
)

// reads are the readings of changes that d started and whose page the window
// has not shown yet, by session, shared by every copy of the Model. Each
// reading, and each page it closes, ends when all ends (design.md of change
// 80, D 1 and OD 6).
type reads struct {
	all  context.Context
	stop context.CancelFunc
	runs map[string]*reading
	// busy counts the readings and the calls to a Neovim that have not
	// returned; ended, under mu, says that end has run.
	busy  sync.WaitGroup
	mu    sync.Mutex
	ended bool
}

// reading is one reading of a session's changes.
type reading struct {
	ses    window.Session
	ctx    context.Context
	cancel context.CancelFunc
	// back is what the reading found while the user was elsewhere, until d
	// shows it.
	back *readMsg
}

// readMsg is what the reading run found: its page, or why there is none.
type readMsg struct {
	run  *reading
	page *changes.Page
	err  error
}

// pageMsg says that the page of run was shown, or why not.
type pageMsg struct {
	run *reading
	err error
}

// closedMsg says that a page closed, or why not.
type closedMsg struct{ err error }

// readings are m's readings, made the first time they are needed.
func (m *Model) readings() *reads {
	if m.reads == nil {
		r := &reads{runs: map[string]*reading{}}
		r.all, r.stop = context.WithCancel(context.Background())
		m.reads = r
	}
	return m.reads
}

// end ends every reading and every call to a Neovim of d, and with wait
// returns once each has returned, so that no git of d still runs (changes
// requirement "A slow git leaves the window usable", scenario "Quitting
// while git reads").
func (r *reads) end(wait bool) {
	if r == nil {
		return
	}
	r.mu.Lock()
	r.ended = true
	r.mu.Unlock()
	r.stop()
	if wait {
		r.busy.Wait()
	}
}

// background runs do in the background, counted in busy from when it
// starts, so that a command that Bubble Tea never runs, as at quitting, is
// not waited for; once end has run, do does not run.
func (r *reads) background(do func() tea.Msg) tea.Cmd {
	return func() tea.Msg {
		r.mu.Lock()
		if r.ended {
			r.mu.Unlock()
			return nil
		}
		r.busy.Add(1)
		r.mu.Unlock()
		defer r.busy.Done()
		return do()
	}
}

// changesKey answers d: it shows what a reading of the selected session
// found while the user was elsewhere, or starts reading its changes in the
// background, after it ended the reading of the same session that has not
// come back (OD 6). A session of another machine, or one without a
// folder, gets a message, and nothing starts (changes requirements "d
// shows what changed in a session's folder", "d works on every row with a
// folder" and "d says why it shows no page").
func (m Model) changesKey() (Model, tea.Cmd) {
	r := m.rows[m.sel]
	switch {
	case r.machine != m.host:
		m.note = fmt.Sprintf(changesElsewhere, r.name, Clean(r.machine))
		return m, nil
	case r.cwd == "":
		m.note = fmt.Sprintf(changesNoFolder, r.name)
		return m, nil
	}
	rs := m.readings()
	if old := rs.runs[r.id]; old != nil {
		if old.back != nil {
			return m.read(*old.back)
		}
		old.cancel()
	}
	run := &reading{ses: window.Session{ID: r.id, Name: r.name, Folder: r.cwd, AgentPID: r.pid}}
	run.ctx, run.cancel = context.WithCancel(rs.all)
	rs.runs[r.id] = run
	read := m.readChanges
	if read == nil {
		read = changes.Read
	}
	return m, rs.background(func() tea.Msg {
		page, err := read(run.ctx, run.ses.Folder)
		return readMsg{run: run, page: page, err: err}
	})
}

// elsewhere says whether the user is somewhere that the page must not take
// the focus from: in a question, in the key help, or in another area of the
// window than the list, as the window says now.
func (m Model) elsewhere() bool {
	if m.hasQuestion() || m.help {
		return true
	}
	active, err := m.win.ListActive()
	return err == nil && !active // the calls that follow report an error
}

// current says whether run is the reading of its session that d started
// last and whose page the window has not shown yet.
func (m Model) current(run *reading) bool {
	return m.reads != nil && m.reads.runs[run.ses.ID] == run
}

// done forgets run.
func (m Model) done(run *reading) {
	delete(m.reads.runs, run.ses.ID)
	run.cancel()
}

// read takes what a reading found. With a page, it shows the session's code
// beside the list, starting its Neovim when none runs, as enter does, and
// sends the page to it; without one, it says why and closes a page that the
// session's Neovim shows (changes requirements "d shows what changed in a
// session's folder", "d says why it shows no page" and "No page shows
// changes that are gone"). While the user is elsewhere it changes nothing
// in the window and keeps what it found for the next d, so that no key typed
// there ends in Neovim, and no focus moves without a key of the user's
// (changes requirement "The page never takes the focus from where the user
// is"). While the list quits, nothing is shown.
func (m Model) read(msg readMsg) (Model, tea.Cmd) {
	run := msg.run
	if !m.current(run) {
		return m, nil // ended by d again
	}
	if m.closing {
		m.done(run)
		return m, nil
	}
	run.back = nil
	if m.elsewhere() {
		run.back = &msg
		return m, nil
	}
	var no *changes.NoPage
	switch {
	case errors.As(msg.err, &no):
		m.done(run)
		m.note = fmt.Sprintf(noPageText, run.ses.Name, Clean(no.Text))
		return m, m.closePage(run.ses.ID)
	case msg.err != nil:
		m.done(run)
		m.note = fmt.Sprintf(pageFailed, run.ses.Name, Clean(msg.err.Error()))
		return m, nil
	}
	if err := m.win.ShowCode(run.ses, m.listWidth()); err != nil {
		m.done(run)
		m.note = fmt.Sprintf(pageFailed, run.ses.Name, err)
		return m, nil
	}
	m.code = true
	m.setList(m.evs)
	eds, err := m.win.Editors()
	i := editorOf(eds, run.ses.ID)
	if err != nil || i < 0 {
		m.done(run)
		m.note = fmt.Sprintf(pageFailed, run.ses.Name, cmpErr(err))
		return m, nil
	}
	page, e := m.windowPage(run.ses, msg.page), eds[i]
	return m, m.reads.background(func() tea.Msg {
		return pageMsg{run: run, err: m.win.ShowChanges(run.ctx, e, page)}
	})
}

// cmpErr is err, or that the session's Neovim is gone.
func cmpErr(err error) error {
	if err != nil {
		return err
	}
	return errors.New("its Neovim has ended")
}

// pageShown takes the answer of the Neovim that the page went to.
func (m Model) pageShown(msg pageMsg) Model {
	if !m.current(msg.run) {
		return m
	}
	m.done(msg.run)
	if msg.err != nil {
		m.note = fmt.Sprintf(pageFailed, msg.run.ses.Name, Clean(msg.err.Error()))
	}
	return m
}

// closePage closes the page of changes in the Neovim of session id, if it
// has one, in the background (OD 7). It runs after a reading, so m has
// its readings.
func (m Model) closePage(id string) tea.Cmd {
	eds, err := m.win.Editors()
	i := editorOf(eds, id)
	if err != nil || i < 0 {
		return nil
	}
	e, rs := eds[i], m.reads
	return rs.background(func() tea.Msg { return closedMsg{err: m.win.CloseChanges(rs.all, e)} })
}

// windowPage is p as the Neovim of ses shows it: its first line, the line
// that names the sessions in its folder, and git's lines, each with its
// file, line and kind, and where each change starts (design.md of change 80,
// D 4, D 6 and D 8).
func (m Model) windowPage(ses window.Session, p *changes.Page) window.Page {
	wp := window.Page{Head: []string{p.First, m.workers(ses, p.Top)}}
	for i, l := range p.Lines {
		wp.Lines = append(wp.Lines, l.Text)
		wp.Files = append(wp.Files, l.File)
		wp.Rows = append(wp.Rows, l.Line)
		wp.Kinds = append(wp.Kinds, string(l.Kind))
		if l.Change && (i == 0 || !p.Lines[i-1].Change) {
			wp.Starts = append(wp.Starts, i+1)
		}
	}
	return wp
}

// workers is the page's line that names ses and the other listed sessions of
// this machine that work in the working tree top, those whose folder is
// inside it, and that have not ended (changes requirement "The page of
// several sessions' folder says so"; design.md D 6, OD 11).
func (m Model) workers(ses window.Session, top string) string {
	top = resolved(top)
	names := []string{ses.Name}
	for _, ev := range m.evs {
		cwd := resolved(ev.CWD)
		if ev.SessionID == ses.ID || ev.Machine != m.host || ev.Status == session.StatusExited ||
			(cwd != top && !strings.HasPrefix(cwd, top+string(filepath.Separator))) {
			continue
		}
		names = append(names, Clean(ev.Name))
	}
	slices.Sort(names[1:])
	folder := m.shortFolder(top)
	if len(names) == 1 {
		return fmt.Sprintf(workersOne, folder, names[0])
	}
	return fmt.Sprintf(workersMany, folder, strings.Join(names[:len(names)-1], ", "), names[len(names)-1])
}

// resolved is the folder path with its links followed, as git names the top
// of a working tree, or path as it is when that fails.
func resolved(path string) string {
	if p, err := filepath.EvalSymlinks(path); err == nil {
		return p
	}
	return path
}

// readingLines are what the list says while it reads changes: one line for
// each session whose reading has not come back, or has while the user was
// elsewhere, as long as the list has a row of it for d, by name.
func (m Model) readingLines() []string {
	if m.reads == nil {
		return nil
	}
	var lines []string
	for _, run := range m.reads.runs {
		text := readingText
		if run.back != nil {
			if !slices.ContainsFunc(m.rows, func(r row) bool { return r.id == run.ses.ID }) {
				continue
			}
			text = readText
		}
		lines = append(lines, fmt.Sprintf(text, Clean(run.ses.Name)))
	}
	slices.Sort(lines)
	return lines
}
