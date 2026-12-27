package mcp

import (
	"bytes"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aphelion-labs/aphelion/internal/hubdb"
)

// staleSocket leaves a socket file in a new folder that nobody listens on,
// as a daemon that ended without removing it does, and returns its path.
func staleSocket(t *testing.T) string {
	t.Helper()
	sock := filepath.Join(t.TempDir(), "hub.sock")
	ln, err := net.ListenUnix("unix", &net.UnixAddr{Name: sock, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	ln.SetUnlinkOnClose(false)
	if err := ln.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(sock); err != nil {
		t.Fatal(err)
	}
	return sock
}

// Requirement "A tool says what to do when the daemon does not run" (AC6;
// design.md, D8): every tool, with no socket, a stale socket and no
// XDG_RUNTIME_DIR, answers with the error that says what to do next.
func TestDaemonNotRunning(t *testing.T) {
	t.Parallel()
	notRunningFor := func(tool string) string {
		if tool == "sessions" {
			return fmt.Sprintf(notRunning, "the sessions")
		}
		return fmt.Sprintf(notRunning, "the knowledge base")
	}
	for _, tc := range []struct {
		name string
		sock string
		want func(tool string) string
	}{
		{"no socket", filepath.Join(t.TempDir(), "hub.sock"), notRunningFor},
		{"stale socket", staleSocket(t), notRunningFor},
		{"no runtime folder", "", func(string) string { return noRuntimeDir }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cs := connect(t, Config{Socket: tc.sock, Folder: t.TempDir(), Caller: byID("s-1")})
			for _, c := range everyCall {
				text, isErr := call(t, cs, c.tool, c.args)
				if want := tc.want(c.tool); !isErr || text != want {
					t.Errorf("%s: %q (error %v), want the error %q", c.tool, text, isErr, want)
				}
			}
		})
	}
	// Scenario "No daemon", word for word.
	if got := notRunningFor("search"); got != `aphelion's daemon is not running, so the knowledge base cannot be reached. `+
		`Ask your user to start it with "aphelion daemon". Nothing was read or saved.` {
		t.Errorf("the error of no daemon is %q, not the one of the scenario \"No daemon\"", got)
	}
}

// Same requirement as TestListingTheTools, scenario "Daemon starts later":
// the server starts while no daemon runs and asks the hub again on the next
// call.
func TestDaemonStartsLater(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	sock := filepath.Join(dir, "hub.sock")
	folder := t.TempDir()
	cs := connect(t, Config{Socket: sock, Folder: folder, Caller: byID("s-1")})
	if text, isErr := call(t, cs, "search", map[string]any{"q": []string{"checkout"}}); !isErr {
		t.Fatalf("search before the daemon started: %q, want an error", text)
	}
	h := serveHub(t, hubdb.Path(dir, ""), sock)
	h.publish(t, session("s-1", folder))
	v := answer(t, cs, "search", map[string]any{"q": []string{"checkout"}})
	if _, ok := v["results"]; !ok {
		t.Errorf("search after the daemon started: %v, want the hub's answer", v)
	}
}

// Requirement "A tool passes on why the hub refused".
func TestHubRefusals(t *testing.T) {
	t.Parallel()
	t.Run("knowledge is off", func(t *testing.T) {
		dir := t.TempDir()
		path := hubdb.Path(dir, "")
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, bytes.Repeat([]byte("the shop's notes, not a database\n"), 100), 0o600); err != nil {
			t.Fatal(err)
		}
		folder := t.TempDir()
		serveHub(t, path, filepath.Join(dir, "hub.sock")).publish(t, session("s-1", folder))
		cs := connect(t, Config{Socket: filepath.Join(dir, "hub.sock"), Folder: folder, Caller: byID("s-1")})
		text, isErr := call(t, cs, "search", map[string]any{"q": []string{"checkout"}})
		if !isErr || !strings.Contains(text, "KNOWLEDGE AND PROJECTS ARE OFF") || !strings.Contains(text, "Tell your user.") {
			t.Errorf("search: %q (error %v), want the hub's message that knowledge is off", text, isErr)
		}
	})

	t.Run("a plan cannot be replaced", func(t *testing.T) {
		folder := realDir(t, t.TempDir())
		h := newHub(t, session("s-1", folder))
		cs := connect(t, Config{Socket: h.sock, Folder: folder, Caller: byID("s-1")})
		id := func(v map[string]any) string {
			n, _ := v["node"].(map[string]any)
			s, _ := n["id"].(string)
			return s
		}
		old := id(answer(t, cs, "write", map[string]any{"label": "decision", "title": "Card payments go through Stripe"}))
		start := time.Now().Add(30 * 24 * time.Hour).UTC().Format(time.RFC3339)
		plan := id(answer(t, cs, "write", map[string]any{
			"label": "decision", "title": "Card payments go through Adyen",
			"links": []map[string]any{{"label": "replaces", "to": old}}, "valid_from": start,
		}))
		newer := id(answer(t, cs, "write", map[string]any{"label": "decision", "title": "Card payments go through Mollie"}))
		text, isErr := call(t, cs, "supersede", map[string]any{"old": plan, "new": newer})
		if !isErr || !strings.Contains(text, "Retract it instead, which leaves "+old+" in force, and then replace "+old) {
			t.Errorf("supersede %s by %s: %q (error %v), want the hub's message to retract %s and then replace %s",
				plan, newer, text, isErr, plan, old)
		}
	})

	t.Run("folder that cannot be used", func(t *testing.T) {
		folder := realDir(t, filepath.Join(t.TempDir(), "notes-\xff"))
		h := newHub(t, session("s-1", folder))
		cs := connect(t, Config{Socket: h.sock, Folder: folder, Caller: byID("s-1")})
		for _, c := range []struct {
			tool string
			args map[string]any
		}{
			{"write", map[string]any{"title": "Checkout times out after 30 seconds"}},
			{"sessions", map[string]any{}},
		} {
			text, isErr := call(t, cs, c.tool, c.args)
			if !isErr || !strings.HasPrefix(text, "folder cannot be used: ") || !strings.HasSuffix(text, " "+badFolder) {
				t.Errorf("%s: %q (error %v), want the hub's reason and %q", c.tool, text, isErr, badFolder)
			}
		}
	})
}
