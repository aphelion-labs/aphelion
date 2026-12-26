package keymap_test

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/aphelion-labs/aphelion/internal/keymap"
	"github.com/aphelion-labs/aphelion/internal/window"
)

func readPage(t *testing.T) []byte {
	t.Helper()
	page, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(keymap.PagePath)))
	if err != nil {
		t.Fatal(err)
	}
	return page
}

// TestMapMatchesKeys is the test of issue 115: a key added to, changed in or
// removed from internal/window/keys.go without the map fails here.
func TestMapMatchesKeys(t *testing.T) {
	for _, msg := range keymap.Check(readPage(t), window.Keys) {
		t.Error(msg)
	}
}

func TestCheckNamesWhatToDo(t *testing.T) {
	page := readPage(t)
	added := append(append([]window.Key{}, window.Keys...), window.Key{Names: []string{"ctrl-alt-q"}, Tmux: []string{"M-q", "kill-pane"}})
	changed := append([]window.Key{}, window.Keys...)
	changed[0].Help = "another text"
	removed := window.Keys[1:]

	tests := []struct {
		name string
		keys []window.Key
		want []string
	}{
		{"added", added, []string{
			"key ctrl-alt-q is in internal/window/keys.go and not in the map; run: make keymap",
			`key ctrl-alt-q has no row of aphelion with status "today"`,
			`key ctrl-alt-q is taken from claude-code and the map says nothing of it`,
		}},
		{"changed", changed, []string{"key j differs between internal/window/keys.go and the map; run: make keymap"}},
		{"removed", removed, []string{
			"key j is in the map and no longer in internal/window/keys.go; run: make keymap",
			"the map says key j works today and internal/window/keys.go has no such key",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := strings.Join(keymap.Check(page, tt.keys), "\n")
			for _, w := range tt.want {
				if !strings.Contains(got, w) {
					t.Errorf("missing %q in:\n%s", w, got)
				}
			}
		})
	}
}

func TestSyncBringsPageUpAndTouchesOnlyTheBlock(t *testing.T) {
	page := readPage(t)
	keys := append(append([]window.Key{}, window.Keys...), window.Key{Names: []string{"ctrl-alt-q"}, Help: "what $1 does"})
	out, err := keymap.Sync(page, keys)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(out, page) {
		t.Fatal("Sync changed nothing for a new key")
	}
	if !bytes.Contains(out, []byte(`"what $1 does"`)) {
		t.Error("the text of a key was not written as it is")
	}
	re := regexp.MustCompile(`(?s)<script type="application/json" id="window-keys">.*?</script>`)
	if !bytes.Equal(re.ReplaceAll(out, nil), re.ReplaceAll(page, nil)) {
		t.Error("Sync changed something outside the block window-keys")
	}
	if msgs := keymap.Check(out, keys); containsAny(msgs, "differs", "not in the map") {
		t.Errorf("the block is still out of date: %v", msgs)
	}
	again, err := keymap.Sync(page, window.Keys)
	if err != nil || !bytes.Equal(again, page) {
		t.Error("Sync of the current table is not a no-op")
	}
}

func containsAny(msgs []string, subs ...string) bool {
	for _, m := range msgs {
		for _, s := range subs {
			if strings.Contains(m, s) {
				return true
			}
		}
	}
	return false
}

// A key that aphelion takes needs words on what it does elsewhere.
func TestTakenKeyNeedsAWordPerProgram(t *testing.T) {
	page := readPage(t)
	taken := append(append([]window.Key{}, window.Keys...), window.Key{Names: []string{"ctrl-alt-q"}, Tmux: []string{"M-q", "kill-pane"}})
	out, err := keymap.Sync(page, taken)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(keymap.Check(out, taken), "\n")
	for _, prog := range []string{"claude-code", "opencode", "neovim", "bash", "zsh"} {
		if !strings.Contains(got, "key ctrl-alt-q is taken from "+prog) {
			t.Errorf("no complaint for %s in:\n%s", prog, got)
		}
	}
}

// The page opens from disk, loads nothing from outside and holds nothing about
// a person or a machine (issue 115, acceptance criteria).
func TestPageIsSelfContainedAndImpersonal(t *testing.T) {
	page := string(readPage(t))
	for _, re := range []string{
		`(?i)<(script|link|img|iframe|source|video|audio)\b[^>]*\b(src|href)\s*=`,
		`(?i)@import`, `(?i)url\(\s*['"]?(https?:)?//`, `\bfetch\(`, `XMLHttpRequest`, `\bimport\(`, `WebSocket`,
	} {
		if m := regexp.MustCompile(re).FindString(page); m != "" {
			t.Errorf("the page may load from outside: %q", m)
		}
	}
	for _, re := range []string{
		`/home/\w+`, `/Users/\w+`, `[\w.+-]+@[\w-]+\.[\w.]+`, `(?i)\bmegatron\b`, `(?i)\b[A-Z]:\\Users\\`,
	} {
		if m := regexp.MustCompile(re).FindString(page); m != "" {
			t.Errorf("the page holds something about a person or a machine: %q", m)
		}
	}
}
