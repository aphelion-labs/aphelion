package tui

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/exp/teatest/v2"

	"github.com/aphelion-labs/aphelion/internal/session"
)

// Foreground colours as the screen writes them: the terminal's yellow and
// red, and the two teals of draft ADR 0020.
const (
	fgYellow    = "33"
	fgRed       = "31"
	fgTealDark  = "38;2;38;206;180" // #26CEB4
	fgTealLight = "38;2;22;121;105" // #167969
)

// sgr matches a Select Graphic Rendition sequence, and styled a text drawn
// between one and a reset, as lipgloss draws each styled word.
var (
	sgr    = regexp.MustCompile(`\x1b\[([0-9;]*)m`)
	styled = regexp.MustCompile(`\x1b\[([0-9;]*)m([^\x1b]*)\x1b\[m`)
)

// look is how a text is drawn.
type look struct {
	fg          string // the foreground colour's parameters, or "" for none
	bold, faint bool
}

// lookOf reads the parameters of one SGR sequence.
func lookOf(params string) look {
	var l look
	ps := strings.Split(params, ";")
	for i := 0; i < len(ps); i++ {
		switch p := ps[i]; {
		case p == "1":
			l.bold = true
		case p == "2":
			l.faint = true
		case p == "38" && i+1 < len(ps) && ps[i+1] == "2": // 38;2;r;g;b
			l.fg = strings.Join(ps[i:i+5], ";")
			i += 4
		case p == "38": // 38;5;n
			l.fg = strings.Join(ps[i:i+3], ";")
			i += 2
		case len(p) == 2 && (p[0] == '3' || p[0] == '9') && p != "39":
			l.fg = p
		}
	}
	return l
}

// segment is a styled text on screen.
type segment struct {
	look
	text string
}

// segments are the styled texts of screen, in order.
func segments(screen string) []segment {
	var out []segment
	for _, m := range styled.FindAllStringSubmatch(screen, -1) {
		out = append(out, segment{lookOf(m[1]), m[2]})
	}
	return out
}

// drawnIn are the texts of screen drawn in the foreground fg, sorted.
func drawnIn(screen, fg string) []string {
	var out []string
	for _, s := range segments(screen) {
		if s.fg == fg {
			out = append(out, s.text)
		}
	}
	slices.Sort(out)
	return out
}

// lookAt is how text is drawn on screen; it fails when text is not styled.
func lookAt(t *testing.T, screen, text string) look {
	t.Helper()
	for _, s := range segments(screen) {
		if s.text == text {
			return s.look
		}
	}
	t.Fatalf("%q is not styled on screen:\n%q", text, screen)
	return look{}
}

// coloured reports whether any sequence on screen sets a colour.
func coloured(screen string) bool {
	for _, m := range sgr.FindAllStringSubmatch(screen, -1) {
		if lookOf(m[1]).fg != "" {
			return true
		}
	}
	return false
}

// onLight is m after the terminal reported a light background.
func onLight(m Model) Model { return update(m, tea.BackgroundColorMsg{Color: color.White}) }

// theme is a terminal's text colour and background, as issue #84 measured
// them.
type theme struct{ text, background color.Color }

var (
	latte          = theme{lipgloss.Color("#4C4F69"), lipgloss.Color("#EFF1F5")} // Catppuccin Latte
	nord           = theme{lipgloss.Color("#D8DEE9"), lipgloss.Color("#2E3440")}
	solarizedLight = theme{lipgloss.Color("#657B83"), lipgloss.Color("#FDF6E3")}
	solarizedDark  = theme{lipgloss.Color("#839496"), lipgloss.Color("#002B36")}
)

// reported is m on a true-colour terminal after it reported the colours of
// th, and in a window whose terminals all have 256 colours.
func reported(m Model, th theme) Model {
	m = update(update(m, tea.ColorProfileMsg{Profile: colorprofile.TrueColor}), paletteMsg(true))
	m = update(m, tea.ForegroundColorMsg{Color: th.text})
	return update(m, tea.BackgroundColorMsg{Color: th.background})
}

// greyFg is the foreground parameters the screen writes for the grey on th.
func greyFg(th theme) string {
	return fmt.Sprintf("38;5;%d", greyOf(th.text, th.background))
}

