package window

import "strings"

// Key is one key of the window. Keys is the one table of them: the list's
// key handling and key help, tmux's bindings, Neovim's mappings and the key
// line are all made from it (design.md of change 79, "What later tickets
// need from this one"; #82 lets users change them later).
type Key struct {
	Names []string // as the help shows them; the key line shows the first
	Tea   []string // Bubble Tea's names of the key, when the list handles it
	Tmux  []string // tmux's name of the key and the command it runs in every pane
	Vim   string   // Neovim's name of the key, when Neovim's normal mode maps it,
	Split string   // to move to the split in this direction (:wincmd),
	Edge  []string // and from the last split that way to run this tmux command
	// What it does, in the key help (HelpGroups): Help where the list reads it
	// or tmux takes it, VimHelp where Neovim's normal mode maps it.
	Help    string
	VimHelp string
	List    Does // what it does, in the key line with the focus in the list
	Code    Does // what it does, in the key line with the focus in the code
	Agent   Does // what it does, in the key line with the focus in an agent
}

// Does is what a key does in one kind of pane, as the key line names it, ""
// when the line does not name it there, and what must be shown beside the
// list for the key to do it.
type Does struct {
	Text string
	When Shown
}

// Shown is what must be shown beside the list for a key to do something, so
// that the key line names it (draft ADR 0054; design.md of change 125, D 9).
type Shown int

// What a key needs beside the list.
const (
	Always    Shown = iota // whatever is shown
	WithOther              // code or an agent
	WithCode               // code
	WithAgent              // an agent
)

// Beside is what the window shows beside the list: code, an agent, both or
// nothing.
type Beside struct{ Code, Agent bool }

// holds says whether the key does something with b beside the list.
func (w Shown) holds(b Beside) bool {
	switch w {
	case WithOther:
		return b.Code || b.Agent
	case WithCode:
		return b.Code
	case WithAgent:
		return b.Agent
	}
	return true
}

// tmux is w as a condition of a tmux format on the window shown, "" for
// Always: more panes than the list's, or a pane of code (optSession) or of an
// agent (optAgent) among the window's panes.
func (w Shown) tmux() string {
	switch w {
	case WithOther:
		return "#{!=:#{window_panes},1}"
	case WithCode:
		return "#{P:#{?" + optSession + ",1,}}"
	case WithAgent:
		return "#{P:#{?" + optAgent + ",1,}}"
	}
	return ""
}

// moveText is the key line's text of ctrl-h and ctrl-l in the code, which
// Neovim maps in normal mode only (requirement "The key line names the keys
// of the pane with the focus").
const moveText = "splits and list (normal mode)"

