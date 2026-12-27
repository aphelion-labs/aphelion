package tui

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/exp/teatest/v2"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/session"
)

// The sizes of the surface goldens: the widths of the acceptance criterion
// of issue #125, 180, 100 and 80 columns (AC3), at the heights the drafts'
// kit draws them, and drawing C of issue #72 with the details below the list
// (task 4.7 of change 125).
var surfaceSizes = [][2]int{{180, 48}, {100, 30}, {smallW, smallH}, {narrowW, narrowH}}

// looks are m in Moonfly, on a dark terminal, in GitHub Light, on a light
// one, and without colour.
func looks(m Model) map[string]Model {
	noColour := reported(m, nord)
	noColour.noColor = true
	return map[string]Model{"moonfly": reported(m, nord), "github-light": reported(m, latte), "no-color": noColour}
}

// TestSurfaceScreens compares drawing A at 180x48, 100x30 and 80x24 in both
// schemes and without colour with golden files in testdata: the list and the
// details each on a surface of its own and no line between them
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
	rows := listCount(below)
	if runs := surfaceBackgrounds(below.screen(), rows-1); len(runs) != 1 || runs[0] != list {
		t.Errorf("the list's last row lies on %q, want %s", runs, list)
	}
	if runs := surfaceBackgrounds(below.screen(), rows); len(runs) != 1 || runs[0] != details {
		t.Errorf("the details' first line lies on %q, want %s", runs, details)
	}
}

// The selected row lies on the selection surface with ▌ in blue while the
// list has the focus, and on the quieter surface with ▌ in quiet text while
// another area has it, as the terminal's focus events say; its state keeps
// its colour where it keeps its contrast there, in both schemes, for a
// waiting and a working row (window-look requirements "The selected row has
// a background and a mark", scenarios "Selection with the focus", "Selection
// without the focus" and "A selected waiting row", and "Louder text where a
// colour falls short", scenario "A selected row on Moonfly's focus
// surface").
func TestSelectedRow(t *testing.T) {
	if !listed(smallW, smallH).View().ReportFocus {
		t.Fatal("the list does not ask the terminal for focus events")
	}
	waiting := listed(smallW, smallH, drawn()...) // 9-tui-list, waiting: permission
	for _, s := range schemes {
		th := nord
		if s.light {
			th = latte
		}
		for _, blurred := range []bool{false, true} {
			for _, c := range []struct {
				m       Model
				meaning meaning
			}{{waiting, meaningWait}, {press(waiting, "j", "j"), meaningWork}} {
				m := reported(c.m, th)
				on, mark := surfaceSelected, s.icon(meaningKeys, surfaceSelected)
				if blurred {
					m = update(m, tea.BlurMsg{})
					on, mark = surfaceSelectedOff, s.textIcon(textQuiet, surfaceSelectedOff)
				} else {
					m = update(update(m, tea.BlurMsg{}), tea.FocusMsg{})
				}
				r := m.rows[m.sel]
				lines := strings.Split(m.screen(), "\n")
				row := lines[slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, markSelected) })]
				name := fmt.Sprintf("%s, %s selected, blurred %t", s.name, r.name, blurred)
				if got := surfaceBackgrounds(row, 0); len(got) == 0 || got[0] != bgOf(s.surfaces[on]) {
					t.Errorf("%s: the row lies on %q, want %s", name, got, s.surfaces[on].name)
				}
				for text, want := range map[string]swatch{
					markSelected:  mark,
					stateIcon(r):  s.icon(c.meaning, on),
					r.name:        s.text(textStrong, on),
					listStatus(r): s.word(c.meaning, on),
				} {
					if got := lookAt(t, row, text).fg; got != fgOf(want) {
						t.Errorf("%s: %q drawn in %s, want %s", name, text, got, want.name)
					}
				}
			}
		}
	}
	// GitHub Light keeps yellow on both selection surfaces; on Moonfly's
	// focus surface the waiting word is strong and its icon yellow.
	for _, on := range []surface{surfaceSelected, surfaceSelectedOff} {
		if githubLight.word(meaningWait, on) != githubLight.meanings[meaningWait] {
			t.Errorf("GitHub Light's waiting word on surface %d is not yellow", on)
		}
	}
	if moonfly.word(meaningWait, surfaceSelected) != moonfly.texts[textStrong] || moonfly.icon(meaningWait, surfaceSelected) != moonfly.meanings[meaningWait] {
		t.Error("on Moonfly's focus surface the waiting word is not strong or its icon not yellow")
	}
}

