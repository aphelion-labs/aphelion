package tui

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
)

// hexColour is a colour as a scheme's table writes it.
var hexColour = regexp.MustCompile(`^#[0-9A-F]{6}$`)

// mitPermission is the start of the permission notice of the MIT licence,
// which the licence asks to keep with its copyright notice.
const mitPermission = "Permission is hereby granted, free of charge, to any person obtaining a copy"

// swatches are every colour of s, each with where it stands in the table.
func swatches(s *scheme) map[string]swatch {
	all := map[string]swatch{"onBadge": s.onBadge, "waitBadge": s.waitBadge}
	for i, c := range s.surfaces {
		all[fmt.Sprint("surface ", i)] = c
	}
	for i, c := range s.texts {
		all[fmt.Sprint("text ", i)] = c
	}
	for i, c := range s.meanings {
		all[fmt.Sprint("meaning ", i)] = c
	}
	return all
}

// Each scheme is a table with every surface, kind of text and meaning, each
// colour with its name in its project, and its project, version, licence and
// copyright; the repository holds each project's MIT licence with its
// copyright line beside the tables (window-look requirement "A scheme is a
// table with its source and licence", scenario "Notices kept"; draft ADR
// 0051).
func TestSchemeTables(t *testing.T) {
	for _, s := range schemes {
		t.Run(s.name, func(t *testing.T) {
			for field, v := range map[string]string{
				"name": s.name, "project": s.project, "version": s.version,
				"licence": s.licence, "copyright": s.copyright, "notice": s.notice,
			} {
				if strings.TrimSpace(v) == "" {
					t.Errorf("the %s is empty", field)
				}
			}
			for at, c := range swatches(s) {
				if !hexColour.MatchString(c.hex) || strings.TrimSpace(c.name) == "" {
					t.Errorf("%s is %+v, want #RRGGBB and its name", at, c)
				}
			}
			if s.licence != "MIT" {
				t.Errorf("the licence is %q; this test knows the notice of MIT only", s.licence)
			}
			notice, err := os.ReadFile(s.notice)
			if err != nil {
				t.Fatal(err)
			}
			for _, line := range []string{s.copyright, mitPermission} {
				if !strings.Contains(string(notice), line) {
					t.Errorf("%s does not hold %q", s.notice, line)
				}
			}
		})
	}
}

// keeps fails unless c, drawn on bg, is a colour of s's table and keeps need
// with bg, as written and as tmux rounds both to 256 colours.
func keeps(t *testing.T, s *scheme, what string, c, bg swatch, need float64) {
	t.Helper()
	found := false
	for _, o := range swatches(s) {
		found = found || o == c
	}
	if !found {
		t.Errorf("%s is %v, not a colour of the table", what, c)
	}
	exact, round := contrast(c.rgba(), bg.rgba()), contrast(rounded(c.rgba()), rounded(bg.rgba()))
	if exact < need || round < need {
		t.Errorf("%s: %s on %s has %.2f:1 and %.2f:1 rounded, want %.1f", what, c.name, bg.name, exact, round, need)
	}
}

// Every kind of text and every meaning's word and icon, on every surface of
// both schemes, keeps 4.5:1 for text and 3:1 for an icon, as written and
// after tmux's rounding to 256 colours, with a louder kind of the same scheme
// only where its own falls short, and no colour that is not in the table;
// text on the badges and the blue chip too (window-look requirements "Text
// and icons can be read on their surface", "Louder text where a colour falls
// short" and "With 256 colours the scheme keeps its contrast"; AC2).
func TestEveryPairReadable(t *testing.T) {
	for _, s := range schemes {
		t.Run(s.name, func(t *testing.T) { checkEveryPair(t, s) })
	}
}

