// Package keymap keeps the keyboard map, docs/keyboard-map/index.html, in step
// with the key table of internal/window/keys.go (issue 115, ADR 0043).
// The map is one self-contained page. What it shows of the keys that work today
// stands in it once, in the block "window-keys": Sync writes it from the table
// and the page draws it. What the table cannot say (the label on the keycap,
// remarks, sources) is written by hand in the block "key-data", and Check fails
// when a key has changed since a person last read those words.
package keymap

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"github.com/aphelion-labs/aphelion/internal/window"
)

// PagePath is the page, relative to the root of the repository.
const PagePath = "docs/keyboard-map/index.html"

// Command is what a person runs to bring the page up to date; messages name it.
const Command = "make keymap"

// Ids of contexts[] in the page: where the list reads a key, and where Neovim
// does with a mapping of aphelion.
const (
	inList   = "list"
	inNormal = "nvim-normal"
)

// aphelion is the id that the page's own rows carry in "by".
const aphelion = "aphelion"

// takenFrom lists the programs whose keys aphelion takes away: the agents,
// Neovim and the shells the map describes (issue 115, "A key that aphelion
// takes needs an entry"). Ids are those of programs[] in the page.
var takenFrom = []string{"claude-code", "opencode", "neovim", "bash", "zsh"}

var errBlock = errors.New("keymap: block not found in the page")

// row is one key as the page draws it, for the panes where it does one thing.
type row struct {
	Key  string   `json:"key"`            // the name of its words in "key-data"
	Each []string `json:"each"`           // the strokes, each of which does it
	In   []string `json:"in"`             // ids of contexts[]
	Does string   `json:"does,omitempty"` // the key help's text there; "" when that does not name it, then its words say it
	How  string   `json:"how"`            // what reads the key, and what that runs
}

// rows gives the rows of k; panes are the panes of the window. The help
// describes a key as the list and tmux handle it with Help, and what Neovim's
// normal mode does with it with VimHelp, which is a row of its own.
func rows(k window.Key, panes []string) []row {
	var each []string
	for _, n := range k.Names {
		each = append(each, stroke(n))
	}
	var out []row
	if len(k.Tea) > 0 || len(k.Tmux) > 0 {
		r := row{Key: each[0], Each: each, In: []string{inList}, Does: k.Help}
		var how []string
		if len(k.Tea) > 0 {
			how = append(how, "the list reads "+strings.Join(k.Tea, ", "))
		}
		if len(k.Tmux) > 0 {
			r.In = panes
			how = append(how, "tmux "+k.Tmux[0]+": "+strings.Join(k.Tmux[1:], " "))
		}
		r.How = strings.Join(how, "; ")
		out = append(out, r)
	}
	if k.Vim != "" {
		how := "Neovim " + k.Vim + ": wincmd " + k.Split
		if len(k.Edge) > 0 {
			how += "; from the last split, tmux: " + strings.Join(k.Edge, " ")
		}
		out = append(out, row{Key: each[0] + " in Neovim", Each: each, In: []string{inNormal}, Does: k.VimHelp, How: how})
	}
	if k.Leaves != 0 {
		for i := range out {
			out[i].How += fmt.Sprintf("; a key line too narrow for it drops it at rank %d, 1 first", k.Leaves)
		}
	}
	return out
}

func allRows(keys []window.Key, panes []string) []row {
	var out []row
	for _, k := range keys {
		out = append(out, rows(k, panes)...)
	}
	return out
}

// stroke is a key as the page writes it: Names of keys.go carry "ctrl+c" and
// arrows.
func stroke(name string) string {
	name = strings.ReplaceAll(name, "+", "-")
	switch name {
	case "↑":
		return "up"
	case "↓":
		return "down"
	}
	return name
}

// seen stands for everything keys.go says of k. A person copies it to the words
// of k after reading them, so that Check can tell when k changes after that. A
// checksum does, because a change is to be noticed and nobody hides one. A
// field without a value is left out, so a new field of window.Key asks only for
// the keys that use it.
func seen(k window.Key) string {
	var b []byte
	v := reflect.ValueOf(k)
	for i := range v.NumField() {
		if f := v.Field(i); !f.IsZero() {
			b = fmt.Appendf(b, "%s %q\n", v.Type().Field(i).Name, f.Interface())
		}
	}
	return fmt.Sprintf("%08x", crc32.ChecksumIEEE(b))
}

// words is what a person wrote about one row.
type words struct {
	Label string `json:"label"`
	Does  string `json:"does"`
	Seen  string `json:"seen"`
}

type binding struct {
	By     string   `json:"by"`
	Keys   []string `json:"keys"`
	Each   []string `json:"each"`
	In     []string `json:"in"`
	When   string   `json:"when"`
	Status string   `json:"status"`
	Src    []string `json:"src"`
}

// covers says whether the row is for exactly this one key.
func (b binding) covers(s string) bool {
	return slices.Contains(b.Each, s) || len(b.Keys) == 1 && b.Keys[0] == s
}

