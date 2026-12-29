package window

import (
	"cmp"
	"context"
	"encoding/hex"
	"fmt"
	"math/bits"
	"slices"
	"strconv"
	"strings"
)

// The sessions on screen stand in columns to the right of the list, each its
// code above its agent (side-by-side requirement "Several sessions stand side
// by side"; design.md of change 81, D 1). tmux's layout of the shown window is
// the one record of the columns: the cells beside the list's, left to right,
// each one pane or two above each other. The window's panes stand in tmux's
// list of the window's panes in the order of the layout's cells, the list's
// first, because every pane joins right after the pane before it there
// (join-pane, window_add_pane in tmux's window.c) and swap-pane swaps the
// places too; select-layout gives the panes the cells in that order
// (layout_assign in tmux's layout-custom.c).

// optUsed is the server option that holds the panes in the order in which
// they got the focus, the latest first, each with a space before and after
// it, so that the session used last outlives the list (side-by-side
// requirement "The session used last"; design.md of change 81, D 3, OD 5).
// Pane ids are tmux's own, so it holds no text from a session.
const optUsed = "@aphelion_used"

// usedHook is the one place that writes optUsed: it puts the hook's own pane
// first and takes it out of the rest, when that pane has the focus in the
// shown window now. tmux runs it on usedHooks, so that nothing that arranges
// panes has to record the focus itself. tmux expands the pattern of s/ as a
// format (format_replace in format.c).
//
// Before that it counts the move in optMoves, unless the pane is first in
// optUsed already, as when the second of usedHooks tells of the same move,
// and after it, it wakes the list (AwaitFocus).
const usedHook = "set-option -s -F " + optMoves + " '#{?#{&&:" + focusHere + ",#{!=:#{m: #{pane_id} *,#{" + optUsed + "}},1}}," +
	"#{e|+|:#{" + optMoves + "},1},#{" + optMoves + "}}' ; " +
	"set-option -s -F " + optUsed + " '#{?" + focusHere + "," +
	" #{pane_id}#{?" + optUsed + ",#{s/ #{pane_id} / :" + optUsed + "}, },#{" + optUsed + "}}' ; " +
	"wait-for -S " + focusChannel

// focusHere says, as a format of tmux, whether the hook's pane has the focus
// in the shown window now.
const focusHere = "#{&&:#{==:#{window_index},0},#{pane_active}}"

// optMoves is the server option that counts the moves of the focus in the
// shown window, so that who saw the count before knows whether the focus
// moved since, also when it came back (side-by-side requirement "The room
// question waits for no clock").
const optMoves = "@aphelion_moves"

// focusChannel is the tmux channel of wait-for that usedHook signals.
const focusChannel = "aphelion-focus"

// AwaitFocus returns once the focus has moved in the window, also when it
// did before AwaitFocus waits, as AwaitPaneExit, and also when nothing about
// it changed. The error says that tmux no longer answers, as when the window
// has ended.
func (s Server) AwaitFocus() error { return s.run("wait-for", focusChannel) }

// usedHooks are the hooks of usedHook. tmux runs window-pane-changed
// whenever a window gets another active pane: by select-pane, by swap-pane,
// which gives the focus to the pane that comes in for the one that had it,
// also with -d, so that a select-pane after it finds nothing to do, by a new
// pane, and when tmux itself chooses a pane, because the one with the focus
// ended, was killed or went to another window (window_set_active_pane and
// window_lost_pane in tmux's window.c, 3.2a to 3.6, the only two that change
// it there). It runs only after the commands that are waiting, when a second
// key or heirHook may have moved the focus on, so that usedHook leaves out a
// pane that only had it in between. after-select-pane runs right after each
// select-pane, so that of two moves made at once, as Hide makes for alt-x and
// alt-w typed at once, the first counts too.
var usedHooks = []string{"window-pane-changed", "after-select-pane"}

// Column is one session on screen: the panes of its code and of its agent
// below it, each "" when the column shows none, and its session's id.
type Column struct {
	Code, Agent string
	ID          string
}

// first is the column's upper pane, and last its lower one, or the same pane
// when it has one.
func (c Column) first() string { return cmp.Or(c.Code, c.Agent) }
func (c Column) last() string  { return cmp.Or(c.Agent, c.Code) }

// has says whether pane is one of the column's.
func (c Column) has(pane string) bool { return pane != "" && (c.Code == pane || c.Agent == pane) }

