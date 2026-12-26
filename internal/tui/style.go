package tui

import (
	"image/color"
	"math"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
)

// Teal is the only fixed colour (draft ADR 0020, "Colour roles"): the logo's
// teal on a dark background (issue #72), and the logo's hue with a lightness
// of 28% on a light one (owner, OD 3, issue #72, 2026-12-25).
var (
	tealDark  = lipgloss.Color("#26CEB4")
	tealLight = lipgloss.Color("#167969")
)

// Styles without a colour (draft ADR 0020, "Colour roles"). Bold only ever
// adds to a mark or word that is already there, and stays without colour.
var (
	plainStyle = lipgloss.NewStyle()
	bold       = lipgloss.NewStyle().Bold(true)
)

// minContrast is the least contrast the grey keeps with the background
// (owner decision, issue #84, 2026-12-25): WCAG 2, level AA for normal text,
// as for the teal of draft ADR 0020.
const minContrast = 4.5

// The WCAG 2 relative luminance of an sRGB colour and the contrast ratio of
// two colours, with the values of their definitions (WCAG 2.2, glossary,
// "relative luminance" and "contrast ratio").
const (
	channelMax  = 255     // an 8-bit sRGB channel at full strength
	linearBelow = 0.04045 // a channel at or below it is linear...
	linearSlope = 12.92   // ...and divided by this
	gammaOffset = 0.055   // else ((c + gammaOffset) / gammaScale) ^ gamma
	gammaScale  = 1.055
	gamma       = 2.4
	weightRed   = 0.2126
	weightGreen = 0.7152
	weightBlue  = 0.0722
	flare       = 0.05 // added to both luminances of the contrast ratio
)

// colour draws in c, unless NO_COLOR is set (requirement "The screen works
// without colour").
func (m Model) colour(c color.Color) lipgloss.Style {
	if m.noColor {
		return plainStyle
	}
	return plainStyle.Foreground(c)
}

// The greys of the 256-colour palette, 232 to 255, from #080808 to #EEEEEE.
// A terminal shows them as xterm does unless its user changed them, whether
// it has 24-bit colour or not, and a tmux between passes them on as they are
// (draft ADR 0050).
const (
	firstGrey ansi.IndexedColor = 232
	greys     ansi.IndexedColor = 24
)

// grey draws what is quiet (requirement "Grey is for what is quiet"): in
// greyOf the terminal's colours once the terminal has reported both and has
// 256 colours, in the window as the window says (askPalette), else in the
// normal text colour (requirement "Quiet text falls back to the normal text
// colour").
func (m Model) grey() lipgloss.Style {
	if m.profile < colorprofile.ANSI256 || m.win != nil && !m.palette || m.text == nil || m.background == nil {
		return plainStyle
	}
	g := greyOf(m.text, m.background)
	if g == nil {
		return plainStyle
	}
	return m.colour(g)
}

// greyOf is the grey of the palette with the least contrast with bg that is
// at least minContrast and less than the contrast of text, or nil when there
// is none (draft ADR 0050).
func greyOf(text, bg color.Color) color.Color {
	b := rgbaOf(bg)
	var quietest color.Color
	least := contrast(rgbaOf(text), b)
	for i := range greys {
		g := firstGrey + i
		if c := contrast(rgbaOf(g), b); c >= minContrast && c < least {
			quietest, least = g, c
		}
	}
	return quietest
}

// rgbaOf is c with 8 bits per channel.
func rgbaOf(c color.Color) color.RGBA { return color.RGBAModel.Convert(c).(color.RGBA) }

// luminance is the WCAG 2 relative luminance of c.
func luminance(c color.RGBA) float64 {
	lin := func(v uint8) float64 {
		s := float64(v) / channelMax
		if s <= linearBelow {
			return s / linearSlope
		}
		return math.Pow((s+gammaOffset)/gammaScale, gamma)
	}
	return weightRed*lin(c.R) + weightGreen*lin(c.G) + weightBlue*lin(c.B)
}

// contrast is the WCAG 2 contrast ratio of a and b.
func contrast(a, b color.RGBA) float64 {
	la, lb := luminance(a), luminance(b)
	return (max(la, lb) + flare) / (min(la, lb) + flare)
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
