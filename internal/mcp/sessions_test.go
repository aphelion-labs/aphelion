package mcp

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/aphelion-labs/aphelion/internal/feed"
	agentsession "github.com/aphelion-labs/aphelion/internal/session"
)

// join makes folder a repository of the project name in h.
func (h *testHub) join(t *testing.T, folder, name string) {
	t.Helper()
	b, _ := json.Marshal(map[string]string{"folder": folder, "project": name})
	rec := httptest.NewRecorder()
	h.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/projects/join", strings.NewReader(string(b))))
	if rec.Code != http.StatusOK {
		t.Fatalf("join %s to %s: %d %s", folder, name, rec.Code, rec.Body)
	}
}

// listed is the sessions of a sessions answer.
func listed(t *testing.T, v map[string]any) []map[string]any {
	t.Helper()
	var out []map[string]any
	list, ok := v["sessions"].([]any)
	if !ok {
		t.Fatalf("answer %v has no list of sessions", v)
	}
	for _, s := range list {
		m, _ := s.(map[string]any)
		out = append(out, m)
	}
	return out
}

// ids is the session ids of ss.
func ids(ss []map[string]any) []string {
	var out []string
	for _, s := range ss {
		id, _ := s["session_id"].(string)
		out = append(out, id)
	}
	return out
}

// Requirement "The sessions tool lists the sessions of the caller's
// project", scenario "Two projects": the two sessions of shop, with status,
// status facts, folder, branch and activity, and not the one in notes.
func TestSessionsOfTwoProjects(t *testing.T) {
	root := realDir(t, t.TempDir())
	web, api := gitRepo(t, filepath.Join(root, "shop-web")), gitRepo(t, filepath.Join(root, "shop-api"))
	notes := realDir(t, filepath.Join(root, "notes"))
	at := time.Date(2026, 12, 26, 9, 30, 0, 0, time.UTC)
	sWeb := session("s-web", web)
	sWeb.Branch = "main"
	sWeb.StatusFacts = []agentsession.Fact{{Text: "edits files", At: at}}
	sWeb.Activity = &agentsession.Activity{Action: "Edit", Target: "src/cart.ts", At: at}
	h := newHub(t, sWeb, session("s-api", api), session("s-notes", notes))
	h.join(t, web, "shop")
	h.join(t, api, "shop")

	cs := connect(t, Config{Socket: h.sock, Folder: web, Caller: byID("s-web")})
	ss := listed(t, answer(t, cs, "sessions", map[string]any{}))
	if got := ids(ss); !slices.Equal(got, []string{"s-web", "s-api"}) {
		t.Fatalf("sessions %q, want s-web and s-api", got)
	}
	for _, field := range []string{"status", "status_facts", "cwd", "branch", "activity"} {
		if _, ok := ss[0][field]; !ok {
			t.Errorf("s-web has no %s: %v", field, ss[0])
		}
	}
}

// Same requirement, scenario "No agent-specific data": a session whose
// event has raw is answered without it.
func TestSessionsWithoutRaw(t *testing.T) {
	folder := realDir(t, t.TempDir())
	ev := session("s-1", folder)
	ev.Raw = map[string]any{"permission_mode": "default"}
	h := newHub(t, ev)
	cs := connect(t, Config{Socket: h.sock, Folder: folder, Caller: byID("s-1")})
	ss := listed(t, answer(t, cs, "sessions", map[string]any{}))
	if len(ss) != 1 {
		t.Fatalf("sessions %v, want s-1", ss)
	}
	if _, ok := ss[0]["raw"]; ok {
		t.Errorf("s-1 has raw: %v", ss[0])
	}
}

// Same requirement, scenario "Folder without git": the sessions of that
// folder, without branch.
func TestSessionsOfFolderWithoutGit(t *testing.T) {
	root := realDir(t, t.TempDir())
	notes, web := realDir(t, filepath.Join(root, "notes")), realDir(t, filepath.Join(root, "shop-web"))
	h := newHub(t, session("s-1", notes), session("s-web", web))
	cs := connect(t, Config{Socket: h.sock, Folder: notes, Caller: byID("s-1")})
	ss := listed(t, answer(t, cs, "sessions", map[string]any{}))
	if got := ids(ss); !slices.Equal(got, []string{"s-1"}) {
		t.Fatalf("sessions %q, want s-1", got)
	}
	if _, ok := ss[0]["branch"]; ok {
		t.Errorf("s-1 has a branch: %v", ss[0])
	}
}

// sessions takes start, the place in the list from which to go on
// (requirement "An answer that was cut says how to get the rest").
func TestSessionsFromStart(t *testing.T) {
	folder := realDir(t, t.TempDir())
	var evs []feed.Event
	for _, id := range []string{"s-1", "s-2", "s-3"} {
		evs = append(evs, session(id, folder))
	}
	h := newHub(t, evs...)
	cs := connect(t, Config{Socket: h.sock, Folder: folder, Caller: byID("s-1")})
	for start, want := range map[int][]string{1: {"s-1", "s-2", "s-3"}, 3: {"s-3"}, 4: nil} {
		if got := ids(listed(t, answer(t, cs, "sessions", map[string]any{"start": start}))); !slices.Equal(got, want) {
			t.Errorf("sessions from %d: %q, want %q", start, got, want)
		}
	}
	if text, isErr := call(t, cs, "sessions", map[string]any{"start": 0}); !isErr {
		t.Errorf("sessions from 0: %q, want it refused as invalid", text)
	}
}
