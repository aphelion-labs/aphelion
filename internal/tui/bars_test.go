package tui

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/session"
	"github.com/aphelion-labs/aphelion/internal/window"
)

// tmuxStyle matches a style of tmux in a format, such as #[fg=#e3c78a].
var tmuxStyle = regexp.MustCompile(`#\[[^\]]*\]`)

// barPlain is f, a format of tmux that the list made, as tmux shows its
// text: without its styles, each ## one #.
func barPlain(f string) string {
	const hash = "\x00" // a doubled #, which starts no style
	return strings.ReplaceAll(tmuxStyle.ReplaceAllString(strings.ReplaceAll(f, "##", hash), ""), hash, "#")
}

// listBarText is the text of the list's title bar without the focus.
func listBarText(m Model) string { return barPlain(m.listBar(false)) }

// styleOf is the style of tmux in f right before text.
func styleOf(t *testing.T, f, text string) string {
	t.Helper()
	i := strings.Index(f, text)
	if i < 0 {
		t.Fatalf("%q is not in %q", text, f)
	}
	all := tmuxStyle.FindAllStringIndex(f[:i], -1)
	if len(all) == 0 {
		return ""
	}
	last := all[len(all)-1]
	return f[last[0]+2 : last[1]-1]
}

// tmuxHex is the colour of s as a style of tmux writes it.
func tmuxHex(s swatch) string { return strings.ToLower(s.hex) }

// waitingOf are n sessions that wait and m that work.
func waitingOf(n, m int) []feed.Event {
	var evs []feed.Event
	for i := range n + m {
		st := session.StatusWorking
		if i < n {
			st = session.StatusWaitingQuestion
		}
		evs = append(evs, feed.Event{SessionID: fmt.Sprint(i), Name: fmt.Sprint("s", i), Status: st})
	}
	return evs
}

// The list's title bar shows its icon, Sessions, the number of sessions and
// the waiting count as a yellow badge; where it is narrow, the number goes
// first, then the word, and the badge stays whole as long as it fits
// (window-look requirement "The list's title bar counts the sessions",
// scenarios "The list's title bar" and "A narrow list").
func TestListBarCounts(t *testing.T) {
	m := reported(listed(60, smallH, waitingOf(3, 5)...), nord)
	whole := " " + iconList + " Sessions " + chipEnd + " 8   3 waiting "
	if got, want := listBarText(m), whole+barGap; got != want {
		t.Errorf("at 60 columns the bar reads %q, want %q", got, want)
	}
	f := m.listBar(false)
	if got, want := styleOf(t, f, " 3 waiting "), "fg="+tmuxHex(moonfly.badgeText(moonfly.waitBadge))+",bg="+tmuxHex(moonfly.waitBadge)+",bold"; got != want {
		t.Errorf("the waiting badge is drawn in %q, want %q", got, want)
	}
	full := ansi.StringWidth(whole)
	for _, c := range []struct {
		w    int
		want string
	}{
		{full + titleEdges, whole},
		{full + titleEdges - 1, " " + iconList + " Sessions " + chipEnd + "  3 waiting " + barGap},
		{ansi.StringWidth(" "+iconList+" "+chipEnd+"  3 waiting ") + titleEdges, " " + iconList + " " + chipEnd + "  3 waiting "},
		{ansi.StringWidth(" 3 waiting ") + titleEdges, " 3 waiting "},
		{titleEdges + 1, ""},
	} {
		n := update(m, paneOf(c.w, smallH))
		if got := listBarText(n); got != c.want {
			t.Errorf("at %d columns the bar reads %q, want %q", c.w, got, c.want)
		}
	}
}

// What the list says in place of sessions stands in its bar as a red badge,
// and the key help names itself there (window-look requirement "The list's
// title bar counts the sessions"; draft ADR 0053, "Icons").
func TestListBarTrouble(t *testing.T) {
	for st, words := range troubles {
		m := reported(update(listed(smallW, smallH), stateMsg(st)), nord)
		f := m.listBar(false)
		if got, want := barPlain(f), " "+iconList+" Sessions "+chipEnd+"  "+words+" "+barGap; got != want {
			t.Errorf("%s: the bar reads %q, want %q", words, got, want)
		}
		if got, want := styleOf(t, f, words), "fg="+tmuxHex(moonfly.badgeText(moonfly.meanings[meaningLoss]))+",bg="+tmuxHex(moonfly.meanings[meaningLoss])+",bold"; got != want {
			t.Errorf("%s is drawn in %q, want %q", words, got, want)
		}
	}
	help := press(listed(smallW, smallH, drawn()...), "?")
	if got := listBarText(help); !strings.HasPrefix(got, " "+iconHelp+" Keys ") || strings.Contains(got, "Sessions") {
		t.Errorf("the key help's bar reads %q", got)
	}
}