// The keys of the window (requirements "Keys", "ctrl-l moves from the list
// to the code", "ctrl-h and ctrl-l in Neovim go through its splits first",
// "ctrl-l in Neovim's rightmost split works as without aphelion",
// "alt-w goes to the list from anywhere" and "alt-s is full screen and
// back"; ADRs 0022 and 0044). tmux takes alt-w before the pane in front, so it works
// whatever that pane does (owner decision, issue #111, 2026-12-26).
// select-pane on the pane that has the focus already returns before it
// touches full screen (cmd_select_pane_exec in tmux's cmd-select-pane.c,
// 3.2 to 3.6), so alt-w in the list changes nothing, also in full screen.
// The key line's texts are one word each, so that every line names every
// key of its pane in 80 columns (owner decision, issue #10, 2026-12-26, "one
// short text for every width"; draft ADR 0037). A key that does nothing
// where the focus is, with what is shown beside the list, is left out of
// the line (draft ADR 0054): ctrl-l in the list moves to the pane beside it;
// alt-g in the list and the code needs an agent, and in an agent the code
// above it (toLoneAgent, toCodeOrAgent); alt-s needs a pane besides the
// list's to fill the window. The key help's texts are those of the tui
// requirement "The key help lists every active key", the picture's that the
// owner chose (issue #138; draft ADR 0058).
var (
	KeyNext = Key{Names: []string{"j", "↓"}, Tea: []string{"j", "down"}, Help: "next session"}
	KeyPrev = Key{Names: []string{"k", "↑"}, Tea: []string{"k", "up"}, Help: "previous session"}
	KeyOpen = Key{Names: []string{"enter"}, Tea: []string{"enter"}, Help: "open its code", List: Does{"open", Always}}
	// KeyAgent asks for a folder and starts an agent there, in the list only
	// (owner decision, issue #10, 2026-12-26, OD 2; ADR 0036).
	KeyAgent = Key{Names: []string{"a"}, Tea: []string{"a"}, Help: "start a new agent in a folder", List: Does{"new", Always}}
	KeyLeft  = Key{
		Names: []string{"ctrl-h"}, Vim: "<C-h>", Split: "h", Edge: []string{"select-pane", "-t", listPane},
		VimHelp: "to the split on the left; from the leftmost, to the list",
		Code:    Does{moveText, Always},
	}
	// KeyRight in Neovim's rightmost split does what it did there before
	// aphelion's mapping (Aphelion.keys of editor.lua; draft ADR 0058).
	KeyRight = Key{
		Names: []string{"ctrl-l"}, Tea: []string{"ctrl+l"}, Vim: "<C-l>", Split: "l",
		Help: "from the list to the code", VimHelp: "to the split on the right; from the rightmost, Neovim's own",
		List: Does{"code", WithOther}, Code: Does{moveText, Always},
	}
	KeyList = Key{
		Names: []string{"alt-w"}, Tmux: []string{"M-w", "select-pane", "-t", listPane},
		Help: "to the list, from anywhere",
		Code: Does{"list", Always}, Agent: Does{"list", Always},
	}
	KeySwitch = Key{
		Names: []string{"alt-g"}, Tmux: []string{"M-g", "if-shell", "-F", bothShown, toCodeOrAgent, toLoneAgent},
		Help: "to the agent; from the agent, to the code",
		List: Does{"agent", WithAgent}, Code: Does{"agent", WithAgent}, Agent: Does{"code", WithCode},
	}
	// KeyWaiting is tmux's in every pane, which hands it to the list: only
	// the list knows the order of the sessions and arranges the panes
	// (design.md of change 10, D4; draft ADR 0037).
	KeyWaiting = Key{
		Names: []string{"alt-n"}, Tea: []string{"alt+n"}, Tmux: []string{"M-n", "send-keys", "-t", listPane, "M-n"},
		Help: "to the next session that waits",
		List: Does{"next", Always}, Code: Does{"next", Always}, Agent: Does{"next", Always},
	}
	KeyFull = Key{
		Names: []string{"alt-s"}, Tmux: []string{"M-s", "resize-pane", "-Z"},
		Help: "this area over the whole window, and back",
		List: Does{"full", WithOther}, Code: Does{"full", WithOther}, Agent: Does{"full", WithOther},
	}
	KeyHelp = Key{Names: []string{"?"}, Tea: []string{"?"}, Help: "this help; esc, q or ? closes it", List: Does{"keys", Always}}
	KeyQuit = Key{Names: []string{"q", "ctrl+c"}, Tea: []string{"q", "ctrl+c"}, Help: "quit", List: Does{"quit", Always}}
)

// Keys is every key of the window, in the order of the help and the key
// line.
var Keys = []Key{KeyNext, KeyPrev, KeyOpen, KeyAgent, KeyLeft, KeyRight, KeyList, KeySwitch, KeyWaiting, KeyFull, KeyHelp, KeyQuit}

// The headings of the key help's groups, in their order: a key is in the
// group of each place where it works (tui requirement "The key help lists
// every active key"; design.md of change 138, D 4).
const (
	HelpEverywhere = "Everywhere"
	HelpList       = "In the list"
	HelpCode       = "In your code (normal mode)"
)

