package tui

import (
	"image/color"
	"math"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
)

// Styles without a colour (draft ADR 0020, "Colour roles"). Bold only ever
// adds to a mark or word that is already there, and stays without colour.
var (
	plainStyle = lipgloss.NewStyle()
	bold       = lipgloss.NewStyle().Bold(true)
)

// minContrast is the least contrast text keeps with its surface: WCAG 2,
// level AA for normal text (issue #125, acceptance criteria; window-look
// requirement "Text and icons can be read on their surface").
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

// look is the scheme the window is drawn in now: GitHub Light once the
// terminal has reported a light background, else Moonfly, also while the
// background is not known; or nil, for no colour, with NO_COLOR and while a
// terminal that shows the window has fewer than 256 colours (draft ADR 0051,
// "Choosing the scheme" and "Colour depth"; window-look requirements "The
// terminal's background chooses the scheme", "Until the background is known
// the window is drawn in Moonfly" and "With fewer than 256 colours the
// window draws no colour").
func (m Model) look() *scheme {
	switch {
	case m.noColor || !m.deep():
		return nil
	case m.light:
		return &githubLight
	}
	return &moonfly
}

// deep says whether every terminal that shows the list has 256 colours or
// more: in the window as tmux says (askPalette), and false until it has
// said so; outside it as Bubble Tea's profile says, once it has reported one.
func (m Model) deep() bool {
	if m.win != nil {
		return m.palette
	}
	return m.profile == colorprofile.Unknown || m.profile >= colorprofile.ANSI256
}

// ink draws text of kind k on surface on, louder where k falls short there
// (scheme.text).
func (m Model) ink(k kind, on surface) lipgloss.Style {
	if s := m.look(); s != nil {
		return plainStyle.Foreground(s.text(k, on).colour())
	}
	return plainStyle
}

// word draws a word of meaning mn on surface on, strong where the meaning's
// colour falls short there (scheme.word).
func (m Model) word(mn meaning, on surface) lipgloss.Style {
	if s := m.look(); s != nil {
		return plainStyle.Foreground(s.word(mn, on).colour())
	}
	return plainStyle
}

// icon draws an icon or mark of meaning mn on surface on, strong where the
// meaning's colour falls short there (scheme.icon).
func (m Model) icon(mn meaning, on surface) lipgloss.Style {
	if s := m.look(); s != nil {
		return plainStyle.Foreground(s.icon(mn, on).colour())
	}
	return plainStyle
}

// waiting is the status of a session that waits for the user, on surface
// on: bold, in the scheme's yellow (draft ADR 0053, "One meaning for each
// colour").
func (m Model) waiting(on surface) lipgloss.Style { return m.word(meaningWait, on).Bold(true) }
