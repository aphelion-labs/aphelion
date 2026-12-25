package feed_test

import (
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/session"
)

// adr0009Fields is the field list of ADR 0009, in its order.
var adr0009Fields = []string{
	"schema", "ts", "machine", "type", "agent", "session_id", "name", "kind",
	"status", "status_facts", "pid", "cwd", "branch", "activity", "started_at",
	"last_activity_at", "subagents", "changed", "raw",
}

// agentNames are the agents ADR 0009 names; a top-level field name holding
// one of them is agent-specific and belongs under raw.
var agentNames = []string{"claude", "opencode"}

// jsonFields returns the JSON names of a struct type's fields.
func jsonFields(t reflect.Type) []string {
	var names []string
	for f := range t.Fields() {
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "" {
			name = f.Name
		}
		names = append(names, name)
	}
	return names
}

// agentNamedFields returns the field names that contain an agent's name.
func agentNamedFields(names []string) []string {
	var bad []string
	for _, n := range names {
		for _, a := range agentNames {
			if strings.Contains(strings.ToLower(n), a) {
				bad = append(bad, n)
			}
		}
	}
	return bad
}

func TestEventHasExactlyADR0009Fields(t *testing.T) {
	got := jsonFields(reflect.TypeFor[feed.Event]())
	if !slices.Equal(got, adr0009Fields) {
		t.Errorf("event fields\n got %v\nwant %v", got, adr0009Fields)
	}
}

// TestEventFieldNamesAreAgentNeutral is the schema test of AC5 (requirement
// "Field names are agent-neutral").
func TestEventFieldNamesAreAgentNeutral(t *testing.T) {
	if bad := agentNamedFields(jsonFields(reflect.TypeFor[feed.Event]())); len(bad) > 0 {
		t.Errorf("top-level fields name an agent: %v; move them under raw (ADR 0009)", bad)
	}
}

// TestSchemaCheckCatchesAgentNamedField proves the schema test fails for an
// event type with an agent-specific top-level field.
func TestSchemaCheckCatchesAgentNamedField(t *testing.T) {
	type badEvent struct {
		Schema        string `json:"schema"`
		ClaudeVersion string `json:"claude_version"`
	}
	bad := agentNamedFields(jsonFields(reflect.TypeFor[badEvent]()))
	if !slices.Equal(bad, []string{"claude_version"}) {
		t.Errorf("schema check found %v, want [claude_version]", bad)
	}
}

func TestLineShapeAndUTCTimes(t *testing.T) {
	zone := time.FixedZone("UTC+5:30", 5*60*60+30*60)
	at := time.Date(2026, 12, 23, 15, 30, 0, 0, zone)
	s := session.Session{
		ID: "s1", Agent: "test-agent", Name: "n", Kind: session.KindInteractive,
		Status: session.StatusWorking, PID: 42,
		StatusFacts: []session.Fact{{Text: "Busy (registry)", At: at}, {Text: "No status (registry)"}},
		CWD:         "/w", Branch: "main", StartedAt: at, LastActivityAt: at,
		Activity: session.Activity{Action: "Read", Target: "main.go", At: at, Running: true},
		Raw:      map[string]any{"k": "v"},
	}
	ev := feed.FromSession("m", feed.TypeUpdated, s, at)
	ev.Changed = []string{"status"}
	line, err := json.Marshal(ev)
	if err != nil {
		t.Fatal(err)
	}
	var obj map[string]any
	if err := json.Unmarshal(line, &obj); err != nil {
		t.Fatal(err)
	}
	if obj["schema"] != feed.Schema {
		t.Errorf("schema = %v, want %s", obj["schema"], feed.Schema)
	}
	for k := range obj {
		if !slices.Contains(adr0009Fields, k) {
			t.Errorf("unexpected top-level key %q", k)
		}
	}
	want := "2026-12-23T10:00:00Z"
	activity, _ := obj["activity"].(map[string]any)
	facts, _ := obj["status_facts"].([]any)
	if len(facts) != len(s.StatusFacts) {
		t.Fatalf("status_facts = %v, want %d entries", obj["status_facts"], len(s.StatusFacts))
	}
	timed, _ := facts[0].(map[string]any)
	for name, got := range map[string]any{
		"ts": obj["ts"], "started_at": obj["started_at"],
		"last_activity_at": obj["last_activity_at"], "activity.at": activity["at"],
		"status_facts[0].at": timed["at"],
	} {
		if got != want {
			t.Errorf("%s = %v, want %s", name, got, want)
		}
	}
	// A fact with no recorded time has no at (requirement "Each fact carries
	// its time as a field").
	if untimed, _ := facts[1].(map[string]any); !maps.Equal(untimed, map[string]any{"text": "No status (registry)"}) {
		t.Errorf("status_facts[1] = %v, want only its text", untimed)
	}
}
