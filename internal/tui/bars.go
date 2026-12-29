package tui

// The title bars that tmux draws at the top of the list, the code and the
// agent, which the list makes from its scheme (ADR 0053, "Surfaces and
// title bars"; window-look requirements "Each area has a title bar", "A chip
// ends in a slant", "The list's title bar counts the sessions" and "The area
// with the focus is marked").

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/aphelion-labs/aphelion/internal/window"
)

// titleEdges is how many cells of a pane's width its title bar does not
// have: tmux draws the edge's line in two cells before it, and up to 3.5a two
// after it (screen_redraw_make_pane_status of tmux 3.2a, a width of sx - 4,
// and of 3.6, sx - 2).
const titleEdges = 4

// The kinds of the areas, as their title bars name them (window-look
// requirement "Each area has a title bar"), the key help's (ADR 0053,
// "Icons"), and what the agent's bar says once the agent has ended (agents
// requirement "The agent's title names its session").
const (
	kindList  = "Sessions"
	kindHelp  = "Keys"
	kindCode  = "Code"
	kindAgent = "Agent"
	agentGone = "ended"
)

// barGap pads a chip or badge, and stands after a chip's end; itemGap stands
// between the items after it, as in the pictures the owner chose (issue
// #125; ADR 0053, "Surfaces and title bars").
const (
	barGap  = " "
	itemGap = "  "
)

// chipEnd is the slanted end of a chip, drawn in the chip's colour on the
// bar: the upper left triangle of the Nerd Fonts' Powerline Extra set, one
// cell wide like the icons (ADR 0053, "Surfaces and title bars").
const chipEnd = "\ue0bc"

// paneBar is what the title bar of a pane of code or of an agent names: the
// session's name and folder, and for an agent the state of its session, nil
// until the hub lists it, or that the agent has ended.
type paneBar struct {
	pane         string
	agent, ended bool
	name, folder string
	state        *row
}

// barItem is a part of a title bar as a format of tmux, and its width.
type barItem struct {
	text string
	w    int
}

// barSurface is the surface of a title bar with the focus or without.
func barSurface(focus bool) surface {
	if focus {
		return surfaceFocus
	}
	return surfaceBar
}

// barFill starts a title bar on surface on: tmux fills the rest of the bar
// with it, also where the edge's style would leave another colour, as at the
// code above an agent (window.Server.Colours); without colour nothing.
func (m Model) barFill(on surface) string {
	if s := m.look(); s != nil {
		return "#[fill=" + s.surfaces[on].hex + "]"
	}
	return ""
}

// barText is text, a format of tmux, in the colour that fg gives on surface
// on, on that surface, and bold or not; without colour only bold.
func (m Model) barText(text string, on surface, bold bool, fg func(*scheme, surface) swatch) string {
	st := window.Style{Bold: bold}
	if s := m.look(); s != nil {
		st.Fg, st.Bg = fg(s, on).colour(), s.surfaces[on].colour()
	}
	return st.Format(text)
}

// textOf, wordOf and iconOf give barText the colour of a kind of text, of a
// meaning's word and of a meaning's icon (scheme.text, scheme.word and
// scheme.icon).
func textOf(k kind) func(*scheme, surface) swatch {
	return func(s *scheme, on surface) swatch { return s.text(k, on) }
}

func wordOf(mn meaning) func(*scheme, surface) swatch {
	return func(s *scheme, on surface) swatch { return s.word(mn, on) }
}

func iconOf(mn meaning) func(*scheme, surface) swatch {
	return func(s *scheme, on surface) swatch { return s.icon(mn, on) }
}

// barBadge is text bold on a badge of the colour that pick takes from the
// scheme, padded (badge).
func (m Model) barBadge(text string, pick func(*scheme) swatch) barItem {
	return m.barGround(barGap+text+barGap, pick)
}

// barGround is barBadge without the padding.
func (m Model) barGround(text string, pick func(*scheme) swatch) barItem {
	st := window.Style{Bold: true}
	if s := m.look(); s != nil {
		bg := pick(s)
		st.Fg, st.Bg = s.badgeText(bg).colour(), bg.colour()
	}
	return barItem{st.Format(text), ansi.StringWidth(text)}
}

