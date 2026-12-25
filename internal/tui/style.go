package tui

import "charm.land/lipgloss/v2"

// Styles of the screen (draft ADR 0020, "Colour roles"). Bold and faint only
// ever add to a mark or word that is already there.
var (
	plainStyle = lipgloss.NewStyle()
	bold       = lipgloss.NewStyle().Bold(true)
	grey       = lipgloss.NewStyle().Faint(true) // what is quiet
)

// teal marks aphelion itself.
func (m Model) teal() lipgloss.Style { return plainStyle }

// amber marks what waits for the user.
func (m Model) amber() lipgloss.Style { return plainStyle }

// red marks trouble.
func (m Model) red() lipgloss.Style { return plainStyle }

// waiting is the status of a session that waits for the user: bold.
func (m Model) waiting() lipgloss.Style { return bold }