// The bar of the area with the focus has a blue chip, bold, on the focus
// surface, the others their chip on the chip surface on the bar surface, each
// with its slanted end in its own colour on the bar; without colour only
// bold tells them apart, and a space stands in place of the end (window-look
// requirements "The area with the focus is marked", scenarios "The list has
// the focus" and "No colour", and "A chip ends in a slant").
func TestBarFocus(t *testing.T) {
	m := reported(listed(smallW, smallH, drawn()...), nord)
	chip := " " + iconList + " Sessions "
	if got, want := styleOf(t, m.listBar(true), chip), "fg="+tmuxHex(moonfly.badgeText(moonfly.meanings[meaningKeys]))+",bg="+tmuxHex(moonfly.meanings[meaningKeys])+",bold"; got != want {
		t.Errorf("the chip with the focus is drawn in %q, want %q", got, want)
	}
	if got, want := styleOf(t, m.listBar(false), chip), "fg="+tmuxHex(moonfly.text(textNormal, surfaceChip))+",bg="+tmuxHex(moonfly.surfaces[surfaceChip]); got != want {
		t.Errorf("the chip without the focus is drawn in %q, want %q", got, want)
	}
	for _, focus := range []bool{false, true} {
		if got, want := styleOf(t, m.listBar(focus), "6#["), tmuxHex(moonfly.surfaces[barSurface(focus)]); !strings.Contains(got, "bg="+want) {
			t.Errorf("focus %v: the count lies on %q, want bg=%s", focus, got, want)
		}
		chip := moonfly.surfaces[surfaceChip]
		if focus {
			chip = moonfly.meanings[meaningKeys]
		}
		if got, want := styleOf(t, m.listBar(focus), chipEnd), "fg="+tmuxHex(chip)+",bg="+tmuxHex(moonfly.surfaces[barSurface(focus)]); got != want {
			t.Errorf("focus %v: the chip's end is drawn in %q, want %q", focus, got, want)
		}
	}
	plainM := m
	plainM.noColor = true
	if got, want := listBarText(plainM), strings.ReplaceAll(listBarText(m), chipEnd, " "); got != want {
		t.Errorf("without colour the bar reads %q, want %q", got, want)
	}
	if got := styleOf(t, plainM.listBar(true), chip); got != "bold" {
		t.Errorf("without colour the chip with the focus is drawn in %q, want bold", got)
	}
	if got := styleOf(t, plainM.listBar(false), chip); got != "default" {
		t.Errorf("without colour the chip without the focus is drawn in %q, want nothing", got)
	}
	for _, f := range []string{plainM.listBar(true), plainM.listBar(false)} {
		if strings.Contains(f, "fg=") || strings.Contains(f, "bg=") {
			t.Errorf("without colour the bar holds a colour: %q", f)
		}
	}
}