// chip is an area's icon and kind at the start of its title bar, or its icon
// alone where kind is "": on the chip surface without the focus, on blue and
// bold with it, with a slanted end; without colour bold with the focus, and a
// space in place of the end, because there is no surface to end (window-look
// requirement "Without colour the icons and words carry everything").
func (m Model) chip(icon, kind string, focus bool) barItem {
	text := barGap + icon + iconGap
	if kind != "" {
		text += kind + barGap
	}
	on := barSurface(focus)
	st, end := window.Style{Bold: focus}, spaces(ansi.StringWidth(chipEnd))
	if s := m.look(); s != nil {
		bg, fg := s.surfaces[surfaceChip], s.text(textNormal, surfaceChip)
		if focus {
			bg = s.meanings[meaningKeys]
			fg = s.badgeText(bg)
		}
		st.Fg, st.Bg = fg.colour(), bg.colour()
		end = window.Style{Fg: bg.colour(), Bg: s.surfaces[on].colour()}.Format(chipEnd)
	}
	return barItem{st.Format(text) + end + m.barText(barGap, on, false, textOf(textNormal)), ansi.StringWidth(text + chipEnd + barGap)}
}

// barPad ends a title bar on surface on, so that tmux's line, which goes on
// after it without colour, does not touch its last item.
func (m Model) barPad(on surface) string { return m.barText(barGap, on, false, textOf(textNormal)) }

// barLine is chip and after it items, with itemGap between them, on surface
// on; an item without a width is left out.
func (m Model) barLine(on surface, chip barItem, items ...barItem) barItem {
	line, gap := chip, barItem{}
	for _, it := range items {
		if it.w == 0 {
			continue
		}
		line = barItem{line.text + gap.text + it.text, line.w + gap.w + it.w}
		gap = barItem{m.barText(itemGap, on, false, textOf(textNormal)), len(itemGap)}
	}
	return line
}

// waitingCount is the number of sessions that wait for the user.
func (m Model) waitingCount() int {
	n := 0
	for _, r := range m.rows {
		if r.need == needWaiting {
			n++
		}
	}
	return n
}

// troubles are what the list's title bar says, as a red badge, in place of
// the number of sessions (window-look requirement "The list's title bar
// counts the sessions").
var troubles = map[state]string{hubOff: "hub off", noDaemon: "no daemon", stopped: "daemon stopped"}

// listBar is the list's title bar with the focus or without: its chip, the
// number of sessions and the waiting count, or the trouble, as wide as the
// list's pane allows, dropping whole items, the number first, then the
// kind's word, the badge last (window-look requirement "The list's title bar
// counts the sessions").
func (m Model) listBar(focus bool) string {
	on := barSurface(focus)
	icon, kind := iconList, kindList
	if m.help {
		icon, kind = iconHelp, kindHelp
	}
	chip := m.chip(icon, kind, focus)
	var count, badge barItem
	if m.state == listing && !m.help {
		n := strconv.Itoa(len(m.evs))
		count = barItem{m.barText(n, on, false, textOf(textNormal)), len(n)}
	}
	if n := m.waitingCount(); n > 0 {
		badge = m.barBadge(fmt.Sprintf("%d waiting", n), waitBadge)
	}
	if t, ok := troubles[m.state]; ok {
		badge = m.barBadge(t, lossBadge)
	}
	line, room := m.barLine(on, chip, count, badge), m.width-titleEdges
	for _, less := range []barItem{m.barLine(on, chip, badge), m.barLine(on, m.chip(icon, "", focus), badge), badge, {}} {
		if line.w <= room {
			break
		}
		line = less
	}
	if line.w > 0 && line.w < room {
		line.text += m.barPad(on)
	}
	return m.barFill(on) + line.text
}

