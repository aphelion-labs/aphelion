package tui

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/aphelion-labs/aphelion/internal/window"
)

// The quit question's heading, the labels of its parts, what its keys do and
// what a pane too small for it says, as the draft the owner saw words them
// (design.md of change 125, D 8; requirement "Quitting asks and closes
// everything"; design.md of change 79, "Rules the drawings follow").
const (
	questionTitle = "Quit aphelion?"
	labelUnsaved  = "Not saved, would be lost"
	labelNoAnswer = "Not answered yet"
	labelAgents   = "Agents that would end"
	labelOpen     = "Code that would close"
	quitPlain     = "quit"
	quitLoseOne   = "quit and lose the file"
	quitLoseMany  = "quit and lose the %d files"
	otherKey      = "any other key"
	stay          = "stay"
	questionSmall = "Too small to ask before quitting. Make the window larger."
	unsavedIn     = "in %s" // after a file, the session whose Neovim holds it
)

// The part of the list's pane while the Neovims and agents end after y, an
// agent's item there, and its last line, which names the session of the
// Neovim being ended, and the agents, which y ends too (requirements
// "Quitting lets each Neovim end by itself", "Neovims end one after another"
// and "Quitting lets each agent end by itself"; draft ADR 0024; design.md
// of change 10, D6).
const (
	labelNotEnded       = "Not ended yet"
	agentNotEnded       = "agent" // after the name of its session
	closingPrompt       = "y ends %s now"
	closingPromptAgents = "y ends %s and every agent now"
	closingAgentsOnly   = "y ends every agent now"
)

// yes is the key that answers the quit question with quitting (requirement
// "Quitting asks and closes everything"; draft ADR 0024).
const yes = "y"

// The key line's words for the quit question where they are not the
// question's own, short as the window's keys (draft ADR 0054): in a pane too
// small to ask, every key stays; while the Neovims and agents end, y ends
// them now.
const (
	anyKey  = "any key"
	lineEnd = "end now"
)

// askedKeys are the keys of the question or the key help shown, as the key
// line names them in place of the list's own, or none (requirement "One line
// shows aphelion's keys", scenarios "A question" and "The key help";
// window-look requirement "The key line tells keys and words apart").
func (m Model) askedKeys() []window.Item {
	switch {
	case m.sizing != nil:
		return m.roomKeys()
	case m.help:
		return helpKeys()
	case m.folder != nil:
		return []window.Item{{Keys: folderStart.Keys()[0], Does: lineStart}, {Keys: folderCancel.Keys()[0], Does: folderCancels}}
	case m.asking == nil:
		return nil
	case m.closing:
		return []window.Item{{Keys: yes, Does: lineEnd}}
	}
	if _, asks := m.paneQuestion(m.inner(m.width)); !asks {
		return []window.Item{{Keys: anyKey, Does: stay}}
	}
	return []window.Item{{Keys: yes, Does: quitPlain}, {Keys: otherKey, Does: stay}}
}

// question is the quit question while it is shown: the window's Neovims,
// asked all at once, the answers that have come, and the window's running
// agents, which are asked nothing (requirements "Quitting asks and closes
// everything" and "The quit question waits for no clock").
type question struct {
	editors []window.Editor
	answers map[string][]string // by socket: the unsaved files of each Neovim that answered
	got     chan answerMsg      // the answers, as they come
	ctx     context.Context     // ends the asks still waiting
	cancel  context.CancelFunc
	asks    sync.WaitGroup
	left    []leaving // once y answered: the Neovims not ended yet, in the order they end, the one ending first
	agents  []window.Agent
	// agentsLeft: once y answered, the agents not ended yet, in the order
	// of the question.
	agentsLeft []window.Agent
}

// leaving is one Neovim not ended yet after y.
type leaving struct {
	window.Editor
	waits bool // it did not answer the question, and may wait in a prompt
}

// answerMsg is one Neovim's answer to question q.
type answerMsg struct {
	q      *question
	socket string
	files  []string
	err    error
}

