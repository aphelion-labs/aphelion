package claudecode

import (
	"bytes"
	"encoding/json"
	"strings"
)

// program is the Claude Code command, found on PATH, which the window starts
// with nothing but aphelion's hooks, aphelion's agent tools and the rule that
// lets those run (owner decisions, issue #10, 2026-12-26, OD 5, and issue #7,
// 2026-12-26; draft ADRs 0036 and 0046).
const program = "claude"

// settingsFlag gives Claude Code settings that add to the user's own, so no
// file of the user's changes (requirement "The user's agent settings stay as
// they are", draft ADR 0035).
const settingsFlag = "--settings"

// mcpConfigFlag gives Claude Code aphelion's server for this session only, so
// no file of the user's changes (requirement "Sessions that aphelion starts
// get the tools"; draft ADR 0046).
const mcpConfigFlag = "--mcp-config"

// mcpServer is the name of aphelion's server, which starts the full name of
// each of its tools, as in mcp__aphelion__search (design.md of change 7, D2;
// draft ADR 0047).
const mcpServer = "aphelion"

// mcpTools are the nine tools of `aphelion mcp`, which run without a question
// in the sessions that aphelion starts, those that write too (owner decision,
// issue #7, 2026-12-26; draft ADR 0046). Each is allowed by its full name and
// never with a wildcard, so that a later tool runs without a question only
// when somebody decides it.
var mcpTools = []string{"sessions", "search", "get", "neighbors", "write", "link", "tag", "supersede", "retract"}

// anyTool and waitNotifications are the matchers of the seven hooks of
// docs/daemon.md, section "Hooks".
const (
	anyTool           = "*"
	waitNotifications = "permission_prompt|idle_prompt|agent_needs_input"
)

// hookMatchers names each of the seven hooks of docs/daemon.md with its
// matcher; "" is a hook without one.
var hookMatchers = map[string]string{
	"PreToolUse":         anyTool,
	"PermissionRequest":  anyTool,
	"Notification":       waitNotifications,
	"PostToolUse":        anyTool,
	"PostToolUseFailure": anyTool,
	"Stop":               "",
	"UserPromptSubmit":   "",
}

// hookGroup and commandHook are the form of a hook in Claude Code's settings.
type (
	hookGroup struct {
		Matcher string        `json:"matcher,omitempty"`
		Hooks   []commandHook `json:"hooks"`
	}
	commandHook struct {
		Type    string `json:"type"`
		Command string `json:"command"`
	}
)

// Starter starts Claude Code in aphelion's window; it implements
// session.Starter.
type Starter struct{}

// StartCommand returns `claude --settings <json> --mcp-config <json>`. The
// settings hold the seven hooks of docs/daemon.md as command hooks that run
// `<aphelion> hook claude-code` (draft ADRs 0035 and 0036), and
// permissions.allow with the full name of each of aphelion's tools and no
// other rule (draft ADR 0046). Claude Code runs a command hook through a
// shell, so the path is quoted for one (D7); it starts the server `aphelion`,
// `<aphelion> mcp`, as an argument list, so the path is given as it is
// (design.md of change 7, D1).
func (Starter) StartCommand(aphelion string) (string, []string) {
	hook := []commandHook{{Type: "command", Command: shellQuote(aphelion) + " hook " + agentName}}
	hooks := make(map[string][]hookGroup, len(hookMatchers))
	for event, matcher := range hookMatchers {
		hooks[event] = []hookGroup{{Matcher: matcher, Hooks: hook}}
	}
	allow := make([]string, len(mcpTools))
	for i, tool := range mcpTools {
		allow[i] = "mcp__" + mcpServer + "__" + tool
	}
	settings := map[string]any{"hooks": hooks, "permissions": map[string][]string{"allow": allow}}
	servers := map[string]any{"mcpServers": map[string]any{mcpServer: map[string]any{"command": aphelion, "args": []string{"mcp"}}}}
	return program, []string{settingsFlag, compactJSON(settings), mcpConfigFlag, compactJSON(servers)}
}

// compactJSON is v as JSON on one line, with the path as it is, for a reader
// of the command line.
func compactJSON(v any) string {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	// Maps of strings to strings, slices and plain structs always encode.
	_ = enc.Encode(v)
	return strings.TrimSuffix(b.String(), "\n")
}

// shellQuote quotes s as one word for a POSIX shell: in single quotes, each
// single quote in it closed, escaped with a backslash and opened again.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
