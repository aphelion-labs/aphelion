package claudecode

import (
	"maps"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/aphelion-labs/aphelion/internal/session"
)

// testDir stands in for the Claude Code directory in raw paths.
const testDir = "/claude"

func registryEntryOf(t *testing.T, pid int) *registryEntry {
	t.Helper()
	e, ok := registryByPID(firstRead(t, loadMapFS(t, testClaudeDir)))[pid]
	if !ok {
		t.Fatalf("no registry entry for pid %d", pid)
	}
	return &e
}

func TestIdentityFromRegistryAndTranscript(t *testing.T) {
	got := identity(testDir, registryEntryOf(t, 4266), load(t, loadMapFS(t, testClaudeDir), permTranscript))
	want := session.Session{
		ID: "5b0f2c1e-8a4d-4c6b-9e21-3f7a1d2c4b55", Agent: "claude-code", Name: "perm-demo",
		Kind: session.KindInteractive, PID: 4266, CWD: "/home/dev/work/perm-demo", Branch: "HEAD",
		StartedAt:      at(t, "2026-10-17T18:11:20Z"),
		LastActivityAt: at(t, "2026-10-17T18:11:24.7Z"), // registry status change, newer than the transcript
		Raw: map[string]any{
			"registry_file":        filepath.Join(testDir, "sessions", "4266.json"),
			"registry_kind":        "interactive",
			"registry_status":      "waiting",
			"registry_waiting_for": "permission prompt",
			"entrypoint":           "cli",
			"version":              "2.1.302",
			"tmux":                 "demo:@3.%5",
			"name_source":          "user",
			"transcript":           filepath.Join(testDir, filepath.FromSlash(permTranscript)),
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("\n got %+v\nwant %+v", got, want)
	}
}

// TestIdentityName covers the name order: registry name, transcript title,
// then claude-<first group of the id>.
func TestIdentityName(t *testing.T) {
	m := loadMapFS(t, testClaudeDir)
	if got := identity(testDir, registryEntryOf(t, 4388), load(t, m, idleTranscript)).Name; got != "Summarise the README" {
		t.Errorf("title: name = %q", got)
	}
	if got := identity(testDir, registryEntryOf(t, 4455), nil).Name; got != "claude-8b1e4f72" {
		t.Errorf("fallback: name = %q", got)
	}
	e := &registryEntry{SessionID: "d29977a1-3cd7-43f5-ac35-12540355414e"}
	if got := identity(testDir, e, nil).Name; got != "claude-d29977a1" {
		t.Errorf("scenario Unnamed session: name = %q", got)
	}
}

func TestIdentityKind(t *testing.T) {
	for pid, want := range map[int]string{4266: session.KindInteractive, 4301: session.KindHeadless, 4377: "bg"} {
		if got := identity(testDir, registryEntryOf(t, pid), nil).Kind; got != want {
			t.Errorf("pid %d: kind = %q, want %q", pid, got, want)
		}
	}
}

// TestIdentityMissingRegistryFields: the cwd falls back to the transcript's,
// and absent registry values are left out of raw.
func TestIdentityMissingRegistryFields(t *testing.T) {
	const p = "projects/-home-dev-work-misc/8b1e4f72-3a9c-4d26-9f05-7c2d1e6a4b83.jsonl"
	got := identity(testDir, registryEntryOf(t, 4455), load(t, loadMapFS(t, testClaudeDir), p))
	if got.CWD != "/home/dev/work/misc" || got.Branch != "HEAD" || got.PID != 4455 {
		t.Errorf("cwd %q branch %q pid %d", got.CWD, got.Branch, got.PID)
	}
	for _, k := range []string{"registry_status", "registry_waiting_for", "tmux", "name_source"} {
		if _, ok := got.Raw[k]; ok {
			t.Errorf("raw has %s for a missing field", k)
		}
	}
	if !got.LastActivityAt.Equal(at(t, "2026-10-17T18:11:12.5Z")) {
		t.Errorf("last activity = %v", got.LastActivityAt)
	}
}

// TestIdentityTranscriptOnly is a session that never registered.
func TestIdentityTranscriptOnly(t *testing.T) {
	const p = "projects/-home-dev-work-unregistered/a5c8e2f1-6d4b-4093-8e7a-1f3b9d6c2e58.jsonl"
	got := identity(testDir, nil, load(t, loadMapFS(t, testClaudeDir), p))
	if got.ID != "a5c8e2f1-6d4b-4093-8e7a-1f3b9d6c2e58" || got.Name != "one-off script" || got.Kind != session.KindHeadless ||
		got.CWD != "/home/dev/work/unregistered" || got.Branch != "main" || got.PID != 0 || !got.StartedAt.IsZero() {
		t.Errorf("got %+v", got)
	}
	wantRaw := map[string]any{
		"entrypoint": "sdk-ts",
		"version":    "2.1.302",
		"transcript": filepath.Join(testDir, filepath.FromSlash(p)),
	}
	if !maps.Equal(got.Raw, wantRaw) {
		t.Errorf("raw = %v, want %v", got.Raw, wantRaw)
	}
}