// data is what this package reads of the block "key-data".
type data struct {
	Contexts []struct {
		ID     string `json:"id"`
		Status string `json:"status"` // "" when the pane is built
	} `json:"contexts"`
	Words     map[string]words           `json:"words"`
	Bindings  []binding                  `json:"bindings"`
	NoDefault []binding                  `json:"noDefault"`
	Sources   map[string]json.RawMessage `json:"sources"`
}

// panes are the places of the window that are built, in the page's order.
func (d data) panes() []string {
	var out []string
	for _, c := range d.Contexts {
		if c.Status == "" {
			out = append(out, c.ID)
		}
	}
	return out
}

func parse(page []byte) (data, error) {
	var d data
	m := blockRe("key-data").FindSubmatch(page)
	if m == nil {
		return d, fmt.Errorf("%w: key-data", errBlock)
	}
	if err := json.Unmarshal(m[2], &d); err != nil {
		return d, fmt.Errorf("keymap: the page's key-data is not JSON: %w", err)
	}
	return d, nil
}

func blockRe(id string) *regexp.Regexp {
	return regexp.MustCompile(`(?s)(<script type="application/json" id="` + regexp.QuoteMeta(id) + `">\n)(.*?)(\n</script>)`)
}

// Sync returns the page with its block "window-keys" written from keys, and
// nothing else changed.
func Sync(page []byte, keys []window.Key) ([]byte, error) {
	d, err := parse(page)
	if err != nil {
		return nil, err
	}
	body, err := encode(keys, d.panes())
	if err != nil {
		return nil, err
	}
	re := blockRe("window-keys")
	if !re.Match(page) {
		return nil, fmt.Errorf("%w: window-keys", errBlock)
	}
	body = bytes.ReplaceAll(body, []byte("$"), []byte("$$"))
	return re.ReplaceAll(page, append(append([]byte("${1}"), body...), "${3}"...)), nil
}

// encode writes the rows of keys, one line each so that a change shows in a
// diff, the key lines of the list, the code and an agent, and the key help's
// rule and groups, as the program makes them.
func encode(keys []window.Key, panes []string) ([]byte, error) {
	var lines [][]byte
	for _, r := range allRows(keys, panes) {
		line, err := marshal(r)
		if err != nil {
			return nil, err
		}
		lines = append(lines, append([]byte("  "), line...))
	}
	keyLines, err := marshal(paneLines(keys))
	if err != nil {
		return nil, err
	}
	keyHelp, err := marshal(helpOf(keys))
	if err != nil {
		return nil, err
	}
	return fmt.Appendf(nil, "{\"keys\": [\n%s\n],\n\"lines\": %s,\n\"help\": %s}", bytes.Join(lines, []byte(",\n")), keyLines, keyHelp), nil
}

// helpOf is the key help's rule and its groups of keys, as the list draws
// them (tui requirements "The key help starts with the rule of its groups"
// and "The key help lists every active key").
func helpOf(keys []window.Key) any {
	type key struct {
		Names []string `json:"names"`
		Text  string   `json:"text"`
	}
	type group struct {
		Heading string `json:"heading"`
		Keys    []key  `json:"keys"`
	}
	var groups []group
	for _, g := range window.HelpGroups(keys) {
		out := group{Heading: g.Heading}
		for _, k := range g.Keys {
			out.Keys = append(out.Keys, key{k.Names, k.Text})
		}
		groups = append(groups, out)
	}
	return struct {
		Rule   string  `json:"rule"`
		Groups []group `json:"groups"`
	}{window.HelpRule, groups}
}

// What can be shown beside the list, by the names the page reads the key
// lines by.
var beside = map[string]window.Beside{
	"code and agent": {Code: true, Agent: true}, "code": {Code: true}, "agent": {Agent: true}, "nothing": {},
}

// paneLines are the key lines of the list, the code and an agent, each by what
// is shown beside the list where that pane can have the focus.
func paneLines(keys []window.Key) map[string]map[string]string {
	out := map[string]map[string]string{}
	for pane, p := range map[string]struct {
		does func(window.Key) window.Does
		with []string
	}{
		"list":  {func(k window.Key) window.Does { return k.List }, []string{"code and agent", "code", "agent", "nothing"}},
		"code":  {func(k window.Key) window.Does { return k.Code }, []string{"code and agent", "code"}},
		"agent": {func(k window.Key) window.Does { return k.Agent }, []string{"code and agent", "agent"}},
	} {
		out[pane] = map[string]string{}
		for _, w := range p.with {
			out[pane][w] = window.KeyLine(keys, p.does, beside[w])
		}
	}
	return out
}

// marshal is json.Marshal without the escaping of <, > and &, so that
// Neovim's "<C-h>" stays readable in the page.
func marshal(v any) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(b.Bytes(), "\n"), nil
}

