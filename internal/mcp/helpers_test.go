package mcp

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aphelion-labs/aphelion/internal/feed"
	hubserver "github.com/aphelion-labs/aphelion/internal/hub"
	"github.com/aphelion-labs/aphelion/internal/hubdb"
	"github.com/aphelion-labs/aphelion/internal/kb"
	"github.com/aphelion-labs/aphelion/internal/tickets"
)

const testMachine = "ana-laptop"

// byID is a Caller that finds the session with its id, as an adapter would
// find the agent's.
type byID string

func (id byID) Find(_ string, evs []feed.Event) (feed.Event, bool) {
	for _, ev := range evs {
		if ev.SessionID == string(id) {
			return ev, true
		}
	}
	return feed.Event{}, false
}

// testHub is a hub with its database under a temporary folder, served on a
// Unix socket as the daemon serves it.
type testHub struct {
	*hubserver.Hub
	sock string
}

// serveHub serves a hub with the database at dbPath on the socket sock.
func serveHub(t *testing.T, dbPath, sock string) *testHub {
	t.Helper()
	db := hubdb.Open(dbPath)
	t.Cleanup(func() { _ = db.Close() })
	h := hubserver.New(tickets.New(tickets.Options{}), db, kb.New(db, testMachine, time.Now))
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: h.Handler()}
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(func() { _ = srv.Close() })
	return &testHub{Hub: h, sock: sock}
}

// newHub serves a hub in a new temporary folder that lists sessions.
func newHub(t *testing.T, sessions ...feed.Event) *testHub {
	t.Helper()
	dir := t.TempDir()
	h := serveHub(t, hubdb.Path(dir, ""), filepath.Join(dir, "hub.sock"))
	h.publish(t, sessions...)
	return h
}

func (h *testHub) publish(t *testing.T, sessions ...feed.Event) {
	t.Helper()
	if err := h.Publish(sessions); err != nil {
		t.Fatal(err)
	}
}

// session is a working Claude Code session of this machine in cwd.
func session(id, cwd string) feed.Event {
	return feed.Event{
		Schema: feed.Schema, Machine: testMachine, Type: "snapshot", Agent: "claude-code",
		SessionID: id, Status: "working", CWD: cwd,
	}
}

// connect starts the server of c and connects a client to it through
// in-memory transports.
func connect(t *testing.T, c Config) *sdk.ClientSession {
	t.Helper()
	ctx := context.Background()
	st, ct := sdk.NewInMemoryTransports()
	ss, err := New(c).Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ss.Close() })
	cs, err := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "v0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

// call calls the tool name with args and returns its text and whether it is
// an error.
func call(t *testing.T, cs *sdk.ClientSession, name string, args map[string]any) (string, bool) {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &sdk.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	var b strings.Builder
	for _, c := range res.Content {
		if tc, ok := c.(*sdk.TextContent); ok {
			b.WriteString(tc.Text)
		}
	}
	return b.String(), res.IsError
}

// answer calls the tool name with args, fails unless it answers without an
// error, and decodes the answer.
func answer(t *testing.T, cs *sdk.ClientSession, name string, args map[string]any) map[string]any {
	t.Helper()
	text, isErr := call(t, cs, name, args)
	if isErr {
		t.Fatalf("%s %v: error %s", name, args, text)
	}
	var v map[string]any
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		t.Fatalf("%s: answer %q is not a JSON object: %v", name, text, err)
	}
	return v
}

// everyCall is a call of each of the nine tools with the fields it needs.
var everyCall = []struct {
	tool string
	args map[string]any
}{
	{"sessions", map[string]any{}},
	{"search", map[string]any{"q": []string{"checkout"}}},
	{"get", map[string]any{"id": "note-1"}},
	{"neighbors", map[string]any{"id": "note-1"}},
	{"write", map[string]any{"title": "Checkout times out after 30 seconds"}},
	{"link", map[string]any{"from": "note-1", "to": "note-2"}},
	{"tag", map[string]any{"node": "note-1", "tags": []string{"#checkout"}}},
	{"supersede", map[string]any{"old": "note-1", "new": "note-2"}},
	{"retract", map[string]any{"node": "note-1"}},
}

// realDir makes dir and returns it with symbolic links resolved.
func realDir(t *testing.T, dir string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	p, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	return p
}