// ask asks each of eds, the window's Neovims, at once whether it holds
// unsaved edits, and names agents, the window's running agents. Each answer
// comes as an answerMsg when it arrives, and no clock limits the wait.
func (m Model) ask(eds []window.Editor, agents []window.Agent) (*question, tea.Cmd) {
	q := &question{editors: eds, agents: agents, answers: map[string][]string{}, got: make(chan answerMsg, len(eds))}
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

// end answers the question with y: it ends the asks still waiting and then
// the question's Neovims by themselves, one after another, so that no two
// write their ShaDa file at once: those that answered first, then each one
// that has not answered, as one that may wait in a prompt, each in the
// order of the question. A Neovim that hangs therefore holds up only others
// that did not answer. Every agent is asked to end at once, together with
// the first Neovim, and waits for no Neovim, as no Neovim waits for an
// agent, because agents do not write Neovim's ShaDa file (requirements
// "Quitting lets each Neovim end by itself", "Neovims end one after
// another" and "Quitting lets each agent end by itself"; design.md of
// change 10, D6).
func (m Model) end() (Model, tea.Cmd) {
	q := m.asking
	q.cancel()
	m.reads.end(false) // finish waits for them
	m.closing = true
	var waiting []leaving
	for _, e := range q.editors {
		if _, answered := q.answers[e.Socket]; answered {
			q.left = append(q.left, leaving{Editor: e})
		} else {
			waiting = append(waiting, leaving{Editor: e, waits: true})
		}
	}
	q.left = append(q.left, waiting...)
	q.agentsLeft = slices.Clone(q.agents)
	var cmds []tea.Cmd
	if len(q.left) > 0 {
		cmds = append(cmds, m.endFirst())
	}
	for _, a := range q.agents {
		cmds = append(cmds, func() tea.Msg {
			m.win.EndAgent(a)
			return agentEndedMsg{q: q, pane: a.Pane}
		})
	}
	cmds = append(cmds, m.quitWhenEnded()) // the agents that the question named have ended since
	return m, tea.Batch(cmds...)
}

// agentEndedMsg says that the end of the agent in pane, of question q, has
// returned.
type agentEndedMsg struct {
	q    *question
	pane string
}

// agentEnded notes that an agent has ended; once every Neovim and every
// agent has, the list quits and Run closes the window.
func (m Model) agentEnded(msg agentEndedMsg) (Model, tea.Cmd) {
	q := msg.q
	if q != m.asking {
		return m, nil
	}
	q.agentsLeft = slices.DeleteFunc(q.agentsLeft, func(a window.Agent) bool { return a.Pane == msg.pane })
	return m, m.quitWhenEnded()
}

// quitWhenEnded quits once every Neovim and every agent of the question has
// ended.
func (m Model) quitWhenEnded() tea.Cmd {
	if len(m.asking.left) == 0 && len(m.asking.agentsLeft) == 0 {
		return tea.Quit
	}
	return nil
}

// endFirst ends the first Neovim not ended yet; its end comes back as an
// endedMsg once its process has ended, and no clock limits the wait
// (requirement "The quit question waits for no clock").
func (m Model) endFirst() tea.Cmd {
	q, e := m.asking, m.asking.left[0]
	return func() tea.Msg {
		m.win.End(e.Editor, e.waits)
		return endedMsg{q: q, socket: e.Socket}
	}
}

// ended notes that the Neovim being ended has ended, and ends the next; once
// every Neovim and every agent has, the list quits and Run closes the
// window.
func (m Model) ended(msg endedMsg) (Model, tea.Cmd) {
	q := msg.q
	if q != m.asking || len(q.left) == 0 || q.left[0].Socket != msg.socket {
		return m, nil
	}
	q.left = q.left[1:]
	if len(q.left) == 0 {
		return m, m.quitWhenEnded()
	}
	return m, m.endFirst()
}

// quitKey answers q or ctrl+c: with no Neovim and no agent running in the
// window, or outside the window, the list quits at once; otherwise it asks.
// The pane of an agent that has ended stays (D5 of change 10), so with one
// the list quits closing the window, which ends it (Run).
func (m Model) quitKey() (Model, tea.Cmd) {
	if m.win == nil {
		return m, tea.Quit
	}
	eds, err := m.win.Editors()
	var agents []window.Agent
	if err == nil {
		agents, err = m.win.Agents()
	}
	if err != nil {
		m.note = err.Error()
		return m, nil
	}
	running := slices.DeleteFunc(slices.Clone(agents), func(a window.Agent) bool { return a.Dead })
	if len(eds) == 0 && len(running) == 0 {
		m.closing = len(agents) > 0
		return m, tea.Quit
	}
	var cmd tea.Cmd
	m.asking, cmd = m.ask(eds, running)
	return m, cmd
}

// answerKey answers the shown question with key k: y ends each Neovim and
// each agent (end); any other key closes the question and keeps
// everything, and so does y in a pane too small to ask. ctrl-l then goes to
// the code, where the edits that the question named can be saved. While
// the Neovims and agents end, y kills the Neovim being ended, whose end then
// returns, and the next ends by itself, and every agent not ended yet; any
// other key changes nothing, because their edits are being thrown away
// already (requirements "Quitting lets each Neovim end by itself",
// "Neovims end one after another" and "Quitting lets each agent end by
// itself"). When a kill fails, the list quits and then closes the window
// (Run), which kills those not ended yet.
func (m Model) answerKey(k tea.KeyPressMsg) (Model, tea.Cmd) {
	switch _, asks := m.paneQuestion(m.inner(m.width)); {
	case m.closing && k.String() == yes:
		var errs []error
		if len(m.asking.left) > 0 {
			errs = append(errs, m.win.Kill(m.asking.left[0].Editor))
		}
		for _, a := range m.asking.agentsLeft {
			errs = append(errs, m.win.KillAgent(a))
		}
		if errors.Join(errs...) != nil {
			return m, tea.Quit
		}
		return m, nil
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

// part is one part of the quit question: what it lists, whether that would
// be lost, and each item wrapped into lines.
type part struct {
	label string
	loss  bool
	items [][]string
}

// item is text w cells wide in normal text after itemIndent and lead, the
// lines after the first under the text, with of in the style ofSt after it,
// on its last line where it fits and else on a line of its own (design.md
// of change 125, D 8).
func (m Model) item(w int, lead, text, of string, ofSt lipgloss.Style) []string {
	first := itemIndent + lead
	lines := para(text, w, first, m.ink(textNormal, surfaceQuestion))
	if of == "" {
		return lines
	}
	last := lines[len(lines)-1]
	if ansi.StringWidth(last+colGap+of) <= w {
		lines[len(lines)-1] = last + colGap + ofSt.Render(of)
		return lines
	}
	indent := spaces(ansi.StringWidth(first))
	return append(lines, indent+ofSt.Render(cut(of, w-len(indent))))
}

// questionParts are the parts of the quit question, w cells wide, those that
// list nothing left out: first what y throws away, each unsaved file with
// its session, then each Neovim that has not answered and so may hold more,
// then each running agent with its session and status, then the sessions
// whose code is open (design.md of change 10, D6; design.md of change 125,
// D 8). While the Neovims and agents end after y, the one part is the
// sessions whose Neovim has not ended yet, in the order they end, the one
// being ended first, and then the sessions whose agent has not.
func (m Model) questionParts(w int) []part {
	on := surfaceQuestion
	if m.closing {
		left := part{label: labelNotEnded}
		for _, e := range m.asking.left {
			left.items = append(left.items, m.item(w, "", Clean(e.Name), "", plainStyle))
		}
		for _, a := range m.asking.agentsLeft {
			left.items = append(left.items, m.item(w, "", Clean(a.Name), agentNotEnded, m.ink(textQuiet, on)))
		}
		if len(left.items) == 0 {
			return nil
		}
		return []part{left}
	}
	agents := part{label: labelAgents}
	for _, a := range m.asking.agents {
		r := m.rowOf(a.ID)
		_, word := m.stateLook(r, on)
		agents.items = append(agents.items, m.item(w, "", Clean(a.Name), listStatus(r), word))
	}
	unsaved, waiting, open := part{label: labelUnsaved, loss: true}, part{label: labelNoAnswer}, part{label: labelOpen}
	for _, e := range m.asking.editors {
		name := Clean(e.Name)
		open.items = append(open.items, m.item(w, "", name, "", plainStyle))
		files, ok := m.asking.answers[e.Socket]
		if !ok {
			waiting.items = append(waiting.items, m.item(w, "", name, "", plainStyle))
		}
		for _, f := range files {
			icon := m.icon(meaningLoss, on).Render(iconUnsaved) + iconGap
			unsaved.items = append(unsaved.items, m.item(w, icon, Clean(f), fmt.Sprintf(unsavedIn, name), m.ink(textQuiet, on)))
		}
	}
	return slices.DeleteFunc([]part{unsaved, waiting, agents, open}, func(p part) bool { return len(p.items) == 0 })
}

// rowOf is the row of session id, or, without one, the row of an agent of
// the window while its process runs (requirement "A started agent keeps a
// row").
func (m Model) rowOf(id string) row {
	if i := slices.IndexFunc(m.rows, func(r row) bool { return r.id == id }); i >= 0 {
		return m.rows[i]
	}
	return row{status: statusAgentOpen, need: needCode}
}

// labelled is text, the first line of part p, in quiet text, or for what
// would be lost on a red badge after the icon of loss (design.md of change
// 125, D 8).
func (m Model) labelled(p part, text string, w int) []string {
	if p.loss {
		lines := wrap(iconLoss+iconGap+text, w-2*len(chipPad), "", "")
		for i, l := range lines {
			lines[i] = m.badge(lossBadge, chipPad+l+chipPad)
		}
		return lines
	}
	return para(text, w, "", m.ink(textQuiet, surfaceQuestion))
}

// count is p in short: its label and how many items it has.
func (m Model) count(p part, w int) []string {
	return m.labelled(p, fmt.Sprintf("%s: %d", p.label, len(p.items)), w)
}

// draw is p in at most room lines: every item, or those that fit and how
// many more there are, or in short when not even one fits.
func (m Model) draw(p part, w, room int) []string {
	label := m.labelled(p, p.label, w)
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

// wholeQuestion is the quit question w cells wide with every name: its
// heading, its parts and its keys last (design.md of change 125, D 8).
func (m Model) wholeQuestion(w int) []string {
	lines := append([]string{""}, m.heading(questionTitle, w)...)
	for _, p := range m.questionParts(w) {
		lines = append(append(append(lines, ""), m.labelled(p, p.label, w)...), slices.Concat(p.items...)...)
	}
	keys, _ := m.prompt(w)
	return append(append(lines, ""), keys...)
}

// prompt is the question's keys w cells wide, each with what it does, and
// what a pane too small for the question shows instead: y names the files
// it would lose; while the Neovims and agents end, y works in any pane, and
// the line names the session of the Neovim that y ends, and the agents,
// which y ends too.
func (m Model) prompt(w int) (keys []string, small string) {
	q := m.asking
	now := ""
	switch {
	case !m.closing:
		lost := 0
		for _, files := range q.answers {
			lost += len(files)
		}
		does := quitPlain
		switch {
		case lost == 1:
			does = quitLoseOne
		case lost > 1:
			does = fmt.Sprintf(quitLoseMany, lost)
		}
		return m.keyLines(w, surfaceQuestion, [2]string{yes, does}, [2]string{otherKey, stay}), questionSmall
	case len(q.left) > 0 && len(q.agentsLeft) > 0:
		now = fmt.Sprintf(closingPromptAgents, Clean(q.left[0].Name))
	case len(q.left) > 0:
		now = fmt.Sprintf(closingPrompt, Clean(q.left[0].Name))
	case len(q.agentsLeft) > 0:
		now = closingAgentsOnly
	} // else every one has ended, and the list quits
	return m.keyed(now, w, surfaceQuestion, yes), now
}

// paneQuestion is the quit question w cells wide over the list's whole pane,
// and whether it asks. Names that do not fit are counted, so that y never
// throws away something that the question neither named nor counted; a
// pane too small even for the numbers says so instead of asking
// (requirement "The quit question leaves nothing out").
func (m Model) paneQuestion(w int) (lines []string, asks bool) {
	if all := m.wholeQuestion(w); len(all) <= m.height {
		return all, true
	}
	parts := m.questionParts(w)
	prompt, small := m.prompt(w)
	room, least := m.height-len(prompt), 0 // least: the lines the parts still to draw take in short
	for _, p := range parts {
		least += len(m.count(p, w))
	}
	if least > room {
		return wrap(small, w, "", ""), false
	}
	for _, p := range parts {
		least -= len(m.count(p, w))
		drawn := m.draw(p, w, room-least)
		room -= len(drawn)
		lines = append(lines, drawn...)
	}
	return append(lines, prompt...), true
}

// questionOver is the quit question or the folder question over the whole
// pane when it does not fit in the place of the details, w cells wide and
// room lines high; nil when it fits there or is not shown.
func (m Model) questionOver(w, room int) []string {
	if !m.hasQuestion() || len(m.inPlace(w, 0)) <= room {
		return nil
	}
	if m.folder != nil {
		return m.asked(m.width, m.height, m.folderPane(m.inner(m.width)))
	}
	lines, _ := m.paneQuestion(m.inner(m.width))
	return m.asked(m.width, m.height, lines)
}

// inPlace is the question that is shown, w cells wide, in the place of the
// details, room lines high.
func (m Model) inPlace(w, room int) []string {
	if m.folder != nil {
		return m.asked(w, room, m.folderLines(m.inner(w)))
	}
	return m.asked(w, room, m.wholeQuestion(m.inner(w)))
}

// asked is lines of a question, w cells wide with its margins, on the
// question's surface, with an empty row after them where room has one left
// (window-look requirements "Questions stand on a surface of their own" and
// "Empty rows set the parts apart").
func (m Model) asked(w, room int, lines []string) []string {
	if len(lines) < room {
		lines = append(lines, "")
	}
	return m.onEach(surfaceQuestion, w, m.inMargin(w, lines))
}