// Check compares the page with keys and returns one message for each thing to
// do, which names the key and the step.
func Check(page []byte, keys []window.Key) []string {
	d, err := parse(page)
	if err != nil {
		return []string{err.Error()}
	}
	var out []string
	synced, err := Sync(page, keys)
	switch {
	case err != nil:
		out = append(out, err.Error())
	case !bytes.Equal(synced, page):
		out = append(out, "the map does not show the keys of internal/window/keys.go as they are; run: "+Command)
	}
	out = append(out, checkWords(d, keys)...)
	out = append(out, checkBindings(d, keys)...)
	return append(out, checkTaken(d, keys)...)
}

// elsewhere names the other places of the page that tell of a key by hand.
const elsewhere = `what it says of the key elsewhere ("bindings", "notes") and does with it in the drawn window (simPress and TOUR)`

// checkWords looks at the hand-written words: each row of keys has them, a
// person read them after the key last changed, and no others are left.
func checkWords(d data, keys []window.Key) []string {
	var out []string
	left := maps.Clone(d.Words)
	for _, k := range keys {
		rs := rows(k, d.panes())
		if len(rs) == 0 {
			out = append(out, fmt.Sprintf("key %s has neither Tea nor Tmux nor Vim in internal/window/keys.go, so nothing reads it; add one or remove the key", k.Names[0]))
		}
		for _, r := range rs {
			w, ok := d.Words[r.Key]
			delete(left, r.Key)
			if msg := w.wrong(r, seen(k), ok); msg != "" {
				out = append(out, msg)
			}
		}
	}
	for _, key := range slices.Sorted(maps.Keys(left)) {
		out = append(out, fmt.Sprintf(
			`key %s is no longer in internal/window/keys.go; in %s remove %q from "words" of key-data, and correct %s`, key, PagePath, key, elsewhere))
	}
	return out
}

// wrong says what to do about the words of r, "" when they are right. want is
// the key as it is now, and ok whether there are words at all.
func (w words) wrong(r row, want string, ok bool) string {
	switch {
	case !ok:
		does := ""
		if r.Does == "" {
			does = `, "does"`
		}
		return fmt.Sprintf(`key %s has no words on the map; in %s add %q to "words" of key-data, with "label"%s, "src" and "seen": %q`,
			r.Key, PagePath, r.Key, does, want)
	case w.Seen != want:
		return fmt.Sprintf(`key %s changed in internal/window/keys.go since a person read its words on the map; in %s read %q in "words" of key-data, and %s; correct what is wrong, then set its "seen" to %q`,
			r.Key, PagePath, r.Key, elsewhere, want)
	case w.Label == "":
		return fmt.Sprintf(`key %s has no "label" in "words" of key-data; add the short text for the keycap`, r.Key)
	case r.Does == "" && w.Does == "":
		return fmt.Sprintf(`the help does not say what key %s does; add "does" to its entry in "words" of key-data`, r.Key)
	case r.Does != "" && w.Does != "":
		return fmt.Sprintf(`what key %s does is written twice; the map shows Help or VimHelp of internal/window/keys.go, so remove "does" from its entry in "words" of key-data`, r.Key)
	}
	return ""
}

// checkBindings looks at aphelion's hand-written rows, which are for keys that
// do not work yet and for temporary states: none is for a key that works today
// in the same place.
func checkBindings(d data, keys []window.Key) []string {
	var out []string
	for _, b := range d.Bindings {
		if b.By != aphelion || b.When != "" {
			continue
		}
		if b.Status == "today" {
			out = append(out, fmt.Sprintf(
				`the map's bindings say by hand that key %s works today; remove that row, because these keys come from internal/window/keys.go`, strings.Join(append(b.Each, b.Keys...), " ")))
			continue
		}
		for _, r := range allRows(keys, d.panes()) {
			for _, s := range r.Each {
				for _, in := range r.In {
					if b.covers(s) && slices.Contains(b.In, in) {
						out = append(out, fmt.Sprintf(
							`key %s works today in %q and the map's bindings still have it there as %q; remove that place from the row, or the row`, s, in, b.Status))
					}
				}
			}
		}
	}
	return out
}

// checkTaken wants a word on what each program does with each key that
// aphelion takes from it.
func checkTaken(d data, keys []window.Key) []string {
	var out []string
	for _, k := range keys {
		if len(k.Tmux) == 0 && k.Vim == "" {
			continue // the list handles it; no program loses it
		}
		for _, n := range k.Names {
			s := stroke(n)
			for _, prog := range takenFrom {
				if !hasWord(d, prog, s) {
					out = append(out, fmt.Sprintf(
						`key %s is taken from %s and the map says nothing of it; add a row by %q for it, or an entry in noDefault with the words "no default" and a source`,
						s, prog, prog))
				}
			}
		}
	}
	return out
}

func hasWord(d data, prog, s string) bool {
	for _, b := range d.Bindings {
		if b.By == prog && b.covers(s) {
			return true
		}
	}
	for _, b := range d.NoDefault {
		if b.By == prog && b.covers(s) && len(b.Src) > 0 {
			for _, id := range b.Src {
				if _, ok := d.Sources[id]; !ok {
					return false
				}
			}
			return true
		}
	}
	return false
}
