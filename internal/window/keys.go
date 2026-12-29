package window

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// Key is one key of the window. Keys is the one table of them: the list's
// key handling and key help, tmux's bindings, Neovim's mappings and the key
// line are all made from it (design.md of change 79, "What later tickets
// need from this one"; #82 lets users change them later).
type Key struct {
	Names []string // as the help shows them; the key line shows the first
	Tea   []string // Bubble Tea's names of the key, when the list handles it
	Tmux  []string // tmux's name of the key and the command it runs in every pane
	// Vim is Neovim's name of the key, when Neovim's normal mode maps it to
	// move to the split in the direction Split (:wincmd), and from the last
	// split that way to the area beside it (Aphelion.keys of editor.lua).
	Vim, Split string
	// What it does, in the key help (HelpGroups): Help where the list reads it
	// or tmux takes it, VimHelp where Neovim's normal mode maps it.
	Help    string
	VimHelp string
	List    Does // what it does, in the key line with the focus in the list
	Code    Does // what it does, in the key line with the focus in the code
	Agent   Does // what it does, in the key line with the focus in an agent
	// Its place in the key line is its place in Keys, but for ctrl-v
	// (lineOrder); Leaves is when it
	// leaves a line too narrow for it, in every kind of pane.
	Leaves Rank
}

// Does is what a key does in one kind of pane, as the key line names it, ""
// when the line does not name it there, and what must be shown for the key
// to do it.
type Does struct {
	Text string
	When Shown
}

// Rank is when a key's item leaves a key line too narrow for all of its
// items: whole items leave, those of rank 1 first, then those of 2 and so
// on, and those that stay never, so that no word is cut (requirement "The
// key line names the keys of the pane with the focus"; draft ADR 0058;
// design.md of change 80, D 7).
type Rank int

// The ranks of the items. The alt keys and ? stay (draft ADR 0058; design.md
// of change 80, OD 1). In the list ctrl-l code leaves first, then ctrl-v
// beside, q quit, d changes, a new and enter open (scenario "The order in
// the list"; owner, 2026-12-28; design.md of change 80, OD 5; change 81); in
// the code ctrl-h ctrl-l leaves before the alt keys (scenario "The code in a
// narrow window").
const (
	stays         Rank = iota
	leavesFirst        // ctrl-l code in the list, ctrl-h ctrl-l in the code
	leavesBeside       // ctrl-v beside
	leavesQuit         // q quit
	leavesChanges      // d changes
	leavesNew          // a new
	leavesOpen         // enter open
)

// Shown is what must be shown for a key to do something, so that the key
// line names it (draft ADR 0054; design.md of change 125, D 9).
type Shown int

// What a key needs beside the list, or in it.
const (
	Always         Shown = iota // whatever is shown
	WithOther                   // code or an agent
	WithCode                    // code
	WithAgent                   // an agent
	WithRow                     // a selected row in the list; only for keys of the list
	WithOtherRow                // code or an agent, and a selected row in the list
	WithStep                    // a step left for alt-z, whatever is shown
	WithAgentBelow              // an agent below the code with the focus, in its column
	WithCodeAbove               // code above the agent with the focus, in its column
)

// Beside is what the window shows beside the list: code, an agent, both or
// nothing; Empty says that the list has no row that could be selected, as
// without a daemon, and Step that a step for alt-z is left. For the key line
// of the code or an agent, Code and Agent are what the column with the
// focus shows.
type Beside struct{ Code, Agent, Empty, Step bool }

// holds says whether the key does something with b shown.
func (w Shown) holds(b Beside) bool {
	switch w {
	case WithRow:
		return !b.Empty
	case WithOtherRow:
		return !b.Empty && (b.Code || b.Agent)
	case WithStep:
		return b.Step
	case WithOther:
		return b.Code || b.Agent
	case WithCode, WithCodeAbove:
		return b.Code
	case WithAgent, WithAgentBelow:
		return b.Agent
	}
	return true
}

