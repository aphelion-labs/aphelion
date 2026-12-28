package tui

import (
	"os"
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

// asksColours says whether cmd asks the terminal for its background.
func asksColours(cmd tea.Cmd) bool {
	return slices.Contains(told(cmd), tea.RequestBackgroundColor())
}

// besideCode is the list in the window f with an idle session, in tmux's 256
// colours, before any terminal has answered.
func besideCode(f *fakeWindow) Model {
	m := inWindow(f, smallW, smallH, feed.Event{SessionID: "a", Name: "a", Status: session.StatusIdle})
	m.background = nil
	return update(m, tea.ColorProfileMsg{Profile: colorprofile.ANSI256})
}

// colours hands m the background of th.
func colours(m Model, th theme) Model {
	return update(m, tea.BackgroundColorMsg{Color: th.background})
}

// drawnWith fails unless the list draws in the scheme want, nil for none,
// and the window last got the styles of tmux's parts in it.
func drawnWith(t *testing.T, f *fakeWindow, m Model, want *scheme) {
	t.Helper()
	if got := m.look(); got != want {
		t.Errorf("the list draws in %v, want %v", got, want)
	}
	if got, w := f.colours[len(f.colours)-1], m.tmuxColours(); got != w || (want == nil) != (got == noColours) {
		t.Errorf("the window got %+v, want %+v", got, w)
	}
}

// The list asks its terminal for no key in its long form, although Bubble
// Tea does, and writes everything else as it is (requirement "Other keys
// arrive as before"; draft ADR 0059).
func TestListAsksForNoLongKeys(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	b := ansi.SetModeAltScreen + ansi.SetModifyOtherKeys2 + "a list" + ansi.ResetModifyOtherKeys
	if n, err := (shortKeys{f}).Write([]byte(b)); n != len(b) || err != nil {
		t.Errorf("wrote %d of %d bytes, %v", n, len(b), err)
	}
	got, _ := os.ReadFile(f.Name())
	if want := ansi.SetModeAltScreen + "a list" + ansi.ResetModifyOtherKeys; string(got) != want {
		t.Errorf("the terminal got %q, want %q", got, want)
	}
}

// In the window the list always finds itself in a terminal with 256
// colours, tmux; it draws a scheme only once the window has said that every
// terminal that shows it has as many, in whichever order that and the
// terminal's colours arrive, and no colour while one has fewer (window-look
// requirement "With fewer than 256 colours the window draws no colour";
// design.md of change 125, OD 3).
func TestWindowSixteenColours(t *testing.T) {
	f := &fakeWindow{width: largeW}
	m := colours(besideCode(f), latte)
	drawnWith(t, f, m, nil)
	drawnWith(t, f, update(m, paletteMsg(false)), nil)
	m = update(m, paletteMsg(true))
	drawnWith(t, f, m, &githubLight)
	drawnWith(t, f, update(m, paletteMsg(false)), nil)

	m = update(besideCode(f), paletteMsg(true))
	drawnWith(t, f, m, &moonfly)
	drawnWith(t, f, colours(m, latte), &githubLight)
}

// When a terminal shows the window or leaves it, the list forgets what the
// one before reported, draws without colour until the window says the
// terminals have 256 colours, then in Moonfly until the background is
// known, asks again, and draws by the new answer (window-look requirements
// "The terminal's background chooses the scheme", scenario "Opened in
// another terminal", and "Until the background is known the window is drawn
// in Moonfly").
func TestWindowOtherTerminal(t *testing.T) {
	f := &fakeWindow{width: largeW, palette: true}
	m := colours(update(besideCode(f), paletteMsg(true)), latte)
	drawnWith(t, f, m, &githubLight)

	next, cmd := m.Update(clientsMsg{})
	m = next.(Model)
	drawnWith(t, f, m, nil)
	if !asksColours(cmd) || !slices.Contains(told(cmd), tea.Msg(paletteMsg(true))) {
		t.Errorf("the list does not ask the terminal again: %v", told(cmd))
	}
	m = update(m, paletteMsg(true))
	drawnWith(t, f, m, &moonfly)
	drawnWith(t, f, colours(m, nord), &moonfly)
	drawnWith(t, f, colours(m, latte), &githubLight)
}

// Over a slow connection tmux may not know the terminal's background yet
// when the list asks, and then says nothing. The list asks again when tmux
// reports the terminal's background, which it asks tmux to do, and on each
// key press until it has it; without a window it asks its terminal only once
// (window-look requirement "The terminal's background chooses the scheme",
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
	if _, cmd := colours(m, nord).Update(keyPress("j")); asksColours(cmd) {
		t.Error("with the background a key press asks again")
	}
	alone := listed(smallW, smallH, drawn()...)
	if _, cmd := alone.Update(keyPress("j")); asksColours(cmd) {
		t.Error("without a window a key press asks again")
	}
	if msg := alone.reportTheme(); msg != nil {
		t.Errorf("without a window the list sends %v", msg)
	}
}