// The list leaves one empty row between the sessions that wait, those that
// work and those that rest, one at its top and one after its last session,
// only where every session and every empty row fit in the rows it may take;
// the two around it go first, then those between the groups (window-look
// requirements "Groups of the list are set apart", scenarios "Room for the
// groups" and "No room", and "Empty rows set the parts apart", scenarios
// "Room for every row" and "The rows around the list go first").
func TestGroupsApart(t *testing.T) {
	var evs []feed.Event
	for i, s := range []string{
		session.StatusWaitingQuestion, session.StatusWaitingPermission, session.StatusWorking, session.StatusWorking,
		session.StatusIdle, session.StatusIdle, session.StatusIdle,
	} {
		evs = append(evs, feed.Event{SessionID: fmt.Sprint(i), Name: fmt.Sprint("s", i), Status: s})
	}
	for _, c := range []struct {
		room int
		want []string // each row of the list, by the name it shows, "" for an empty row
	}{
		{12, []string{"", "s0", "s1", "", "s2", "s3", "", "s4", "s5", "s6", ""}},
		{10, []string{"s0", "s1", "", "s2", "s3", "", "s4", "s5", "s6"}},
		{7, []string{"s0", "s1", "s2", "s3", "s4", "s5", "s6"}},
	} {
		m := listed(smallW, c.room+titleRow, evs...)
		var got []string
		for _, l := range below(m)[:len(c.want)] {
			name := ""
			if f := strings.Fields(ansi.Cut(l, 0, m.sideWidth())); len(f) > 1 {
				name = f[1]
			}
			got = append(got, name)
		}
		rest := slices.Concat(below(m)[len(c.want):], []string{""})[0]
		if !slices.Equal(got, c.want) || strings.TrimSpace(ansi.Cut(rest, 0, m.sideWidth())) != "" {
			t.Errorf("the list may take %d rows: it shows %q, want %q and no more", c.room, got, c.want)
		}
	}
}

// The details begin with an empty row on their surface where all of them fit
// with it, and with their name where they need every row they have, side by
// side and below the list; no line of theirs is hidden for it (window-look
// requirement "Empty rows set the parts apart", scenario "The details need
// every row").
func TestDetailsTopRow(t *testing.T) {
	for _, w := range []int{smallW, narrowW} {
		full := false // the details needed every row at some height
		for h := smallH / halves; h <= largeH*halves; h++ {
			m := listed(w, h, drawn()...)
			lines, x, rows := below(m), m.sideWidth(), m.height
			if m.stacked() {
				lines, x, rows = lines[listCount(m):], 0, m.height-listCount(m)
			}
			need := len(m.detailRows(w - x))
			full = full || need == rows
			if first := strings.TrimSpace(ansi.Cut(lines[0], x, w)); (first == "") != (need < rows) {
				t.Errorf("%dx%d, the details need %d of %d rows: they begin with %q", w, h, need, rows, first)
			}
			if d := detailLines(m); (d[len(d)-1] == tail) != (need > rows) {
				t.Errorf("%dx%d, the details need %d of %d rows, and end in %q", w, h, need, rows, d[len(d)-1])
			}
		}
		if !full {
			t.Errorf("%d columns: at no height do the details need every row", w)
		}
	}
}

// A question ends in an empty row on its surface where the room has one
// left, and the empty rows of the list give way to it before it hides the
// list: at the height at which it just fits below the bare list, every
// session is still shown (window-look requirement "Empty rows set the parts
// apart", scenario "A question").
func TestQuestionRows(t *testing.T) {
	bare := 0 // the least height at which the list stands above the question
	for h := smallH / halves; h <= largeH; h++ {
		m, _ := folderOf(narrowW, h, "", drawn()...)
		m = reported(press(m, "a"), nord)
		question := len(m.inPlace(m.width, 0))
		fits := question <= m.height-len(m.rows)
		if shown := strings.Contains(plain(m), "squash-fix"); shown != fits {
			t.Errorf("height %d: the list is shown %v above a question of %d rows, want %v", m.height, shown, question, fits)
		}
		if !fits {
			continue
		}
		if bare == 0 {
			if bare = h; listCount(m) != len(m.rows) {
				t.Errorf("height %d: the list takes %d rows, want its %d sessions alone", m.height, listCount(m), len(m.rows))
			}
		}
		if after := listCount(m) + question; after < m.height {
			if got := surfaceBackgrounds(m.screen(), after); len(got) != 1 || got[0] != bgOf(moonfly.surfaces[surfaceQuestion]) {
				t.Errorf("height %d: the row after the question lies on %q, want the question's surface", m.height, got)
			}
		}
	}
	if bare == 0 {
		t.Error("the list never stands above the question")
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
