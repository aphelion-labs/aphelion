package tui

import (
	"context"
	"sync"

	tea "charm.land/bubbletea/v2"

	"github.com/aphelion-labs/aphelion/internal/window"
)

// The quit question's labels and its last line (design.md of change 79,
// "Rules the drawings follow").
const (
	labelOpen      = "Code open"
	labelUnsaved   = "Unsaved"
	labelNoAnswer  = "Not answered yet"
	questionPrompt = "y quit · any other key keeps everything"
)

// yes is the key that answers the quit question with quitting (requirement
// "Quitting asks and closes everything"; draft ADR 0024).
const yes = "y"

// question is the quit question while it is shown: the window's Neovims,
// asked all at once, and the answers that have come (requirements
// "Quitting asks and closes everything" and "The quit question waits for no
// clock").
type question struct {
	editors []window.Editor
	answers map[string][]string // by socket: the unsaved files of each Neovim that answered
	got     chan answerMsg      // the answers, as they come
	ctx     context.Context     // ends the asks still waiting
	cancel  context.CancelFunc
	asks    sync.WaitGroup
}

// answerMsg is one Neovim's answer to question q.
type answerMsg struct {
	q      *question
	socket string
	files  []string
	err    error
}

// ask asks each of eds, the window's Neovims, at once whether it holds
// unsaved edits. Each answer comes as an answerMsg when it arrives, and no
// clock limits the wait.
func (m Model) ask(eds []window.Editor) (*question, tea.Cmd) {
	q := &question{editors: eds, answers: map[string][]string{}, got: make(chan answerMsg, len(eds))}
	q.ctx, q.cancel = context.WithCancel(context.Background())
	cmds := make([]tea.Cmd, 0, len(eds))
	for _, e := range eds {
		q.asks.Go(func() {
			files, err := m.win.Unsaved(q.ctx, e.Socket)
			q.got <- answerMsg{q: q, socket: e.Socket, files: files, err: err}
		})
		cmds = append(cmds, q.next)
	}
	return q, tea.Batch(cmds...)
}

// next waits for the next answer, until the question closes.
func (q *question) next() tea.Msg {
	select {
	case a := <-q.got:
		return a
	case <-q.ctx.Done():
		return nil
	}
}

// stop ends the asks still waiting, such as that of a Neovim held in a
// prompt, and waits until their programs have ended.
func (q *question) stop() {
	q.cancel()
	q.asks.Wait()
}

// split returns the Neovims that answered and those that did not.
func (q *question) split() (answered, others []window.Editor) {
	for _, e := range q.editors {
		if _, ok := q.answers[e.Socket]; ok {
			answered = append(answered, e)
		} else {
			others = append(others, e)
		}
	}
	return answered, others
}

// quitKey answers q or ctrl+c: with no Neovim in the window, or outside the
// window, the list quits at once; otherwise it asks.
func (m Model) quitKey() (Model, tea.Cmd) {
	if m.win == nil {
		return m, tea.Quit
	}
	eds, err := m.win.Editors()
	if err != nil {
		m.note = err.Error()
		return m, nil
	}
	if len(eds) == 0 {
		return m, tea.Quit
	}
	var cmd tea.Cmd
	m.help = false
	m.asking, cmd = m.ask(eds)
	return m, cmd
}

// answerKey answers the shown question with key k: y quits and the list then
// closes the window (Run); any other key closes the question and keeps
// everything.
func (m Model) answerKey(k tea.KeyPressMsg) (Model, tea.Cmd) {
	if k.String() == yes {
		m.closing = true
		return m, tea.Quit
	}
	m.asking.cancel()
	m.asking = nil
	return m, nil
}

// questionLines draws the quit question w cells wide in at most room lines,
// in place of the details: the sessions whose code is open, each unsaved
// file with its session, each Neovim that has not answered yet, and the
// question's keys last (design.md of change 79, "Rules the drawings
// follow").
func (m Model) questionLines(w, room int) []string {
	var open, unsaved, waiting []string
	for _, e := range m.asking.editors {
		name := Clean(e.Name)
		open = append(open, wrap(name, w, itemIndent, itemIndent)...)
		files, ok := m.asking.answers[e.Socket]
		if !ok {
			waiting = append(waiting, wrap(name, w, itemIndent, itemIndent)...)
		}
		for _, f := range files {
			unsaved = append(unsaved, wrap(Clean(f)+" in "+name, w, itemIndent, itemIndent)...)
		}
	}
	var lines []string
	for _, g := range []struct {
		label string
		items []string
	}{{labelOpen, open}, {labelUnsaved, unsaved}, {labelNoAnswer, waiting}} {
		if len(g.items) > 0 {
			lines = append(append(lines, m.grey().Render(g.label)), g.items...)
			lines = append(lines, "")
		}
	}
	prompt := wrap(questionPrompt, w, "", "")
	if keep := max(room-len(prompt), 0); len(lines) > keep { // the keys stay; the rest ends in a line …
		lines = lines[:keep]
		if keep > 0 {
			lines[keep-1] = tail
		}
	}
	return append(lines, prompt[:min(len(prompt), room)]...)
}
