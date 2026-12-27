package claudecode

import (
	"os"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/session"
)

// sessionIDEnv is the variable in which Claude Code gives a stdio MCP server
// the id of its session (https://code.claude.com/docs/en/env-vars, checked
// 2026-12-26; design.md of change 7, D6).
const sessionIDEnv = "CLAUDE_CODE_SESSION_ID"

// mcpName is the name that Claude Code gives itself as an MCP client
// (clientInfo; https://github.com/apify/mcp-client-capabilities, which lists
// clients by it, checked 2026-12-27; draft ADR 0049).
const mcpName = "claude-code"

// Caller finds the Claude Code session that started `aphelion mcp` among the
// sessions that the hub lists (requirement "The calling session is found from
// the agent's process"; draft ADR 0049).
type Caller struct {
	Machine   string // this machine's name, as its feed events carry it
	Parent    int    // the server's parent process, Claude Code itself
	SessionID string // the value of CLAUDE_CODE_SESSION_ID; "" when it is not set
}

// ThisCaller is the Caller of the running process on machine.
func ThisCaller(machine string) Caller {
	return Caller{Machine: machine, Parent: os.Getppid(), SessionID: os.Getenv(sessionIDEnv)}
}

// Find returns the one session of this machine that has not ended and whose
// process is the server's parent: after /clear the old session is listed as
// exited with the same process, and a process number can be used again (D6,
// as in design.md of change 10, D1). Without exactly one, it returns the
// session whose id is SessionID, and false when there is none either. That
// counts only when the calling program, client, is Claude Code: every other
// one that was started from a shell in a session inherits the variable
// (issue #127).
func (c Caller) Find(client string, evs []feed.Event) (feed.Event, bool) {
	var found []feed.Event
	for _, ev := range evs {
		if ev.PID == c.Parent && ev.Machine == c.Machine && ev.Status != session.StatusExited {
			found = append(found, ev)
		}
	}
	if len(found) == 1 {
		return found[0], true
	}
	for _, ev := range evs {
		if client == mcpName && c.SessionID != "" && ev.SessionID == c.SessionID {
			return ev, true
		}
	}
	return feed.Event{}, false
}
