package tui

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

// Teal is the only fixed colour (draft ADR 0020, "Colour roles"): the logo's
// teal on a dark background (issue #72), and the logo's hue with a lightness
// of 28% on a light one (owner, OD 3, issue #72, 2026-12-25).
var (
	tealDark  = lipgloss.Color("#26CEB4")
	tealLight = lipgloss.Color("#167969")
)

// Styles without a colour (draft ADR 0020, "Colour roles"). Bold and faint
// only ever add to a mark or word that is already there, and stay without
// colour.
var (
	plainStyle = lipgloss.NewStyle()
	bold       = lipgloss.NewStyle().Bold(true)
	// grey is the terminal's normal text colour drawn faint, not its bright
	// black (owner, issue #72, 2026-12-25): what is quiet.
	grey = lipgloss.NewStyle().Faint(true)
)

// colour draws in c, unless NO_COLOR is set (requirement "The screen works
// without colour").
func (m Model) colour(c color.Color) lipgloss.Style {
	if m.noColor {
		return plainStyle
	}
	return plainStyle.Foreground(c)
}

// teal marks aphelion itself (requirement "Teal follows the terminal's
// background").
func (m Model) teal() lipgloss.Style {
	return m.colour(lipgloss.LightDark(!m.light)(tealLight, tealDark))
}

// amber, the terminal's yellow, marks what waits for the user (requirement
// "Amber is only for waiting").
func (m Model) amber() lipgloss.Style { return m.colour(lipgloss.Yellow) }

// red, the terminal's red, marks trouble (requirement "Red is only for
// trouble").
func (m Model) red() lipgloss.Style { return m.colour(lipgloss.Red) }

// waiting is the status of a session that waits for the user: bold, and
// amber on a dark background only, because yellow is hard to read on most
// light ones (owner, issue #72, 2026-12-25).
func (m Model) waiting() lipgloss.Style {
	if m.light {
		return bold
	}
	return m.amber().Bold(true)
}
