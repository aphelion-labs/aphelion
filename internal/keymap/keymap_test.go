package keymap_test

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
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

// drawnRe is the block that the page draws aphelion's working keys from.
var drawnRe = regexp.MustCompile(`(?s)<script type="application/json" id="window-keys">.*?</script>`)

// TestMapMatchesKeys is the test of issue 115: a key added to, changed in or
// removed from internal/window/keys.go without the map fails here.
func TestMapMatchesKeys(t *testing.T) {
	for _, msg := range keymap.Check(readPage(t), window.Keys) {
		t.Error(msg)
	}
}

// changed is the table with one key, found by its first name, changed.
func changed(t *testing.T, name string, change func(*window.Key)) []window.Key {
	t.Helper()
	keys := slices.Clone(window.Keys)
	i := slices.IndexFunc(keys, func(k window.Key) bool { return k.Names[0] == name })
	if i < 0 {
		t.Fatalf("no key %s in the table", name)
	}
	change(&keys[i])
	return keys
}

// syncedCheck does what a person does after changing the table: the test
// fails and names the command, the command writes the page, and the test
// says what is left. It returns the block the page draws and what is left.
func syncedCheck(t *testing.T, keys []window.Key) (drawn, left string) {
	t.Helper()
	page := readPage(t)
	if got := strings.Join(keymap.Check(page, keys), "\n"); !strings.Contains(got, "run: make keymap") {
		t.Errorf("no word of the command in:\n%s", got)
	}
	out, err := keymap.Sync(page, keys)
	if err != nil {
		t.Fatal(err)
	}
	left = strings.Join(keymap.Check(out, keys), "\n")
	if strings.Contains(left, "run: make keymap") {
		t.Errorf("the page is still out of date after the command:\n%s", left)
	}
	return string(drawnRe.Find(out)), left
}

// No field of window.Key changes without the page that people see: each shows
// in the block the page draws, and the words written by hand must be read again
// before the test passes. There is no field that a user cannot see: what a key
// is bound to shows as the line below its description.
func TestEveryFieldOfAKeyReachesThePage(t *testing.T) {
	tests := []struct {
		field, key string
		change     func(*window.Key)
		shows      string // in the block the page draws, after the command and not before
		left       string // what the test then asks for, beside the key's name
	}{
		{
			"Names", "q", func(k *window.Key) { k.Names = []string{"q", "ctrl+d"} },
			`"each":["q","ctrl-d"]`, `key q changed in`,
		},
		{
			"Names", "alt-s", func(k *window.Key) { k.Names = []string{"alt-f"} },
			`"key":"alt-f","each":["alt-f"]`, `key alt-s is no longer in`,
		},
		{
			"Tea", "j", func(k *window.Key) { k.Tea = []string{"n", "down"} },
			`the list reads n, down`, `key j changed in`,
		},
		{
			"Tmux", "alt-s", func(k *window.Key) { k.Tmux = []string{"M-s", "kill-pane"} },
			`tmux M-s: kill-pane`, `key alt-s changed in`,
		},
		{ // where it works: from the list to every pane that is built
			"Tmux", "?", func(k *window.Key) { k.Tmux = []string{"?", "kill-pane"} },
			`"key":"?","each":["?"],"in":["list","nvim-normal","nvim-insert","nvim-terminal","agent"]`, `key ? changed in`,
		},
		{
			"Vim", "ctrl-h", func(k *window.Key) { k.Vim = "<C-b>" },
			`Neovim <C-b>: wincmd h`, `key ctrl-h in Neovim changed in`,
		},
		{
			"Split", "ctrl-l", func(k *window.Key) { k.Split = "k" },
			`Neovim <C-l>: wincmd k`, `key ctrl-l in Neovim changed in`,
		},
		{
			"Edge", "ctrl-l", func(k *window.Key) { k.Edge = []string{"kill-pane"} },
			`from the last split, tmux: kill-pane`, `key ctrl-l in Neovim changed in`,
		},
		{
			"Help", "alt-s", func(k *window.Key) { k.Help = "close the pane" },
			`"does":"close the pane"`, `key alt-s changed in`,
		},
		{
			"VimHelp", "ctrl-h", func(k *window.Key) { k.VimHelp = "to the left" },
			`"key":"ctrl-h in Neovim","each":["ctrl-h"],"in":["nvim-normal"],"does":"to the left"`, `key ctrl-h in Neovim changed in`,
		},
		{
			"List", "alt-s", func(k *window.Key) { k.List = window.Does{Text: "zoom", When: window.WithOther} },
			`alt: g agent n next s zoom"`, `key alt-s changed in`,
		},
		{
			"Code", "alt-w", func(k *window.Key) { k.Code = window.Does{Text: "home"} },
			`splits, list · alt: w home g agent`, `key alt-w changed in`,
		},
		{
			"Agent", "alt-g", func(k *window.Key) { k.Agent = window.Does{Text: "swap", When: window.WithCode} },
			`"code and agent":"alt: w list g swap n next`, `key alt-g changed in`,
		},
		{
			"Leaves", "?", func(k *window.Key) { k.Leaves = 1 },
			`the list reads ?; a key line too narrow for it drops it at rank 1, 1 first`, `key ? changed in`,
		},
	}
	known := map[string]bool{}
	for _, tt := range tests {
		known[tt.field] = true
		t.Run(tt.field+" of "+tt.key, func(t *testing.T) {
			if before := string(drawnRe.Find(readPage(t))); strings.Contains(before, tt.shows) {
				t.Fatalf("the page shows %q before the change", tt.shows)
			}
			drawn, left := syncedCheck(t, changed(t, tt.key, tt.change))
			if !strings.Contains(drawn, tt.shows) {
				t.Errorf("the page does not show %q:\n%s", tt.shows, drawn)
			}
			if !strings.Contains(left, tt.left) || !strings.Contains(left, `"seen"`) && !strings.Contains(left, "remove") {
				t.Errorf("nobody is asked to read the words of %s again (%q):\n%s", tt.key, tt.left, left)
			}
		})
	}
	for f := range reflect.TypeFor[window.Key]().Fields() {
		if !known[f.Name] {
			t.Errorf("window.Key has the field %s, which this test does not know; show it on the map (rows and encode in keymap.go, and the page's script), then add a case here", f.Name)
		}
	}
}