// Screen is what the shown window holds: its size without the key line,
// the list's pane, the pane with the focus, and the sessions on screen, left
// to right, with the column of the session used last.
type Screen struct {
	Width, Height int
	List, Focus   string
	Columns       []Column
	Last          int // the column of the session used last, -1 with none
	// Used are the columns from the session used last to the one used
	// longest ago, then those whose panes never had the focus, left to right.
	Used []int
	// Moves tells two moments apart between which the focus moved (optMoves).
	Moves string
}

// AltG is the column whose agent alt-g goes to from the list: that of the
// session used last, or, when it shows no agent, of the one used before it
// that shows one; ok is false when none does (agents requirement "alt-g stays
// in its column"; design.md of change 81, OD 7). It is the one answer to that
// question: FocusAgent goes there, and the list's details say so.
func (sc Screen) AltG() (c Column, ok bool) {
	for _, i := range sc.Used {
		if sc.Columns[i].Agent != "" {
			return sc.Columns[i], true
		}
	}
	return Column{}, false
}

// On returns the column that shows something of the session id, or -1.
func (sc Screen) On(id string) int {
	return slices.IndexFunc(sc.Columns, func(c Column) bool { return c.ID == id })
}

// screenFormat is what Screen reads of the shown window, and paneFormat of
// each of its panes: its kind by its options.
const (
	screenFormat = "#{window_width} #{window_height} #{pane_id} #{?" + optMoves + ",#{" + optMoves + "},0} #{window_layout}#{" + optUsed + "}"
	screenFields = 5
	kindFormat   = "#{pane_id} #{" + optSession + "} #{" + optAgent + "}"
	kindFields   = 3
)

// Screen reads the columns of the shown window from tmux's layout, which is
// the one before full screen while one pane fills the window (window_layout
// in tmux's format.c), and the session used last: the column with the focus,
// or else the one whose pane had it most recently (optUsed).
func (s Server) Screen() (Screen, error) {
	out, err := s.Command("display-message", "-p", "-t", shownWindow, screenFormat, ";",
		"list-panes", "-t", shownWindow, "-F", kindFormat).Output()
	if err != nil {
		return Screen{}, fmt.Errorf("ask tmux for the sessions on screen: %w", err)
	}
	head, panes, _ := strings.Cut(string(out), "\n")
	f := strings.SplitN(head, " ", screenFields)
	if len(f) != screenFields {
		return Screen{}, fmt.Errorf("tmux describes the window as %q", head)
	}
	var sc Screen
	if sc.Width, err = strconv.Atoi(f[0]); err == nil {
		sc.Height, err = strconv.Atoi(f[1])
	}
	if err != nil {
		return Screen{}, fmt.Errorf("tmux describes the window as %q", head)
	}
	layout, used, _ := strings.Cut(f[4], " ")
	cells, err := layoutColumns(layout)
	if err != nil {
		return Screen{}, err
	}
	kinds := map[string][2]string{} // by pane: the hex session id of its code and of its agent
	for line := range strings.SplitSeq(strings.TrimRight(panes, "\n"), "\n") {
		p := strings.Split(line, " ")
		if len(p) == kindFields {
			kinds[p[0]] = [2]string{p[1], p[2]}
		}
	}
	sc.List, sc.Focus, sc.Moves, sc.Last = cells[0][0], f[2], f[3], -1
	for _, cell := range cells[1:] {
		var c Column
		for _, p := range cell {
			k := kinds[p]
			switch {
			case k[0] != "" && c.Code == "":
				c.Code, c.ID = p, k[0]
			case k[1] != "" && c.Agent == "":
				c.Agent, c.ID = p, cmp.Or(c.ID, k[1])
			}
		}
		id, err := hex.DecodeString(c.ID)
		if err != nil {
			return Screen{}, fmt.Errorf("the session in pane %s: %w", c.first(), err)
		}
		c.ID = string(id)
		sc.Columns = append(sc.Columns, c)
	}
	for _, p := range append([]string{f[2]}, strings.Fields(used)...) {
		if i := slices.IndexFunc(sc.Columns, func(c Column) bool { return c.has(p) }); i >= 0 && !slices.Contains(sc.Used, i) {
			sc.Used = append(sc.Used, i)
		}
	}
	for i := range sc.Columns {
		if !slices.Contains(sc.Used, i) {
			sc.Used = append(sc.Used, i) // the focus was never there, as in a window of an older aphelion
		}
	}
	if len(sc.Used) > 0 {
		sc.Last = sc.Used[0]
	}
	return sc, nil
}

