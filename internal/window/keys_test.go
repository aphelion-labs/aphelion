package window

import (
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// The key line names every key that does something in the pane with the
// focus, with what is shown beside the list, the alt keys together at the
// end, in the owner's words of issue #10, as draft ADR 0054's table says
// (requirement "The key line names the keys of the pane with the focus";
// task 4.1 of change 79, task 1.2 of change 111, task 4.5 of change 10, task
// 6.1 of change 125); ctrl-v beside only with a session on screen and a row
// selected, x hide in the code and an agent, z back with a step left (task
// 9.1 of change 81).
func TestKeyLine(t *testing.T) {
	list := func(k Key) Does { return k.List }
	code := func(k Key) Does { return k.Code }
	agent := func(k Key) Does { return k.Agent }
	both, codeOnly, agentOnly := Beside{Code: true, Agent: true}, Beside{Code: true}, Beside{Agent: true}
	for _, c := range []struct {
		does   func(Key) Does
		beside Beside
		want   string
	}{
		{list, both, "enter open · a new · d changes · ctrl-v beside · ctrl-l code · ? keys · q quit · alt: g agent n next s full"},
		{list, codeOnly, "enter open · a new · d changes · ctrl-v beside · ctrl-l code · ? keys · q quit · alt: n next s full"},
		{list, agentOnly, "enter open · a new · d changes · ctrl-v beside · ctrl-l code · ? keys · q quit · alt: g agent n next s full"},
		{list, Beside{}, "enter open · a new · d changes · ? keys · q quit · alt: n next"},
		{list, Beside{Empty: true}, "a new · ? keys · q quit · alt: n next"},
		{list, Beside{Code: true, Empty: true}, "a new · ctrl-l code · ? keys · q quit · alt: n next s full"},
		{list, Beside{Code: true, Agent: true, Step: true}, "enter open · a new · d changes · ctrl-v beside · ctrl-l code · ? keys · q quit · alt: g agent n next s full z back"},
		{list, Beside{Step: true}, "enter open · a new · d changes · ? keys · q quit · alt: n next z back"},
		{code, both, "ctrl-h ctrl-l splits, list · alt: w list g agent n next s full x hide"},
		{code, codeOnly, "ctrl-h ctrl-l splits, list · alt: w list n next s full x hide"},
		{code, Beside{Code: true, Agent: true, Step: true}, "ctrl-h ctrl-l splits, list · alt: w list g agent n next s full x hide z back"},
		{agent, both, "alt: w list g code n next s full x hide"},
		{agent, agentOnly, "alt: w list n next s full x hide"},
		{agent, Beside{Code: true, Agent: true, Step: true}, "alt: w list g code n next s full x hide z back"},
	} {
		if got := KeyLine(Keys, c.does, c.beside); got != c.want {
			t.Errorf("key line with %+v beside the list %q, want %q", c.beside, got, c.want)
		}
	}
}

// The key line in a window of each width of the scenarios of requirements
// "The key line names the keys of the pane with the focus" and "One line
// shows aphelion's keys" (tasks 2.1 and 5.1 of change 80), and of the
// side-by-side requirement "The key line names ctrl-v, alt-x and alt-z where
// they do something" (task 9.1 of change 81). At 30 columns only the items
// that stay are left, which tmux then cuts.
func TestKeyLineIn(t *testing.T) {
	list := func(k Key) Does { return k.List }
	code := func(k Key) Does { return k.Code }
	agent := func(k Key) Does { return k.Agent }
	both, withStep := Beside{Code: true, Agent: true}, Beside{Code: true, Agent: true, Step: true}
	for _, c := range []struct {
		scenario string
		does     func(Key) Does
		beside   Beside
		width    int
		want     string
	}{
		{"Focus in the list", list, both, 120, "enter open · a new · d changes · ctrl-v beside · ctrl-l code · ? keys · q quit · alt: g agent n next s full"},
		{"80 columns", list, both, 80, "enter open · a new · d changes · ? keys · q quit · alt: g agent n next s full"},
		{"Focus in the list beside code", list, Beside{Code: true}, 120, "enter open · a new · d changes · ctrl-v beside · ctrl-l code · ? keys · q quit · alt: n next s full"},
		{"A narrow window", list, both, 60, "enter open · a new · ? keys · alt: g agent n next s full"},
		{"The list alone", list, Beside{}, 80, "enter open · a new · d changes · ? keys · q quit · alt: n next"},
		{"No session in the list", list, Beside{Empty: true}, 80, "a new · ? keys · q quit · alt: n next"},
		{"Focus in the code", code, both, 80, "ctrl-h ctrl-l splits, list · alt: w list g agent n next s full x hide"},
		{"Focus in the code without an agent", code, Beside{Code: true}, 80, "ctrl-h ctrl-l splits, list · alt: w list n next s full x hide"},
		{"The code in a narrow window", code, both, 50, "alt: w list g agent n next s full x hide"},
		{"Focus in an agent", agent, both, 120, "alt: w list g code n next s full x hide"},
		{"Too narrow for the keys that stay", list, both, 30, "? keys · alt: g agent n next s full"},
		{"A step left", list, withStep, 120, "enter open · a new · d changes · ctrl-v beside · ctrl-l code · ? keys · q quit · alt: g agent n next s full z back"},
		{"A step left at 80 columns", list, withStep, 80, "enter open · a new · d changes · ? keys · alt: g agent n next s full z back"},
		{"A step left at 60 columns", list, withStep, 60, "enter open · ? keys · alt: g agent n next s full z back"},
		{"A step left at 50 columns", list, withStep, 50, "? keys · alt: g agent n next s full z back"},
		{"Focus in the code with a step left", code, withStep, 80, "ctrl-h ctrl-l splits, list · alt: w list g agent n next s full x hide z back"},
		{"Focus in the code with a step left at 60 columns", code, withStep, 60, "alt: w list g agent n next s full x hide z back"},
		{"Focus in an agent with a step left", agent, withStep, 120, "alt: w list g code n next s full x hide z back"},
	} {
		if got := KeyLineIn(Keys, c.does, c.beside, c.width); got != c.want {
			t.Errorf("scenario %q: at %d columns the key line is %q, want %q", c.scenario, c.width, got, c.want)
		}
	}
}

// The list's items stand in one order and leave in another, whole, as the
// window gets narrower, and at every width from 120 columns down to that of
// the items that stay the line and the space before it fit (scenarios "The
// order in the list" and "No word is cut"; task 2.1 of change 80).
func TestKeyLineLeaves(t *testing.T) {
	list := func(k Key) Does { return k.List }
	both := Beside{Code: true, Agent: true}
	keys := Keys
	whole := strings.Split(KeyLine(keys, list, both), keySep)
	if want := []string{"enter open", "a new", "d changes", "ctrl-v beside", "ctrl-l code", "? keys", "q quit", "alt: g agent n next s full"}; !slices.Equal(whole, want) {
		t.Errorf("the list's items are %q, want %q", whole, want)
	}
	const widest = 120 // the widest width of the scenarios
	var left []string
	last := whole
	for w := widest; ; w-- {
		line := KeyLineIn(keys, list, both, w)
		items := strings.Split(line, keySep)
		if width := ansi.StringWidth(keyLead + line); width > w {
			if !slices.Equal(items, []string{"? keys", "alt: g agent n next s full"}) {
				t.Errorf("at %d columns the line %q is %d wide, and not only of the items that stay", w, line, width)
			}
			break
		}
		for _, it := range last {
			if !slices.Contains(items, it) {
				left = append(left, it)
			}
		}
		if !isSubsequence(items, whole) {
			t.Errorf("at %d columns the items %q are not whole items of %q in its order", w, items, whole)
		}
		last = items
	}
	if want := []string{"ctrl-l code", "ctrl-v beside", "q quit", "d changes", "a new", "enter open"}; !slices.Equal(left, want) {
		t.Errorf("the list's items leave in the order %q, want %q", left, want)
	}
}

// isSubsequence says whether sub is part of all, in its order.
func isSubsequence(sub, all []string) bool {
	for _, s := range sub {
		i := slices.Index(all, s)
		if i < 0 {
			return false
		}
		all = all[i+1:]
	}
	return true
}

// helpGaps names each key of keys that the key help leaves out, or shows in
// a group without a text.
func helpGaps(keys []Key) []string {
	shown := map[string]bool{}
	var gaps []string
	for _, g := range HelpGroups(keys) {
		for _, k := range g.Keys {
			shown[k.Names[0]] = true
			if k.Text == "" {
				gaps = append(gaps, k.Names[0]+" has no text in "+g.Heading)
			}
		}
	}
	for _, k := range keys {
		if !shown[k.Names[0]] {
			gaps = append(gaps, k.Names[0]+" is in no group")
		}
	}
	return gaps
}

// Every key of the table is in a group of the key help with a text there,
// in the groups, order and texts of the tui requirement "The key help lists
// every active key", and a key with no group or text is found (scenario
// "Every key of the table"; task 2.1 of change 138).
func TestHelpGroups(t *testing.T) {
	if gaps := helpGaps(Keys); gaps != nil {
		t.Errorf("the key help lacks keys of the table: %q", gaps)
	}
	var got []string
	for _, g := range HelpGroups(Keys) {
		got = append(got, g.Heading)
		for _, k := range g.Keys {
			got = append(got, strings.Join(k.Names, " ")+": "+k.Text)
		}
	}
	want := []string{
		"Everywhere",
		"alt-w: to the list, from anywhere",
		"alt-g: to the agent; from the list, the one used last; back to the code",
		"alt-n: to the next session that waits",
		"alt-s: this area over the whole window, and back",
		"alt-x: hide the code or the agent you are in",
		"alt-z: undo the latest alt-n or alt-x",
		"In the list",
		"j ↓: next session",
		"k ↑: previous session",
		"enter: open its code",
		"ctrl-v: open its code beside the session used last",
		"a: start a new agent in a folder",
		"d: show what changed in its folder",
		"ctrl-l: from the list to the code",
		"?: this help; esc, q or ? closes it",
		"q ctrl+c: quit",
		"In your code (normal mode)",
		"ctrl-h: to the split on the left, then the session there, then the list",
		"ctrl-l: to the split on the right, then the session there, or Neovim's own",
	}
	if !slices.Equal(got, want) {
		t.Errorf("the key help's groups are\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	for _, c := range []struct {
		key  Key
		want string
	}{
		{Key{Names: []string{"ctrl-alt-q"}, Tmux: []string{"M-C-q", "kill-pane"}, Help: "close"}, "ctrl-alt-q is in no group"},
		{Key{Names: []string{"/"}, Tea: []string{"/"}}, "/ has no text in In the list"},
		{Key{Names: []string{"alt-z"}, Tmux: []string{"M-z", "kill-pane"}}, "alt-z has no text in Everywhere"},
		{Key{Names: []string{"ctrl-j"}, Vim: "<C-j>", Split: "j", Help: "down"}, "ctrl-j has no text in In your code (normal mode)"},
	} {
		if gaps := helpGaps(append(slices.Clone(Keys), c.key)); !slices.Equal(gaps, []string{c.want}) {
			t.Errorf("with %s added the key help lacks %q, want %q", c.key.Names[0], gaps, c.want)
		}
	}
}

// tmux binds exactly the keys of the table that tmux handles, alt-w to the
// list's pane, alt-g to the list in its pane and else between the code and
// the agent, alt-n and alt-z to the list, alt-s to full screen and alt-x,
// with the pane to hide, to the list from every other pane, and Neovim's
// mappings are those of the table's keys that Neovim takes (task 4.1 of
// change 79, task 1.1 of change 111, tasks 4.3 and 4.4 of change 10, tasks
// 6.1 and 6.3 of change 81).
func TestKeysFromTable(t *testing.T) {
	var binds [][]string
	for _, c := range settings(MinTmux) {
		if c[0] == "bind-key" {
			binds = append(binds, c)
		}
	}
	if want := [][]string{
		{"bind-key", "-n", "M-w", "select-pane", "-t", "aphelion:0.0"},
		{
			"bind-key", "-n", "M-g", "if-shell", "-F", "#{==:#{pane_index},0}", "send-keys -t aphelion:0.0 M-g",
			"if-shell -F '#{?@aphelion_agent,1,0}' 'select-pane -Z -U' 'select-pane -Z -D'",
		},
		{"bind-key", "-n", "M-n", "send-keys", "-t", "aphelion:0.0", "M-n"},
		{"bind-key", "-n", "M-s", "resize-pane", "-Z"},
		{
			"bind-key", "-n", "M-x", "if-shell", "-F", "#{!=:#{pane_index},0}",
			"set-option -s -F @aphelion_hide '#{@aphelion_hide} #{pane_id}' ; send-keys -t aphelion:0.0 M-x",
		},
		{"bind-key", "-n", "M-z", "send-keys", "-t", "aphelion:0.0", "M-z"},
	}; !slices.EqualFunc(binds, want, slices.Equal) {
		t.Errorf("tmux binds %q, want %q", binds, want)
	}
	cmd := New("/run/x").editorCmd("%1")
	for _, want := range []string{`lhs=\"<C-h>\",split=\"h\"`, `lhs=\"<C-l>\",split=\"l\"`, `{\"tmux\",\"-S\",\"/run/x/tmux.sock\"},\"%1\")`} {
		if !strings.Contains(cmd, want) {
			t.Errorf("Neovim's command line lacks %s:\n%s", want, cmd)
		}
	}
}

// Neovim gets aphelion's Lua as one line of printable ASCII, and runs it:
// Aphelion.keys exists after --cmd (task 4.2; ADR 0025, Neovim 0.7.0).
func TestEditorCmdOneLine(t *testing.T) {
	cmd := New("/run/\"x\\\n").editorCmd("%1")
	for _, c := range cmd {
		if c < ' ' || c > '~' {
			t.Fatalf("Neovim's command line holds %q", c)
		}
	}
	needNvim(t)
	out, err := exec.Command("nvim", "--headless", "--clean", "--cmd", cmd,
		"-c", "lua io.stdout:write(type(Aphelion.keys))", "-c", "qa!").CombinedOutput()
	if err != nil || !strings.Contains(string(out), "function") {
		t.Errorf("nvim with the command line: %v: %q", err, out)
	}
}
