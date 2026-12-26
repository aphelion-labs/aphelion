package tui

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"charm.land/bubbles/v2/key"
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
	questionSmall  = "Too small to ask before quitting. Make the window larger."
)

// The part of the list's pane while the Neovims end after y, and its last
// line (requirement "Quitting lets each Neovim end by itself"; draft ADR
// 0024).
const (
	labelNotEnded = "Not ended yet"
	closingPrompt = "y ends them now"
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
	ending  map[string]bool // by socket: each Neovim not ended yet, once y answered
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

// endedMsg says that the end of the Neovim on socket, of question q, has
// returned.
type endedMsg struct {
	q      *question
	socket string
}

// end answers the question with y: it ends the asks still waiting and each
// of the question's Neovims by itself, all at once, each one that has not
// answered as one that may wait in a prompt. Each end comes back as an
// endedMsg, and no clock limits the wait (requirements "Quitting lets each
// Neovim end by itself" and "The quit question waits for no clock").
func (m Model) end() (Model, tea.Cmd) {
	q := m.asking
	q.cancel()
	m.closing = true
	q.ending = map[string]bool{}
	cmds := make([]tea.Cmd, 0, len(q.editors))
	for _, e := range q.editors {
		_, answered := q.answers[e.Socket]
		q.ending[e.Socket] = true
		cmds = append(cmds, func() tea.Msg {
			m.win.End(e, !answered)
			return endedMsg{q: q, socket: e.Socket}
		})
	}
	return m, tea.Batch(cmds...)
}

// ended notes that one Neovim's end has returned; once every one has, the
// list quits and Run closes the window.
func (m Model) ended(msg endedMsg) (Model, tea.Cmd) {
	delete(msg.q.ending, msg.socket)
	if len(msg.q.ending) == 0 {
		return m, tea.Quit
	}
	return m, nil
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

// answerKey answers the shown question with key k: y ends each Neovim (end);
// any other key closes the question and keeps everything, and so does y in a
// pane too small to ask. ctrl-l then goes to the code, where the edits that
// the question named can be saved. While the Neovims end, y quits at once and
// the list then closes the window (Run), which kills those not ended yet;
// any other key changes nothing, because their edits are being thrown away
// already (requirement "Quitting lets each Neovim end by itself").
func (m Model) answerKey(k tea.KeyPressMsg) (Model, tea.Cmd) {
	switch _, asks := m.paneQuestion(); {
	case m.closing && k.String() == yes:
		return m, tea.Quit
	case m.closing:
		return m, nil
	case asks && k.String() == yes:
		return m.end()
	}
	m.asking.cancel()
	m.asking = nil
	if key.Matches(k, keys.code) {
		m.focusCode()
	}
	return m, nil
}

// part is one part of the quit question: what it lists, and each item
// wrapped into lines.
type part struct {
	label string
	items [][]string
}

// questionParts are the parts of the quit question, w cells wide, those that
// list nothing left out: first what y throws away, each unsaved file with
// its session, then each Neovim that has not answered and so may hold more,
// then the sessions whose code is open. While the Neovims end after y, the
// one part is the sessions whose Neovim has not ended yet.
func (m Model) questionParts(w int) []part {
	if m.closing {
		left := part{label: labelNotEnded}
		for _, e := range m.asking.editors {
			if m.asking.ending[e.Socket] {
				left.items = append(left.items, wrap(Clean(e.Name), w, itemIndent, itemIndent))
			}
		}
		return []part{left}
	}
	unsaved, waiting, open := part{label: labelUnsaved}, part{label: labelNoAnswer}, part{label: labelOpen}
	for _, e := range m.asking.editors {
		name := Clean(e.Name)
		item := wrap(name, w, itemIndent, itemIndent)
		open.items = append(open.items, item)
		files, ok := m.asking.answers[e.Socket]
		if !ok {
			waiting.items = append(waiting.items, item)
		}
		for _, f := range files {
			unsaved.items = append(unsaved.items, wrap(Clean(f)+" in "+name, w, itemIndent, itemIndent))
		}
	}
	return slices.DeleteFunc([]part{unsaved, waiting, open}, func(p part) bool { return len(p.items) == 0 })
}

// labelled is text, the first line of a part, in the grey of the labels.
func (m Model) labelled(text string, w int) []string {
	lines := wrap(text, w, "", "")
	for i, l := range lines {
		lines[i] = m.grey().Render(l)
	}
	return lines
}

// count is p in short: its label and how many items it has.
func (m Model) count(p part, w int) []string {
	return m.labelled(fmt.Sprintf("%s: %d", p.label, len(p.items)), w)
}

// draw is p in at most room lines: every item, or those that fit and how
// many more there are, or in short when not even one fits.
func (m Model) draw(p part, w, room int) []string {
	label := m.labelled(p.label, w)
	if all := append(slices.Clone(label), slices.Concat(p.items...)...); len(all) <= room {
		return all
	}
	best, lines := m.count(p, w), label
	for i, item := range p.items[:len(p.items)-1] {
		lines = append(lines, item...)
		more := wrap(fmt.Sprintf("%s and %d more", tail, len(p.items)-i-1), w, itemIndent, itemIndent)
		if len(lines)+len(more) > room {
			break
		}
		best = slices.Concat(lines, more)
	}
	return best
}

// wholeQuestion is the quit question w cells wide with every name, and its
// keys last (design.md of change 79, "Rules the drawings follow").
func (m Model) wholeQuestion(w int) []string {
	var lines []string
	for _, p := range m.questionParts(w) {
		lines = append(append(append(lines, m.labelled(p.label, w)...), slices.Concat(p.items...)...), "")
	}
	last, _ := m.prompt()
	return append(lines, wrap(last, w, "", "")...)
}

// prompt is the question's last line, and what a pane too small for the
// question shows instead: while the Neovims end, y works in any pane.
func (m Model) prompt() (last, small string) {
	if m.closing {
		return closingPrompt, closingPrompt
	}
	return questionPrompt, questionSmall
}

// paneQuestion is the quit question over the list's whole pane, and whether
// it asks. Names that do not fit are counted, so that y never throws away
// something that the question neither named nor counted; a pane too small
// even for the numbers says so instead of asking (requirement "The quit
// question leaves nothing out").
func (m Model) paneQuestion() (lines []string, asks bool) {
	if all := m.wholeQuestion(m.width); len(all) <= m.height {
		return all, true
	}
	last, small := m.prompt()
	parts, prompt := m.questionParts(m.width), wrap(last, m.width, "", "")
	room, least := m.height-len(prompt), 0 // least: the lines the parts still to draw take in short
	for _, p := range parts {
		least += len(m.count(p, m.width))
	}
	if least > room {
		return wrap(small, m.width, "", ""), false
	}
	for _, p := range parts {
		least -= len(m.count(p, m.width))
		drawn := m.draw(p, m.width, room-least)
		room -= len(drawn)
		lines = append(lines, drawn...)
	}
	return append(lines, prompt...), true
}

// questionOver is the quit question over the whole pane when it does not
// fit in the place of the details, w cells wide and room lines high; nil
// when it fits there or is not shown.
func (m Model) questionOver(w, room int) []string {
	if m.asking == nil || len(m.wholeQuestion(w)) <= room {
		return nil
	}
	lines, _ := m.paneQuestion()
	return lines
}