// FocusAgent moves the focus from the list to the agent of AltG, and does
// nothing when no session on screen shows an agent.
// It moves the focus only while the list has it, so that it never takes the
// focus from where the user went since.
func (s Server) FocusAgent() error {
	sc, err := s.Screen()
	if err != nil {
		return err
	}
	c, ok := sc.AltG()
	if !ok {
		return nil
	}
	return s.run("if-shell", "-F", "-t", listPane, "#{pane_active}", "select-pane -t "+c.Agent)
}

// optHeirs is the server option that holds, for each pane on screen, the
// pane that gets the focus when its program ends while it has it, each as
// its id, "=" and the heir's id after a space, with a space at the end: the
// upper area of the column on its left, or the list (tui requirement "An
// editor the user ends leaves its place"; design.md of change 81, D 6). An
// agent that takes the place of its code gets no focus, so that keys typed
// after :q never reach it; only an agent's pane that closes leaves it to
// the code above it. The list keeps it as it last looked at the window
// (Tidy). Pane ids are tmux's own, so it holds no text from a session.
const optHeirs = "@aphelion_heirs"

// heirHook is the hook of pane-exited that gives the focus to the heir of
// the pane whose program ended (hook_pane), when that pane had the focus
// last (optUsed): tmux gives it to the pane that had it before
// (window_lost_pane in tmux's window.c), which may be far away. tmux runs
// it before the keys typed after the end, so that the focus never moves
// under them. run-shell -C expands the format of the command it runs, and
// if-shell cannot run in a hook whose pane has gone (tmux 3.2a and 3.6,
// tried).
const heirHook = `run-shell -C "#{?#{&&:#{m: #{hook_pane} *,#{` + optUsed + `}},#{m:* #{hook_pane}=*,#{` + optHeirs + `}}},` +
	`select-pane -t #{s/^.* #{hook_pane}=([^ ]*) .*/\\1/:` + optHeirs + `},}"`

// heirs is optHeirs for the window sc.
func (sc Screen) heirs() string {
	var b strings.Builder
	for _, c := range sc.Columns {
		for _, p := range panesOf(c) {
			b.WriteString(" " + p + "=" + sc.heir(p))
		}
	}
	return b.String() + " "
}

// heir is the pane that gets the focus when p, a pane on screen that has
// it, goes (optHeirs).
func (sc Screen) heir(p string) string {
	left := sc.List
	for _, c := range sc.Columns {
		switch {
		case p == c.Agent && c.Code != "":
			return c.Code
		case c.has(p):
			return left
		}
		left = c.first()
	}
	return left
}

// Tidy keeps the heirs of the panes of the window sc for heirHook, and
// joins the code and the agent of each session that are both out of sight
// into one hidden window (rejoined).
func (s Server) Tidy(sc Screen) error {
	ps, err := s.panes()
	if err != nil {
		return err
	}
	return s.run(append(ps.rejoined(), "set-option", "-s", optHeirs, sc.heirs())...)
}

// layoutColumns reads tmux's layout text of the shown window: its cells
// beside each other, each as its panes from the top, the list's first. A
// window that shows only the list has that one cell. tmux writes a layout
// as a checksum and a cell; a cell is its size and place, then a pane's
// number, or its cells beside each other in {} or above each other in []
// (layout_dump in tmux's layout-custom.c).
func layoutColumns(layout string) ([][]string, error) {
	_, rest, ok := strings.Cut(layout, ",")
	if !ok {
		return nil, fmt.Errorf("tmux writes the window's layout as %q", layout)
	}
	root, rest, err := layoutCell(rest)
	if err != nil || rest != "" || root.pane == "" && len(root.cells) == 0 {
		return nil, fmt.Errorf("tmux writes the window's layout as %q", layout)
	}
	if root.pane != "" || !root.across {
		return [][]string{root.panes()}, nil
	}
	var cols [][]string
	for _, c := range root.beside() {
		cols = append(cols, c.panes())
	}
	return cols, nil
}

// beside are the cells of c beside each other, those of a cell beside
// others among them too: a pane split over the window's whole width or
// height, as restoreList splits the list's, puts its cell and the window's
// old one into a new one (layout_split_pane in tmux's layout.c).
func (c cell) beside() []cell {
	var out []cell
	for _, k := range c.cells {
		if k.pane == "" && k.across {
			out = append(out, k.beside()...)
		} else {
			out = append(out, k)
		}
	}
	return out
}

// cell is one cell of a layout: a pane, or cells beside each other (across)
// or above each other.
type cell struct {
	pane   string
	across bool
	cells  []cell
}

// panes are the panes of c, from left to right and from the top.
func (c cell) panes() []string {
	if c.pane != "" {
		return []string{c.pane}
	}
	var ps []string
	for _, k := range c.cells {
		ps = append(ps, k.panes()...)
	}
	return ps
}