// tmux is w as a condition of a tmux format on the window shown, "" for
// Always: the option optSelected of the list's pane, which has the focus
// where the list's keys are named; more panes than the list's, or a pane of
// code (optSession) or of an agent (optAgent) among the window's panes; both
// of the first two, as 1 or 0; steps in optSteps, which is empty without
// one and never 0 with one, as each step begins with stepSep.
func (w Shown) tmux() string {
	switch w {
	case WithRow:
		return "#{" + optSelected + "}"
	case WithOther:
		return "#{!=:#{window_panes},1}"
	case WithOtherRow:
		return "#{?" + WithRow.tmux() + "," + WithOther.tmux() + ",0}"
	case WithStep:
		return "#{" + optSteps + "}"
	case WithCode:
		return "#{P:#{?" + optSession + ",1,}}"
	case WithAgent:
		return "#{P:#{?" + optAgent + ",1,}}"
	// In a column only its session's agent stands below its code (Screen).
	// tmux's layout writes the two as [cell,code,cell,agent], a cell as its
	// size and place (layoutColumns), and is the one before full screen while
	// one pane fills the window: code with an agent below it is followed by
	// one more cell with its pane and a ], and an agent with code above it by
	// a ] at once (agents requirement "alt-g stays in its column"; tui
	// requirement "The key line names the keys of the pane with the focus",
	// scenario "Focus in the code without an agent").
	case WithAgentBelow:
		return "#{m/r:#," + paneNumber + "#,[0-9x]+#,[0-9]+#,[0-9]+#,[0-9]+],#{window_layout}}"
	case WithCodeAbove:
		return "#{m:*#," + paneNumber + "]*,#{window_layout}}"
	}
	return ""
}

// paneNumber is, as a format of tmux, a pane's id as tmux's layout writes
// it, without its %, which the status line would give to strftime.
const paneNumber = "#{s/[^0-9]//:pane_id}"

// moveText is the key line's text of ctrl-h and ctrl-l in the code, which
// Neovim maps in normal mode only (requirement "The key line names the keys
// of the pane with the focus", scenario "Focus in the code"; owner,
// 2026-12-28; design.md of change 80, D 7).
const moveText = "splits, list"

