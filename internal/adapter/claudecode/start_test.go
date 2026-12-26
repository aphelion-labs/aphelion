//go:build unix

// The hook command runs through sh, as Claude Code runs it.

package claudecode

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/aphelion-labs/aphelion/internal/session"
)

var _ session.Starter = Starter{}

// settingsHooks decodes the hooks of a Claude Code settings JSON.
func settingsHooks(t *testing.T, settings string) map[string][]hookGroup {
	t.Helper()
	var s struct {
		Hooks map[string][]hookGroup `json:"hooks"`
	}
	if err := json.Unmarshal([]byte(settings), &s); err != nil {
		t.Fatalf("settings %q: %v", settings, err)
	}
	return s.Hooks
}

// startSettings returns the settings JSON of StartCommand for aphelion, and
// fails unless the program is claude and the only arguments are --settings
// and that JSON (owner decision OD 5 of change 10).
func startSettings(t *testing.T, aphelion string) string {
	t.Helper()
	prog, args := Starter{}.StartCommand(aphelion)
	if prog != "claude" || len(args) != 2 || args[0] != "--settings" {
		t.Fatalf("StartCommand = %q %q, want claude --settings <json>", prog, args)
	}
	return args[1]
}

// The settings hold the seven hooks of docs/daemon.md, with the same
// events and matchers, each one command hook that runs the quoted binary
// with `hook claude-code` (tui requirement "The agents aphelion starts
// report to the daemon by themselves", scenario "The seven hooks").
func TestStartCommandHooks(t *testing.T) {
	doc, err := os.ReadFile("../../../docs/daemon.md")
	if err != nil {
		t.Fatal(err)
	}
	_, block, ok := strings.Cut(string(doc), "\n```json\n")
	block, _, _ = strings.Cut(block, "\n```\n")
	if !ok {
		t.Fatal("docs/daemon.md has no JSON block of hooks")
	}
	pasted := settingsHooks(t, block)

	got := settingsHooks(t, startSettings(t, "/usr/local/bin/aphelion"))
	if len(got) != len(pasted) {
		t.Errorf("%d hooks, want the %d of docs/daemon.md", len(got), len(pasted))
	}
	want := []commandHook{{Type: "command", Command: "'/usr/local/bin/aphelion' hook claude-code"}}
	for event, groups := range pasted {
		g := got[event]
		if len(g) != 1 || g[0].Matcher != groups[0].Matcher || !reflect.DeepEqual(g[0].Hooks, want) {
			t.Errorf("hook %s = %+v, want matcher %q and %+v", event, g, groups[0].Matcher, want)
		}
	}
}

// standInBinary writes, at path, a program that stands in for aphelion: it
// writes word, then its arguments one per line, to the file named by $RAN.
func standInBinary(t *testing.T, path, word string) {
	t.Helper()
	script := "#!/bin/sh\nprintf '%s\\n' " + word + ` "$@" > "$RAN"` + "\n"
	if err := os.WriteFile(path, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
}

// runHookCommand runs the command of the settings' Stop hook with sh -c, as
// Claude Code runs a command hook, and returns what the stand-in wrote.
func runHookCommand(t *testing.T, settings string) string {
	t.Helper()
	ran := filepath.Join(t.TempDir(), "ran")
	cmd := exec.Command("sh", "-c", settingsHooks(t, settings)["Stop"][0].Hooks[0].Command)
	cmd.Env = []string{"RAN=" + ran}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("sh -c: %v %s", err, out)
	}
	b, err := os.ReadFile(ran)
	if err != nil {
		t.Fatalf("the stand-in did not run: %v", err)
	}
	return string(b)
}

// A binary path with a space and a ' runs as one word (tui requirement
// "Nothing from outside reaches the agent's command line", scenario "A
// binary path with a quote").
func TestStartCommandQuotesPath(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "my bin's")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "aphelion")
	standInBinary(t, bin, "ran")
	if got, want := runHookCommand(t, startSettings(t, bin)), "ran\nhook\nclaude-code\n"; got != want {
		t.Errorf("the hook command ran the stand-in with %q, want %q", got, want)
	}
}

// The command names the path that was read when the list started, so a
// binary replaced since, as by an update, is the one the hooks run (tui
// requirement "Nothing from outside reaches the agent's command line",
// scenario "The binary was replaced").
func TestStartCommandAfterReplace(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "aphelion")
	standInBinary(t, bin, "old")
	settings := startSettings(t, bin)
	if err := os.Remove(bin); err != nil {
		t.Fatal(err)
	}
	standInBinary(t, bin, "new")
	if got := runHookCommand(t, settings); !strings.HasPrefix(got, "new\n") {
		t.Errorf("the hook command ran %q, want the new binary", got)
	}
}