// sizeFields are the fields of a cell, WxH and X, before the last of its
// place, Y, which its pane's number or its cells follow.
const sizeFields = 2

// layoutCell reads the cell at the start of s and returns it and the rest.
func layoutCell(s string) (cell, string, error) {
	for range sizeFields {
		i := strings.IndexByte(s, ',')
		if i < 0 {
			return cell{}, "", fmt.Errorf("no cell in %q", s)
		}
		s = s[i+1:]
	}
	i := strings.IndexAny(s, ",{[")
	if i < 0 {
		return cell{}, "", fmt.Errorf("a cell without its pane in %q", s)
	}
	open := s[i]
	s = s[i+1:]
	if open == ',' {
		j := strings.IndexAny(s+",", ",]}")
		return cell{pane: "%" + s[:j]}, s[j:], nil
	}
	c, end := cell{across: open == '{'}, "]"
	if c.across {
		end = "}"
	}
	for {
		k, rest, err := layoutCell(s)
		if err != nil {
			return cell{}, "", err
		}
		c.cells = append(c.cells, k)
		switch {
		case strings.HasPrefix(rest, ","):
			s = rest[1:]
		case strings.HasPrefix(rest, end):
			return c, rest[1:], nil
		default:
			return cell{}, "", fmt.Errorf("a cell without an end in %q", rest)
		}
	}
}

// Widths are the widths of n columns that share the window's width beside
// the list's pane listW columns wide, the lines between the panes included:
// evenly, the columns on the left one column more each where it does not
// divide (side-by-side requirement "The sessions on screen share the width
// evenly"; design.md of change 81, OD 3). A line stands left of each column.
func Widths(width, listW, n int) []int {
	if n <= 0 {
		return nil
	}
	free := width - listW - n
	ws := make([]int, n)
	for i := range ws {
		ws[i] = free / n
		if i < free%n {
			ws[i]++
		}
	}
	return ws
}

// agentHeight is the height of the agent's pane below code in a window h
// lines high: the code and the agent share the height above the key line
// evenly, the agent taking the odd line (owner decision, issue #10,
// 2026-12-26, OD 7; draft ADR 0037), the line of each title bar left out
// (requirement "The agent stands below its code", scenario "120 by 36").
func agentHeight(h int) int { return (h - titles + 1) / halves }

// place returns the tmux commands that bring code and agent, the panes of
// one session, each "" when it has none, on screen, and the columns then.
// What of the session is on screen already stays in its column, and the
// other pane joins it there, so that nothing of a session is shown twice.
// When both are on screen in two columns, as after an agent took over a
// session whose code another column shows (issue #155), the left one keeps
// them, and the column that the other pane leaves closes. Else the panes go
// beside the list when no session is on screen; with beside, into a new
// column right of the session used last; or else in its
// place, whose panes then go into the window that the first of code and
// agent leaves, in the same order (side-by-side requirements "A session on
// screen is never shown twice", "ctrl-v opens a session beside the one used
// last" and "The session used last"; design.md of change 10, D2). Every
// pane joins right after the pane before it in the columns' order.
func (sc Screen) place(code, agent string, beside bool) ([]string, []Column) {
	cols := slices.Clone(sc.Columns)
	for i, c := range cols {
		if !c.has(code) && !c.has(agent) {
			continue
		}
		var cmds []string
		switch {
		case code != "" && c.Code == "":
			cmds = []string{"join-pane", "-d", "-v", "-b", "-s", code, "-t", c.Agent, ";"}
		case agent != "" && c.Agent == "":
			cmds = []string{"join-pane", "-d", "-v", "-s", agent, "-t", c.Code, ";"}
		}
		cols[i].Code, cols[i].Agent = cmp.Or(c.Code, code), cmp.Or(c.Agent, agent)
		rest := slices.DeleteFunc(cols[i+1:], func(o Column) bool { return o.has(code) || o.has(agent) })
		return cmds, append(cols[:i+1], rest...)
	}
	switch {
	case len(cols) == 0:
		return sc.insert(code, agent, 0)
	case beside:
		return sc.insert(code, agent, sc.Last+1)
	}
	first, second := cmp.Or(code, agent), ""
	if code != "" {
		second = agent
	}
	old := cols[sc.Last]
	cols[sc.Last] = Column{Code: code, Agent: agent}
	cmds := []string{"swap-pane", "-d", "-s", first, "-t", old.first(), ";"}
	oldSecond := ""
	if old.Code != "" {
		oldSecond = old.Agent
	}
	switch {
	case second != "" && oldSecond != "":
		return append(cmds, "swap-pane", "-d", "-s", second, "-t", oldSecond, ";"), cols
	case oldSecond != "":
		return append(cmds, "join-pane", "-d", "-v", "-s", oldSecond, "-t", old.first(), ";"), cols
	case second != "":
		cmds = append(cmds, "join-pane", "-d", "-v", "-s", second, "-t", first, ";")
	}
	return cmds, cols
}

