package tui

import (
	"fmt"
	"testing"

	"github.com/charmbracelet/x/exp/teatest/v2"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/window"
)

// Sizes of drawings C and D of issue #72, below 80 columns (design.md of
// change 72, "The screen").
const (
	narrowW         = 43
	narrowH, shortH = 36, 20
)

// TestScreens drives the program with teatest at a fixed size and compares
// its final screen, without colour, below the text of the list's title bar,
// with the golden files in testdata (AC1, ADR 0007 confirmation): split-A to
// stacked-D are drawings A to D of design.md of change 72, and D-80x24 to
// H-80x24 the screens without a list of design.md of issue #9, and beside-code
// the list's pane beside code, with the details below the list at 80
// columns (task 3.1 of change 79). Run
// go test ./internal/tui -update to rewrite them, and compare them with the
// drawings by eye.
func TestScreens(t *testing.T) {
	cases := []struct {
		name string
		w, h int
		hub  []feed.Event // a hub serves these sessions; nil and no then: no daemon runs
		sock bool         // the runtime folder is set; else XDG_RUNTIME_DIR is not
		then string       // once the list is shown: keys typed, or "stop" to stop the hub
		want string       // text that the screen shows at the end
		code bool         // the list runs in a window with code beside it
	}{
		{name: "split-A-80x24", w: smallW, h: smallH, hub: drawn(), sock: true, want: "Waiting for your permission"},
		{name: "split-B-120x36", w: largeW, h: largeH, hub: drawn(), sock: true, then: "jjjj", want: markSelected + iconIdleLong + iconGap + "Nightly"},
		{name: "stacked-C-43x36", w: narrowW, h: narrowH, hub: drawn(), sock: true, want: "Waiting for your permission"},
		{name: "stacked-D-43x20", w: narrowW, h: shortH, hub: twelve(), sock: true, then: "jjjjjjjj", want: markSelected + iconIdle + iconGap + "hook-port"},
		{name: "D-80x24", w: smallW, h: smallH, sock: true, want: "no daemon"},
		{name: "E-80x24", w: smallW, h: smallH, hub: drawn(), sock: true, then: "stop", want: "daemon stopped"},
		{name: "F-80x24", w: smallW, h: smallH, want: "hub off"},
		{name: "G-80x24", w: smallW, h: smallH, hub: drawn(), sock: true, then: "?", want: window.HelpList},
		{name: "H-80x24", w: smallW, h: smallH, sock: true, then: "empty", want: sessionsBar + "0"},
		// The details' name starts a line only below the list.
		{name: "beside-code-80x24", w: smallW, h: smallH, hub: drawn(), sock: true, want: "\n" + margin + iconPermission + iconGap + "9-tui-list", code: true},
		// The key help in the window names every key with its full words
		// (task 4.5 of change 10).
		{name: "G-window-80x24", w: smallW, h: smallH, hub: drawn(), sock: true, then: "?", want: window.HelpList, code: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sock := ""
			if c.sock {
				sock = sockIn(shortDir(t))
			}
			var h *testHub
			switch {
			case c.then == "empty":
				h = serve(t, sock)
			case c.hub != nil:
				h = serve(t, sock, c.hub...)
			}
			var win Window
			if c.code {
				// A window of 240 columns, whose third leaves the list's
				// pane 80 columns (scenario "Beside code on a wide window").
				win = &fakeWindow{width: 240, code: true}
			}
			tm, shot := runIn(t, win, sock, c.w, c.h)
			listed := fmt.Sprint(sessionsBar, len(c.hub))
			switch c.then {
			case "", "empty":
			case "stop":
				shot.waitText(t, listed)
				h.stop()
			default:
				shot.waitText(t, listed)
				tm.Type(c.then)
			}
			screen := shot.waitText(t, c.want)
			if c.then == "?" { // the key help takes q, and ? closes it
				tm.Type("?")
			}
			if final := quit(t, tm); c.then != "?" {
				screen = final
			}
			teatest.RequireEqualOutput(t, []byte(screen))
		})
	}
}
