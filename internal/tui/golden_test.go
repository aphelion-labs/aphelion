package tui

import (
	"testing"

	"github.com/charmbracelet/x/exp/teatest/v2"
)

// TestScreens drives the program with teatest at a fixed size and compares
// its final screen, without colour, with the golden files in testdata, one
// for each drawing in design.md, "The screen" (AC1, ADR 0007 confirmation).
// Run go test ./internal/tui -update to rewrite them, and compare them with
// the drawings by eye.
func TestScreens(t *testing.T) {
	cases := []struct {
		name string
		w, h int
		hub  bool   // a hub serves the drawings' sessions; else no daemon runs
		sock bool   // the runtime folder is set; else XDG_RUNTIME_DIR is not
		then string // once the list is shown: keys typed, or "stop" to stop the hub
		want string // text that the screen shows at the end
	}{
		{name: "A-80x24", w: smallW, h: smallH, hub: true, sock: true, want: "why 9-tui-list"},
		{name: "A-120x36", w: largeW, h: largeH, hub: true, sock: true, want: "why 9-tui-list"},
		{name: "B-120x36", w: largeW, h: largeH, hub: true, sock: true, then: "jjj", want: "why squash-fix"},
		{name: "D-80x24", w: smallW, h: smallH, sock: true, want: "no daemon"},
		{name: "E-80x24", w: smallW, h: smallH, hub: true, sock: true, then: "stop", want: "daemon stopped"},
		{name: "F-80x24", w: smallW, h: smallH, want: "hub off"},
		{name: "G-80x24", w: smallW, h: smallH, hub: true, sock: true, then: "?", want: "Marks"},
		{name: "H-80x24", w: smallW, h: smallH, sock: true, then: "empty", want: "0 sessions"},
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
			case c.hub:
				h = serve(t, sock, drawn()...)
			}
			tm, shot := run(t, sock, c.w, c.h)
			switch c.then {
			case "", "empty":
			case "stop":
				shot.waitText(t, "6 sessions")
				h.stop()
			default:
				shot.waitText(t, "6 sessions")
				tm.Type(c.then)
			}
			shot.waitText(t, c.want)
			teatest.RequireEqualOutput(t, []byte(quit(t, tm)))
		})
	}
}
