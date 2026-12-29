package window

import (
	"cmp"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// optSteps is the server option that holds the steps for alt-z, the latest
// last, each as Step.text writes it, after stepSep. It holds only pane ids
// and places, so no text from a session, and lives as long as the window's
// tmux server, with no number of steps chosen (side-by-side requirements
// "alt-z undoes the latest alt-n or alt-x" and "The sessions on screen
// outlive the list and the terminal"; design.md of change 81, D 3, OD 11).
const optSteps = "@aphelion_steps"

// optHide is the server option in which alt-x leaves the pane it hides, each
// after a space, until the list hides it (Hide): the list arranges the
// panes, and by the time it reads the key the focus may have moved on.
const optHide = "@aphelion_hide"

// stepSep stands before each step in optSteps, and none stands in a step.
const stepSep = ","

// Step is one alt-x or alt-n that alt-z can undo: the column it changed, by
// its place among the columns on screen, its panes before and after, "" for
// none, and the pane that had the focus before, "" for the list's, which is
// another one once the list was started again. A column that the step added
// has no panes before, and one that it closed none after; the columns' ID is
// "" (design.md of change 81, D 3).
type Step struct {
	Hide          bool // alt-x; else alt-n
	Col           int
	Before, After Column
	Focus         string
}

// The kinds of a step in its text.
const (
	kindHide = "x"
	kindJump = "n"
)

// none stands for a pane that is "" in a step's text.
const none = "-"

// stepFields are the fields of a step's text: its kind, its column, the
// pane that had the focus, and the code and agent before and after.
const stepFields = 7

// text is st as optSteps holds it: its fields after a space each.
func (st Step) text() string {
	kind := kindJump
	if st.Hide {
		kind = kindHide
	}
	f := []string{kind, strconv.Itoa(st.Col)}
	for _, p := range []string{st.Focus, st.Before.Code, st.Before.Agent, st.After.Code, st.After.Agent} {
		f = append(f, cmp.Or(p, none))
	}
	return strings.Join(f, " ")
}

// parseSteps reads the steps of optSteps, the latest last.
func parseSteps(text string) ([]Step, error) {
	var sts []Step
	for t := range strings.SplitSeq(text, stepSep) {
		if t == "" {
			continue
		}
		f := strings.Fields(t)
		if len(f) != stepFields || f[0] != kindHide && f[0] != kindJump {
			return nil, fmt.Errorf("tmux holds the step %q", t)
		}
		col, err := strconv.Atoi(f[1])
		if err != nil {
			return nil, fmt.Errorf("tmux holds the step %q", t)
		}
		st := Step{Hide: f[0] == kindHide, Col: col}
		ps := []*string{&st.Focus, &st.Before.Code, &st.Before.Agent, &st.After.Code, &st.After.Agent}
		for i, p := range f[len(f)-len(ps):] {
			if p != none {
				*ps[i] = p
			}
		}
		sts = append(sts, st)
	}
	return sts, nil
}

// stepsText is sts as optSteps holds them.
func stepsText(sts []Step) string {
	var b strings.Builder
	for _, st := range sts {
		b.WriteString(stepSep + st.text())
	}
	return b.String()
}

// hexID is the session id that a pane option holds in hex (inHex).
func hexID(h string) (string, error) {
	id, err := hex.DecodeString(h)
	return string(id), err
}

// panesOnly is c without its session's id, as a step holds it.
func panesOnly(c Column) Column { return Column{Code: c.Code, Agent: c.Agent} }

// panesOf are the panes of c, from the top.
func panesOf(c Column) []string {
	var ps []string
	for _, p := range []string{c.Code, c.Agent} {
		if p != "" {
			ps = append(ps, p)
		}
	}
	return ps
}

// without are the panes of a that b does not have.
func without(a, b Column) []string {
	var ps []string
	for _, p := range panesOf(a) {
		if !b.has(p) {
			ps = append(ps, p)
		}
	}
	return ps
}

// steps reads the steps of the window's server.
func (s Server) steps() ([]Step, error) {
	out, err := s.Command("show-options", "-sqv", optSteps).Output()
	if err != nil {
		return nil, fmt.Errorf("ask tmux for the steps of alt-z: %w", err)
	}
	return parseSteps(strings.TrimSpace(string(out)))
}

// keepSteps are the tmux commands that keep sts as the steps.
func keepSteps(sts []Step) []string {
	if len(sts) == 0 {
		return []string{"set-option", "-su", optSteps}
	}
	return []string{"set-option", "-s", optSteps, stepsText(sts)}
}

// hidden are the tmux commands that take first and second, the panes of one
// session, "" for none, out of the shown window into a window of their own,
// second below first, where they keep running (design.md of change 81, D 4).
func hidden(first, second string) []string {
	cmds := []string{"break-pane", "-d", "-s", first, ";"}
	if second != "" {
		cmds = append(cmds, "join-pane", "-d", "-v", "-s", second, "-t", first, ";")
	}
	return cmds
}

// rejoined are the tmux commands that join the code and the agent of each
// session that are both out of sight, each in a window of its own, as alt-x
// leaves one of them, into one hidden window, the agent below the code, as
// every session out of sight waits (design.md of change 81, D 4).
func (ps panes) rejoined() []string {
	shown := strings.TrimPrefix(shownWindow, sessionName+":")
	var cmds []string
	for _, c := range ps {
		if c.code == "" || c.window == shown {
			continue
		}
		for _, a := range ps {
			if a.agent == c.code && a.window != shown && a.window != c.window {
				cmds = append(cmds, "join-pane", "-d", "-v", "-s", a.id, "-t", c.id, ";")
			}
		}
	}
	return cmds
}

// arranged are the tmux commands that end a change of the shown window to
// cols: the widths and heights of layout, with the list's pane listW columns
// wide, and the focus in focus. With no column the list's pane is the window's
// only pane and takes all of it.
func (sc Screen) arranged(cols []Column, listW int, focus string) []string {
	cmds := []string{
		"set-hook", "-u", "-w", "-t", shownWindow, fitHook, ";",
		"set-hook", "-u", "-w", "-t", shownWindow, evenHook, ";",
	}
	if len(cols) > 0 {
		cmds = append(cmds, "select-layout", "-t", shownWindow, sc.layout(cols, listW), ";")
	}
	return append(cmds, "select-pane", "-t", focus)
}

// Hide hides each pane that alt-x left in optHide and that is still on
// screen, as a step for alt-z: the pane goes to a window of its own and keeps
// running, the other area of its column takes the column's height and the
// focus, or else the column closes, the other columns share its width and
// the focus goes to the column on its left, its upper area, or to the list;
// a focus that went elsewhere since the key came goes back there after it,
// so that the session used last is the one that two slower keys leave
// (usedHook; side-by-side requirements "alt-x hides the area with the focus"
// and "After alt-x the rest of the window closes the gap"; design.md of
// change 81, D 4, OD 8). The list's pane is listW columns wide.
func (s Server) Hide(listW int) error {
	out, err := s.Command("show-options", "-sqv", optHide, ";", "set-option", "-su", optHide).Output()
	if err != nil {
		return fmt.Errorf("ask tmux for the pane to hide: %w", err)
	}
	var done []string
	for _, p := range strings.Fields(string(out)) {
		if slices.Contains(done, p) {
			// A second alt-x came before the list hid the pane of the
			// first, which then still had the focus: it hides the area
			// that has the focus now, as it would have one key later.
			p = ""
		}
		hid, err := s.hide(p, listW)
		if err != nil {
			return err
		}
		done = append(done, hid)
	}
	return nil
}

// hide hides pane, or with "" the pane with the focus, when it is on
// screen, as Hide says, and returns it.
func (s Server) hide(pane string, listW int) (string, error) {
	sc, err := s.Screen()
	if err != nil {
		return "", err
	}
	pane = cmp.Or(pane, sc.Focus)
	j := slices.IndexFunc(sc.Columns, func(c Column) bool { return c.has(pane) })
	if j < 0 {
		return "", nil
	}
	sts, err := s.steps()
	if err != nil {
		return "", err
	}
	cols := slices.Clone(sc.Columns)
	st := Step{Hide: true, Col: j, Before: panesOnly(cols[j]), Focus: pane}
	if pane == st.Before.Code {
		st.After.Agent = st.Before.Agent
	} else {
		st.After.Code = st.Before.Code
	}
	focus := st.After.first()
	if focus != "" {
		cols[j].Code, cols[j].Agent = st.After.Code, st.After.Agent
	} else {
		cols = slices.Delete(cols, j, j+1)
		focus = sc.List
		if j > 0 {
			focus = cols[j-1].first()
		}
	}
	cmds := append(hidden(pane, ""), sc.arranged(cols, listW, focus)...)
	if sc.Focus != pane {
		cmds = append(cmds, ";", "select-pane", "-t", sc.Focus)
	}
	cmds = append(append(cmds, ";"), keepSteps(append(sts, st))...)
	return pane, s.run(cmds...)
}

// RecordJump records what alt-n changed since before, the window as it was
// when the key came, as a step for alt-z: the column it replaced, added or
// joined a pane to, or, when it only moved the focus, the column it moved
// it to (side-by-side requirement "alt-z goes back to what was there before
// alt-n"). An alt-n that changed nothing is no step.
func (s Server) RecordJump(before Screen) error {
	after, err := s.Screen()
	if err != nil {
		return err
	}
	st := Step{Col: -1, Focus: before.Focus}
	if st.Focus == before.List {
		st.Focus = ""
	}
	for i, c := range after.Columns {
		if i >= len(before.Columns) || panesOnly(c) != panesOnly(before.Columns[i]) {
			st.Col, st.After = i, panesOnly(c)
			if len(after.Columns) == len(before.Columns) {
				st.Before = panesOnly(before.Columns[i])
			}
			break
		}
	}
	if st.Col < 0 {
		st.Col = slices.IndexFunc(after.Columns, func(c Column) bool { return c.has(after.Focus) })
		if after.Focus == before.Focus || st.Col < 0 {
			return nil
		}
		st.Before, st.After = panesOnly(after.Columns[st.Col]), panesOnly(after.Columns[st.Col])
	}
	sts, err := s.steps()
	if err != nil {
		return err
	}
	return s.run(keepSteps(append(sts, st))...)
}

// Undone is what NextStep found: the latest step that alt-z can undo, and
// whether it brings back a column, for which there must be room.
type Undone struct {
	Step
	Adds bool
}

// NextStep returns the latest step that alt-z can undo exactly, after
// dropping each later one that it cannot: one whose panes to bring back have
// ended, are on screen again or belong to a session that ended, as ended
// says by its id, one whose column no longer shows what the step left there,
// and one that only moved the focus to a pane that has gone (side-by-side
// requirement "alt-z skips what it cannot bring back exactly"; design.md of
// change 81, OD 10). ok is false when no step is left.
func (s Server) NextStep(ended func(id string) bool) (u Undone, ok bool, err error) {
	sts, err := s.steps()
	if err != nil {
		return Undone{}, false, err
	}
	sc, err := s.Screen()
	if err != nil {
		return Undone{}, false, err
	}
	ps, err := s.panes()
	if err != nil {
		return Undone{}, false, err
	}
	ags, err := s.Agents()
	if err != nil {
		return Undone{}, false, err
	}
	n := len(sts)
	for n > 0 && !sc.undoable(sts[n-1], ps, ags, ended) {
		n--
	}
	if n < len(sts) {
		if err := s.run(keepSteps(sts[:n])...); err != nil {
			return Undone{}, false, err
		}
	}
	if n == 0 {
		return Undone{}, false, nil
	}
	st := sts[n-1]
	return Undone{st, st.After.first() == "" && len(sc.Columns) > 0}, true, nil
}

// undoable says whether st can be undone exactly on sc, with the window's
// panes ps and agents ags (NextStep).
func (sc Screen) undoable(st Step, ps panes, ags []Agent, ended func(id string) bool) bool {
	back, gone := without(st.Before, st.After), without(st.After, st.Before)
	if len(back) > 0 && len(gone) > 0 && (st.Before.has(st.After.Code) || st.Before.has(st.After.Agent)) {
		return false // half the same session: no step leaves that
	}
	onScreen := func(p string) bool {
		return p == sc.List || slices.ContainsFunc(sc.Columns, func(c Column) bool { return c.has(p) })
	}
	for _, p := range back {
		i := slices.IndexFunc(ps, func(q pane) bool { return q.id == p })
		if i < 0 || onScreen(p) || slices.ContainsFunc(ags, func(a Agent) bool { return a.Pane == p && a.Dead }) {
			return false
		}
		if id, err := hexID(cmp.Or(ps[i].code, ps[i].agent)); err != nil || ended(id) {
			return false
		}
	}
	if st.After.first() != "" && !slices.ContainsFunc(sc.Columns, func(c Column) bool { return panesOnly(c) == st.After }) {
		return false
	}
	return len(back)+len(gone) > 0 || st.Focus == "" || onScreen(st.Focus)
}

// ErrStale says that the step to undo is no longer the latest that the
// window holds.
var ErrStale = errors.New("the step to undo is no longer the latest")

// Undo undoes u, the latest step, which NextStep returned, with the list's
// pane listW columns wide: it brings back what the step took off screen, in
// its column and its place there, or as a column in its old place among the
// columns, takes what the step showed off screen again, into a window of
// its own, and moves the focus to the pane that had it before the step, or
// else to the column (side-by-side requirements "alt-z brings back what
// alt-x hid in its place" and "alt-z goes back to what was there before
// alt-n"). Whether a column fits, the list asks before. It changes nothing
// and returns ErrStale when another step became the latest since.
func (s Server) Undo(u Undone, listW int) error {
	sts, err := s.steps()
	if err != nil {
		return err
	}
	if len(sts) == 0 || sts[len(sts)-1] != u.Step {
		return ErrStale
	}
	sc, err := s.Screen()
	if err != nil {
		return err
	}
	st := u.Step
	j := slices.IndexFunc(sc.Columns, func(c Column) bool { return panesOnly(c) == st.After })
	var cmds []string
	cols := slices.Clone(sc.Columns)
	switch back, gone := without(st.Before, st.After), without(st.After, st.Before); {
	case st.After.first() == "":
		j = min(st.Col, len(cols))
		cmds, cols = sc.insert(st.Before.Code, st.Before.Agent, j)
	case j < 0:
		return ErrStale
	case st.Before.first() == "":
		second := ""
		if st.After.Code != "" {
			second = st.After.Agent
		}
		cmds = hidden(st.After.first(), second)
		cols = slices.Delete(cols, j, j+1)
	case len(gone) == 0:
		cmds, cols = sc.place(st.Before.Code, st.Before.Agent, false)
	case len(back) == 0:
		for _, p := range gone {
			cmds = append(cmds, hidden(p, "")...)
		}
		cols[j].Code, cols[j].Agent = st.Before.Code, st.Before.Agent
	default:
		sc.Last = j
		cmds, cols = sc.place(st.Before.Code, st.Before.Agent, false)
	}
	focus := cmp.Or(st.Focus, sc.List)
	if focus != sc.List && !slices.ContainsFunc(cols, func(c Column) bool { return c.has(focus) }) {
		focus = sc.List
		if j >= 0 && j < len(cols) {
			focus = cols[j].first()
		}
	}
	cmds = slices.Concat(cmds, sc.arranged(cols, listW, focus), []string{";"}, keepSteps(sts[:len(sts)-1]))
	return s.run(cmds...)
}
