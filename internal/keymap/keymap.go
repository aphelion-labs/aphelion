// Package keymap keeps the keyboard map, docs/keyboard-map/index.html, in step
// with the key table of internal/window/keys.go (issue 115). The map is one
// self-contained page. Its block "window-keys" is written from the table by
// Sync and checked by Check; everything else in it is written by hand.
package keymap

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/aphelion-labs/aphelion/internal/window"
)

// PagePath is the page, relative to the root of the repository.
const PagePath = "docs/keyboard-map/index.html"

// Command is what a person runs to bring the page up to date; messages name it.
const Command = "make keymap"

// takenFrom lists the programs whose keys aphelion takes away: the agents,
// Neovim and the shells the map describes (issue 115, "A key that aphelion
// takes needs an entry"). Ids are those of programs[] in the page.
var takenFrom = []string{"claude-code", "opencode", "neovim", "bash", "zsh"}

var errBlock = errors.New("keymap: block not found in the page")

// entry is one key as the page's block "window-keys" holds it: the fields of
// window.Key, one line each, so that a change shows in a diff.
type entry struct {
	Names []string `json:"names"`
	Tea   []string `json:"tea,omitempty"`
	Tmux  []string `json:"tmux,omitempty"`
	Vim   string   `json:"vim,omitempty"`
	Split string   `json:"split,omitempty"`
	Edge  []string `json:"edge,omitempty"`
	Help  string   `json:"help,omitempty"`
	List  string   `json:"list,omitempty"`
	Code  string   `json:"code,omitempty"`
}

func entries(keys []window.Key) []entry {
	out := make([]entry, len(keys))
	for i, k := range keys {
		out[i] = entry(k)
	}
	return out
}

func encode(es []entry) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString("[\n")
	for i, e := range es {
		line, err := marshal(e)
		if err != nil {
			return nil, err
		}
		b.WriteString("  ")
		b.Write(line)
		if i+1 < len(es) {
			b.WriteByte(',')
		}
		b.WriteByte('\n')
	}
	b.WriteString("]")
	return b.Bytes(), nil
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

func blockRe(id string) *regexp.Regexp {
	return regexp.MustCompile(`(?s)(<script type="application/json" id="` + regexp.QuoteMeta(id) + `">\n)(.*?)(\n</script>)`)
}

func block(page []byte, id string) ([]byte, error) {
	m := blockRe(id).FindSubmatch(page)
	if m == nil {
		return nil, fmt.Errorf("%w: %s", errBlock, id)
	}
	return m[2], nil
}

// Sync returns the page with its block "window-keys" written from keys, and
// nothing else changed.
func Sync(page []byte, keys []window.Key) ([]byte, error) {
	body, err := encode(entries(keys))
	if err != nil {
		return nil, err
	}
	re := blockRe("window-keys")
	if !re.Match(page) {
		return nil, fmt.Errorf("%w: window-keys", errBlock)
	}
	return re.ReplaceAll(page, append(append([]byte("${1}"), escapeDollar(body)...), "${3}"...)), nil
}

func escapeDollar(b []byte) []byte { return bytes.ReplaceAll(b, []byte("$"), []byte("$$")) }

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

type binding struct {
	By     string   `json:"by"`
	Keys   []string `json:"keys"`
	Each   []string `json:"each"`
	When   string   `json:"when"`
	Status string   `json:"status"`
	Src    []string `json:"src"`
}

// covers says whether the row is for exactly this one key.
func (b binding) covers(s string) bool {
	for _, k := range b.Each {
		if k == s {
			return true
		}
	}
	return len(b.Keys) == 1 && b.Keys[0] == s
}

type data struct {
	Bindings  []binding `json:"bindings"`
	NoDefault []binding `json:"noDefault"`
	Sources   map[string]json.RawMessage
}

// Check compares the page with keys and returns one message for each
// difference. Each says which key and what to do.
func Check(page []byte, keys []window.Key) []string {
	var out []string
	out = append(out, checkBlock(page, keys)...)

	raw, err := block(page, "key-data")
	if err != nil {
		return append(out, err.Error())
	}
	var d data
	if err := json.Unmarshal(raw, &d); err != nil {
		return append(out, "keymap: the page's key-data is not JSON: "+err.Error())
	}
	return append(out, checkRows(d, keys)...)
}

func checkBlock(page []byte, keys []window.Key) []string {
	raw, err := block(page, "window-keys")
	if err != nil {
		return []string{err.Error()}
	}
	var have []entry
	if err := json.Unmarshal(raw, &have); err != nil {
		return []string{"keymap: the page's window-keys is not JSON; run: " + Command}
	}
	haveBy := map[string]entry{}
	for _, e := range have {
		haveBy[e.Names[0]] = e
	}
	var out []string
	want := entries(keys)
	wantBy := map[string]bool{}
	for _, e := range want {
		name := e.Names[0]
		wantBy[name] = true
		h, ok := haveBy[name]
		switch {
		case !ok:
			out = append(out, fmt.Sprintf("key %s is in internal/window/keys.go and not in the map; run: %s", name, Command))
		case !sameJSON(h, e):
			out = append(out, fmt.Sprintf("key %s differs between internal/window/keys.go and the map; run: %s", name, Command))
		}
	}
	for _, e := range have {
		if !wantBy[e.Names[0]] {
			out = append(out, fmt.Sprintf("key %s is in the map and no longer in internal/window/keys.go; run: %s", e.Names[0], Command))
		}
	}
	return out
}

func sameJSON(a, b entry) bool {
	x, _ := marshal(a)
	y, _ := marshal(b)
	return bytes.Equal(x, y)
}

// checkRows looks at the hand-written rows: each key of keys.go has a row of
// aphelion with status "today", each such row has its key, and each key that
// aphelion takes from a program has a word on what that program does with it.
func checkRows(d data, keys []window.Key) []string {
	var out []string
	inTable := map[string]bool{}
	for _, k := range keys {
		for _, n := range k.Names {
			s := stroke(n)
			inTable[s] = true
			if !hasToday(d.Bindings, s) {
				out = append(out, fmt.Sprintf(
					`key %s has no row of aphelion with status "today" in the map's bindings; add one`, s))
			}
		}
	}
	for _, b := range d.Bindings {
		if b.By != "aphelion" || b.Status != "today" || b.When != "" {
			continue
		}
		for _, s := range append(append([]string{}, b.Keys...), b.Each...) {
			if !inTable[s] {
				out = append(out, fmt.Sprintf(
					`the map says key %s works today and internal/window/keys.go has no such key; change its status or remove the row`, s))
			}
		}
	}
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

func hasToday(rows []binding, s string) bool {
	for _, b := range rows {
		if b.By == "aphelion" && b.Status == "today" && b.When == "" && b.covers(s) {
			return true
		}
	}
	return false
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
