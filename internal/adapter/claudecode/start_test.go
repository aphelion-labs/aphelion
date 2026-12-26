//go:build unix

// The hook command runs through sh, as Claude Code runs it.

package claudecode

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aphelion-labs/aphelion/internal/mcp"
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
// with that JSON and --mcp-config with another (agents requirement "The
// adapter says how its agent starts", scenario "Only the hooks").
func startSettings(t *testing.T, aphelion string) string {
	t.Helper()
	settings, _ := startArgs(t, aphelion)
	return settings
}

// startArgs returns the JSON of --settings and of --mcp-config that
// StartCommand gives for aphelion, and fails unless they are its only
// arguments.
func startArgs(t *testing.T, aphelion string) (settings, servers string) {
	t.Helper()
	prog, args := Starter{}.StartCommand(aphelion)
	if prog != "claude" || len(args) != 4 || args[0] != "--settings" || args[2] != "--mcp-config" {
		t.Fatalf("StartCommand = %q %q, want claude --settings <json> --mcp-config <json>", prog, args)
	}
	return args[1], args[3]
}

// startServers decodes the --mcp-config JSON that StartCommand gives for
// aphelion, refusing a field that a server of Claude Code's stdio form does
// not have here.
func startServers(t *testing.T, aphelion string) map[string]struct {
	Command string   `json:"command"`
	Args    []string `json:"args"`
} {
	t.Helper()
	_, servers := startArgs(t, aphelion)
	var c struct {
		MCPServers map[string]struct {
			Command string   `json:"command"`
			Args    []string `json:"args"`
		} `json:"mcpServers"`
	}
	dec := json.NewDecoder(strings.NewReader(servers))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		t.Fatalf("--mcp-config %q: %v", servers, err)
	}
	return c.MCPServers
}

// startPermissions decodes the permissions of the settings JSON that
// StartCommand gives, every rule list by its name.
func startPermissions(t *testing.T) map[string][]string {
	t.Helper()
	var s struct {
		Permissions map[string][]string `json:"permissions"`
	}
	settings := startSettings(t, "/usr/local/bin/aphelion")
	if err := json.Unmarshal([]byte(settings), &s); err != nil {
		t.Fatalf("settings %q: %v", settings, err)
	}
	return s.Permissions
}

// The start command gives the server aphelion, which runs the absolute path
// of the binary, here one with a space and a ', with the one argument mcp,
// as an argument list; it names no folder and no session, and writes no file
// (mcp requirement "Sessions that aphelion starts get the tools", scenario
// "Start command").
func TestStartCommandServer(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(t.TempDir(), "my bin's")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "aphelion")
	standInBinary(t, bin, "ran")

	servers := startServers(t, bin)
	s, ok := servers["aphelion"]
	if len(servers) != 1 || !ok || s.Command != bin || !reflect.DeepEqual(s.Args, []string{"mcp"}) {
		t.Fatalf("--mcp-config servers = %+v, want only aphelion running %q mcp", servers, bin)
	}
	ran := filepath.Join(t.TempDir(), "ran")
	cmd := exec.Command(s.Command, s.Args...)
	cmd.Env = []string{"RAN=" + ran}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s: %v %s", s.Command, err, out)
	}
	if b, err := os.ReadFile(ran); err != nil || string(b) != "ran\nmcp\n" {
		t.Errorf("the server's command ran the stand-in with %q (%v), want ran and mcp", b, err)
	}
	if entries, err := os.ReadDir(home); err != nil || len(entries) != 0 {
		t.Errorf("the home folder holds %v (%v) after StartCommand, want nothing", entries, err)
	}
}

// The settings allow each of the nine tools by its full name and hold no
// other rule, no wildcard and no permission mode, so that a deny or ask rule
// of the user's or an organisation's still decides (mcp requirements "The
// tools run without a question in sessions that aphelion starts", scenario
// "Rules in the start command", and "A rule that denies a tool wins").
func TestStartCommandPermissions(t *testing.T) {
	want := []string{
		"mcp__aphelion__sessions", "mcp__aphelion__search", "mcp__aphelion__get", "mcp__aphelion__neighbors",
		"mcp__aphelion__write", "mcp__aphelion__link", "mcp__aphelion__tag", "mcp__aphelion__supersede", "mcp__aphelion__retract",
	}
	if got := startPermissions(t); len(got) != 1 || !reflect.DeepEqual(got["allow"], want) {
		t.Errorf("permissions = %q, want only allow %q", got, want)
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal([]byte(startSettings(t, "/usr/local/bin/aphelion")), &top); err != nil {
		t.Fatal(err)
	}
	if len(top) != 2 || top["hooks"] == nil || top["permissions"] == nil {
		t.Errorf("--settings holds %d keys, want only hooks and permissions", len(top))
	}
}

// The rules name exactly the tools that the server lists, under the server's
// name, so that a later tool cannot be forgotten (mcp requirement "The tools
// run without a question in sessions that aphelion starts", scenario "Every
// tool is named").
func TestStartCommandNamesEveryTool(t *testing.T) {
	ctx := context.Background()
	st, ct := sdk.NewInMemoryTransports()
	ss, err := mcp.New(mcp.Config{}).Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ss.Close() }()
	cs, err := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "v0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cs.Close() }()
	res, err := cs.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	var listed []string
	for _, tool := range res.Tools {
		listed = append(listed, "mcp__"+mcp.Name+"__"+tool.Name)
	}
	allowed := startPermissions(t)["allow"]
	if slices.Sort(listed); !slices.Equal(listed, slices.Sorted(slices.Values(allowed))) {
		t.Errorf("allow names %q, the server lists %q", allowed, listed)
	}
	if _, ok := startServers(t, "/usr/local/bin/aphelion")[mcp.Name]; !ok {
		t.Errorf("--mcp-config has no server named %q", mcp.Name)
	}
}

// The permission lines that docs/agent-tools.md gives for Claude Code, the
// one JSON block in it with permissions.allow, hold the same rules as the
// start command, so the two cannot drift apart (mcp requirement "A rule that
// denies a tool wins", scenario "The documented lines").
func TestStartCommandDocumentedPermissions(t *testing.T) {
	doc, err := os.ReadFile("../../../docs/agent-tools.md")
	if err != nil {
		t.Fatal(err)
	}
	var documented []map[string][]string
	for _, part := range strings.Split(string(doc), "\n```json\n")[1:] {
		block, _, _ := strings.Cut(part, "\n```\n")
		var s struct {
			Permissions map[string][]string `json:"permissions"`
		}
		if err := json.Unmarshal([]byte(block), &s); err != nil {
			t.Fatalf("a JSON block of docs/agent-tools.md: %v\n%s", err, block)
		}
		if s.Permissions["allow"] != nil {
			documented = append(documented, s.Permissions)
		}
	}
	if want := startPermissions(t); len(documented) != 1 || !reflect.DeepEqual(documented[0], want) {
		t.Errorf("docs/agent-tools.md gives the permissions %q, want one block with the start command's %q", documented, want)
	}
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
