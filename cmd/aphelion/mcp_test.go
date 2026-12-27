package main

import (
	"context"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aphelion-labs/aphelion/internal/daemon"
	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/hub"
	"github.com/aphelion-labs/aphelion/internal/hubdb"
	"github.com/aphelion-labs/aphelion/internal/kb"
	"github.com/aphelion-labs/aphelion/internal/tickets"
)

// mcpClient is a go-sdk client named name that has started the built binary
// as its server, with env, in a new folder. The server reaches a hub in a
// temporary folder that lists the Claude Code session s-1 of the process pid
// in that folder. No agent runs.
func mcpClient(t *testing.T, name string, pid int, env ...string) (cs *sdk.ClientSession, folder string) {
	t.Helper()
	bin := aphelionBinary(t)
	// A short folder of its own: a socket path has at most 108 bytes (man 7
	// unix), and t.TempDir() can be longer.
	runtimeDir, err := os.MkdirTemp("", "aph-mcp")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(runtimeDir) })
	folder = filepath.Join(t.TempDir(), "notes")
	if err := os.Mkdir(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	if folder, err = filepath.EvalSymlinks(folder); err != nil {
		t.Fatal(err)
	}
	host, err := os.Hostname()
	if err != nil {
		t.Fatal(err)
	}

	sock := daemon.HubSocket(runtimeDir)
	if err := os.MkdirAll(filepath.Dir(sock), 0o700); err != nil {
		t.Fatal(err)
	}
	db := hubdb.Open(hubdb.Path(t.TempDir(), ""))
	t.Cleanup(func() { _ = db.Close() })
	h := hub.New(tickets.New(tickets.Options{}), db, kb.New(db, host, time.Now))
	if err := h.Publish([]feed.Event{{
		Schema: feed.Schema, Machine: host, Type: "snapshot", Agent: "claude-code",
		SessionID: "s-1", Status: "working", PID: pid, CWD: folder,
	}}); err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: h.Handler()}
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(func() { _ = srv.Close() })

	cmd := exec.Command(bin, "mcp")
	cmd.Dir = folder
	cmd.Env = append([]string{"XDG_RUNTIME_DIR=" + runtimeDir, "HOME=" + t.TempDir(), "PATH=" + os.Getenv("PATH")}, env...)
	cs, err = sdk.NewClient(&sdk.Implementation{Name: name, Version: "v0"}, nil).Connect(context.Background(), &sdk.CommandTransport{Command: cmd}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs, folder
}

// mcpCall calls a tool and returns its text and whether it is an error.
func mcpCall(t *testing.T, cs *sdk.ClientSession, tool string, args map[string]any) (string, bool) {
	t.Helper()
	r, err := cs.CallTool(context.Background(), &sdk.CallToolParams{Name: tool, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", tool, err)
	}
	var text strings.Builder
	for _, content := range r.Content {
		if tc, ok := content.(*sdk.TextContent); ok {
			text.WriteString(tc.Text)
		}
	}
	return text.String(), r.IsError
}

// The session id in the environment names the session only for Claude Code
// itself: every program that is started from a shell inside a Claude Code
// session inherits it (issue #127; requirements "The calling session is found
// from the agent's process", scenario "Session id from the environment", and
// "Without a known session writes are refused").
func TestMCPWithAnInheritedSessionID(t *testing.T) {
	for _, c := range []struct {
		client string
		writes bool
	}{{"claude-code", true}, {"opencode", false}} {
		t.Run(c.client, func(t *testing.T) {
			// The session is another process, not the one that starts the server.
			cs, folder := mcpClient(t, c.client, os.Getppid(), "CLAUDE_CODE_SESSION_ID=s-1")
			text, isErr := mcpCall(t, cs, "write", map[string]any{"title": "Refunds take five days"})
			if c.writes && (isErr || !strings.Contains(text, `"session":"s-1"`)) {
				t.Errorf("write: %s (error %v), want the note of s-1", text, isErr)
			}
			if !c.writes && (!isErr || !strings.Contains(text, "aphelion does not see this session") || !strings.Contains(text, "Nothing was saved.")) {
				t.Errorf("write: %s (error %v), want it refused", text, isErr)
			}
			text, isErr = mcpCall(t, cs, "search", map[string]any{"q": []string{"refunds"}})
			if isErr || !strings.Contains(text, `"project":"`+folder+`"`) || strings.Contains(text, "Refunds take five days") != c.writes {
				t.Errorf("search: %s (error %v), want an answer, with the note: %v", text, isErr, c.writes)
			}
		})
	}
}

// The built binary serves the nine tools over stdio to the go-sdk client,
// and each call reaches a hub that lists this test as the Claude Code session
// that started the server (AC9; requirement "aphelion serves the agent tools
// over stdio").
func TestMCPOverStdio(t *testing.T) {
	ctx := context.Background()
	cs, folder := mcpClient(t, "test", os.Getpid())
	res, err := cs.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range res.Tools {
		names = append(names, tool.Name)
	}
	slices.Sort(names)
	if want := []string{"get", "link", "neighbors", "retract", "search", "sessions", "supersede", "tag", "write"}; !slices.Equal(names, want) {
		t.Fatalf("tools %q, want %q", names, want)
	}

	// The hub numbers every node in one row: dec-1, note-2 and dec-3.
	for _, c := range []struct {
		tool string
		args map[string]any
		want string // in the answer
	}{
		{"write", map[string]any{"label": "decision", "title": "Refunds take five days"}, `"session":"s-1"`},
		{"write", map[string]any{"title": "Refunds wait for the bank"}, `"id":"note-2"`},
		{"sessions", map[string]any{}, `"session_id":"s-1"`},
		{"search", map[string]any{"q": []string{"refunds"}}, `"project":"` + folder + `"`},
		{"get", map[string]any{"id": "dec-1"}, `"title":"Refunds take five days"`},
		{"neighbors", map[string]any{"id": "dec-1"}, `"links":[`},
		{"link", map[string]any{"from": "note-2", "label": "depends on", "to": "dec-1"}, `"label":"depends on"`},
		{"tag", map[string]any{"node": "note-2", "tags": []string{"#bank"}}, `"tag":"#bank"`},
		{"write", map[string]any{"label": "decision", "title": "Refunds take three days"}, `"id":"dec-3"`},
		{"supersede", map[string]any{"old": "dec-1", "new": "dec-3"}, `"status":"superseded"`},
		{"retract", map[string]any{"node": "note-2"}, `"status":"retracted"`},
	} {
		if text, isErr := mcpCall(t, cs, c.tool, c.args); isErr || !strings.Contains(text, c.want) {
			t.Errorf("%s %v: %s (error %v), want an answer with %s", c.tool, c.args, text, isErr, c.want)
		}
	}
}
