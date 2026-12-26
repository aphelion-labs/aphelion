package tui

import (
	"image/color"
	"reflect"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/session"
)

// maxSteps bounds settle: far more messages than the profile ever needs to
// settle, so that a loop of messages fails the test instead of hanging it.
const maxSteps = 100

// settle hands m the messages msgs one after the other, and then those
// that the commands of Update return, as Bubble Tea's event loop does, until
// none is left: the messages of the colour profile and the window's clients,
// and the request to redraw the whole screen, which it counts.
func settle(t *testing.T, m Model, msgs ...tea.Msg) (Model, int) {
	t.Helper()
	clears := 0
	for steps := 0; len(msgs) > 0; steps++ {
		if steps == maxSteps {
			t.Fatalf("the messages do not settle: %v", msgs)
		}
		next, cmd := m.Update(msgs[0])
		m, msgs = next.(Model), append(msgs[1:], results(cmd, &clears)...)
	}
	return m, clears
}

// results runs cmd and returns the messages of it that settle hands on,
// counting each request to redraw the whole screen in clears.
func results(cmd tea.Cmd, clears *int) []tea.Msg {
	if cmd == nil {
		return nil
	}
	switch msg := cmd().(type) {
	case tea.BatchMsg:
		var msgs []tea.Msg
		for _, c := range msg {
			msgs = append(msgs, results(c, clears)...)
		}
		return msgs
	case tea.ColorProfileMsg, trueColourMsg, clientsMsg:
		return []tea.Msg{msg}
	default:
		if reflect.TypeOf(msg) == reflect.TypeOf(tea.ClearScreen()) {
			*clears++
		}
		return nil
	}
}

// inTerminal is the list in the window f of a terminal whose environment
// gives the colour profile detected, with an idle session, before Bubble
// Tea has reported any profile.
func inTerminal(f *fakeWindow, detected colorprofile.Profile) Model {
	m := Model{home: home, clock: clockAt(now), win: f, detected: detected}
	m = update(m, tea.WindowSizeMsg{Width: smallW, Height: smallH})
	return update(m, listMsg{Sessions: []feed.Event{{SessionID: "a", Name: "a", Status: session.StatusIdle}}})
}

// nordGrey is the grey of the terminal colours nord.
func nordGrey() color.Color { return greyOf(nord.text, nord.background) }

// In the window, where TERM says 256 colours, the list draws in true colour
// once the window says that every terminal shows 24-bit colour, whichever of
// that and Bubble Tea's own first report arrives first, and redraws the
// whole screen once with it; the renderer gets it from the same message
// (draft ADR 0050; issue #123).
func TestWindowTrueColourInAnyOrder(t *testing.T) {
	for name, order := range map[string][]tea.Msg{
		"Bubble Tea first": {tea.ColorProfileMsg{Profile: colorprofile.ANSI256}, trueColourMsg(true)},
		"window first":     {trueColourMsg(true), tea.ColorProfileMsg{Profile: colorprofile.ANSI256}},
	} {
		t.Run(name, func(t *testing.T) {
			f := &fakeWindow{width: largeW}
			m, clears := settle(t, inTerminal(f, colorprofile.ANSI256), order...)
			if m.profile != colorprofile.TrueColor {
				t.Fatalf("the profile is %v, want true colour", m.profile)
			}
			if clears != 1 {
				t.Errorf("the whole screen is redrawn %d times, want once", clears)
			}
			m = update(update(m, tea.ForegroundColorMsg{Color: nord.text}), tea.BackgroundColorMsg{Color: nord.background})
			if got := f.colours[len(f.colours)-1][0]; got != nordGrey() {
				t.Errorf("the key line is drawn in %v, want the grey %v", got, nordGrey())
			}
			if got := m.grey().GetForeground(); got != nordGrey() {
				t.Errorf("quiet text is drawn in %v, want the grey %v", got, nordGrey())
			}
		})
	}
}

