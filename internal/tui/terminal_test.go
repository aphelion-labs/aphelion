package tui

import (
	"image/color"
	"slices"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/session"
)

// told are the messages that cmd ends in, those of a batch one by one.
func told(cmd tea.Cmd) []tea.Msg {
	if cmd == nil {
		return nil
	}
	msg := cmd()
	batch, ok := msg.(tea.BatchMsg)
	if !ok {
		return []tea.Msg{msg}
	}
	var msgs []tea.Msg
	for _, c := range batch {
		msgs = append(msgs, told(c)...)
	}
	return msgs
}

// asksColours says whether cmd asks the terminal for both its colours.
func asksColours(cmd tea.Cmd) bool {
	msgs := told(cmd)
	return slices.Contains(msgs, tea.RequestForegroundColor()) && slices.Contains(msgs, tea.RequestBackgroundColor())
}

// besideCode is the list in the window f with an idle session, in tmux's 256
// colours, before any terminal has answered.
func besideCode(f *fakeWindow) Model {
	m := inWindow(f, smallW, smallH, feed.Event{SessionID: "a", Name: "a", Status: session.StatusIdle})
	m.text, m.background = nil, nil
	return update(m, tea.ColorProfileMsg{Profile: colorprofile.ANSI256})
}

// colours hands m the text colour and the background of th.
func colours(m Model, th theme) Model {
	return update(update(m, tea.ForegroundColorMsg{Color: th.text}), tea.BackgroundColorMsg{Color: th.background})
}

// quietIs fails unless the list in f and the window's own lines draw what is
// quiet in want, nil for the normal text colour.
func quietIs(t *testing.T, f *fakeWindow, m Model, want color.Color) {
	t.Helper()
	if got := f.colours[len(f.colours)-1][0]; got != want {
		t.Errorf("the key line is drawn in %v, want %v", got, want)
	}
	if got := foreground(m.grey()); got != want {
		t.Errorf("quiet text is drawn in %v, want %v", got, want)
	}
}

// In the window the list always finds itself in a terminal with 256 colours,
// tmux; quiet text is grey only once the window has said that every terminal
// that shows it has as many, in whichever order that and the terminal's
// colours arrive (requirement "Quiet text falls back to the normal text
// colour", scenario "Sixteen colours"; issue #123).
func TestWindowSixteenColours(t *testing.T) {
	grey := greyOf(nord.text, nord.background)
	f := &fakeWindow{width: largeW}
	m := colours(besideCode(f), nord)
	quietIs(t, f, m, nil)
	quietIs(t, f, update(m, paletteMsg(false)), nil)
	m = update(m, paletteMsg(true))
	quietIs(t, f, m, grey)
	quietIs(t, f, update(m, paletteMsg(false)), nil)

	m = update(besideCode(f), paletteMsg(true))
	quietIs(t, f, m, nil)
	quietIs(t, f, colours(m, nord), grey)
}

// When a terminal shows the window or leaves it, the list forgets what the
// one before reported, is drawn as before any answer, and asks again; then it
// is drawn by the new answer (requirement "The colours follow the terminal
// that shows the window").
func TestWindowOtherTerminal(t *testing.T) {
	f := &fakeWindow{width: largeW, palette: true}
	m := colours(update(besideCode(f), paletteMsg(true)), latte)
	quietIs(t, f, m, greyOf(latte.text, latte.background))

	next, cmd := m.Update(clientsMsg{})
	m = next.(Model)
	quietIs(t, f, m, nil)
	if got := foreground(m.teal()); got != tealDark {
		t.Errorf("the teal is %v, want %v until the terminal reports a background", got, tealDark)
	}
	if !asksColours(cmd) || !slices.Contains(told(cmd), tea.Msg(paletteMsg(true))) {
		t.Errorf("the list does not ask the terminal again: %v", told(cmd))
	}
	quietIs(t, f, colours(update(m, paletteMsg(true)), nord), greyOf(nord.text, nord.background))
}

// Over a slow connection tmux may not know the terminal's colours yet when
// the list asks, and then says nothing. The list asks again when tmux reports
// the terminal's background, which it asks tmux to do, and on each key press
// until it has both colours; without a window it asks its terminal only once
// (requirement "The colours follow the terminal that shows the window",
// scenario "A slow connection").
func TestColoursAskedAgain(t *testing.T) {
	f := &fakeWindow{width: largeW}
	m := besideCode(f)
	if !slices.Contains(told(m.reportTheme), tea.Msg(tea.RawMsg{Msg: ansi.SetModeLightDark})) {
		t.Error("the list does not ask tmux to report the background")
	}
	for name, msg := range map[string]tea.Msg{
		"a dark background": uv.DarkColorSchemeEvent{}, "a light background": uv.LightColorSchemeEvent{}, "a key press": keyPress("j"),
	} {
		if _, cmd := m.Update(msg); !asksColours(cmd) {
			t.Errorf("after %s the list does not ask again", name)
		}
	}
	if _, cmd := update(m, tea.BackgroundColorMsg{Color: nord.background}).Update(keyPress("j")); !asksColours(cmd) {
		t.Error("with only the background a key press does not ask again")
	}
	if _, cmd := colours(m, nord).Update(keyPress("j")); asksColours(cmd) {
		t.Error("with both colours a key press asks again")
	}
	alone := listed(smallW, smallH, drawn()...)
	if _, cmd := alone.Update(keyPress("j")); asksColours(cmd) {
		t.Error("without a window a key press asks again")
	}
	if msg := alone.reportTheme(); msg != nil {
		t.Errorf("without a window the list sends %v", msg)
	}
}
