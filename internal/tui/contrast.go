package tui

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

// minIconContrast is the least contrast an icon keeps with its surface: WCAG
// 2.1, success criterion 1.4.11, "Non-text contrast", for graphical objects
// (draft ADR 0053, "Loudness"). Text keeps minContrast.
const minIconContrast = 3

// rgba is the colour of s.
func (s swatch) rgba() color.RGBA { return rgbaOf(s.colour()) }

// colour is s as lipgloss draws it, in 24-bit colour.
func (s swatch) colour() color.Color { return lipgloss.Color(s.hex) }

// readable says whether fg keeps at least need with bg as written and after
// tmux rounds both to the 256-colour palette, because aphelion cannot know
// whether a tmux on the way rounds (design.md of change 125, D 5 and D 6).
func readable(fg, bg color.RGBA, need float64) bool {
	return contrast(fg, bg) >= need && contrast(rounded(fg), rounded(bg)) >= need
}

// firstReadable is the first of cs that keeps need with bg, or the last of them.
func firstReadable(bg color.RGBA, need float64, cs ...swatch) swatch {
	for _, c := range cs[:len(cs)-1] {
		if readable(c.rgba(), bg, need) {
			return c
		}
	}
	return cs[len(cs)-1]
}

// louder are the kinds of text from k to strong, k first.
func (s *scheme) louder(k kind) []swatch { return s.texts[k:] }

// text is the colour of text of kind k on surface on: k's colour, or that of
// the next louder kind that keeps minContrast there (window-look requirement
// "Louder text where a colour falls short").
func (s *scheme) text(k kind, on surface) swatch {
	return firstReadable(s.surfaces[on].rgba(), minContrast, s.louder(k)...)
}

// textIcon is the colour of a mark of kind k on surface on, such as the quiet
// selection mark: k's colour, or that of the next louder kind that keeps
// minIconContrast there.
func (s *scheme) textIcon(k kind, on surface) swatch {
	return firstReadable(s.surfaces[on].rgba(), minIconContrast, s.louder(k)...)
}

// word is the colour of a word of meaning m on surface on: m's colour, or
// strong text where m's falls short of minContrast (window-look requirement
// "Louder text where a colour falls short").
func (s *scheme) word(m meaning, on surface) swatch {
	return firstReadable(s.surfaces[on].rgba(), minContrast, s.meanings[m], s.texts[textStrong])
}

// icon is the colour of an icon of meaning m on surface on: m's colour where
// it keeps minIconContrast, else strong text (window-look requirement
// "Louder text where a colour falls short").
func (s *scheme) icon(m meaning, on surface) swatch {
	return firstReadable(s.surfaces[on].rgba(), minIconContrast, s.meanings[m], s.texts[textStrong])
}

// badgeText is the colour of text on a badge or chip of colour bg, such as
// the waiting badge or the blue chip: the scheme's text for badges, or strong
// text where that falls short of minContrast.
func (s *scheme) badgeText(bg swatch) swatch {
	return firstReadable(bg.rgba(), minContrast, s.onBadge, s.texts[textStrong])
}

// The 256-colour palette as tmux rounds a 24-bit colour to it for a terminal
// without 24-bit colour: its 6x6x6 cube and its 24 greys, by colour_find_rgb,
// colour_to_6cube and colour_dist_sq of tmux's colour.c, which are the same
// from 3.2a to 3.6 (design.md of change 125, D 6), and their values as tmux
// and xterm hold them (colour_256toRGB; draft ADR 0050, "Is the ramp the
// same everywhere?").
const (
	cubeFirst  = 16  // the palette's index of the cube's first colour
	cubeSide   = 6   // levels on each side of the cube
	cubeLevel1 = 48  // a channel below it is on the cube's level 0
	cubeLevel2 = 114 // a channel below it, and not below cubeLevel1, on level 1
	cubeOffset = 35  // any other channel is on level (v - cubeOffset) / cubeStep
	cubeStep   = 40
	greyFirst  = 232 // the palette's index of the first grey
	greyLast   = 23  // the last grey's place among the 24
	greyTop    = 238 // an average of the channels above it takes the last grey
	greyBias   = 3   // any other takes grey (average - greyBias) / greyStep
	greyStep   = 10  // the step between two greys, which start at greyStart
	greyStart  = 8
	channels   = 3 // red, green and blue, averaged for the grey
)

// cubeLevels are the values of the cube's six levels (q2c in tmux's
// colour_find_rgb).
var cubeLevels = [cubeSide]int{0x00, 0x5f, 0x87, 0xaf, 0xd7, 0xff}

// cubeOf is the cube's level of a channel's value v.
func cubeOf(v int) int {
	switch {
	case v < cubeLevel1:
		return 0
	case v < cubeLevel2:
		return 1
	}
	return (v - cubeOffset) / cubeStep
}

// distance is the square of the distance of two colours.
func distance(r1, g1, b1, r2, g2, b2 int) int {
	return (r1-r2)*(r1-r2) + (g1-g2)*(g1-g2) + (b1-b2)*(b1-b2)
}

// tmuxIndex is the colour of the 256-colour palette that tmux sends for c to
// a terminal without 24-bit colour, as colour_find_rgb finds it.
func tmuxIndex(c color.RGBA) int {
	r, g, b := int(c.R), int(c.G), int(c.B)
	qr, qg, qb := cubeOf(r), cubeOf(g), cubeOf(b)
	cr, cg, cb := cubeLevels[qr], cubeLevels[qg], cubeLevels[qb]
	cube := cubeFirst + cubeSide*cubeSide*qr + cubeSide*qg + qb
	if cr == r && cg == g && cb == b {
		return cube
	}
	gi := greyLast
	if avg := (r + g + b) / channels; avg <= greyTop {
		gi = (avg - greyBias) / greyStep
	}
	grey := greyStart + greyStep*gi
	if distance(grey, grey, grey, r, g, b) < distance(cr, cg, cb, r, g, b) {
		return greyFirst + gi
	}
	return cube
}

// paletteRGB is colour i of the 256-colour palette, from cubeFirst on.
func paletteRGB(i int) color.RGBA {
	if i >= greyFirst {
		v := uint8(greyStart + greyStep*(i-greyFirst))
		return color.RGBA{R: v, G: v, B: v, A: channelMax}
	}
	i -= cubeFirst
	return color.RGBA{
		R: uint8(cubeLevels[i/(cubeSide*cubeSide)]),
		G: uint8(cubeLevels[i/cubeSide%cubeSide]),
		B: uint8(cubeLevels[i%cubeSide]),
		A: channelMax,
	}
}

// rounded is c as a terminal with 256 colours shows it behind tmux.
func rounded(c color.RGBA) color.RGBA { return paletteRGB(tmuxIndex(c)) }
