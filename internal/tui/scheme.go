package tui

// The window takes its colours from one of two schemes that aphelion brings
// along, Moonfly on a dark background and GitHub Light on a light one (draft
// ADR 0051; window-look requirement "The window takes its colours from a
// scheme"). A scheme is one table, so that another scheme is one more table
// (#82). Both projects are MIT licensed; their notices are kept beside this
// file, in LICENSE.moonfly and LICENSE.github-light, as the licences ask
// (window-look requirement "A scheme is a table with its source and
// licence").

// surface is a background that a part of the window lies on (draft ADR
// 0051, "The schemes"; draft ADR 0053, "Surfaces and title bars").
type surface int

const (
	surfacePane        surface = iota // the agent's pane, a question's field
	surfaceDetails                    // the details
	surfaceList                       // the list
	surfaceBar                        // title bars and the bottom line
	surfaceChip                       // the chip of a title bar without focus
	surfaceFocus                      // the title bar with the focus
	surfaceSelected                   // the selected row with the focus
	surfaceSelectedOff                // the selected row without the focus
	surfaceQuestion                   // a question
	surfaces                          // the number of surfaces
)

// kind is a kind of text, the quietest first, so that the kind after one is
// the next louder (draft ADR 0053, "Loudness").
type kind int

const (
	textQuiet  kind = iota // labels, times, states of resting sessions
	textSoft               // names of resting sessions, the key line's words, a fact
	textNormal             // names and values
	textStrong             // the name and phrase of a waiting session, a title
	kinds                  // the number of kinds of text
)

// meaning is one of the six colours that each mean one thing (draft ADR
// 0053, "One meaning for each colour"; window-look requirement "Each colour
// has one meaning").
type meaning int

const (
	meaningWait  meaning = iota // waits for the user: yellow
	meaningWork                 // works: green
	meaningBusy                 // busy with something else: magenta
	meaningKeys                 // where the keys go, and the keys: blue
	meaningPlace                // where the work is: cyan
	meaningLoss                 // goes wrong or gets lost: red
	meanings                    // the number of meanings
)

// swatch is a colour of a scheme as its project writes it, and its name
// there.
type swatch struct{ hex, name string }

// scheme is a table of colours with its source and licence (draft ADR 0051).
type scheme struct {
	name      string // as its project calls it
	project   string // where it comes from
	version   string // the version or commit it was taken from
	licence   string // its licence's SPDX identifier
	copyright string // its project's copyright line
	notice    string // the file beside this one that holds its licence
	light     bool   // made for a light background
	surfaces  [surfaces]swatch
	texts     [kinds]swatch
	onBadge   swatch // text on a badge or a chip
	meanings  [meanings]swatch
	waitBadge swatch // the badge of waiting, such as "3 waiting"
}

// moonfly is the scheme on a dark background, and while the background is
// not known (draft ADR 0051; owner, OD 2 of change 125's design.md). Its
// colours are those of lua/moonfly/init.lua at that commit.
var moonfly = scheme{
	name:      "Moonfly",
	project:   "github.com/bluz71/vim-moonfly-colors",
	version:   "commit 2b11ac6, 2026-12-19",
	licence:   "MIT",
	copyright: "Copyright (c) 2017-present vim-moonfly-colors authors",
	notice:    "LICENSE.moonfly",
	surfaces: [surfaces]swatch{
		surfacePane:        {"#080808", "black"},
		surfaceDetails:     {"#121212", "grey7"},
		surfaceList:        {"#212121", "grey13"},
		surfaceBar:         {"#2E2E2E", "grey18"},
		surfaceChip:        {"#444444", "grey27"},
		surfaceFocus:       {"#4D5D8D", "bay"},
		surfaceSelected:    {"#4D5D8D", "bay"},
		surfaceSelectedOff: {"#323437", "grey0"},
		surfaceQuestion:    {"#323437", "grey0"},
	},
	texts: [kinds]swatch{
		textQuiet:  {"#9E9E9E", "grey62"},
		textSoft:   {"#B2B2B2", "grey70"},
		textNormal: {"#C6C6C6", "white"},
		textStrong: {"#E4E4E4", "grey89"},
	},
	onBadge: swatch{"#1C1C1C", "grey11"},
	meanings: [meanings]swatch{
		meaningWait:  {"#E3C78A", "yellow"},
		meaningWork:  {"#8CC85F", "green"},
		meaningBusy:  {"#CF87E8", "violet"},
		meaningKeys:  {"#80A0FF", "blue"},
		meaningPlace: {"#79DAC8", "turquoise"},
		meaningLoss:  {"#FF5D5D", "red"},
	},
	waitBadge: swatch{"#E3C78A", "yellow"},
}

// githubLight is the scheme on a light background (draft ADR 0051). Its
// colours are those of src/tokens/base/color/light/light.json5 at that
// commit, and its cyan of display-light.json5 beside it; the selection
// surfaces are the lighter ones the owner chose (OD 6 of change 125's
// design.md).
var githubLight = scheme{
	name:      "GitHub Light",
	project:   "github.com/primer/primitives",
	version:   "11.10.1, commit 4f2d11b",
	licence:   "MIT",
	copyright: "Copyright (c) 2018 GitHub Inc.",
	notice:    "LICENSE.github-light",
	light:     true,
	surfaces: [surfaces]swatch{
		surfacePane:        {"#FFFFFF", "white"},
		surfaceDetails:     {"#F6F8FA", "neutral.1"},
		surfaceList:        {"#E6EAEF", "neutral.3"},
		surfaceBar:         {"#D1D9E0", "neutral.6"},
		surfaceChip:        {"#F6F8FA", "neutral.1"},
		surfaceFocus:       {"#80CCFF", "blue.2"},
		surfaceSelected:    {"#DDF4FF", "blue.0"},
		surfaceSelectedOff: {"#F6F8FA", "neutral.1"},
		surfaceQuestion:    {"#DDF4FF", "blue.0"},
	},
	texts: [kinds]swatch{
		textQuiet:  {"#59636E", "neutral.9"},
		textSoft:   {"#454C54", "neutral.10"},
		textNormal: {"#25292E", "neutral.12"},
		textStrong: {"#1F2328", "black"},
	},
	onBadge: swatch{"#FFFFFF", "white"},
	meanings: [meanings]swatch{
		meaningWait:  {"#7D4E00", "yellow.6"},
		meaningWork:  {"#116329", "green.6"},
		meaningBusy:  {"#6639BA", "purple.6"},
		meaningKeys:  {"#0550AE", "blue.6"},
		meaningPlace: {"#106E75", "display.teal.6"},
		meaningLoss:  {"#A40E26", "red.6"},
	},
	waitBadge: swatch{"#EAC54F", "yellow.2"},
}

// schemes are the schemes aphelion brings along.
var schemes = []*scheme{&moonfly, &githubLight}
