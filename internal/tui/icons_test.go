package tui

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// fontDirs are where fontconfig looks for the fonts of the user and of the
// system on Linux (fonts-conf(5), the default configuration).
func fontDirs() []string {
	dirs := []string{"/usr/share/fonts", "/usr/local/share/fonts"}
	if home, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs, filepath.Join(home, ".local", "share", "fonts"), filepath.Join(home, ".fonts"))
	}
	return dirs
}

// The file names of a Nerd Font's "Mono" variant and of its normal one, as
// the Nerd Fonts release names them, such as 0xProtoNerdFontMono-Regular.ttf
// and 0xProtoNerdFont-Regular.ttf.
const (
	monoSuffix   = "NerdFontMono-Regular.ttf"
	normalSuffix = "NerdFont-Regular.ttf"
)

// nerdFonts are the "Mono" and normal variant of each Nerd Font installed on
// this machine whose both variants are installed.
func nerdFonts() [][2]string {
	var pairs [][2]string
	for _, dir := range fontDirs() {
		_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, monoSuffix) {
				return nil
			}
			normal := strings.TrimSuffix(path, monoSuffix) + normalSuffix
			if _, err := os.Stat(normal); err == nil {
				pairs = append(pairs, [2]string{path, normal})
			}
			return nil
		})
	}
	return pairs
}

// Each icon of the window, and the slanted end of its chips, is in a Nerd
// Font's "Mono" and normal variant with the advance of one cell, the advance
// of the letter M in the same font, and the list measures it as one cell
// (window-look requirements "Each icon takes one cell and a space", scenario
// "Icons are one cell", and "A chip ends in a slant"; owner, OD 7 of change
// 125's design.md). The fonts are read only here, in the test.
func TestIconsInNerdFont(t *testing.T) {
	glyphs := append(slices.Clone(icons), chipEnd)
	for _, icon := range glyphs {
		if w := ansi.StringWidth(icon); w != 1 {
			t.Errorf("the list measures %U as %d cells, want 1", []rune(icon)[0], w)
		}
	}
	pairs := nerdFonts()
	if len(pairs) == 0 {
		t.Skipf("skipped: this test needs a Nerd Font's %s and %s in %v", monoSuffix, normalSuffix, fontDirs())
	}
	for _, pair := range pairs {
		t.Logf("reading %s and %s", pair[0], pair[1])
		for _, path := range pair {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			f, err := sfnt.Parse(data)
			if err != nil {
				t.Fatalf("%s: %v", path, err)
			}
			var buf sfnt.Buffer
			ppem := fixed.I(int(f.UnitsPerEm()))
			advance := func(r rune) (fixed.Int26_6, bool) {
				i, err := f.GlyphIndex(&buf, r)
				if err != nil || i == 0 {
					return 0, false
				}
				a, err := f.GlyphAdvance(&buf, i, ppem, font.HintingNone)
				return a, err == nil
			}
			cell, ok := advance('M')
			if !ok {
				t.Fatalf("%s has no M", path)
			}
			for _, icon := range glyphs {
				r := []rune(icon)[0]
				switch a, ok := advance(r); {
				case !ok:
					t.Errorf("%s has no %U", filepath.Base(path), r)
				case a != cell:
					t.Errorf("%s: %U advances %v, want one cell, %v", filepath.Base(path), r, a, cell)
				}
			}
		}
	}
}