// HelpRule is the key help's first line, the rule that its groups teach; its
// first word is a key's name (tui requirement "The key help starts with the
// rule of its groups"; draft ADR 0058).
const HelpRule = "alt with a letter is aphelion's and works everywhere; every other key belongs to the area you are in."

// HelpGroup is one group of the key help: its heading and its keys, in the
// order of Keys.
type HelpGroup struct {
	Heading string
	Keys    []HelpKey
}

// HelpKey is one key in a group of the key help: its names, as Key.Names,
// and what it does there.
type HelpKey struct {
	Names []string
	Text  string
}

// HelpGroups are the key help's groups of keys, made from the table: a key
// whose first name starts with alt- works everywhere, which is the rule the
// help teaches (draft ADR 0058); every other key the list reads (Tea) is in
// the list's group, and a key Neovim maps (Vim) is in the code's, so ctrl-l
// is in both. A key that fits no group is in none, which the test of the
// table finds.
func HelpGroups(keys []Key) []HelpGroup {
	groups := []HelpGroup{{Heading: HelpEverywhere}, {Heading: HelpList}, {Heading: HelpCode}}
	const everywhere, list, code = 0, 1, 2 // the places in groups
	for _, k := range keys {
		switch {
		case strings.HasPrefix(k.Names[0], altPrefix):
			groups[everywhere].Keys = append(groups[everywhere].Keys, HelpKey{k.Names, k.Help})
		case len(k.Tea) > 0:
			groups[list].Keys = append(groups[list].Keys, HelpKey{k.Names, k.Help})
		}
		if k.Vim != "" {
			groups[code].Keys = append(groups[code].Keys, HelpKey{k.Names, k.VimHelp})
		}
	}
	return groups
}

// alt-g is tmux's, before the pane in front, so it works in every mode of
// Neovim and from a Neovim that does not answer, and no ctrl key moves to
// the agent (owner decision, issue #10, 2026-12-26, OD 6; ADR 0044). With
// both a session's code and its agent shown, the window beside the list
// holds three panes: the list (pane 0), the code (1) and the agent below it
// (2, arrange of code.go). alt-g there goes from the agent to the code and
// from the code or the list to the agent. With two panes only the list
// moves, and only to an agent that stands alone; from the code of a session
// started elsewhere, or from an agent whose Neovim has ended, it does
// nothing (requirement "alt-g switches between the code and the agent").
// select-pane brings back the whole window when one pane filled it
// (docs/tmux-and-neovim.md, "select-pane -t"), as alt-g from the list does;
// between the code and the agent select-pane -Z moves the full screen to the
// pane it selects instead (tmux 3.1 and later, cmd-select-pane.c;
// requirement "alt-g between the code and the agent keeps the full screen";
// owner decision on #112, 2026-12-28; design.md of change 138, D 6). An agent's
// optAgent can begin with 0, which if-shell -F takes for false by its first
// character (cmd_if_shell_exec in tmux's cmd-if-shell.c), so a conditional
// turns it into 1 or 0.
const (
	bothShown     = "#{==:#{window_panes},3}"
	toCodeOrAgent = "if-shell -F '#{==:#{pane_index},2}' 'select-pane -Z -t " + codePane + "' " +
		`"if-shell -F '#{==:#{pane_index},1}' 'select-pane -Z -t ` + agentPane + `' 'select-pane -t ` + agentPane + `'"`
	toLoneAgent = "if-shell -F '#{==:#{pane_index},0}' " +
		`"if-shell -F -t ` + codePane + ` '#{?` + optAgent + `,1,0}' 'select-pane -t ` + codePane + `'"`
)

// keySep stands between the keys of the key line, as between the parts of
// the list's header (drawings A and B of the change's design.md).
const keySep = " · "