// bar is the title bar of the pane of p, with its folder apart, so that tmux
// leaves the folder out where the pane is too narrow for it (requirements
// "The code's title names its session" and "The agent's title names its
// session").
func (m Model) bar(p paneBar) window.Bar {
	b := window.Bar{}
	for _, focus := range []bool{false, true} {
		on := barSurface(focus)
		icon, kind := iconCode, kindCode
		if p.agent {
			icon, kind = iconAgent, kindAgent
		}
		items := []barItem{{m.barText(window.Literal(p.name), on, focus, textOf(textNormal)), ansi.StringWidth(p.name)}}
		if p.agent {
			items = append(items, m.agentState(p, on))
		}
		where := barItem{}
		if p.folder != "" {
			// After the bar's end, the rest of itemGap.
			where = barItem{
				m.barPad(on) + m.barText(iconFolder+iconGap, on, false, iconOf(meaningPlace)) +
					m.barText(window.Literal(p.folder), on, false, wordOf(meaningPlace)) + m.barPad(on),
				ansi.StringWidth(barGap + iconFolder + iconGap + p.folder + barGap),
			}
		}
		line := m.barLine(on, m.chip(icon, kind, focus), items...)
		text := m.barFill(on) + line.text + m.barPad(on)
		if focus {
			b.On, b.WhereOn = text, where.text
		} else {
			b.Off, b.WhereOff = text, where.text
		}
		b.Room = line.w + ansi.StringWidth(barGap) + where.w + titleEdges
		b.Short, b.Name = line.w+ansi.StringWidth(barGap), p.name
		_, b.State = p.shown()
		if focus {
			b.ShortOn = m.shortBar(p, focus)
		} else {
			b.ShortOff = m.shortBar(p, focus)
		}
	}
	return b
}

// shortBar is the title bar of the pane of p, with the focus or without, where
// the pane has no room for the whole one, as a format of tmux that chooses by
// the room for the title. Whole items leave, one after the other: the kind's
// word, as in the list's bar, then the word of an agent's state, whose icon
// stays on its ground, and then the name is shortened with tail and leaves
// where not one character of it fits. The area's icon and the state's never
// leave: at last they stand without padding. Every width is that of the items
// themselves (agents requirement "In a narrow title the state keeps its
// icon"; requirement "The code's title names its session").
func (m Model) shortBar(p paneBar, focus bool) string {
	on := barSurface(focus)
	part := func(text string) string { return strings.ReplaceAll(text, ",", "#,") } // the comma of a style (window.Fits)
	icon := iconCode
	if p.agent {
		icon = iconAgent
	}
	chip, both := m.chip(icon, "", focus), icon // both: the two icons without padding
	var gap, state, short, bare barItem
	if own, _ := p.shown(); own != "" {
		state, short, bare = m.agentStates(p, on)
		gap, both = barItem{m.barText(itemGap, on, false, textOf(textNormal)), len(itemGap)}, icon+iconGap
	}
	pad, name := ansi.StringWidth(barGap), part(m.barText("", on, focus, textOf(textNormal)))
	least := chip.w + short.w + pad // the two icons
	cut, first := least+gap.w+ansi.StringWidth(tail), 0
	for _, c := range p.name {
		first = ansi.StringWidth(string(c))
		break
	}
	nameW := ansi.StringWidth(p.name)
	return m.barFill(on) + window.Fits(least,
		part(chip.text)+
			window.Fits(least+gap.w+nameW, name+window.BarName+part(gap.text), window.Fits(cut+first, name+window.ShortName(cut, tail)+part(gap.text), ""))+
			window.Fits(chip.w+nameW+gap.w+state.w+pad, part(state.text), part(short.text))+part(m.barPad(on)),
		window.Fits(ansi.StringWidth(both)+bare.w, part(m.barText(both, on, false, textOf(textNormal))), "")+part(bare.text))
}

// agentState is the state of an agent's session in its title bar: a yellow
// badge while it waits, quiet text otherwise, that the agent has ended once
// it has, and nothing until the hub lists its session (agents requirement
// "The agent's title says what its session does").
func (m Model) agentState(p paneBar, on surface) barItem {
	icon, word := p.shown()
	if icon == "" {
		return barItem{}
	}
	text, w := icon+iconGap+window.Literal(word), ansi.StringWidth(icon+iconGap+word)
	if p.waits() {
		return barItem{m.barBadge(text, waitBadge).text, w + ansi.StringWidth(barGap+barGap)}
	}
	return barItem{m.barText(text, on, false, textOf(textQuiet)), w}
}

