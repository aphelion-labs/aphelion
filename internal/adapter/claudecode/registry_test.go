package claudecode

import (
	"io/fs"
	"slices"
	"testing"
	"testing/fstest"
	"time"

	"github.com/aphelion-labs/aphelion/internal/session"
)

// firstRead reads the registry of claude with no earlier result.
func firstRead(t *testing.T, claude fs.FS) []registryEntry {
	t.Helper()
	entries, err := readRegistry(claude, nil)
	if err != nil {
		t.Fatal(err)
	}
	return entries
}

func registryByPID(entries []registryEntry) map[int]registryEntry {
	m := map[int]registryEntry{}
	for _, e := range entries {
		m[e.PID] = e
	}
	return m
}

// TestReadRegistryNeverTouchesKeys is AC7: the registry holds a .key beside
// every .json, and none of them is opened, read or statted.
func TestReadRegistryNeverTouchesKeys(t *testing.T) {
	guard := &keyGuardFS{fail: t.Errorf, fs: loadMapFS(t, testClaudeDir)}
	entries := firstRead(t, guard)
	if len(entries) == 0 {
		t.Fatal("no entries read")
	}
	if !slices.Contains(guard.opened, "sessions/4266.json") {
		t.Errorf("sessions/4266.json was not opened; opened %v", guard.opened)
	}
}

// TestKeyGuardCatchesKeyAccess checks that the guard itself fails on each kind
// of access, so TestReadRegistryNeverTouchesKeys cannot pass vacuously.
func TestKeyGuardCatchesKeyAccess(t *testing.T) {
	m := fstest.MapFS{"sessions/1.json": {}, "sessions/1.abc.key": {}}
	for name, touch := range map[string]func(g *keyGuardFS){
		"open": func(g *keyGuardFS) { _, _ = g.Open("sessions/1.abc.key") },
		"read": func(g *keyGuardFS) { _, _ = fs.ReadFile(g, "sessions/1.abc.key") },
		"stat": func(g *keyGuardFS) { _, _ = fs.Stat(g, "sessions/1.abc.key") },
		"info": func(g *keyGuardFS) {
			es, _ := fs.ReadDir(g, "sessions")
			for _, e := range es {
				_, _ = e.Info()
			}
		},
	} {
		caught := false
		touch(&keyGuardFS{fail: func(string, ...any) { caught = true }, fs: m})
		if !caught {
			t.Errorf("%s of a .key file went unnoticed", name)
		}
	}
}

func TestReadRegistryEntries(t *testing.T) {
	got := registryByPID(firstRead(t, loadMapFS(t, testClaudeDir)))

	if _, ok := got[4499]; ok {
		t.Error("half-written 4499.json was returned")
	}
	e, ok := got[4266]
	if !ok {
		t.Fatal("4266.json missing")
	}
	want := registryEntry{
		PID: 4266, SessionID: "5b0f2c1e-8a4d-4c6b-9e21-3f7a1d2c4b55", CWD: "/home/dev/work/perm-demo",
		StartedAt: 1792260680000, ProcStart: "378200100", Version: "2.1.302",
		Kind: "interactive", Entrypoint: "cli", Tmux: "demo:@3.%5",
		Name: "perm-demo", NameSource: "user", Status: "waiting", WaitingFor: "permission prompt",
		StatusUpdatedAt: 1792260684700, File: "sessions/4266.json",
	}
	if e != want {
		t.Errorf("4266:\n got %+v\nwant %+v", e, want)
	}
}

// TestReadRegistryMissingFields: an entry without status, name and cwd is
// still returned, with those fields empty (requirement "Parsers tolerate
// unknown and malformed input").
func TestReadRegistryMissingFields(t *testing.T) {
	e, ok := registryByPID(firstRead(t, loadMapFS(t, testClaudeDir)))[4455]
	if !ok {
		t.Fatal("4455.json missing")
	}
	if e.Status != "" || e.Name != "" || e.CWD != "" || e.SessionID != "8b1e4f72-3a9c-4d26-9f05-7c2d1e6a4b83" {
		t.Errorf("4455: %+v", e)
	}
}

func TestReadRegistrySkipsEntryWithoutSessionID(t *testing.T) {
	m := fstest.MapFS{"sessions/1.json": {Data: []byte(`{"pid":1}`)}}
	if got := firstRead(t, m); len(got) != 0 {
		t.Errorf("got %+v", got)
	}
}

func TestReadRegistryWithoutSessionsDir(t *testing.T) {
	if got := firstRead(t, fstest.MapFS{}); len(got) != 0 {
		t.Errorf("got %+v", got)
	}
}

// TestKindOf is AC1.
func TestKindOf(t *testing.T) {
	for _, c := range []struct{ entrypoint, kind, want string }{
		{"cli", "interactive", session.KindInteractive},
		{"sdk-cli", "interactive", session.KindHeadless},
		{"cli", "bg", "bg"},
		{"cli", "", session.KindInteractive},
		{"sdk-ts", "", session.KindHeadless},
	} {
		if got := kindOf(c.entrypoint, c.kind); got != c.want {
			t.Errorf("kindOf(%q, %q) = %q, want %q", c.entrypoint, c.kind, got, c.want)
		}
	}
}

func TestMsTime(t *testing.T) {
	if !msTime(0).IsZero() {
		t.Error("msTime(0) is not zero")
	}
	want := time.Date(2026, 10, 17, 18, 11, 20, 0, time.UTC)
	if got := msTime(1792260680000); !got.Equal(want) || got.Location() != time.UTC {
		t.Errorf("msTime = %v, want %v", got, want)
	}
}
