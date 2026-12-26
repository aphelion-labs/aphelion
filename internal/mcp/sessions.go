package mcp

import (
	"context"
	"net/url"

	"github.com/google/jsonschema-go/jsonschema"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// sessionsIn is the input of sessions: where to go on in the list, which
// the tool pages itself, because the hub does not (design.md, D4).
type sessionsIn struct {
	Start int `json:"start,omitempty" jsonschema:"Where to go on, as cut or next in the answer before said."`
}

// addSessions adds the tool sessions: the sessions of the project of the
// server's folder, from GET /sessions?folder=, each without raw, which holds
// data of one agent (design.md, D7; requirement "The sessions tool lists
// the sessions of the caller's project"; ADR 0009).
func (s *server) addSessions(srv *sdk.Server) {
	add(srv, &sdk.Tool{
		Name: "sessions", Annotations: readOnly,
		Description: "List the agent sessions of this project and what each one is doing: its status (working, idle, waiting for its user, or exited), " +
			"its folder, its branch if it has one, and its latest activity. Use it to see who else works here, before you start something that may overlap, " +
			"and when your user asks what is going on. For what the sessions decided or found out, use search.",
	}, theSessions, func(p map[string]*jsonschema.Schema) {
		p["start"].Minimum = atLeastOne
	}, func(ctx context.Context, in sessionsIn) ([]byte, error) {
		b, err := s.hub.get(ctx, "/sessions", url.Values{"folder": {s.folder}})
		if err != nil {
			return nil, err
		}
		v, err := parse(b)
		if err != nil {
			return nil, err
		}
		list := v.get("sessions")
		for _, ev := range list.items {
			ev.drop("raw")
		}
		list.from(in.Start)
		return v.encode(nil), nil
	})
}