// checkEveryPair runs the checks of TestEveryPairReadable on s.
func checkEveryPair(t *testing.T, s *scheme) {
	t.Helper()
	for on := range surfaces {
		bg := s.surfaces[on]
		for k := range kinds {
			got := s.text(k, on)
			keeps(t, s, fmt.Sprintf("text %d on surface %d", k, on), got, bg, minContrast)
			if readable(s.texts[k].rgba(), bg.rgba(), minContrast) && got != s.texts[k] {
				t.Errorf("text %d on surface %d is %s, though its own %s is readable", k, on, got.name, s.texts[k].name)
			}
			keeps(t, s, fmt.Sprintf("mark %d on surface %d", k, on), s.textIcon(k, on), bg, minIconContrast)
		}
		for m := range meanings {
			word, icon := s.word(m, on), s.icon(m, on)
			keeps(t, s, fmt.Sprintf("word %d on surface %d", m, on), word, bg, minContrast)
			keeps(t, s, fmt.Sprintf("icon %d on surface %d", m, on), icon, bg, minIconContrast)
			for got, need := range map[swatch]float64{word: minContrast, icon: minIconContrast} {
				if got != s.meanings[m] && (got != s.texts[textStrong] || readable(s.meanings[m].rgba(), bg.rgba(), need)) {
					t.Errorf("meaning %d on surface %d is %s, want %s or else strong", m, on, got.name, s.meanings[m].name)
				}
			}
		}
	}
	for _, badge := range []swatch{s.waitBadge, s.meanings[meaningLoss], s.meanings[meaningKeys]} {
		keeps(t, s, "text on the badge "+badge.name, s.badgeText(badge), badge, minContrast)
	}
}

// The replacements that design.md of change 125 computed, D 5 and OD 6, and
// the scenarios of window-look requirement "Louder text where a colour falls
// short" and "The selected row has a background and a mark", scenario "A
// selected waiting row".
func TestReplacements(t *testing.T) {
	for _, c := range []struct {
		what      string
		got, want swatch
	}{
		{"Moonfly's normal text on the focus surface", moonfly.text(textNormal, surfaceFocus), moonfly.texts[textStrong]},
		{"Moonfly's waiting word on the selection", moonfly.word(meaningWait, surfaceSelected), moonfly.texts[textStrong]},
		{"Moonfly's waiting icon on the selection", moonfly.icon(meaningWait, surfaceSelected), moonfly.meanings[meaningWait]},
		{"Moonfly's working icon on the selection", moonfly.icon(meaningWork, surfaceSelected), moonfly.meanings[meaningWork]},
		{"Moonfly's busy icon on the selection", moonfly.icon(meaningBusy, surfaceSelected), moonfly.texts[textStrong]},
		{"Moonfly's blue mark on the selection", moonfly.icon(meaningKeys, surfaceSelected), moonfly.texts[textStrong]},
		{"Moonfly's red on the bar", moonfly.word(meaningLoss, surfaceBar), moonfly.texts[textStrong]},
		{"GitHub Light's quiet text on the bar", githubLight.text(textQuiet, surfaceBar), githubLight.texts[textSoft]},
		{"GitHub Light's cyan word on the bar", githubLight.word(meaningPlace, surfaceBar), githubLight.texts[textStrong]},
		{"GitHub Light's cyan icon on the bar", githubLight.icon(meaningPlace, surfaceBar), githubLight.meanings[meaningPlace]},
		{"GitHub Light's waiting word on the selection", githubLight.word(meaningWait, surfaceSelected), githubLight.meanings[meaningWait]},
		{"GitHub Light's waiting word on the selection without focus", githubLight.word(meaningWait, surfaceSelectedOff), githubLight.meanings[meaningWait]},
		{"Moonfly's quiet text on the list", moonfly.text(textQuiet, surfaceList), moonfly.texts[textQuiet]},
	} {
		if c.got != c.want {
			t.Errorf("%s is %s, want %s", c.what, c.got.name, c.want.name)
		}
	}
}

// tmux rounds as design.md of change 125 says: Moonfly's quiet text is a grey
// of the palette already, and GitHub Light's selection surfaces become
// #D7FFFF and #FFFFFF (OD 6); a colour of the cube stays itself.
func TestRounded(t *testing.T) {
	for in, want := range map[string]string{
		"#9E9E9E": "#9e9e9e", "#DDF4FF": "#d7ffff", "#F6F8FA": "#ffffff", "#5F87AF": "#5f87af", "#000000": "#000000", "#FAFAFA": "#ffffff", "#808080": "#808080", "#7D4E00": "#875f00",
	} {
		if got := rounded(swatch{hex: in}.rgba()); fmt.Sprintf("#%02x%02x%02x", got.R, got.G, got.B) != want {
			t.Errorf("%s rounds to %v, want %s", in, got, want)
		}
	}
}
