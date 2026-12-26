package mcp

import (
	"context"
	"net/url"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// sessionsIn is the input of sessions, which takes nothing.
type sessionsIn struct{}

// addSessions adds the tool sessions: the sessions of the project of the
// server's folder, from GET /sessions?folder= (design.md, D7; requirement
// "The sessions tool lists the sessions of the caller's project").
func (s *server) addSessions(srv *sdk.Server) {
	add(srv, &sdk.Tool{
		Name: "sessions",
		Description: "List the agent sessions of this project and what each one is doing: its status (working, idle, waiting for its user, or exited), " +
			"its folder, its branch if it has one, and its latest activity. Use it to see who else works here, before you start something that may overlap, " +
			"and when your user asks what is going on. For what the sessions decided or found out, use search.",
	}, theSessions, nil, func(ctx context.Context, _ sessionsIn) ([]byte, error) {
		return s.hub.get(ctx, "/sessions", url.Values{"folder": {s.folder}})
	})
}
