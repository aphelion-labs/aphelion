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
)

// fgOf is the parameters with which the screen sets c as the text colour, in
// 24-bit colour.
func fgOf(c swatch) string {
	rgb := c.rgba()
	return fmt.Sprintf("38;2;%d;%d;%d", rgb.R, rgb.G, rgb.B)
}

// fgsOf are the parameters of every colour of s as a text colour.
func fgsOf(s *scheme) []string {
	var out []string
	for _, c := range swatches(s) {
		out = append(out, fgOf(c))
	}
	return out
}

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
	latte = theme{lipgloss.Color("#4C4F69"), lipgloss.Color("#EFF1F5")} // Catppuccin Latte
	nord  = theme{lipgloss.Color("#D8DEE9"), lipgloss.Color("#2E3440")}
)

// reported is m on a true-colour terminal after it reported the colours of
// th, and in a window whose terminals all have 256 colours.
func reported(m Model, th theme) Model {
	m = update(update(m, tea.ColorProfileMsg{Profile: colorprofile.TrueColor}), paletteMsg(true))
	m = update(m, tea.ForegroundColorMsg{Color: th.text})
	return update(m, tea.BackgroundColorMsg{Color: th.background})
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

// The terminal's background chooses the scheme: Moonfly on a dark one and
// while none is reported, GitHub Light on a light one, and back; every colour
// drawn is one of that scheme's, quiet text in its quiet text (window-look
// requirements "The window takes its colours from a scheme", scenarios "Dark
// terminal" and "Light terminal", "The terminal's background chooses the
// scheme" and "Until the background is known the window is drawn in
// Moonfly").
func TestSchemeByBackground(t *testing.T) {
	m := listed(smallW, smallH, drawn()...)
	for _, c := range []struct {
		name string
		m    Model
		want *scheme
	}{
		{"before a background is reported", m, &moonfly},
		{"dark", reported(m, nord), &moonfly},
		{"light", reported(m, latte), &githubLight},
		{"only a light background", onLight(m), &githubLight},
		{"dark after light", update(reported(m, latte), tea.BackgroundColorMsg{Color: nord.background}), &moonfly},
	} {
		t.Run(c.name, func(t *testing.T) {
			scr := c.m.screen()
			checkQuiet(t, scr, fgOf(c.want.texts[textQuiet]))
			for _, s := range segments(scr) {
				if s.fg != "" && !slices.Contains(fgsOf(c.want), s.fg) {
					t.Errorf("%q is drawn in %s, not a colour of %s", s.text, s.fg, c.want.name)
				}
			}
		})
	}
	if got := lookAt(t, reported(m, nord).screen(), "question").fg; got != "38;2;227;199;138" {
		t.Errorf("a waiting state on a dark terminal is drawn in %s, want Moonfly's yellow #E3C78A", got)
	}
}

// Each colour has one meaning: yellow only for what waits, bold for its
// words, in both schemes; red only for trouble; blue for the selection's mark
// (window-look requirement "Each colour has one meaning", scenarios "Yellow
// is only waiting" and "Red is only trouble and loss").
func TestMeanings(t *testing.T) {
	list := listed(smallW, smallH, drawn()...)
	for name, m := range map[string]Model{"dark": reported(list, nord), "light": reported(list, latte)} {
		t.Run(name, func(t *testing.T) {
			s, scr := m.look(), m.screen()
			want := slices.Sorted(slices.Values(append([]string{markWaiting, markWaiting, "2 waiting"}, waitingWords...)))
			if got := drawnIn(scr, fgOf(s.meanings[meaningWait])); !slices.Equal(got, want) {
				t.Errorf("yellow %q, want %q", got, want)
			}
			for _, w := range waitingWords {
				if !lookAt(t, scr, w).bold {
					t.Errorf("%q is not bold", w)
				}
			}
			if got := drawnIn(scr, fgOf(s.meanings[meaningLoss])); len(got) > 0 {
				t.Errorf("red on the list %q, want none", got)
			}
			if got := drawnIn(press(m, "j", "j").screen(), fgOf(s.meanings[meaningKeys])); !slices.Equal(got, []string{markSelected}) {
				t.Errorf("blue %q, want only the selection's mark", got)
			}
		})
	}
	for st, words := range map[state]string{noDaemon: "no daemon", stopped: "daemon stopped", hubOff: "hub off"} {
		m := update(update(Model{}, tea.WindowSizeMsg{Width: smallW, Height: smallH}), stateMsg(st))
		if got := drawnIn(m.screen(), fgOf(moonfly.meanings[meaningLoss])); !slices.Equal(got, []string{words}) {
			t.Errorf("red %q, want only %q", got, words)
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

// A running program draws in Moonfly before the terminal reports its
// background, and in GitHub Light once it reports a light one, with no key
// pressed (window-look requirement "The terminal's background chooses the
// scheme", scenario "A slow connection").
func TestSchemeAnswerLater(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	sock := sockIn(shortDir(t))
	serve(t, sock, drawn()...)
	tm, shot := run(t, sock, smallW, smallH)
	tm.Send(tea.ColorProfileMsg{Profile: colorprofile.TrueColor})
	idleIn := func(s *scheme) func(string) bool {
		return func(string) bool {
			for _, seg := range segments(shot.styled()) {
				if seg.text == "idle 60s+" {
					return seg.fg == fgOf(s.texts[textQuiet])
				}
			}
			return false
		}
	}
	shot.wait(t, "draw idle in Moonfly", idleIn(&moonfly))
	tm.Send(tea.BackgroundColorMsg{Color: latte.background})
	shot.wait(t, "draw idle in GitHub Light", idleIn(&githubLight))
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
// before or after the terminal reports its colours (window-look requirement
// "Labels, times and sources step back", scenario "No faint text").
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
			reported(m, latte), reported(m, nord),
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

// NO_COLOR set to any value that is not empty, and a terminal with fewer
// than 256 colours, draw no colour and the same characters as a scheme,
// also after the terminal reported its colours; bold stays (window-look
// requirements "Without colour the icons and words carry everything" and
// "With fewer than 256 colours the window draws no colour", scenario
// "Sixteen colours"; design.md of change 125, OD 3).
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
	for p, want := range map[colorprofile.Profile]bool{
		colorprofile.ASCII: false, colorprofile.ANSI: false, colorprofile.ANSI256: true, colorprofile.TrueColor: true,
	} {
		scr := update(reported(listed(smallW, smallH, drawn()...), nord), tea.ColorProfileMsg{Profile: p}).screen()
		if got := coloured(scr); got != want {
			t.Errorf("%v: colour drawn %t, want %t", p, got, want)
		}
		if ansi.Strip(scr) != ansi.Strip(withColour) {
			t.Errorf("%v: characters differ from the screen with colour", p)
		}
		if !lookAt(t, scr, "permission").bold {
			t.Errorf("%v: the waiting status is not bold", p)
		}
	}
}

// TestColourScreens compares drawing A in Moonfly, after the terminal
// reported the colours of Nord, dark, in GitHub Light, after those of
// Catppuccin Latte, light, and with NO_COLOR, with golden files in testdata
// (AC2); the light one differs from the dark one only in its colours, and the
// NO_COLOR one has no colour and the characters of the layout golden. Run go
// test ./internal/tui -update to rewrite them.
func TestColourScreens(t *testing.T) {
	list := listed(smallW, smallH, drawn()...)
	dark, light, noColour := reported(list, nord), reported(list, latte), reported(list, nord)
	noColour.noColor = true
	for name, m := range map[string]Model{"A-moonfly": dark, "A-github-light": light, "A-no-color": noColour} {
		t.Run(name, func(t *testing.T) { teatest.RequireEqualOutput(t, []byte(m.screen())) })
	}

	d, l := segments(dark.screen()), segments(light.screen())
	if ansi.Strip(dark.screen()) != ansi.Strip(light.screen()) || len(d) != len(l) {
		t.Fatal("the light screen has other characters or styles than the dark one")
	}
	for i := range d {
		if d[i].text != l[i].text || d[i].bold != l[i].bold || (d[i].fg == "") != (l[i].fg == "") {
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
