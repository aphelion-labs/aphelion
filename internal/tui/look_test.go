package tui

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/exp/teatest/v2"
)

// The sizes of the surface goldens: the widths of the acceptance criterion
// of issue #125, 180, 100 and 80 columns (AC3), at the heights the drafts'
// kit draws them.
var surfaceSizes = [][2]int{{180, 48}, {100, 30}, {smallW, smallH}}

// looks are m in Moonfly, on a dark terminal, in GitHub Light, on a light
// one, and without colour.
func looks(m Model) map[string]Model {
	noColour := reported(m, nord)
	noColour.noColor = true
	return map[string]Model{"moonfly": reported(m, nord), "github-light": reported(m, latte), "no-color": noColour}
}

// TestSurfaceScreens compares drawing A at 180x48, 100x30 and 80x24 in both
// schemes and without colour with golden files in testdata: the header, the
// list and the details each on a surface of its own and no line between them
// (task 4.1 of change 125; window-look requirement "Each part of the window
// has a surface of its own"). Run go test ./internal/tui -update to rewrite
// them, and look at them drawn.
func TestSurfaceScreens(t *testing.T) {
	for _, size := range surfaceSizes {
		for name, m := range looks(listed(size[0], size[1], drawn()...)) {
			t.Run(fmt.Sprintf("A-%dx%d-%s", size[0], size[1], name), func(t *testing.T) {
				scr := m.screen()
				teatest.RequireEqualOutput(t, []byte(scr))
				if strings.ContainsAny(chars(scr), "│─┬┼") {
					t.Errorf("a line stands between the parts:\n%s", chars(scr))
				}
				checkIcons(t, m)
				if m.look() == nil {
					return
				}
				for i, l := range strings.Split(scr, "\n") {
					if parts := splitSGR(l); len(parts) == 0 || !parts[0].sgr || lookOf(parts[0].text).bg == "" {
						t.Errorf("line %d starts without a surface: %q", i+1, l)
					}
				}
			})
		}
	}
}

// checkIcons fails unless every icon on m's screen is followed by a space and
// no row of the list shows a mark of before, !, ? or ▸ (window-look
// requirements "Each icon takes one cell and a space", scenario "A space
// after each icon", and "Each state has an icon beside its word").
func checkIcons(t *testing.T, m Model) {
	t.Helper()
	rs := []rune(plain(m))
	for i, r := range rs {
		if slices.Contains(icons, string(r)) && (i+1 == len(rs) || rs[i+1] != ' ') {
			t.Errorf("icon %U is not followed by a space", r)
		}
	}
	for _, row := range listRows(m) {
		if strings.ContainsAny(row, "!?▸") {
			t.Errorf("row %q shows a mark of before", row)
		}
	}
}

// The list's rows lie on the list's surface and the details on theirs, with
// no line between them, beside the list and below it (window-look
// requirement "Each part of the window has a surface of its own", scenario
// "List and details").
func TestListAndDetailsSurfaces(t *testing.T) {
	list, details := bgOf(moonfly.surfaces[surfaceList]), bgOf(moonfly.surfaces[surfaceDetails])
	side := reported(listed(smallW, smallH, drawn()...), nord)
	if runs := surfaceBackgrounds(side.screen(), 2); len(runs) != 2 || runs[0] != list || runs[1] != details {
		t.Errorf("side by side a row lies on %q, want the list's %s and then the details' %s", runs, list, details)
	}
	below := reported(listed(narrowW, narrowH, drawn()...), nord)
	rows := len(drawn())
	if runs := surfaceBackgrounds(below.screen(), rows); len(runs) != 1 || runs[0] != list {
		t.Errorf("the list's last row lies on %q, want %s", runs, list)
	}
	if runs := surfaceBackgrounds(below.screen(), rows+1); len(runs) != 1 || runs[0] != details {
		t.Errorf("the details' first line lies on %q, want %s", runs, details)
	}
}

// surfaceBackgrounds are the backgrounds that line i of screen sets for the
// cells it draws, in order, each once where it repeats.
func surfaceBackgrounds(screen string, i int) []string {
	var out []string
	for _, p := range splitSGR(strings.Split(screen, "\n")[i]) {
		if bg := lookOf(p.text).bg; p.sgr && bg != "" && (len(out) == 0 || out[len(out)-1] != bg) {
			out = append(out, bg)
		}
	}
	return out
}