// The quiet texts of drawing A with no row selected: idle, idle 60s+ and
// exited rows, and the labels, the folder, the branch and the key hint of the
// details of the first row.
var (
	quietRows  = []string{"Nightly dependency au…", "idle 60s+", "old-port-test", "exited"}
	quietWords = []string{labelRunning, labelWhy, labelFolder, labelBranch, "…work/aphelion/.worktrees/9-tui-list", "9-tui-live-list-of-the-sessions-on-…", "? keys · q quit"}
)

// checkQuiet fails unless every quiet text of drawing A, and the lines, are
// on scr, drawn in fg ("" for the normal text colour) and not bold.
func checkQuiet(t *testing.T, scr, fg string) {
	t.Helper()
	for _, text := range append(append([]string{lineV}, quietRows...), quietWords...) {
		if !strings.Contains(ansi.Strip(scr), text) {
			t.Errorf("%q is not on screen", text)
			continue
		}
		if fg != "" {
			lookAt(t, scr, text)
		}
		for _, s := range segments(scr) {
			if s.text == text && (s.fg != fg || s.bold) {
				t.Errorf("%q drawn %+v, want %q and not bold", text, s.look, fg)
			}
		}
	}
}

// The waiting statuses of drawing A, in the list and in the details.
var waitingWords = []string{"permission", "question", "Waiting for your permission"}

// Amber marks only waiting: on a dark background the ! marks, the count and
// the waiting statuses, bold; on a light one only the ! marks and the count,
// and the statuses bold in the normal colour (requirement "Amber is only for
// waiting", AC2).
func TestAmber(t *testing.T) {
	dark := listed(smallW, smallH, drawn()...)
	want := slices.Sorted(slices.Values(append([]string{markWaiting, markWaiting, "2 waiting"}, waitingWords...)))
	if got := drawnIn(dark.screen(), fgYellow); !slices.Equal(got, want) {
		t.Errorf("amber on dark %q, want %q", got, want)
	}
	light := onLight(dark)
	if got, want := drawnIn(light.screen(), fgYellow), []string{markWaiting, markWaiting, "2 waiting"}; !slices.Equal(got, want) {
		t.Errorf("amber on light %q, want %q", got, want)
	}
	for _, w := range waitingWords {
		if l := lookAt(t, dark.screen(), w); !l.bold {
			t.Errorf("%q on dark is not bold", w)
		}
		if l := lookAt(t, light.screen(), w); !l.bold || l.fg != "" {
			t.Errorf("%q on light drawn %+v, want bold with no colour", w, l)
		}
	}
}

// greysOn are common themes with their text colour and background, from
// mbadolato/iTerm2-Color-Schemes (read 2026-12-26), and the grey of the
// palette on them, worked out by a program other than this one; 0 where no
// grey has at least 4.5:1 and less than the text (draft ADR 0050).
var greysOn = []struct {
	name, text, background string
	grey                   ansi.IndexedColor
}{
	{"Atom One Dark", "#ABB2BF", "#21252B", 246},
	{"Atom One Light", "#383A42", "#FAFAFA", 242},
	{"Builtin Dark", "#BBBBBB", "#000000", 243},
	{"Builtin Light", "#000000", "#FFFFFF", 243},
	{"Catppuccin Latte", "#4C4F69", "#EFF1F5", 242},
	{"Catppuccin Mocha", "#CDD6F4", "#1E1E2E", 245},
	{"Dracula", "#F8F8F2", "#282A36", 246},
	{"GitHub Light Default", "#1F2328", "#FFFFFF", 243},
	{"Gruvbox Dark", "#EBDBB2", "#282828", 246},
	{"Gruvbox Light", "#3C3836", "#FBF1C7", 242},
	{"Nord", "#D8DEE9", "#2E3440", 247},
	{"Solarized Dark Higher Contrast", "#9CC2C3", "#001E27", 245},
	{"TokyoNight", "#C0CAF5", "#1A1B26", 245},
	{"Ubuntu", "#EEEEEC", "#300A24", 245},
	{"iTerm2 Solarized Dark", "#839496", "#002B36", 0},
	{"iTerm2 Solarized Light", "#657B83", "#FDF6E3", 0},
}

