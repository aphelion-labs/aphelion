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

// The built binary serves the nine tools over stdio to the go-sdk client,
// and each call reaches a hub in a temporary folder that lists this test as
// the Claude Code session that started the server (AC9; requirement
// "aphelion serves the agent tools over stdio"). No agent runs.
func TestMCPOverStdio(t *testing.T) {
	bin := aphelionBinary(t)
	// A short folder of its own: a socket path has at most 108 bytes (man 7
	// unix), and t.TempDir() can be longer.
	runtimeDir, err := os.MkdirTemp("", "aph-mcp")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(runtimeDir) })
	folder := filepath.Join(t.TempDir(), "notes")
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
	// The server's parent is this test, so the adapter finds this session.
	if err := h.Publish([]feed.Event{{
		Schema: feed.Schema, Machine: host, Type: "snapshot", Agent: "claude-code",
		SessionID: "s-1", Status: "working", PID: os.Getpid(), CWD: folder,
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
	cmd.Env = []string{"XDG_RUNTIME_DIR=" + runtimeDir, "HOME=" + t.TempDir(), "PATH=" + os.Getenv("PATH")}
	ctx := context.Background()
	cs, err := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "v0"}, nil).Connect(ctx, &sdk.CommandTransport{Command: cmd}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cs.Close() })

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
		r, err := cs.CallTool(ctx, &sdk.CallToolParams{Name: c.tool, Arguments: c.args})
		if err != nil {
			t.Fatalf("%s: %v", c.tool, err)
		}
		var text strings.Builder
		for _, content := range r.Content {
			if tc, ok := content.(*sdk.TextContent); ok {
				text.WriteString(tc.Text)
			}
		}
		if r.IsError || !strings.Contains(text.String(), c.want) {
			t.Errorf("%s %v: %s (error %v), want an answer with %s", c.tool, c.args, text.String(), r.IsError, c.want)
		}
	}
}
