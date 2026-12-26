package mcp

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/jsonschema-go/jsonschema"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/kb"
)

// Name is the server's name, which the agent puts before each tool's, as in
// mcp__aphelion__search (design.md, D2; draft ADR 0047).
const Name = "aphelion"

// sourceAgent is the source of every call that stores something (requirement
// "A write records the calling session").
const sourceAgent = "agent"

// Caller finds the session that calls the server among the sessions that the
// hub lists. The adapter of the agent implements it, so that this package
// knows no agent (ADR 0013; draft ADR 0049).
type Caller interface {
	// Find returns the calling session, and false when none of evs is it.
	Find(evs []feed.Event) (feed.Event, bool)
}

// Config is what the server is started with.
type Config struct {
	Version string // the version of the aphelion binary
	Socket  string // the hub's socket; "" when XDG_RUNTIME_DIR is not set
	Folder  string // the folder the server was started in, read once at its start
	Caller  Caller
}

// server answers the tools' calls for one agent session.
type server struct {
	hub    hub
	folder string
	caller Caller
}

// New returns the server with the nine tools (requirement "aphelion serves
// the agent tools over stdio"). It keeps nothing of the hub between calls.
func New(c Config) *sdk.Server {
	s := &server{hub: hub{c.Socket}, folder: c.Folder, caller: c.Caller}
	srv := sdk.NewServer(&sdk.Implementation{Name: Name, Version: c.Version}, nil)
	s.addSessions(srv)
	s.addReads(srv)
	s.addWrites(srv)
	return srv
}

// add adds the tool t, whose call returns the hub's answer, which reaches
// what, to srv. Its input schema is inferred from In and refuses every
// property that In does not list, before the call reaches the hub
// (requirement "No tool takes a folder, a session or an agent"); edit adds
// what Go types cannot say, such as enumerations.
func add[In any](srv *sdk.Server, t *sdk.Tool, what string, edit func(props map[string]*jsonschema.Schema),
	call func(context.Context, In) ([]byte, error),
) {
	s, err := jsonschema.For[In](nil)
	if err != nil {
		panic(err) // the types below always have a schema
	}
	if edit != nil {
		edit(s.Properties)
	}
	t.InputSchema = s
	// The answer is sent once, as text: an output of the typed handler would
	// add the same JSON again as structured content (design.md, D4).
	sdk.AddTool(srv, t, func(ctx context.Context, _ *sdk.CallToolRequest, in In) (*sdk.CallToolResult, any, error) {
		b, err := call(ctx, in)
		if err != nil {
			return nil, nil, errors.New(say(err, what))
		}
		return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: string(b)}}}, nil, nil
	})
}

// enum is the enumeration of values in a schema.
func enum(values ...string) []any {
	e := make([]any, len(values))
	for i, v := range values {
		e[i] = v
	}
	return e
}

// readOnly marks the tools that only read, sessions, search, get and
// neighbors (requirement "Read tools are marked as reading only"; design.md,
// D2).
var readOnly = &sdk.ToolAnnotations{ReadOnlyHint: true}

// atLeastOne is the minimum of every whole number in a schema, as the hub
// reads a count or a start (design.md, D3, "The fields"; kb.ParsePlace).
var atLeastOne = jsonschema.Ptr(1.0)

// callerOf asks the hub for its sessions and returns who makes a call that
// stores something: the calling session's agent and id, with source agent
// (requirement "Without a known session writes are refused").
func (s *server) callerOf(ctx context.Context) (kb.Caller, error) {
	b, err := s.hub.get(ctx, "/sessions", nil)
	if err != nil {
		return kb.Caller{}, err
	}
	var list struct {
		Sessions []feed.Event `json:"sessions"`
	}
	if err := json.Unmarshal(b, &list); err != nil {
		return kb.Caller{}, err
	}
	ev, ok := s.caller.Find(list.Sessions)
	if !ok {
		return kb.Caller{}, errNoSession
	}
	return kb.Caller{Agent: ev.Agent, Session: ev.SessionID, Source: sourceAgent}, nil
}
