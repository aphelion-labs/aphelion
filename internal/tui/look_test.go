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
	"github.com/aphelion-labs/aphelion/internal/window"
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
// where every session and every empty row fit in the rows it may take; else
// it keeps only the one after its last session, and that one never hides a
// session (window-look requirements "Groups of the list are set apart",
// scenarios "Room for the groups" and "No room", "Empty rows set the parts
// apart", scenario "Room for every row", and "Short of rows, the parts stay
// apart longest", scenario "The rows between the groups go first").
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
		{11, []string{"", "s0", "s1", "", "s2", "s3", "", "s4", "s5", "s6", ""}},
		{10, []string{"s0", "s1", "s2", "s3", "s4", "s5", "s6", ""}},
		{8, []string{"s0", "s1", "s2", "s3", "s4", "s5", "s6", ""}},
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

// The chosen picture of 80x24 with eight sessions, code and an agent that
// asks: the list stands without the rows between its groups and the one
// under its title bar, an empty row after the last session and one at the
// start of the details set the two apart, and the folder and the branch are
// shown, with … for the facts (window-look requirement "Short of rows, the
// parts stay apart longest", scenario "Eight sessions at 80 by 24"; owner's
// comment on issue #125, 2026-12-27).
func TestShortWindow(t *testing.T) {
	const pid, listW = 4242, 26 // a third of 80 columns
	asks := asking(pid)
	asks.StartedAt = at("2026-12-25T14:00:00Z")
	evs := []feed.Event{asks}
	for i, s := range []string{
		session.StatusWaitingPermission, session.StatusWaitingQuestion, session.StatusWorking, "compacting",
		session.StatusIdleLong, session.StatusIdle, session.StatusExited,
	} {
		evs = append(evs, feed.Event{SessionID: fmt.Sprint(i), Name: fmt.Sprint("s", i), Status: s, StartedAt: at("2026-12-25T13:00:00Z")})
	}
	f := &fakeWindow{
		width: smallW, code: true, agents: []window.Agent{agentA(pid)},
		editors: []window.Editor{{Session: window.Session{ID: "a", Name: "session-a"}, Pane: "%1"}},
		front:   beside{code: "%1", agent: "%2"},
	}
	m := selectRow(t, inWindow(f, listW, smallH-titleRow, evs...), "session-a") // a row less for the key line
	var got []string
	for _, l := range below(m) {
		got = append(got, strings.Join(strings.Fields(l), " "))
	}
	want := []string{
		iconPermission + " s0 permission", iconQuestion + " s1 question", markSelected + iconQuestion + " session-a question " + iconOnScreen,
		iconWorking + " s2 working", iconBusy + " s3 compacting",
		iconIdleLong + " s4 idle 60s+", iconIdle + " s5 idle", iconExited + " s6 exited", "",
		"", iconQuestion + " session-a", "Waiting for your", "answer", "",
		iconAction + " AskUserQuestion", "14:06 no result yet", "", "alt-g answer it", "",
		iconFolder + " ~/src/app", iconBranch + " main", tail,
	}
	if !slices.Equal(got, want) {
		t.Errorf("the list's pane at 80x24:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// The details begin with an empty row on their surface, for which the facts
// give way first, but no line above the facts: without room for it and the
// lines down to the branch, the details begin with their name, side by side
// and below the list, with facts and without (window-look requirement "Short
// of rows, the parts stay apart longest", scenarios "The facts go before the
// details' empty row" and "The details need every row").
func TestDetailsTopRow(t *testing.T) {
	for _, w := range []int{smallW, narrowW} {
		for _, facts := range []bool{true, false} {
			evs := drawn()
			for i := range evs {
				if !facts {
					evs[i].StatusFacts = nil
				}
			}
			seen := map[bool]bool{} // whether the details began with an empty row and with their name
			for h := smallH / halves; h <= largeH*halves; h++ {
				m := listed(w, h, evs...)
				lines, x, rows := below(m), m.sideWidth(), m.height
				if m.stacked() {
					lines, x, rows = lines[listCount(m):], 0, m.height-listCount(m)
				}
				all, _ := m.detailRows(w - x)
				needs := 1 + 1 + slices.IndexFunc(all, func(l string) bool { return strings.Contains(l, iconBranch) }) // the empty row, and down to the branch
				if facts {
					needs++ // the row of the facts, or of the sign that they are cut
				}
				name := fmt.Sprintf("%dx%d, facts %t, %d rows for the details", w, h, facts, rows)
				first := strings.TrimSpace(ansi.Cut(lines[0], x, w))
				if (first == "") != (rows >= needs) || first != "" && !strings.HasSuffix(first, m.rows[m.sel].name) {
					t.Errorf("%s, %d with the empty row down to the branch: they begin with %q", name, needs, first)
				}
				seen[first == ""] = true
				shown := len(all)
				if first == "" {
					shown++
				}
				if d := detailLines(m); (d[len(d)-1] == tail) != (shown > rows) {
					t.Errorf("%s, all of them in %d: they end in %q", name, shown, d[len(d)-1])
				}
			}
			if len(seen) != 2 {
				t.Errorf("%d columns, facts %t: the details begin with an empty row %v at every height", w, facts, seen[true])
			}
		}
	}
}

// A question ends in an empty row on its surface where the room has one
// left, and the empty rows of the list give way to it before it hides the
// list, the one after the last session last: at the height at which it just
// fits below the bare list, every session is still shown, and one row more
// goes after the last session (window-look requirement "Short of rows, the
// parts stay apart longest", scenario "A question").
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
			bare = h
		}
		if spare := h - bare; spare <= 1 && listCount(m) != len(m.rows)+spare {
			t.Errorf("height %d: the list takes %d rows, want its %d sessions and %d empty rows", m.height, listCount(m), len(m.rows), spare)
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