// insert returns the tmux commands that bring code and agent, the panes of
// one session out of sight, each "" when it has none, on screen as a new
// column at, the place among the columns, and the columns then. The column's
// first pane joins right of the list's pane, or of the last pane of the
// column before it, so that it stands right after that pane in the columns'
// order (D 1).
func (sc Screen) insert(code, agent string, at int) ([]string, []Column) {
	first, second := cmp.Or(code, agent), ""
	if code != "" {
		second = agent
	}
	target := sc.List
	if at > 0 {
		target = sc.Columns[at-1].last()
	}
	cmds := []string{"join-pane", "-d", "-h", "-s", first, "-t", target, ";"}
	if second != "" {
		cmds = append(cmds, "join-pane", "-d", "-v", "-s", second, "-t", first, ";")
	}
	return cmds, slices.Insert(slices.Clone(sc.Columns), at, Column{Code: code, Agent: agent})
}

// layout is tmux's layout text of the shown window with cols beside the
// list's pane listW columns wide: their widths those of Widths, and the
// heights of a column with code and an agent those of agentHeight, the code's
// title bar in the code's cell and the agent's on the line between them
// (layout_dump and layout_checksum in tmux's layout-custom.c).
func (sc Screen) layout(cols []Column, listW int) string {
	cellAt := func(w, h, x, y int) string {
		return strconv.Itoa(w) + "x" + strconv.Itoa(h) + "," + strconv.Itoa(x) + "," + strconv.Itoa(y)
	}
	number := func(pane string) string { return strings.TrimPrefix(pane, "%") }
	l := cellAt(listW, sc.Height, 0, 0) + "," + number(sc.List)
	x := listW + 1
	for i, w := range Widths(sc.Width, listW, len(cols)) {
		c := cols[i]
		l += "," + cellAt(w, sc.Height, x, 0)
		if c.Code != "" && c.Agent != "" {
			agentH := agentHeight(sc.Height)
			codeH := sc.Height - agentH - 1
			l += "[" + cellAt(w, codeH, x, 0) + "," + number(c.Code) + "," + cellAt(w, agentH, x, codeH+1) + "," + number(c.Agent) + "]"
		} else {
			l += "," + number(c.first())
		}
		x += w + 1
	}
	l = cellAt(sc.Width, sc.Height, 0, 0) + "{" + l + "}"
	var sum uint16
	for _, b := range []byte(l) {
		sum = bits.RotateLeft16(sum, -1) + uint16(b)
	}
	return fmt.Sprintf("%04x,%s", sum, l)
}

// fit is the tmux command list that sets the list's pane to listW columns
// and each column but the last to its width of Widths; the last takes the
// rest. A column is never set narrower than one column, which tmux refuses.
func (sc Screen) fit(listW int) string {
	cmds := []string{"resize-pane -t " + sc.List + " -x " + strconv.Itoa(listW)}
	ws := Widths(sc.Width, listW, len(sc.Columns))
	for i, c := range sc.Columns {
		if i < len(ws)-1 {
			cmds = append(cmds, "resize-pane -t "+c.first()+" -x "+strconv.Itoa(max(ws[i], 1)))
		}
	}
	return strings.Join(cmds, " ; ")
}

// needLua answers how many columns a Neovim needs: its 'winwidth' and the
// columns of its current window before the text, for numbers, signs and
// folds (getwininfo()'s textoff, which Neovim 0.7.0 has; side-by-side
// requirement "One more session fits when each Neovim keeps its need";
// design.md of change 81, D 2).
const needLua = "return vim.o.winwidth + vim.fn.getwininfo(vim.fn.win_getid())[1].textoff"

// Need asks the Neovim e how many columns it needs, over its socket, and
// waits for its answer until ctx ends, with no clock of its own (side-by-side
// requirement "The room question waits for no clock"; ADR 0001).
func (s Server) Need(ctx context.Context, e Editor) (int, error) {
	v, err := callLua(ctx, e.Socket, needLua)
	if err != nil {
		return 0, err
	}
	n, ok := v.(int64)
	if !ok {
		return 0, fmt.Errorf("the Neovim on %s answers %v for its width", e.Socket, v)
	}
	return int(n), nil
}
