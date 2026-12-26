package claudecode

import (
	"bytes"
	"encoding/json"
	"strings"
)

// program is the Claude Code command, found on PATH, which the window starts
// with nothing but aphelion's hooks (owner decision, issue #10, 2026-12-26,
// OD 5; draft ADR 0036).
const program = "claude"

// settingsFlag gives Claude Code settings that add to the user's own, so no
// file of the user's changes (requirement "The user's agent settings stay as
// they are", draft ADR 0035).
const settingsFlag = "--settings"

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

// StartCommand returns `claude --settings <json>`, the JSON holding the seven
// hooks of docs/daemon.md as command hooks that run `<aphelion> hook
// claude-code` (draft ADRs 0035 and 0036). Claude Code runs a command hook
// through a shell, so the path is quoted for one (D7).
func (Starter) StartCommand(aphelion string) (string, []string) {
	hook := []commandHook{{Type: "command", Command: shellQuote(aphelion) + " hook " + agentName}}
	hooks := make(map[string][]hookGroup, len(hookMatchers))
	for event, matcher := range hookMatchers {
		hooks[event] = []hookGroup{{Matcher: matcher, Hooks: hook}}
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false) // the path as it is, for a reader of the command line
	// Maps of strings to plain structs always encode.
	_ = enc.Encode(map[string]any{"hooks": hooks})
	return program, []string{settingsFlag, strings.TrimSuffix(b.String(), "\n")}
}

// shellQuote quotes s as one word for a POSIX shell: in single quotes, each
// single quote in it closed, escaped with a backslash and opened again.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
