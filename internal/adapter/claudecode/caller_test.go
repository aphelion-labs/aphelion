package claudecode

import (
	"cmp"
	"testing"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/session"
)

// listed is a Claude Code session of the hub's list.
func listed(id, machine, status string, pid int) feed.Event {
	return feed.Event{Agent: agentName, SessionID: id, Machine: machine, Status: status, PID: pid}
}

// Requirement "The calling session is found from the agent's process", with
// a fake hub list.
func TestCallerFind(t *testing.T) {
	const parent, other = 4242, 5151
	for _, tc := range []struct {
		name   string
		client string // "" for Claude Code
		caller Caller
		list   []feed.Event
		want   string // the session found; "" for none
	}{
		{
			name:   "parent process",
			caller: Caller{Machine: "ana-laptop", Parent: parent},
			list: []feed.Event{
				listed("s-other", "ana-laptop", session.StatusWorking, other),
				listed("s-1", "ana-laptop", session.StatusIdle, parent),
			},
			want: "s-1",
		},
		{
			name:   "after the session id changed",
			caller: Caller{Machine: "ana-laptop", Parent: parent, SessionID: "s-old"},
			list: []feed.Event{
				listed("s-old", "ana-laptop", session.StatusExited, parent),
				listed("s-new", "ana-laptop", session.StatusWorking, parent),
			},
			want: "s-new",
		},
		{
			name:   "session id from the environment",
			caller: Caller{Machine: "ana-laptop", Parent: parent, SessionID: "s-env"},
			list: []feed.Event{
				listed("s-other", "ana-laptop", session.StatusWorking, other),
				listed("s-env", "ana-laptop", session.StatusWorking, other+1),
			},
			want: "s-env",
		},
		{
			// As opencode does that was started from a shell in s-env.
			name:   "another program that inherited the session id",
			client: "opencode",
			caller: Caller{Machine: "ana-laptop", Parent: parent, SessionID: "s-env"},
			list:   []feed.Event{listed("s-env", "ana-laptop", session.StatusWorking, other)},
		},
		{
			name:   "the parent's process on another machine",
			caller: Caller{Machine: "ana-laptop", Parent: parent},
			list:   []feed.Event{listed("s-far", "ana-desktop", session.StatusWorking, parent)},
		},
		{
			name:   "two live sessions with the parent's process",
			caller: Caller{Machine: "ana-laptop", Parent: parent, SessionID: "s-env"},
			list: []feed.Event{
				listed("s-a", "ana-laptop", session.StatusWorking, parent),
				listed("s-b", "ana-laptop", session.StatusWorking, parent),
				listed("s-env", "ana-laptop", session.StatusWorking, other),
			},
			want: "s-env",
		},
		{
			name:   "no session",
			caller: Caller{Machine: "ana-laptop", Parent: parent},
			list:   []feed.Event{listed("s-other", "ana-laptop", session.StatusWorking, other)},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ev, ok := tc.caller.Find(cmp.Or(tc.client, "claude-code"), tc.list)
			if ok != (tc.want != "") || ev.SessionID != tc.want {
				t.Errorf("Find = %q, %v; want %q", ev.SessionID, ok, tc.want)
			}
			if ok && ev.Agent != agentName {
				t.Errorf("Find gave agent %q, want %q", ev.Agent, agentName)
			}
		})
	}
}

// ThisCaller reads the parent process and CLAUDE_CODE_SESSION_ID.
func TestThisCaller(t *testing.T) {
	t.Setenv(sessionIDEnv, "s-env")
	c := ThisCaller("ana-laptop")
	if c.Machine != "ana-laptop" || c.SessionID != "s-env" || c.Parent <= 0 {
		t.Errorf("ThisCaller = %+v, want machine ana-laptop, session s-env and a parent process", c)
	}
}