// aphelion's alt keys stand together at the end of the key line, after
// altHead, each as the letter after altPrefix and its text (owner decision,
// issue #10, 2026-12-26; ADR 0044, draft ADR 0037).
const (
	altPrefix = "alt-"
	altHead   = "alt:"
)

// Item is one item of the key line: keys and what they do.
type Item struct{ Keys, Does string }

// item is an Item of a kind of pane's key line, whether it is an alt key,
// named by its letter after altHead, and what must be shown for it.
type item struct {
	Item
	alt  bool
	when Shown
}

// items are the key line's items of keys for one kind of pane: each key that
// does names, by its first name; keys next to each other that do the same
// share it (drawings A and B of change 79).
func items(keys []Key, does func(Key) Does) []item {
	var out []item
	var names []string
	for i, k := range keys {
		d := does(k)
		if d.Text == "" {
			continue
		}
		if letter, ok := strings.CutPrefix(k.Names[0], altPrefix); ok {
			out = append(out, item{Item{letter, d.Text}, true, d.When})
			continue
		}
		names = append(names, k.Names[0])
		if i+1 < len(keys) && does(keys[i+1]) == d && !strings.HasPrefix(keys[i+1].Names[0], altPrefix) {
			continue
		}
		out = append(out, item{Item{strings.Join(names, " "), d.Text}, false, d.When})
		names = nil
	}
	return out
}

// KeyLine is the key line's text for one kind of pane with b beside the
// list: the items of keys that do something there, the alt keys last,
// together. The keyboard map shows the same lines (issue 115).
func KeyLine(keys []Key, does func(Key) Does, b Beside) string {
	var parts, alts []string
	for _, it := range items(keys, does) {
		switch {
		case !it.when.holds(b):
		case it.alt:
			alts = append(alts, it.Keys+" "+it.Does)
		default:
			parts = append(parts, it.Keys+" "+it.Does)
		}
	}
	if len(alts) > 0 {
		parts = append(parts, altHead+" "+strings.Join(alts, " "))
	}
	return strings.Join(parts, keySep)
}

// Options with the tmux styles of a key's name and of its words in the key
// line, which Colours sets, altHead in the words' style; ` · ` is in the key
// line's own style, status-style (window-look requirement "The key line tells keys and
// words apart"; draft ADR 0054).
const (
	optKeyStyle  = "@aphelion_key_style"
	optWordStyle = "@aphelion_word_style"
)

// Each part of a key line's format starts from the key line's own style.
const (
	keyFormat  = "#[default]#[#{" + optKeyStyle + "}]"
	wordFormat = "#[default]#[#{" + optWordStyle + "}]"
	sepFormat  = "#[default]" + keySep
)

// format is it as a format of tmux: the keys in their style, then what they
// do in the words' style.
func (it Item) format() string { return keyFormat + it.Keys + wordFormat + " " + it.Does }

// itemsFormat is a key line of its as a format of tmux, as a question's.
func itemsFormat(its []Item) string {
	parts := make([]string, len(its))
	for i, it := range its {
		parts[i] = it.format()
	}
	return strings.Join(parts, sepFormat)
}

// lineFormat is KeyLine of the window's own keys as a format of tmux, which
// names an item only where its condition holds on the window shown. The
// first item of each line and alt-n are named wherever the line is shown, so
// the separators need no condition of their own (Keys).
func lineFormat(does func(Key) Does) string {
	var line, alts string
	for _, it := range items(Keys, does) {
		f := it.format()
		switch {
		case it.alt:
			f = " " + f
		case line != "":
			f = sepFormat + f
		}
		if c := it.when.tmux(); c != "" {
			f = "#{?" + c + "," + f + ",}"
		}
		if it.alt {
			alts += f
		} else {
			line += f
		}
	}
	if alts == "" {
		return line
	}
	if line != "" {
		line += sepFormat
	}
	return line + wordFormat + altHead + alts
}