// The grey is the one of the palette's 24 that is quietest and still has at
// least 4.5:1 with the background and less than the text, on every theme
// where one does; else there is none (requirements "Grey is for what is
// quiet" and "Quiet text falls back to the normal text colour").
func TestGreyOf(t *testing.T) {
	for _, th := range greysOn {
		t.Run(th.name, func(t *testing.T) {
			tx, bg := rgbaOf(lipgloss.Color(th.text)), rgbaOf(lipgloss.Color(th.background))
			got := greyOf(tx, bg)
			if th.grey == 0 {
				if got != nil {
					t.Fatalf("grey %v, want none", got)
				}
				return
			}
			if got != th.grey {
				t.Fatalf("grey %v, want %d", got, th.grey)
			}
			c := contrast(rgbaOf(got), bg)
			if c < minContrast || c >= contrast(tx, bg) {
				t.Errorf("the grey has %.2f:1, want at least %.1f and less than the text's %.2f", c, minContrast, contrast(tx, bg))
			}
			for i := range greys {
				if o := contrast(rgbaOf(firstGrey+i), bg); o >= minContrast && o < c {
					t.Errorf("grey %d has %.2f:1, quieter than the %.2f:1 of %d", firstGrey+i, o, c, got)
				}
			}
		})
	}
}

// Idle, idle 60s+ and exited rows, labels, folders, branches, lines and the
// key hint are drawn in the grey of the reported colours, on a light and on a
// dark background; selected, the row's mark and name are teal and its status
// stays grey (requirement "Grey is for what is quiet", scenarios "Grey on a
// light background", "Grey on a dark background", "Idle and exited are grey"
// and "Grey on a selected row").
func TestGrey(t *testing.T) {
	for name, th := range map[string]theme{"latte": latte, "nord": nord} {
		t.Run(name, func(t *testing.T) {
			m := reported(listed(smallW, smallH, drawn()...), th)
			fg := greyFg(th)
			checkQuiet(t, m.screen(), fg)

			sel := press(m, "j", "j", "j", "j").screen() // Nightly dependency audit, idle 60s+
			teal := fgTealDark
			if m.light {
				teal = fgTealLight
			}
			for _, text := range []string{markSelected, "Nightly dependency au…"} {
				if l := lookAt(t, sel, text); l.fg != teal {
					t.Errorf("selected %q drawn %+v, want teal", text, l)
				}
			}
			if l := lookAt(t, sel, "idle 60s+"); l.fg != fg {
				t.Errorf("selected status drawn %+v, want grey %s", l, fg)
			}
		})
	}
}

// Quiet text is drawn in the normal text colour when the text has less than
// 4.5:1 or no grey of the palette has less than it, when the terminal
// reported neither colour or only its background, with 16 colours, and with
// NO_COLOR; the screen is drawn without waiting for an answer (requirement
// "Quiet text falls back to the normal text colour"). With 256 colours it is
// drawn in the same grey as with 24-bit colour (its scenario "256 colours").
func TestGreyFallsBack(t *testing.T) {
	m := listed(smallW, smallH, drawn()...)
	noColour := reported(m, nord)
	noColour.noColor = true
	cases := map[string]struct {
		m  Model
		fg string
	}{
		"text already below 4.5:1": {reported(m, solarizedLight), ""},
		"no grey below the text":   {reported(m, solarizedDark), ""},
		"no answer":                {update(m, tea.ColorProfileMsg{Profile: colorprofile.TrueColor}), ""},
		"no profile and no answer": {m, ""},
		"only the background": {
			update(update(m, tea.ColorProfileMsg{Profile: colorprofile.TrueColor}), tea.BackgroundColorMsg{Color: nord.background}), "",
		},
		"sixteen colours": {update(reported(m, nord), tea.ColorProfileMsg{Profile: colorprofile.ANSI}), ""},
		"256 colours":     {update(reported(m, nord), tea.ColorProfileMsg{Profile: colorprofile.ANSI256}), greyFg(nord)},
		"NO_COLOR":        {noColour, ""},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if plain(c.m) != plain(reported(m, nord)) {
				t.Errorf("the screen has other characters than with the grey")
			}
			checkQuiet(t, c.m.screen(), c.fg)
		})
	}
}

