package tui

import (
	"image/color"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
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

// Idle, idle 60s+ and exited rows are faint with no colour; selected, the
// row's mark and name are teal and not faint, and its status stays faint
// (requirement "Grey is for what is quiet", AC2).
func TestGrey(t *testing.T) {
	m := listed(smallW, smallH, drawn()...)
	for _, text := range []string{"Nightly dependency au…", "idle 60s+", "old-port-test", "exited"} {
		if l := lookAt(t, m.screen(), text); !l.faint || l.fg != "" || l.bold {
			t.Errorf("%q drawn %+v, want faint with no colour", text, l)
		}
	}
	for _, label := range []string{labelRunning, labelWhy, labelFolder, labelBranch, "? keys · q quit"} {
		if l := lookAt(t, m.screen(), label); !l.faint || l.fg != "" {
			t.Errorf("%q drawn %+v, want faint with no colour", label, l)
		}
	}

	sel := press(m, "j", "j", "j", "j").screen() // Nightly dependency audit, idle 60s+
	for _, text := range []string{markSelected, "Nightly dependency au…"} {
		if l := lookAt(t, sel, text); l.fg != fgTealDark || l.faint {
			t.Errorf("selected %q drawn %+v, want teal and not faint", text, l)
		}
	}
	if l := lookAt(t, sel, "idle 60s+"); !l.faint || l.fg != "" {
		t.Errorf("selected status drawn %+v, want faint", l)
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
// characters; bold and faint stay (requirement "The screen works without
// colour", AC2).
func TestNoColor(t *testing.T) {
	withColour := listed(smallW, smallH, drawn()...).screen()
	for _, v := range []string{"1", "yes", ""} {
		t.Setenv("NO_COLOR", v)
		m := New(t.Context(), "", home)
		m.clock = clockAt(now)
		m = update(update(m, tea.WindowSizeMsg{Width: smallW, Height: smallH}), listMsg{Sessions: drawn()})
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

// TestColourScreens compares drawing A with colour on a dark and on a light
// background, and with NO_COLOR, with golden files in testdata (AC2); the
// light one differs from the dark one only in the teal and in the waiting
// statuses, and the NO_COLOR one has no colour and the characters of the
// layout golden. Run go test ./internal/tui -update to rewrite them.
func TestColourScreens(t *testing.T) {
	dark := listed(smallW, smallH, drawn()...)
	light, noColour := onLight(dark), dark
	noColour.noColor = true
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
