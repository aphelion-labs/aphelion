package main

// Tests of the key line by the window's width (issue #80, task 2.2 of its
// change): tmux chooses the items that fit for each terminal, from the one
// format of each kind of pane.

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/aphelion-labs/aphelion/internal/window"
)

// widthKeys are the window's keys with d, which the list's key line names
// (scenario "The order in the list"): until the list reads d, d is not in
// window.Keys (window.KeyChanges, task 5.1 of change 80), and the test puts
// it into the list's line itself.
func widthKeys(t *testing.T, priv tmuxServer) []window.Key {
	t.Helper()
	isD := func(k window.Key) bool { return k.Names[0] == window.KeyChanges.Names[0] }
	if slices.ContainsFunc(window.Keys, isD) {
		return window.Keys
	}
	i := slices.IndexFunc(window.Keys, func(k window.Key) bool { return k.Names[0] == window.KeyAgent.Names[0] })
	keys := slices.Insert(slices.Clone(window.Keys), i+1, window.KeyChanges)
	priv.run("set-option", "-g", "@aphelion_keys_list", window.LineFormat(keys, func(k window.Key) window.Does { return k.List }))
	return keys
}

// widthIs makes the user's terminal width columns wide.
func widthIs(user tmuxServer, width int) {
	user.run("resize-window", "-t", "user", "-x", strconv.Itoa(width))
}

// keyLineFits waits until the key line, in a terminal width columns wide,
// reads want after one space, and checks that it is not wider than the
// terminal.
func keyLineFits(t *testing.T, user tmuxServer, width int, want string) {
	t.Helper()
	widthIs(user, width)
	keyLineIs(t, user, want)
	if w := ansi.StringWidth(strings.TrimRight(lastLine(user), " ")); w > width {
		t.Errorf("at %d columns the key line is %d wide", width, w)
	}
}

// The list's, the code's and an agent's key line at 120, 80, 60, 50 and 30
// columns, and at every width from 120 columns down: whole items leave, the
// least important first, no item is cut and no line is wider than the
// window, and only where the items that stay do not fit is the line cut with
// … (requirements "The key line names the keys of the pane with the focus",
// scenarios "Focus in the list", "80 columns", "A narrow window", "The code
// in a narrow window" and "No word is cut", and "One line shows aphelion's
// keys", scenario "Too narrow for the keys that stay"; task 2.2 of change
// 80).
func TestKeyLineByWidth(t *testing.T) {
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	a := withStandIn(t, e)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, listShown)
	startAgentIn(t, a, user, priv, e.folder(t, "app"))
	keys := widthKeys(t, priv)
	both := window.Beside{Code: true, Agent: true}
	list := func(k window.Key) window.Does { return k.List }
	code := func(k window.Key) window.Does { return k.Code }
	agent := func(k window.Key) window.Does { return k.Agent }

	typeKeys(user, "M-w")
	focusIs(t, priv, "0")
	for _, c := range []struct {
		width int
		want  string
	}{
		{120, "enter open · a new · d changes · ctrl-l code · ? keys · q quit · alt: g agent n next s full"},
		{80, "enter open · a new · d changes · ? keys · q quit · alt: g agent n next s full"},
		{60, "enter open · a new · ? keys · alt: g agent n next s full"},
		{50, "enter open · ? keys · alt: g agent n next s full"},
	} {
		keyLineFits(t, user, c.width, c.want)
	}
	const tooNarrow = 30 // scenario "Too narrow for the keys that stay"
	widthIs(user, tooNarrow)
	waitUntil(t, "the key line cut with …", func() (bool, string) {
		l := lastLine(user)
		return strings.HasPrefix(l, " ? keys · alt: g agent") && strings.HasSuffix(l, "…") && ansi.StringWidth(l) == tooNarrow, l
	})

	typeKeys(user, "M-g")
	focusIs(t, priv, "2")
	typeKeys(user, "M-g")
	focusIs(t, priv, "1")
	for _, c := range []struct {
		width int
		want  string
	}{
		{120, "ctrl-h ctrl-l splits, list · alt: w list g agent n next s full"},
		{80, "ctrl-h ctrl-l splits, list · alt: w list g agent n next s full"},
		{60, "alt: w list g agent n next s full"},
		{50, "alt: w list g agent n next s full"},
	} {
		keyLineFits(t, user, c.width, c.want)
	}

	// Every width, in each kind of pane, as window.KeyLineIn says: the
	// focus in the code, then alt-g to the agent and alt-w to the list.
	const widest = 120 // the widest width of the scenarios
	for _, p := range []struct {
		key, pane string
		does      func(window.Key) window.Does
	}{{"", "1", code}, {"M-g", "2", agent}, {"M-w", "0", list}} {
		if p.key != "" {
			typeKeys(user, p.key)
		}
		focusIs(t, priv, p.pane)
		for w := widest; ; w-- {
			want := window.KeyLineIn(keys, p.does, both, w)
			if ansi.StringWidth(" "+want) > w {
				break
			}
			keyLineFits(t, user, w, want)
		}
	}
}