// With a terminal that does not show 24-bit colour attached, the list keeps
// the profile of its environment and quiet text falls back to the normal
// text colour, also when the terminal reported both colours (requirement
// "Quiet text falls back to the normal text colour", scenario "256
// colours"). With NO_COLOR or without a terminal it never gets colour,
// whatever the window says (requirement "The screen works without colour").
func TestWindowWithoutTrueColour(t *testing.T) {
	for _, c := range []struct {
		name     string
		detected colorprofile.Profile
		rgb      bool
	}{
		{"terminal without 24-bit colour", colorprofile.ANSI256, false},
		{"sixteen colours", colorprofile.ANSI, false},
		{"NO_COLOR", colorprofile.ASCII, true},
		{"no terminal", colorprofile.NoTTY, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := &fakeWindow{width: largeW}
			m, _ := settle(t, inTerminal(f, c.detected), tea.ColorProfileMsg{Profile: c.detected}, trueColourMsg(c.rgb))
			m = update(update(m, tea.ForegroundColorMsg{Color: nord.text}), tea.BackgroundColorMsg{Color: nord.background})
			if m.profile != c.detected {
				t.Errorf("the profile is %v, want %v", m.profile, c.detected)
			}
			if got := f.colours[len(f.colours)-1][0]; got != nil {
				t.Errorf("the key line is drawn in %v, want without colour", got)
			}
			if m.grey().GetForeground() != plainStyle.GetForeground() {
				t.Errorf("quiet text is drawn in %v, want the normal text colour", m.grey().GetForeground())
			}
		})
	}
}

// When a terminal attaches to the window or leaves it, the list forgets the
// colours of the terminal before, asks for them and for 24-bit colour again,
// and draws as the terminals attached now allow: from 24-bit colour to the
// fallback and back (issue #123, "It is right again when the window is
// closed and opened in another terminal").
func TestWindowClientsChange(t *testing.T) {
	f := &fakeWindow{width: largeW, rgb: true}
	m, _ := settle(t, inTerminal(f, colorprofile.ANSI256), tea.ColorProfileMsg{Profile: colorprofile.ANSI256}, trueColourMsg(true))
	m = update(update(m, tea.ForegroundColorMsg{Color: nord.text}), tea.BackgroundColorMsg{Color: nord.background})

	f.rgb = false
	m, clears := settle(t, m, clientsMsg{})
	if m.text != nil || m.background != nil {
		t.Errorf("the colours of the terminal before are kept: %v on %v", m.text, m.background)
	}
	if got := f.colours[len(f.colours)-1][0]; got != nil {
		t.Errorf("the key line is drawn in %v, want without colour until the terminal answers", got)
	}
	if m.profile != colorprofile.ANSI256 || clears != 1 {
		t.Errorf("the profile is %v after %d redraws of the whole screen, want 256 colours after one", m.profile, clears)
	}

	f.rgb = true
	m, _ = settle(t, m, clientsMsg{})
	m = update(update(m, tea.ForegroundColorMsg{Color: nord.text}), tea.BackgroundColorMsg{Color: nord.background})
	if m.profile != colorprofile.TrueColor || m.grey().GetForeground() != nordGrey() {
		t.Errorf("the profile is %v and quiet text %v, want true colour and the grey", m.profile, m.grey().GetForeground())
	}
}

// Outside the window the list takes the profile Bubble Tea reports, as
// before: it asks no window and redraws nothing more (issue #123).
func TestOutsideWindowProfileUnchanged(t *testing.T) {
	m := listed(smallW, smallH)
	if msg := m.trueColour(); msg != nil {
		t.Errorf("outside the window the list asks for 24-bit colour: %v", msg)
	}
	for _, p := range []colorprofile.Profile{colorprofile.ANSI256, colorprofile.TrueColor, colorprofile.ANSI} {
		next, cmd := m.Update(tea.ColorProfileMsg{Profile: p})
		if m = next.(Model); m.profile != p || cmd != nil {
			t.Errorf("after %v the profile is %v with a command %v", p, m.profile, cmd != nil)
		}
	}
}