// The keys of the window (requirements "Keys", "ctrl-l moves from the list
// to the code", "ctrl-h and ctrl-l in Neovim go through its splits first",
// "ctrl-l in Neovim's rightmost split works as without aphelion",
// "alt-w goes to the list from anywhere" and "alt-s is full screen and
// back"; ADRs 0022 and 0044). tmux takes alt-w before the pane in front, so it works
// whatever that pane does (owner decision, issue #111, 2026-12-26).
// select-pane on the pane that has the focus already returns before it
// touches full screen (cmd_select_pane_exec in tmux's cmd-select-pane.c,
// 3.2 to 3.6), so alt-w in the list changes nothing, also in full screen.
// The key line's texts are short, and where a line does not fit the window
// whole items leave it by their Rank (owner, 2026-12-28, which replaces "one
// short text for every width" of issue #10; draft ADR 0058). A key that does nothing
// where the focus is, with what is shown beside the list, is left out of
// the line (draft ADR 0054): ctrl-l in the list moves to the pane beside it;
// enter and d there need a row; alt-g in the list needs an agent, in the
// code the agent below it, and in an agent the code above it (inColumn); alt-s needs a pane besides the
// list's to fill the window. The key help's texts are those of the tui
// requirement "The key help lists every active key", the picture's that the
// owner chose (issue #138; draft ADR 0058).
var (
	KeyNext = Key{Names: []string{"j", "↓"}, Tea: []string{"j", "down"}, Help: "next session"}
	KeyPrev = Key{Names: []string{"k", "↑"}, Tea: []string{"k", "up"}, Help: "previous session"}
	KeyOpen = Key{Names: []string{"enter"}, Tea: []string{"enter"}, Help: "open its code", List: Does{"open", WithRow}, Leaves: leavesOpen}
	// KeyBeside opens the selected session's code in a new column right of
	// the session used last (side-by-side requirement "ctrl-v opens a session
	// beside the one used last"; issue #81). The key line names it while a
	// session is on screen; with none it does what enter does (side-by-side
	// requirement "The key line names ctrl-v, alt-x and alt-z where they do
	// something").
	KeyBeside = Key{
		Names: []string{"ctrl-v"}, Tea: []string{"ctrl+v"}, Help: "open its code beside the session used last",
		List: Does{"beside", WithOtherRow}, Leaves: leavesBeside,
	}
	// KeyAgent asks for a folder and starts an agent there, in the list only
	// (owner decision, issue #10, 2026-12-26, OD 2; ADR 0036).
	KeyAgent = Key{Names: []string{"a"}, Tea: []string{"a"}, Help: "start a new agent in a folder", List: Does{"new", Always}, Leaves: leavesNew}
	// KeyChanges shows what changed in the selected session's folder (issue
	// #80; changes requirement "d shows what changed in a session's folder").
	KeyChanges = Key{Names: []string{"d"}, Tea: []string{"d"}, Help: "show what changed in its folder", List: Does{"changes", WithRow}, Leaves: leavesChanges}
	// KeyLeft in Neovim's leftmost split goes to the session on screen on the
	// left, or the list, which stands left of every column (Aphelion.keys of
	// editor.lua; draft ADR 0061, OD 6).
	KeyLeft = Key{
		Names: []string{"ctrl-h"}, Vim: "<C-h>", Split: "h",
		VimHelp: "to the split on the left, then the session there, then the list",
		Code:    Does{moveText, Always}, Leaves: leavesFirst,
	}
	// KeyRight in Neovim's rightmost split goes to the session on screen on
	// the right, and in the rightmost session's it does what it did there
	// before aphelion's mapping (Aphelion.keys of editor.lua; draft ADRs 0058
	// and 0061, OD 6).
	KeyRight = Key{
		Names: []string{"ctrl-l"}, Tea: []string{"ctrl+l"}, Vim: "<C-l>", Split: "l",
		Help: "from the list to the code", VimHelp: "to the split on the right, then the session there, or Neovim's own",
		List: Does{"code", WithOther}, Code: Does{moveText, Always}, Leaves: leavesFirst,
	}
	KeyList = Key{
		Names: []string{"alt-w"}, Tmux: []string{"M-w", "select-pane", "-t", listPane},
		Help: "to the list, from anywhere",
		Code: Does{"list", Always}, Agent: Does{"list", Always},
	}
	// KeySwitch is tmux's in every pane, which hands it to the list in the
	// list's pane: only the list knows the session used last (FocusAgent;
	// agents requirement "alt-g stays in its column"; draft ADR 0061, OD 7).
	KeySwitch = Key{
		Names: []string{"alt-g"}, Tea: []string{"alt+g"}, Tmux: []string{"M-g", "if-shell", "-F", inList, "send-keys -t " + listPane + " M-g", inColumn},
		Help: "to the agent; from the list, the one used last; back to the code",
		List: Does{"agent", WithAgent}, Code: Does{"agent", WithAgentBelow}, Agent: Does{"code", WithCodeAbove},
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
	// KeyHide is tmux's in every pane but the list's, where it does nothing:
	// it leaves the pane with the focus in optHide and hands the key to the
	// list, which hides that pane (Hide), so that it works while the program
	// there does not answer and no program receives it (side-by-side
	// requirement "alt-x hides the area with the focus"; ADR 0022; design.md
	// of change 81, D 4, OD 8).
	KeyHide = Key{
		Names: []string{"alt-x"}, Tea: []string{"alt+x"},
		Tmux: []string{"M-x", "if-shell", "-F", "#{!=:#{pane_index},0}", "set-option -s -F " + optHide + " '#{" + optHide + "} #{pane_id}' ; send-keys -t " + listPane + " M-x"},
		Help: "hide the code or the agent you are in",
		Code: Does{"hide", Always}, Agent: Does{"hide", Always},
	}
	// KeyUndo is tmux's in every pane, which hands it to the list, as alt-n
	// (side-by-side requirement "alt-z undoes the latest alt-n or alt-x").
	// The key line names it while a step is left, without asking whether
	// that step would be skipped (draft ADR 0061, OD 15).
	KeyUndo = Key{
		Names: []string{"alt-z"}, Tea: []string{"alt+z"}, Tmux: []string{"M-z", "send-keys", "-t", listPane, "M-z"},
		Help: "undo the latest alt-n or alt-x",
		List: Does{"back", WithStep}, Code: Does{"back", WithStep}, Agent: Does{"back", WithStep},
	}
	KeyHelp = Key{Names: []string{"?"}, Tea: []string{"?"}, Help: "this help; esc, q or ? closes it", List: Does{"keys", Always}}
	KeyQuit = Key{Names: []string{"q", "ctrl+c"}, Tea: []string{"q", "ctrl+c"}, Help: "quit", List: Does{"quit", Always}, Leaves: leavesQuit}
)

// Keys is every key of the window, in the order of the help and, but for
// ctrl-v (lineOrder), of the key line.
var Keys = []Key{KeyNext, KeyPrev, KeyOpen, KeyBeside, KeyAgent, KeyChanges, KeyLeft, KeyRight, KeyList, KeySwitch, KeyWaiting, KeyFull, KeyHide, KeyUndo, KeyHelp, KeyQuit}

// lineOrder is keys in the order of the key line: ctrl-v beside, which the
// key help lists after enter, stands after d changes (tui scenarios "The
// order in the list" and "The groups, their keys and texts"; owner,
// 2026-12-28).
func lineOrder(keys []Key) []Key {
	named := func(n string) func(Key) bool { return func(k Key) bool { return k.Names[0] == n } }
	v, d := slices.IndexFunc(keys, named(KeyBeside.Names[0])), slices.IndexFunc(keys, named(KeyChanges.Names[0]))
	if v < 0 || d < v {
		return keys
	}
	out := slices.Delete(slices.Clone(keys), v, v+1)
	return slices.Insert(out, d, keys[v])
}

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
// the agent (owner decision, issue #10, 2026-12-26, OD 6; ADR 0044). The
// list's pane is the first of the shown window (code.go). In a column, the
// agent stands below its code and nothing else above or below either
// (Screen), so alt-g goes from the agent up and from the code down, within
// its column: select-pane -U and -D find the pane above or below that
// shares columns with it, never the pane itself, and do nothing where there
// is none, from the code of a session started elsewhere or from an agent
// whose Neovim has ended (window_pane_find_up and cmd_select_pane_exec in
// tmux's window.c and cmd-select-pane.c, 3.2a to 3.6; agents requirements
// "alt-g switches between the code and the agent" and "alt-g stays in its
// column"). They look at the panes as they stand without full screen, and
// -Z moves the full screen to the pane they select (requirement "alt-g
// between the code and the agent keeps the full screen"; owner decision on
// #112, 2026-12-28; design.md of change 138, D 6). An agent's optAgent can
// begin with 0, which if-shell -F takes for false by its first character
// (cmd_if_shell_exec in tmux's cmd-if-shell.c), so a conditional turns it
// into 1 or 0.
const (
	inList   = "#{==:#{pane_index},0}"
	inColumn = "if-shell -F '#{?" + optAgent + ",1,0}' 'select-pane -Z -U' 'select-pane -Z -D'"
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
// named by its letter after altHead, what must be shown for it and when it
// leaves a line too narrow for it.
type item struct {
	Item
	alt    bool
	when   Shown
	leaves Rank
}

// part is it as the key line shows it, with what stands between it and the
// next item: an alt key after a space, every other item before keySep, as
// the line ends with the alt keys.
func (it item) part() string {
	if it.alt {
		return " " + it.Keys + " " + it.Does
	}
	return it.Keys + " " + it.Does + keySep
}

// items are the key line's items of keys for one kind of pane: each key that
// does names, by its first name; keys next to each other that do the same
// share it (drawings A and B of change 79), in the order of the key line.
func items(keys []Key, does func(Key) Does) []item {
	keys = lineOrder(keys)
	var out []item
	var names []string
	for i, k := range keys {
		d := does(k)
		if d.Text == "" {
			continue
		}
		if letter, ok := strings.CutPrefix(k.Names[0], altPrefix); ok {
			out = append(out, item{Item{letter, d.Text}, true, d.When, k.Leaves})
			continue
		}
		names = append(names, k.Names[0])
		if i+1 < len(keys) && does(keys[i+1]) == d && keys[i+1].Leaves == k.Leaves && !strings.HasPrefix(keys[i+1].Names[0], altPrefix) {
			continue
		}
		out = append(out, item{Item{strings.Join(names, " "), d.Text}, false, d.When, k.Leaves})
		names = nil
	}
	return out
}

// KeyLine is the key line's text for one kind of pane with b shown, as wide as it is: the items of keys that do something there, the alt
// keys last, together. The keyboard map shows the same lines (issue 115).
func KeyLine(keys []Key, does func(Key) Does, b Beside) string {
	return KeyLineIn(keys, does, b, math.MaxInt)
}

// keyLead stands before the key line, at the window's left edge (scenario
// "80 columns", "with tmux's space before it").
const keyLead = " "

// KeyLineIn is KeyLine in a window width columns wide: whole items leave by
// their Rank until keyLead and the line fit; when only the items that stay
// are left, they are all there, and tmux cuts them (requirements "One line
// shows aphelion's keys" and "The key line names the keys of the pane with
// the focus"). LineFormat has tmux choose the same items.
func KeyLineIn(keys []Key, does func(Key) Does, b Beside, width int) string {
	var its []item
	for _, it := range items(keys, does) {
		if it.when.holds(b) {
			its = append(its, it)
		}
	}
	for gone := stays; ; gone++ {
		var left []item
		more := false // whether an item of left can still leave
		for _, it := range its {
			if it.leaves == stays || it.leaves > gone {
				left = append(left, it)
			}
			more = more || it.leaves > gone
		}
		if line := text(left); !more || ansi.StringWidth(keyLead+line) <= width {
			return line
		}
	}
}

// text is the key line of its, the alt keys last, together.
func text(its []item) string {
	var parts, alts []string
	for _, it := range its {
		if it.alt {
			alts = append(alts, it.Keys+" "+it.Does)
		} else {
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
// do in the words' style, a comma as #, so that a text such as moveText
// stays whole inside a conditional (`man tmux`, "FORMATS"). An item without
// keys is only words, such as what the list waits for.
func (it Item) format() string {
	does := wordFormat + strings.ReplaceAll(it.Does, ",", "#,")
	if it.Keys == "" {
		return does
	}
	return keyFormat + strings.ReplaceAll(it.Keys, ",", "#,") + wordFormat + " " + strings.ReplaceAll(it.Does, ",", "#,")
}

// itemsFormat is a key line of its as a format of tmux, as a question's.
func itemsFormat(its []Item) string {
	parts := make([]string, len(its))
	for i, it := range its {
		parts[i] = it.format()
	}
	return strings.Join(parts, sepFormat)
}

// LineFormat is KeyLineIn of keys as a format of tmux, for every width and
// whatever is shown, which tmux draws for each terminal without the list
// drawing it again (design.md of change 80, D 7). It names an item where its
// condition holds on the window shown, and an item that leaves only where
// the line of it and of the items that stay longer fits #{client_width}.
// Every kind of pane has alt keys, alt-n among them wherever the line is
// shown (Keys), so the line ends with them and each other item ends with
// its separator, whichever items leave.
func LineFormat(keys []Key, does func(Key) Does) string {
	its := items(keys, does)
	var line, alts string
	for _, it := range its {
		f := it.format()
		if it.alt {
			f = " " + f
		} else {
			f += sepFormat
		}
		if it.leaves != stays {
			f = "#{?#{e|<=|:" + widthFormat(its, it.leaves) + ",#{client_width}}," + f + ",}"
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
	return line + wordFormat + altHead + alts
}

// widthFormat is, as a format of tmux, the width of keyLead and the key line
// of the items of its that leave at r or later or stay, each counted where
// its condition holds. tmux 3.2a, the oldest the window accepts (ADR 0025),
// has the arithmetic of #{e|+|:} and #{e|<=|:}; #{<=:} compares text.
func widthFormat(its []item, r Rank) string {
	n := ansi.StringWidth(keyLead + altHead)
	var terms []string
	for _, it := range its {
		if it.leaves != stays && it.leaves < r {
			continue
		}
		w := ansi.StringWidth(it.part())
		if c := it.when.tmux(); c != "" {
			terms = append(terms, "#{?"+c+","+strconv.Itoa(w)+",0}")
		} else {
			n += w
		}
	}
	f := strconv.Itoa(n)
	for _, t := range terms {
		f = "#{e|+|:" + f + "," + t + "}"
	}
	return f
}