// A running program draws quiet text in the normal text colour before the
// terminal answers, and redraws it in the grey when both colours arrive,
// with no key pressed (requirement "Quiet text falls back to the normal text
// colour", scenario "The answer comes later"; issue #84, acceptance
// criterion 4).
func TestGreyAnswerLater(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	sock := sockIn(shortDir(t))
	serve(t, sock, drawn()...)
	tm, shot := run(t, sock, smallW, smallH)
	shot.waitText(t, "6 sessions")
	checkQuiet(t, shot.styled(), "")
	tm.Send(tea.ColorProfileMsg{Profile: colorprofile.TrueColor})
	tm.Send(tea.ForegroundColorMsg{Color: latte.text})
	tm.Send(tea.BackgroundColorMsg{Color: latte.background})
	grey := greyFg(latte)
	shot.wait(t, "draw idle in the grey", func(string) bool {
		for _, s := range segments(shot.styled()) {
			if s.text == "idle 60s+" {
				return s.fg == grey
			}
		}
		return false
	})
	quit(t, tm)
}

// Init asks the terminal for its text colour and its background, and the
// model keeps both answers and the colour profile (design D2 of change 84).
func TestColourReports(t *testing.T) {
	msgs := make(chan tea.Msg)
	close(msgs)
	m := Model{follow: func() tea.Msg { return nil }, msgs: msgs}
	batch, ok := m.Init()().(tea.BatchMsg)
	if !ok {
		t.Fatal("Init does not return a batch")
	}
	var asked []tea.Msg
	for _, cmd := range batch {
		msg := cmd()
		asked = append(asked, msg)
		if b, ok := msg.(tea.BatchMsg); ok { // askColours
			for _, c := range b {
				asked = append(asked, c())
			}
		}
	}
	for name, want := range map[string]tea.Msg{"text colour": tea.RequestForegroundColor(), "background": tea.RequestBackgroundColor()} {
		if !slices.Contains(asked, want) {
			t.Errorf("Init does not ask for the %s", name)
		}
	}
	m = reported(m, latte)
	if m.text != latte.text || m.background != latte.background || m.profile != colorprofile.TrueColor {
		t.Errorf("kept %v on %v with %v, want %v on %v with true colour", m.text, m.background, m.profile, latte.text, latte.background)
	}
}

// No screen holds the faint attribute: in no state, with or without colour,
// before or after the terminal reports its colours (requirement "Grey is for
// what is quiet", scenario "No faint text"; issue #84, acceptance criterion
// 3).
func TestNoDimText(t *testing.T) {
	var screens []Model
	for _, st := range []state{starting, hubOff, noDaemon, stopped} {
		screens = append(screens, update(update(Model{}, tea.WindowSizeMsg{Width: smallW, Height: smallH}), stateMsg(st)))
	}
	list := listed(smallW, smallH, drawn()...)
	screens = append(screens, list, press(list, "j", "j", "j", "j"), press(list, "?"), listed(narrowW, shortH, twelve()...))
	for _, m := range screens {
		for _, mm := range []Model{
			m,
			update(m, tea.BackgroundColorMsg{Color: latte.background}),
			reported(m, latte), reported(m, nord), reported(m, solarizedLight),
			update(reported(m, nord), tea.ColorProfileMsg{Profile: colorprofile.ANSI}),
			update(reported(m, nord), tea.ColorProfileMsg{Profile: colorprofile.ANSI256}),
		} {
			for _, noColor := range []bool{false, true} {
				mm.noColor = noColor
				for _, s := range sgr.FindAllStringSubmatch(mm.screen(), -1) {
					if lookOf(s[1]).faint {
						t.Errorf("faint %q on screen:\n%s", s[0], plain(mm))
					}
				}
			}
		}
	}
}

// Teal marks aphelion itself: the title, the selected session's mark and
// name and the name atop the details, #26CEB4 on a dark background or before
// one is reported, #167969 on a light one (requirements "Colours follow the
// style guide" and "Teal follows the terminal's background", AC2).
func TestTeal(t *testing.T) {
	m := press(listed(smallW, smallH, drawn()...), "j", "j") // hub-docs, working
	want := []string{title, "hub-docs", "hub-docs", markSelected}
	slices.Sort(want)
	if got := drawnIn(m.screen(), fgTealDark); !slices.Equal(got, want) {
		t.Errorf("teal before a background is reported %q, want %q", got, want)
	}
	if got := drawnIn(onLight(m).screen(), fgTealLight); !slices.Equal(got, want) {
		t.Errorf("teal on light %q, want %q", got, want)
	}
	if got := drawnIn(update(onLight(m), tea.BackgroundColorMsg{Color: color.Black}).screen(), fgTealDark); !slices.Equal(got, want) {
		t.Errorf("teal on dark %q, want %q", got, want)
	}
	for _, s := range segments(m.screen()) {
		if strings.Contains(s.text, session.StatusWorking) && s.fg != "" {
			t.Errorf("the working status is drawn in %s", s.fg)
		}
	}
}

