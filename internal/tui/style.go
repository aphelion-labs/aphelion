package tui

import (
	"image/color"
	"math"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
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

// inkIcon draws a mark of kind k on surface on, such as the quiet selection
// mark, louder where k falls short of an icon's contrast there
// (scheme.textIcon).
func (m Model) inkIcon(k kind, on surface) lipgloss.Style {
	if s := m.look(); s != nil {
		return plainStyle.Foreground(s.textIcon(k, on).colour())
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

// badge draws text bold on a badge of the colour that pick takes from the
// scheme, such as the waiting count on the yellow of waitBadge, in the text
// that keeps minContrast there; without colour only bold (draft ADR 0053,
// "Surfaces and title bars").
func (m Model) badge(pick func(*scheme) swatch, text string) string {
	if s := m.look(); s != nil {
		bg := pick(s)
		return bold.Foreground(s.badgeText(bg).colour()).Background(bg.colour()).Render(text)
	}
	return bold.Render(text)
}

// waitBadge and lossBadge are the colours of the badges of waiting and of
// trouble (design.md of change 125, D 2 and D 5).
func waitBadge(s *scheme) swatch { return s.waitBadge }
func lossBadge(s *scheme) swatch { return s.meanings[meaningLoss] }

// keysBadge is the colour of a question's heading (design.md of change 125,
// D 2: blue for a question's heading).
func keysBadge(s *scheme) swatch { return s.meanings[meaningKeys] }

// reset ends every style that lipgloss draws.
const reset = "\x1b[m"

// on is text drawn w cells wide on surface s: cut with … where it is wider,
// filled with spaces where it is narrower, and in a scheme with s's
// background and normal text under every cell, also after each part of text
// that sets a style of its own, so that no cell shows the terminal's own
// colours (window-look requirement "Each part of the window has a surface of
// its own"; draft ADR 0053, "Surfaces and title bars").
func (m Model) on(s surface, w int, text string) string {
	text = cut(text, w)
	text += spaces(w - ansi.StringWidth(text))
	sc := m.look()
	if sc == nil {
		return text
	}
	ground := ansi.Style{}.ForegroundColor(sc.text(textNormal, s).colour()).BackgroundColor(sc.surfaces[s].colour()).String()
	return ground + strings.ReplaceAll(text, reset, reset+ground) + reset
}

// onEach is each of lines drawn w cells wide on surface s (on).
func (m Model) onEach(s surface, w int, lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = m.on(s, w, l)
	}
	return out
}

// filled is lines with empty lines w cells wide on surface s added until
// there are n.
func (m Model) filled(lines []string, s surface, w, n int) []string {
	for len(lines) < n {
		lines = append(lines, m.on(s, w, ""))
	}
	return lines
}
