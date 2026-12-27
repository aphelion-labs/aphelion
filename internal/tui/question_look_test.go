package tui

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/aphelion-labs/aphelion/internal/window"
)

// lineWith is the first of lines that holds text; it fails when none does.
func lineWith(t *testing.T, lines []string, text string) string {
	t.Helper()
	i := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(ansi.Strip(l), text) })
	if i < 0 {
		t.Fatalf("no line holds %q", text)
	}
	return lines[i]
}

// The folder question stands on the question's surface, which differs from
// the details', under its sentence on a blue chip, with the folder's line on
// the pane surface below it and what enter found wrong in red after the
// icon of loss; the quit question stands on the question's surface too,
// headed Quit aphelion?, the unsaved files under a red badge and each
// running agent's status in the colour of its state, and its keys in blue;
// while either is shown, the selected row looks as without the focus
// (window-look requirements "Questions stand on a surface of their own",
// scenarios "The folder question" and "The quit question", and "The selected
// row has a background and a mark", scenario "A question"; agents
// requirement "The folder question is asked as a sentence"; tui requirement
// "The quit question names first what would be lost"; design.md of change
// 125, D 8).
func TestQuestionsLook(t *testing.T) {
	for _, s := range schemes {
		th := nord
		if s.light {
			th = latte
		}
		if s.surfaces[surfaceQuestion] == s.surfaces[surfaceDetails] {
			t.Errorf("%s: the question's surface is the details'", s.name)
		}
		question, keys := bgOf(s.surfaces[surfaceQuestion]), bgOf(s.meanings[meaningKeys])

		m, _ := folderOf(paneW, smallH, "", drawn()...)
		m = reported(press(m, "a"), th)
		lines := strings.Split(m.screen(), "\n")
		head := lineWith(t, lines, folderTitle)
		if got := surfaceBackgrounds(head, 0); len(got) < 2 || got[0] != question || got[1] != keys {
			t.Errorf("%s: the folder question's heading lies on %q, want the question's surface and a blue chip", s.name, got)
		}
		cur := m.View().Cursor
		if cur == nil || cur.Y <= slices.Index(lines, head) {
			t.Fatalf("%s: the folder's line is not below the heading", s.name)
		}
		if got := surfaceBackgrounds(lines[cur.Y], 0); !slices.Contains(got, bgOf(s.surfaces[surfacePane])) {
			t.Errorf("%s: the folder's line lies on %q, want the pane surface", s.name, got)
		}
		m, _ = enter(typeIn(press(m, "ctrl+u"), "/no/such/folder"))
		wrong := lineWith(t, strings.Split(m.screen(), "\n"), folderMissing)
		// The icon keeps red where it has an icon's contrast, also where the
		// words fall short of a text's and go strong, as Moonfly's red on
		// its question surface (design.md of change 125, D 5).
		for text, want := range map[string]swatch{iconLoss: s.icon(meaningLoss, surfaceQuestion), folderMissing: s.word(meaningLoss, surfaceQuestion)} {
			if got := lookAt(t, wrong, text).fg; got != fgOf(want) {
				t.Errorf("%s: %q drawn in %s, want %s", s.name, text, got, fgOf(want))
			}
		}
		if s == &moonfly && s.icon(meaningLoss, surfaceQuestion) != s.meanings[meaningLoss] {
			t.Errorf("Moonfly's red has no icon's contrast on the question's surface; the check above no longer tells icon and word apart")
		}

		q, _ := askedWithAgent(t, []window.Editor{editorA}, hubDocsAgent)
		q = reported(update(q, tea.WindowSizeMsg{Width: smallW, Height: largeH}), th)
		lines = strings.Split(q.screen(), "\n")
		if got := surfaceBackgrounds(lineWith(t, lines, questionTitle), 0); len(got) < 2 || got[0] != question || got[1] != keys {
			t.Errorf("%s: the quit question's heading lies on %q, want the question's surface and a blue chip", s.name, got)
		}
		// The question takes the keys, so the selected row steps back.
		for name, lines := range map[string][]string{"folder": strings.Split(m.screen(), "\n"), "quit": lines} {
			row := lineWith(t, lines, markSelected)
			if got := surfaceBackgrounds(row, 0); got[0] != bgOf(s.surfaces[surfaceSelectedOff]) {
				t.Errorf("%s: with the %s question the selected row lies on %q, want the surface without the focus", s.name, name, got)
			}
			if got := lookAt(t, row, markSelected).fg; got != fgOf(s.textIcon(textQuiet, surfaceSelectedOff)) {
				t.Errorf("%s: with the %s question the selection's mark is drawn in %s, want quiet text", s.name, name, got)
			}
		}
		if got := surfaceBackgrounds(lineWith(t, lines, labelUnsaved), 0); len(got) < 2 || got[1] != bgOf(s.meanings[meaningLoss]) {
			t.Errorf("%s: %q lies on %q, want a red badge", s.name, labelUnsaved, got)
		}
		agent := lineWith(t, lines, "hub-docs  working")
		if got := lookAt(t, agent, "working").fg; got != fgOf(s.word(meaningWork, surfaceQuestion)) {
			t.Errorf("%s: the agent's status drawn in %s, want green", s.name, got)
		}
		for k, does := range map[string]string{yes: quitLoseOne, otherKey: stay} {
			if l := lookAt(t, lineWith(t, lines, does), k); l.fg != fgOf(s.word(meaningKeys, surfaceQuestion)) || !l.bold {
				t.Errorf("%s: %q drawn %+v, want bold and blue", s.name, k, l)
			}
		}
	}
}
