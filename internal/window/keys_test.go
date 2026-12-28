package window

import (
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

// The key line names every key that does something in the pane with the
// focus, with what is shown beside the list, the alt keys together at the
// end, in the owner's words of issue #10, as draft ADR 0054's table says
// (requirement "The key line names the keys of the pane with the focus";
// task 4.1 of change 79, task 1.2 of change 111, task 4.5 of change 10, task
// 6.1 of change 125).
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
		{list, both, "enter open · a new · ctrl-l code · ? keys · q quit · alt: g agent n next s full"},
		{list, codeOnly, "enter open · a new · ctrl-l code · ? keys · q quit · alt: n next s full"},
		{list, agentOnly, "enter open · a new · ctrl-l code · ? keys · q quit · alt: g agent n next s full"},
		{list, Beside{}, "enter open · a new · ? keys · q quit · alt: n next"},
		{code, both, "ctrl-h ctrl-l splits and list (normal mode) · alt: w list g agent n next s full"},
		{code, codeOnly, "ctrl-h ctrl-l splits and list (normal mode) · alt: w list n next s full"},
		{agent, both, "alt: w list g code n next s full"},
		{agent, agentOnly, "alt: w list n next s full"},
	} {
		if got := KeyLine(Keys, c.does, c.beside); got != c.want {
			t.Errorf("key line with %+v beside the list %q, want %q", c.beside, got, c.want)
		}
		// ADR 0022: aphelion's keys are always visible. 80 columns is the width
		// of requirement "On a narrow terminal the details go below the list";
		// tmux draws one space before the line.
		if w := utf8.RuneCountInString(c.want) + 1; w > 80 {
			t.Errorf("key line %q needs %d columns, more than 80", c.want, w)
		}
	}
}

// tmux binds exactly the keys of the table that tmux handles, alt-w to the
// list's pane, alt-g between the code and the agent, alt-n to the list
// and alt-s to full screen, and Neovim's mappings are those of the table's
// keys that Neovim takes (task 4.1 of change 79, task 1.1 of change 111,
// tasks 4.3 and 4.4 of change 10).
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
			"bind-key", "-n", "M-g", "if-shell", "-F", "#{==:#{window_panes},3}",
			"if-shell -F '#{==:#{pane_index},2}' 'select-pane -t aphelion:0.1' 'select-pane -t aphelion:0.2'",
			`if-shell -F '#{==:#{pane_index},0}' "if-shell -F -t aphelion:0.1 '#{?@aphelion_agent,1,0}' 'select-pane -t aphelion:0.1'"`,
		},
		{"bind-key", "-n", "M-n", "send-keys", "-t", "aphelion:0.0", "M-n"},
		{"bind-key", "-n", "M-s", "resize-pane", "-Z"},
	}; !slices.EqualFunc(binds, want, slices.Equal) {
		t.Errorf("tmux binds %q, want %q", binds, want)
	}
	cmd := New("/run/x").editorCmd("%1")
	for _, want := range []string{`lhs=\"<C-h>\",split=\"h\"`, `lhs=\"<C-l>\",split=\"l\"`, `\"-S\",\"/run/x/tmux.sock\",\"select-pane\"`} {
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
	if _, err := exec.LookPath("nvim"); err != nil {
		if os.Getenv("CI") != "" { // CI installs Neovim, so it never skips (task 6.2)
			t.Fatalf("running the command line needs nvim on PATH (%v)", err)
		}
		t.Skipf("skipped: running the command line needs nvim on PATH (%v)", err)
	}
	out, err := exec.Command("nvim", "--headless", "--clean", "--cmd", cmd,
		"-c", "lua io.stdout:write(type(Aphelion.keys))", "-c", "qa!").CombinedOutput()
	if err != nil || !strings.Contains(string(out), "function") {
		t.Errorf("nvim with the command line: %v: %q", err, out)
	}
}