// The code's bar names the session, its folder apart in cyan, which tmux
// leaves out where the pane is narrower than the whole bar; the agent's adds
// the session's state, a yellow badge while it waits, quiet otherwise, ended
// once the agent has, and none until the hub lists it; a # of a name is
// drawn as one (requirements "The code's title names its session" and "The
// agent's title names its session"; tui "Text from sessions is only text to
// tmux").
func TestPaneBars(t *testing.T) {
	m := reported(listed(smallW, smallH), nord)
	code := m.bar(paneBar{pane: "%1", name: "#(touch x)y", folder: "~/src/#[fg=red]"})
	if got, want := barPlain(code.Off), " "+iconCode+" Code "+chipEnd+" #(touch x)y"+barGap; got != want {
		t.Errorf("the code's bar reads %q, want %q", got, want)
	}
	if !strings.Contains(code.Off, "##(touch x)y") || !strings.Contains(code.WhereOff, "##[fg=red]") {
		t.Errorf("a # of a name or folder is not doubled: %q %q", code.Off, code.WhereOff)
	}
	if got, want := barPlain(code.WhereOff), " "+iconFolder+" ~/src/#[fg=red]"+barGap; got != want {
		t.Errorf("the code's folder reads %q, want %q", got, want)
	}
	if got, want := styleOf(t, code.WhereOff, "~/src/"), "fg="+tmuxHex(moonfly.word(meaningPlace, surfaceBar))+",bg="+tmuxHex(moonfly.surfaces[surfaceBar]); got != want {
		t.Errorf("the folder is drawn in %q, want %q", got, want)
	}
	if want := ansi.StringWidth(barPlain(code.Off)+barPlain(code.WhereOff)) + titleEdges; code.Room != want {
		t.Errorf("the folder needs a pane %d wide, want %d", code.Room, want)
	}
	for _, c := range []struct {
		p    paneBar
		want string
	}{
		{paneBar{agent: true, name: "review-53", state: barState(session.StatusWaitingQuestion)}, "   " + iconQuestion + " question "},
		{paneBar{agent: true, name: "review-53", state: barState(session.StatusWorking)}, "  " + iconWorking + " working"},
		{paneBar{agent: true, name: "review-53", ended: true, state: barState(session.StatusWorking)}, "  " + iconExited + " ended"},
		{paneBar{agent: true, name: "review-53"}, ""},
	} {
		b := m.bar(c.p)
		if got, want := barPlain(b.Off), " "+iconAgent+" Agent "+chipEnd+" review-53"+c.want+barGap; got != want {
			t.Errorf("the agent's bar reads %q, want %q", got, want)
		}
		if c.want == "" {
			continue
		}
		word := strings.TrimSpace(c.want)
		style := styleOf(t, b.Off, word)
		switch {
		case c.p.state.need == needWaiting:
			if want := "bg=" + tmuxHex(moonfly.waitBadge); !strings.Contains(style, want) {
				t.Errorf("%q is drawn in %q, want the waiting badge %s", word, style, want)
			}
		case !strings.Contains(style, "fg="+tmuxHex(moonfly.text(textQuiet, surfaceBar))):
			t.Errorf("%q is drawn in %q, want quiet text", word, style)
		}
	}
}

// An agent's pane gets the scheme's pane surface and normal text: Moonfly's
// while the background is not known, GitHub Light's once a light one is
// reported, and none without colour; a pane of code gets none (window-look
// requirements "The agent's pane takes the scheme's background", "Until the
// background is known the window is drawn in Moonfly" and "The insides of
// Neovim and the agent stay as they are").
func TestAgentGround(t *testing.T) {
	ground := func(s *scheme) window.Style {
		return window.Style{Fg: s.text(textNormal, surfacePane).colour(), Bg: s.surfaces[surfacePane].colour()}
	}
	f := &fakeWindow{width: largeW, code: true, editors: []window.Editor{editorA}, agents: []window.Agent{hubDocsAgent}}
	m := inWindow(f, smallW, smallH, drawn()...)
	m = update(m, paletteMsg(true))
	if got := f.grounds[hubDocsAgent.Pane]; got != ground(&moonfly) || len(f.grounds) != 1 {
		t.Errorf("with the background not known the panes have the styles %+v, want only the agent's in Moonfly", f.grounds)
	}
	m = reported(m, latte)
	if got := f.grounds[hubDocsAgent.Pane]; got != ground(&githubLight) {
		t.Errorf("on a light terminal the agent's pane has the style %+v, want GitHub Light's", got)
	}
	m.noColor = true
	update(m, paletteMsg(true))
	if got := f.grounds[hubDocsAgent.Pane]; got != (window.Style{}) {
		t.Errorf("with NO_COLOR the agent's pane has the style %+v, want none", got)
	}
}

// The list gives the window each bar once, and again only when it changed
// (dress).
func TestBarsOnlyWhenChanged(t *testing.T) {
	f := &fakeWindow{width: largeW}
	m := inWindow(f, smallW, smallH, drawn()...)
	if f.bars[listBarKey].Off == "" {
		t.Fatal("the list's pane has no title bar")
	}
	before := f.barCalls
	m = press(m, "j")
	if f.barCalls != before {
		t.Errorf("a key that changes no bar gave the window %d bars", f.barCalls-before)
	}
	update(m, stateMsg(noDaemon))
	if f.barCalls != before+1 || !strings.Contains(barPlain(f.bars[listBarKey].Off), "no daemon") {
		t.Errorf("after the daemon stopped: %d more bars, the list's reads %q", f.barCalls-before, barPlain(f.bars[listBarKey].Off))
	}
}
