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
	Help  string   // what it does, in the list's help; "" when the help does not name it
	List  string   // what it does, in the key line with the focus in the list
	Code  string   // what it does, in the key line with the focus in the code
	Agent string   // what it does, in the key line with the focus in an agent
}

// moveText is the key line's text of ctrl-h and ctrl-l in the code, which
// Neovim maps in normal mode only (requirement "The key line names the keys
// of the pane with the focus").
const moveText = "splits and list (normal mode)"

// The keys of the window (requirements "Keys", "ctrl-l moves from the list
// to the code", "ctrl-h and ctrl-l in Neovim go through its splits first",
// "alt-w goes to the list from anywhere" and "alt-s is full screen and
// back"; ADRs 0022 and 0044). tmux takes alt-w before the pane in front, so it works
// whatever that pane does (owner decision, issue #111, 2026-12-26).
// select-pane on the pane that has the focus already returns before it
// touches full screen (cmd_select_pane_exec in tmux's cmd-select-pane.c,
// 3.2 to 3.6), so alt-w in the list changes nothing, also in full screen.
// The key line's texts are one word each, so that every line names every
// key of its pane in 80 columns (owner decision, issue #10, 2026-12-26, "one
// short text for every width"; draft ADR 0037).
var (
	KeyNext = Key{Names: []string{"j", "↓"}, Tea: []string{"j", "down"}, Help: "next session"}
	KeyPrev = Key{Names: []string{"k", "↑"}, Tea: []string{"k", "up"}, Help: "previous session"}
	KeyOpen = Key{Names: []string{"enter"}, Tea: []string{"enter"}, Help: "open the session's code", List: "open"}
	// KeyAgent asks for a folder and starts an agent there, in the list only
	// (owner decision, issue #10, 2026-12-26, OD 2; draft ADR 0036).
	KeyAgent = Key{Names: []string{"a"}, Tea: []string{"a"}, Help: "start an agent in a folder", List: "new"}
	KeyLeft  = Key{
		Names: []string{"ctrl-h"}, Vim: "<C-h>", Split: "h", Edge: []string{"select-pane", "-t", listPane}, Code: moveText,
	}
	KeyRight = Key{
		Names: []string{"ctrl-l"}, Tea: []string{"ctrl+l"}, Vim: "<C-l>", Split: "l",
		Help: "move to the code", List: "code", Code: moveText,
	}
	KeyList = Key{
		Names: []string{"alt-w"}, Tmux: []string{"M-w", "select-pane", "-t", listPane},
		Help: "move to the list from the code or an agent, whatever runs there", Code: "list", Agent: "list",
	}
	KeySwitch = Key{
		Names: []string{"alt-g"}, Tmux: []string{"M-g", "if-shell", "-F", bothShown, toCodeOrAgent, toLoneAgent},
		Help: "switch between code and agent; from the list, go to the agent",
		List: "agent", Code: "agent", Agent: "code",
	}
	// KeyWaiting is tmux's in every pane, which hands it to the list: only
	// the list knows the order of the sessions and arranges the panes
	// (design.md of change 10, D4; draft ADR 0037).
	KeyWaiting = Key{
		Names: []string{"alt-n"}, Tea: []string{"alt+n"}, Tmux: []string{"M-n", "send-keys", "-t", listPane, "M-n"},
		Help: "go to the agent of the next session that waits; if none, say so",
		List: "next", Code: "next", Agent: "next",
	}
	KeyFull = Key{
		Names: []string{"alt-s"}, Tmux: []string{"M-s", "resize-pane", "-Z"},
		Help: "show the pane with the focus over the whole window, and back", List: "full", Code: "full", Agent: "full",
	}
	KeyHelp = Key{Names: []string{"?"}, Tea: []string{"?"}, Help: "show or hide this help", List: "keys"}
	KeyQuit = Key{Names: []string{"q", "ctrl+c"}, Tea: []string{"q", "ctrl+c"}, Help: "quit", List: "quit"}
)

// Keys is every key of the window, in the order of the help and the key
// line.
var Keys = []Key{KeyNext, KeyPrev, KeyOpen, KeyAgent, KeyLeft, KeyRight, KeyList, KeySwitch, KeyWaiting, KeyFull, KeyHelp, KeyQuit}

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
// (draft ADR 0025, "select-pane -t"). An agent's optAgent can begin with 0,
// which if-shell -F takes for false by its first character
// (cmd_if_shell_exec in tmux's cmd-if-shell.c), so a conditional turns it
// into 1 or 0.
const (
	bothShown     = "#{==:#{window_panes},3}"
	toCodeOrAgent = "if-shell -F '#{==:#{pane_index},2}' 'select-pane -t " + codePane + "' 'select-pane -t " + agentPane + "'"
	toLoneAgent   = "if-shell -F '#{==:#{pane_index},0}' " +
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

// keyLine is KeyLine of the window's own keys.
func keyLine(text func(Key) string) string { return KeyLine(Keys, text) }

// KeyLine is the key line's text for one kind of pane: each key that text
// gives a text, by its first name and with that text; keys next to each
// other with the same text share it (drawings A and B); the alt keys come
// last, together. The keyboard map shows the same line (issue 115).
func KeyLine(keys []Key, text func(Key) string) string {
	var parts, alts, names []string
	for i, k := range keys {
		t := text(k)
		if t == "" {
			continue
		}
		if letter, ok := strings.CutPrefix(k.Names[0], altPrefix); ok {
			alts = append(alts, letter+" "+t)
			continue
		}
		names = append(names, k.Names[0])
		if i+1 < len(keys) && text(keys[i+1]) == t && !strings.HasPrefix(keys[i+1].Names[0], altPrefix) {
			continue
		}
		parts = append(parts, strings.Join(names, " ")+" "+t)
		names = nil
	}
	if len(alts) > 0 {
		parts = append(parts, altHead+" "+strings.Join(alts, " "))
	}
	return strings.Join(parts, keySep)
}
