package hub_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aphelion-labs/aphelion/internal/hub"
	"github.com/aphelion-labs/aphelion/internal/hubdb"
	"github.com/aphelion-labs/aphelion/internal/kb"
	"github.com/aphelion-labs/aphelion/internal/tickets"
)

// testMachine is the machine name that the hubs of these tests store.
const testMachine = "ana-laptop"

// serveSocket serves a hub with the database at dbPath on a Unix socket, as
// the daemon does, and returns a client for it.
func serveSocket(t *testing.T, dbPath string) *http.Client {
	t.Helper()
	db := hubdb.Open(dbPath)
	t.Cleanup(func() { _ = db.Close() })
	return serveHub(t, db, func(h http.Handler) http.Handler { return h })
}

// serveHub is serveSocket with the database db and with around put around
// the hub's handler.
func serveHub(t *testing.T, db *hubdb.DB, around func(http.Handler) http.Handler) *http.Client {
	t.Helper()
	return serveOn(t, around(hub.New(tickets.New(tickets.Options{}), db, kb.New(db, testMachine, time.Now)).Handler()))
}

// serveOn serves h on a Unix socket and returns a client for it.
func serveOn(t *testing.T, h http.Handler) *http.Client {
	t.Helper()
	sock := filepath.Join(t.TempDir(), "hub.sock")
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: h}
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(func() { _ = srv.Close() })
	tr := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, "unix", sock)
	}}
	t.Cleanup(tr.CloseIdleConnections)
	return &http.Client{Transport: tr}
}

// post sends body to path and returns the status and the answer as generic
// JSON.
func post(t *testing.T, c *http.Client, path, body string) (int, map[string]any) {
	t.Helper()
	resp, err := c.Post("http://hub"+path, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	var v map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&v); err != nil {
		t.Fatalf("POST %s: %v", path, err)
	}
	return resp.StatusCode, v
}

func body(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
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

// Each project call answers on the hub's socket with its status: 200, 400
// for invalid input, and 409 for a taken name
// (design.md of change 98, D3).
func TestProjectCalls(t *testing.T) {
	root := realDir(t, t.TempDir())
	web, api := realDir(t, filepath.Join(root, "shop-web")), realDir(t, filepath.Join(root, "shop-api"))
	otherWeb := realDir(t, filepath.Join(root, "old", "shop-web"))
	c := serveSocket(t, hubdb.Path(root, ""))

	for _, tc := range []struct {
		name, path, body string
		status           int
		want             string // a part of the answer
	}{
		{"create", "/projects/join", body(t, map[string]string{"folder": web, "project": "shop"}), http.StatusOK, `"created":true`},
		{"join", "/projects/join", body(t, map[string]string{"folder": api, "project": "shop"}), http.StatusOK, `"created":false`},
		{"taken", "/projects/join", body(t, map[string]string{"folder": otherWeb, "project": "shop"}), http.StatusConflict, "--as"},
		{"project that is a folder", "/projects/join", body(t, map[string]string{"folder": otherWeb, "project": web}), http.StatusBadRequest, "is not the name of a project"},
		{"not JSON", "/projects/join", "shop", http.StatusBadRequest, "not a JSON object"},
		{"relative folder", "/projects/join", body(t, map[string]string{"folder": "shop-web", "project": "shop"}), http.StatusBadRequest, "not an absolute path"},
		{"folder with a bad byte", "/projects/join", `{"folder": "` + root + "/caf\xe9" + `", "project": "shop"}`, http.StatusBadRequest, "not valid UTF-8"},
		{"project with a bad byte", "/projects/join", `{"folder": "` + api + `", "project": "caf` + "\xe9" + `"}`, http.StatusBadRequest, "not valid UTF-8"},
		{"name with a bad byte", "/projects/join", `{"folder": "` + api + `", "project": "shop", "as": "caf` + "\xe9" + `"}`, http.StatusBadRequest, "not valid UTF-8"},
		{"leave, folder with a bad byte", "/projects/leave", `{"folder": "` + root + "/caf\xe9" + `"}`, http.StatusBadRequest, "not valid UTF-8"},
		{"no project", "/projects/join", body(t, map[string]string{"folder": web}), http.StatusBadRequest, "is not the name of a project"},
		{"leave", "/projects/leave", body(t, map[string]string{"folder": api}), http.StatusOK, `"left":true`},
		{"leave, not JSON", "/projects/leave", "{", http.StatusBadRequest, "not a JSON object"},
		{"leave, missing folder", "/projects/leave", body(t, map[string]string{"folder": filepath.Join(root, "missing")}), http.StatusBadRequest, "folder cannot be used"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			status, v := post(t, c, tc.path, tc.body)
			if status != tc.status || !strings.Contains(body(t, v), tc.want) {
				t.Errorf("POST %s %s: %d %v, want %d with %q", tc.path, tc.body, status, v, tc.status, tc.want)
			}
			if status != http.StatusOK && v["error"] == nil {
				t.Errorf("answer %v has no error", v)
			}
		})
	}
}

// While the database cannot be used, both calls answer 503 with the
// message of the off state, and the sessions are still served (requirement
// "A strong message says what is off", scenario "Message on a call").
func TestProjectCallsWhileDatabaseOff(t *testing.T) {
	root := realDir(t, t.TempDir())
	path := hubdb.Path(root, "")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, bytes.Repeat([]byte("the shop's notes, not a database\n"), 100), 0o600); err != nil {
		t.Fatal(err)
	}
	c := serveSocket(t, path)
	for _, call := range []string{"/projects/join", "/projects/leave"} {
		status, v := post(t, c, call, body(t, map[string]string{"folder": root, "project": "shop"}))
		msg, _ := v["error"].(string)
		if status != http.StatusServiceUnavailable {
			t.Errorf("POST %s: status %d, want 503", call, status)
		}
		for _, want := range []string{"KNOWLEDGE AND PROJECTS ARE OFF. The database " + path, "Nothing was read or saved. Tell your user."} {
			if !strings.Contains(msg, want) {
				t.Errorf("POST %s: error %q does not say %q", call, msg, want)
			}
		}
	}
}

// Only POST reaches the project calls.
func TestProjectCallsArePost(t *testing.T) {
	c := serveSocket(t, hubdb.Path(t.TempDir(), ""))
	resp, err := c.Get("http://hub/projects/join")
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("GET /projects/join: %s, want 405", resp.Status)
	}
}