// agentStates are agentState for a bar's short form (window.BarState), the
// same without its word, and that without the padding of a badge.
func (m Model) agentStates(p paneBar, on surface) (state, short, bare barItem) {
	icon, _ := p.shown()
	named := icon + iconGap + window.BarState
	if p.waits() {
		state, short, bare = m.barBadge(named, waitBadge), m.barBadge(icon, waitBadge), m.barGround(icon, waitBadge)
	} else {
		quiet := func(text string) string { return m.barText(text, on, false, textOf(textQuiet)) }
		state, bare = barItem{text: quiet(named)}, barItem{quiet(icon), ansi.StringWidth(icon)}
		short = bare
	}
	state.w = m.agentState(p, on).w
	return state, short, bare
}

// shown are the icon and the word of the state that the bar of p shows, ""
// for code and until the hub lists the agent's session.
func (p paneBar) shown() (icon, word string) {
	switch {
	case p.ended:
		return iconExited, agentGone
	case p.state != nil:
		return stateIcon(*p.state), listStatus(*p.state)
	}
	return "", ""
}

// waits says whether the agent of p runs and waits for the user.
func (p paneBar) waits() bool { return !p.ended && p.state != nil && p.state.need == needWaiting }

// barState is the row whose state an agent's bar shows, made from the
// status the hub serves for its session.
func barState(status string) *row {
	return &row{status: Clean(status), need: need(status)}
}

// listBarKey stands for the list's pane among the bars the list has given
// the window.
const listBarKey = ""

// ground is the style of an agent's pane: the scheme's pane surface and
// normal text, Moonfly's while the terminal's background is not known (look),
// and none without colour, so that what the agent draws without a colour of
// its own has the window's look and its own colours stay as they are
// (window-look requirements "The agent's pane takes the scheme's background"
// and "Until the background is known the window is drawn in Moonfly";
// design.md of change 125, OD 2).
func (m Model) ground() window.Style {
	s := m.look()
	if s == nil {
		return window.Style{}
	}
	return window.Style{Fg: s.text(textNormal, surfacePane).colour(), Bg: s.surfaces[surfacePane].colour()}
}

// dress gives the window the title bars of the list and of each pane of code
// and of an agent, each agent's pane its ground, and the key line the keys
// of the question shown and whether a row is selected, that changed since it
// last did.
func (m *Model) dress() {
	if m.win == nil {
		return
	}
	bars := map[string]window.Bar{listBarKey: {On: m.listBar(true), Off: m.listBar(false)}}
	for _, p := range m.bars {
		bars[p.pane] = m.bar(p)
	}
	given := make(map[string]window.Bar, len(bars))
	for pane, b := range bars {
		if m.dressed[pane] == b {
			given[pane] = b
			continue
		}
		set := func() error { return m.win.SetBar(pane, b) }
		if pane == listBarKey {
			set = func() error { return m.win.SetListBar(b) }
		}
		if err := set(); err != nil {
			m.note = err.Error()
			continue
		}
		given[pane] = b
	}
	m.dressed = given
	grounds, st := map[string]window.Style{}, m.ground()
	for _, p := range m.bars {
		if !p.agent {
			continue
		}
		if m.grounds[p.pane] != st {
			if err := m.win.SetGround(p.pane, st); err != nil {
				m.note = err.Error()
				continue
			}
		}
		grounds[p.pane] = st
	}
	m.grounds = grounds
	if yes := m.hasList(); yes != m.selected {
		if err := m.win.SelectedRow(yes); err != nil {
			m.note = err.Error()
			return
		}
		m.selected = yes
	}
	if asked := m.askedKeys(); !slices.Equal(asked, m.keysAsked) {
		if err := m.win.AskKeys(asked); err != nil {
			m.note = err.Error()
			return
		}
		m.keysAsked = asked
	}
}
