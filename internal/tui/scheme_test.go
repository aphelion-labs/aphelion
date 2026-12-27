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