// Red marks only the header's trouble state (requirement "Red is only for
// trouble", AC2).
func TestRed(t *testing.T) {
	if got := drawnIn(listed(smallW, smallH, drawn()...).screen(), fgRed); len(got) > 0 {
		t.Errorf("red on the list %q, want none", got)
	}
	for st, words := range map[state]string{noDaemon: "no daemon", stopped: "daemon stopped", hubOff: "hub off"} {
		m := update(Model{}, tea.WindowSizeMsg{Width: smallW, Height: smallH})
		m = update(m, stateMsg(st))
		if got := drawnIn(m.screen(), fgRed); !slices.Equal(got, []string{words}) {
			t.Errorf("red %q, want only %q", got, words)
		}
	}
}

// NO_COLOR set to any value that is not empty draws no colour and the same
// characters, also after the terminal reported its colours; bold stays
// (requirement "The screen works without colour", AC2).
func TestNoColor(t *testing.T) {
	withColour := reported(listed(smallW, smallH, drawn()...), nord).screen()
	for _, v := range []string{"1", "yes", ""} {
		t.Setenv("NO_COLOR", v)
		m := New(t.Context(), "", home)
		m.clock = clockAt(now)
		m = update(update(m, tea.WindowSizeMsg{Width: smallW, Height: smallH}), listMsg{Sessions: drawn()})
		m = reported(m, nord)
		scr := m.screen()
		if got := coloured(scr); got != (v == "") {
			t.Errorf("NO_COLOR=%q: colour drawn %t, want %t", v, got, v == "")
		}
		if ansi.Strip(scr) != ansi.Strip(withColour) {
			t.Errorf("NO_COLOR=%q: characters differ from the screen with colour", v)
		}
		if l := lookAt(t, scr, "permission"); v != "" && !l.bold {
			t.Errorf("NO_COLOR=%q: the waiting status is not bold", v)
		}
	}
}

// TestColourScreens compares drawing A with colour after the terminal
// reported the colours of Nord, dark, and of Catppuccin Latte, light, and
// with NO_COLOR, with golden files in testdata (AC2); the light one differs
// from the dark one only in the teal, the grey and the waiting statuses
// (requirement "Teal follows the terminal's background", scenario "Light
// background"), and the NO_COLOR one has no colour and the characters of the
// layout golden. Run go test ./internal/tui -update to rewrite them.
func TestColourScreens(t *testing.T) {
	list := listed(smallW, smallH, drawn()...)
	dark, light, noColour := reported(list, nord), reported(list, latte), reported(list, nord)
	noColour.noColor = true
	greyDark, greyLight := greyFg(nord), greyFg(latte)
	for name, m := range map[string]Model{"A-dark": dark, "A-light": light, "A-no-color": noColour} {
		t.Run(name, func(t *testing.T) { teatest.RequireEqualOutput(t, []byte(m.screen())) })
	}

	d, l := segments(dark.screen()), segments(light.screen())
	if ansi.Strip(dark.screen()) != ansi.Strip(light.screen()) || len(d) != len(l) {
		t.Fatal("the light screen has other characters or styles than the dark one")
	}
	for i := range d {
		switch {
		case d[i].fg == fgTealDark:
			if l[i].fg != fgTealLight {
				t.Errorf("teal %q on light drawn %+v", d[i].text, l[i].look)
			}
		case d[i].fg == greyDark:
			if l[i].fg != greyLight || l[i].bold != d[i].bold {
				t.Errorf("grey %q on light drawn %+v", d[i].text, l[i].look)
			}
		case slices.Contains(waitingWords, d[i].text):
		case d[i] != l[i]:
			t.Errorf("%q drawn %+v on dark and %+v on light", d[i].text, d[i].look, l[i].look)
		}
	}

	layout, err := os.ReadFile(filepath.Join("testdata", "TestScreens", "split-A-80x24.golden"))
	if err != nil {
		t.Fatal(err)
	}
	if coloured(noColour.screen()) || ansi.Strip(noColour.screen()) != string(layout) {
		t.Errorf("the NO_COLOR screen has colour or other characters than the layout golden")
	}
}
