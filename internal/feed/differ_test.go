package feed_test

import (
	"slices"
	"testing"
	"time"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/session"
)

var t0 = time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)

func live(id string) session.Session {
	return session.Session{
		ID: id, Agent: "test-agent", Name: "name-" + id, Kind: session.KindInteractive,
		Status: session.StatusWorking, StatusFacts: []string{"registry: busy"}, Live: true,
		PID: 1, CWD: "/w", Branch: "main", StartedAt: t0, LastActivityAt: t0,
		Activity: session.Activity{Action: "Read", Target: "a.go", At: t0, Running: true},
		Raw:      map[string]any{"version": "1"},
	}
}

func exited(s session.Session) session.Session {
	s.Status, s.StatusFacts, s.Live = session.StatusExited, []string{"registry: no live entry"}, false
	return s
}

// started returns a Differ that has already emitted its snapshot of ss.
func started(t *testing.T, ss ...session.Session) *feed.Differ {
	t.Helper()
	d := &feed.Differ{Machine: "m"}
	d.Next(ss, t0)
	return d
}

type want struct {
	typ, id string
	changed []string
}

func check(t *testing.T, got []feed.Event, ws ...want) {
	t.Helper()
	if len(got) != len(ws) {
		t.Fatalf("got %d events %+v, want %d", len(got), got, len(ws))
	}
	for i, w := range ws {
		if got[i].Type != w.typ || got[i].SessionID != w.id || !slices.Equal(got[i].Changed, w.changed) {
			t.Errorf("event %d = {%s %s %v}, want {%s %s %v}",
				i, got[i].Type, got[i].SessionID, got[i].Changed, w.typ, w.id, w.changed)
		}
		if got[i].Machine != "m" || got[i].Schema != feed.Schema {
			t.Errorf("event %d machine %q schema %q", i, got[i].Machine, got[i].Schema)
		}
	}
}

func TestFirstCallIsSnapshot(t *testing.T) {
	d := &feed.Differ{Machine: "m"}
	check(t, d.Next([]session.Session{live("b"), exited(live("c")), live("a")}, t0),
		want{feed.TypeSnapshot, "a", nil},
		want{feed.TypeSnapshot, "b", nil},
		want{feed.TypeSnapshot, "c", nil})
}

func TestEmptyFirstSnapshotThenStarted(t *testing.T) {
	d := started(t)
	check(t, d.Next([]session.Session{live("a")}, t0), want{feed.TypeStarted, "a", nil})
}

func TestStarted(t *testing.T) {
	d := started(t, live("a"))
	check(t, d.Next([]session.Session{live("a"), live("b")}, t0), want{feed.TypeStarted, "b", nil})
}

func TestUnregisteredExitedSessionEndsOnce(t *testing.T) {
	d := started(t)
	check(t, d.Next([]session.Session{exited(live("a"))}, t0), want{feed.TypeEnded, "a", nil})
	check(t, d.Next([]session.Session{exited(live("a"))}, t0))
}

func TestUpdatedListsChangedFields(t *testing.T) {
	tests := []struct {
		field  string
		change func(*session.Session)
	}{
		{"name", func(s *session.Session) { s.Name = "other" }},
		{"kind", func(s *session.Session) { s.Kind = session.KindHeadless }},
		{"status_facts", func(s *session.Session) { s.StatusFacts = []string{"hook: Stop"} }},
		{"cwd", func(s *session.Session) { s.CWD = "/x" }},
		{"branch", func(s *session.Session) { s.Branch = "12-x" }},
		{"activity", func(s *session.Session) { s.Activity.Running = false }},
		{"activity", func(s *session.Session) { s.Activity.At = t0.Add(time.Second) }},
		{"subagents", func(s *session.Session) { s.Subagents = 2 }},
	}
	for _, tt := range tests {
		t.Run(tt.field, func(t *testing.T) {
			d := started(t, live("a"))
			s := live("a")
			tt.change(&s)
			check(t, d.Next([]session.Session{s}, t0), want{feed.TypeUpdated, "a", []string{tt.field}})
		})
	}
}

func TestStatusChangeListsStatusAndFacts(t *testing.T) {
	d := started(t, live("a"))
	s := live("a")
	s.Status, s.StatusFacts = session.StatusIdle, []string{"registry: idle"}
	check(t, d.Next([]session.Session{s}, t0), want{feed.TypeUpdated, "a", []string{"status", "status_facts"}})
}

// TestNoEventOnLastActivityOrRawAlone is AC6.
func TestNoEventOnLastActivityOrRawAlone(t *testing.T) {
	d := started(t, live("a"))
	s := live("a")
	s.LastActivityAt = t0.Add(time.Hour)
	check(t, d.Next([]session.Session{s}, t0))
	s.Raw = map[string]any{"version": "2"}
	check(t, d.Next([]session.Session{s}, t0))
}

func TestEndedOnExit(t *testing.T) {
	d := started(t, live("a"))
	got := d.Next([]session.Session{exited(live("a"))}, t0)
	check(t, got, want{feed.TypeEnded, "a", []string{"status", "status_facts"}})
	if got[0].Status != session.StatusExited {
		t.Errorf("status = %q, want %q", got[0].Status, session.StatusExited)
	}
	// Still listed as exited: nothing new. Then dropped after retention: nothing.
	check(t, d.Next([]session.Session{exited(live("a"))}, t0))
	check(t, d.Next(nil, t0))
}

func TestEndedWhenNoLongerListed(t *testing.T) {
	d := started(t, live("a"), live("b"))
	got := d.Next([]session.Session{live("a")}, t0)
	check(t, got, want{feed.TypeEnded, "b", []string{"status", "status_facts"}})
	if got[0].Status != session.StatusExited || len(got[0].StatusFacts) == 0 {
		t.Errorf("status %q facts %v, want exited with a fact", got[0].Status, got[0].StatusFacts)
	}
	check(t, d.Next([]session.Session{live("a")}, t0))
}