func TestAddedAndRemovedKey(t *testing.T) {
	added := append(slices.Clone(window.Keys), window.Key{
		Names: []string{"ctrl-alt-q"}, Tmux: []string{"M-C-q", "kill-pane"}, Help: "close $1", Code: window.Does{Text: "close"},
	})
	drawn, left := syncedCheck(t, added)
	for _, want := range []string{`"key":"ctrl-alt-q"`, `"does":"close $1"`, `splits, list · ctrl-alt-q close · alt: w list`} {
		if !strings.Contains(drawn, want) {
			t.Errorf("the page does not show %q:\n%s", want, drawn)
		}
	}
	for _, want := range []string{
		`key ctrl-alt-q has no words on the map; in docs/keyboard-map/index.html add "ctrl-alt-q" to "words" of key-data, with "label", "src" and "seen": "`,
		"key ctrl-alt-q is taken from claude-code and the map says nothing of it",
	} {
		if !strings.Contains(left, want) {
			t.Errorf("missing %q in:\n%s", want, left)
		}
	}

	drawn, left = syncedCheck(t, window.Keys[1:])
	if strings.Contains(drawn, `"key":"j"`) {
		t.Errorf("the page still shows j:\n%s", drawn)
	}
	if want := `key j is no longer in internal/window/keys.go; in docs/keyboard-map/index.html remove "j" from "words"`; !strings.Contains(left, want) {
		t.Errorf("missing %q in:\n%s", want, left)
	}
}

// The two steps that the messages name are all there is to do for a changed
// key, and the second is needed again when the key changes again.
func TestStepsBringThePageUpToDate(t *testing.T) {
	keys := changed(t, "alt-s", func(k *window.Key) { k.Help = "another text" })
	page, err := keymap.Sync(readPage(t), keys)
	if err != nil {
		t.Fatal(err)
	}
	msgs := keymap.Check(page, keys)
	if len(msgs) != 1 {
		t.Fatalf("want one thing left to do after the command, got %q", msgs)
	}
	want := regexp.MustCompile(`set its "seen" to "([0-9a-f]+)"$`).FindStringSubmatch(msgs[0])
	if want == nil {
		t.Fatalf("no value for seen in %q", msgs[0])
	}
	page = regexp.MustCompile(`("alt-s": \{.*"seen": ")[0-9a-f]+`).ReplaceAll(page, []byte("${1}"+want[1]))
	if msgs := keymap.Check(page, keys); len(msgs) > 0 {
		t.Errorf("still to do after both steps: %q", msgs)
	}
	if len(keymap.Check(page, window.Keys)) == 0 {
		t.Error("the words count as read for another state of the key too")
	}
}

func TestSyncTouchesOnlyTheBlock(t *testing.T) {
	page := readPage(t)
	out, err := keymap.Sync(page, window.Keys[1:])
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(drawnRe.ReplaceAll(out, nil), drawnRe.ReplaceAll(page, nil)) {
		t.Error("Sync changed something outside the block window-keys")
	}
	if again, err := keymap.Sync(out, window.Keys); err != nil || !bytes.Equal(again, page) {
		t.Errorf("Sync of the current table does not bring the page back (%v)", err)
	}
}

// The page has the working keys from the block alone: it reads the block, and
// a row by hand that says the same, or still calls such a key decided, fails.
func TestWorkingKeysAreWrittenOnce(t *testing.T) {
	page := readPage(t)
	if !bytes.Contains(page, []byte("getElementById('window-keys')")) {
		t.Error("the page's script does not read the block window-keys")
	}
	byHand := bytes.Replace(page, []byte(`"bindings": [`), []byte(`"bindings": [
  {"by": "aphelion", "keys": ["alt-s"], "in": ["list"], "does": "x", "status": "today"},`), 1)
	if got := strings.Join(keymap.Check(byHand, window.Keys), "\n"); !strings.Contains(got, "say by hand that key alt-s works today; remove that row") {
		t.Errorf("a row by hand for a key that works today passes:\n%s", got)
	}
	built := append(slices.Clone(window.Keys), window.Key{Names: []string{"/"}, Tea: []string{"/"}, Help: "search the list"})
	if got, want := strings.Join(keymap.Check(page, built), "\n"), `key / works today in "list" and the map's bindings still have it there as "decided"`; !strings.Contains(got, want) {
		t.Errorf("missing %q in:\n%s", want, got)
	}
}

// A key that aphelion takes needs words on what it does elsewhere.
func TestTakenKeyNeedsAWordPerProgram(t *testing.T) {
	taken := append(slices.Clone(window.Keys), window.Key{Names: []string{"ctrl-alt-q"}, Tmux: []string{"M-C-q", "kill-pane"}})
	_, left := syncedCheck(t, taken)
	for _, prog := range []string{"claude-code", "opencode", "neovim", "bash", "zsh"} {
		if !strings.Contains(left, "key ctrl-alt-q is taken from "+prog) {
			t.Errorf("no complaint for %s in:\n%s", prog, left)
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
