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
		Status: session.StatusWorking, StatusFacts: []session.Fact{{Text: "Busy (registry)", At: t0}}, Live: true,
		PID: 1, CWD: "/w", Branch: "main", StartedAt: t0, LastActivityAt: t0,
		Activity: session.Activity{Action: "Read", Target: "a.go", At: t0, Running: true},
		Raw:      map[string]any{"version": "1"},
	}
}

func exited(s session.Session) session.Session {
	s.Status, s.StatusFacts, s.Live = session.StatusExited, []session.Fact{{Text: "Process 1 is not live (registry)"}}, false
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
		{"status_facts", func(s *session.Session) { s.StatusFacts = []session.Fact{{Text: "Reported idle (hook)", At: t0}} }},
		// A fact whose time alone changes is a meaningful change (draft ADR 0021).
		{"status_facts", func(s *session.Session) { s.StatusFacts[0].At = t0.Add(time.Second) }},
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
	s.Status, s.StatusFacts = session.StatusIdle, []session.Fact{{Text: "Idle (registry)", At: t0}}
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

// TestNoEventOnFactTimeZoneAlone: facts compare by their instant, so the same
// time in another zone is no change.
func TestNoEventOnFactTimeZoneAlone(t *testing.T) {
	d := started(t, live("a"))
	s := live("a")
	s.StatusFacts[0].At = t0.In(time.FixedZone("UTC+1", int(time.Hour/time.Second)))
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

// checkListed checks Listed: the sessions as id=type, and whether the list
// changed.
func checkListed(t *testing.T, d *feed.Differ, wantChanged bool, want ...string) {
	t.Helper()
	evs, changed := d.Listed()
	got := []string{}
	for _, ev := range evs {
		got = append(got, ev.SessionID+"="+ev.Type)
	}
	if want == nil {
		want = []string{}
	}
	if !slices.Equal(got, want) || changed != wantChanged {
		t.Errorf("Listed() = %v, changed %v; want %v, changed %v", got, changed, want, wantChanged)
	}
}

// The first snapshot changes the list even when it is empty, so the hub gets
// its first list (requirement "Clients can fetch every session").
func TestListedAfterFirstSnapshot(t *testing.T) {
	d := &feed.Differ{Machine: "m"}
	d.Next(nil, t0)
	checkListed(t, d, true)
	d.Next(nil, t0)
	checkListed(t, d, false)
}

// Each listed session is held as its last event; a snapshot without a change
// changes nothing (requirement "Hub holds what the daemon lists now").
func TestListedHoldsLastEvent(t *testing.T) {
	d := &feed.Differ{Machine: "m"}
	d.Next([]session.Session{live("a"), live("b")}, t0)
	checkListed(t, d, true, "a=snapshot", "b=snapshot")
	d.Next([]session.Session{live("a"), live("b")}, t0)
	checkListed(t, d, false, "a=snapshot", "b=snapshot")

	s := live("b")
	s.Status, s.StatusFacts = session.StatusIdle, []session.Fact{{Text: "Idle (registry)", At: t0}}
	d.Next([]session.Session{live("a"), s}, t0)
	checkListed(t, d, true, "a=snapshot", "b=updated")
	evs, _ := d.Listed()
	if evs[1].Status != session.StatusIdle || !slices.Equal(evs[1].Changed, []string{"status", "status_facts"}) {
		t.Errorf("b held as %+v, want the updated event", evs[1])
	}
	// A change only to last_activity_at or raw writes no event, so the list
	// keeps the last one written.
	s.LastActivityAt = t0.Add(time.Hour)
	d.Next([]session.Session{live("a"), s}, t0)
	checkListed(t, d, false, "a=snapshot", "b=updated")
	d.Next([]session.Session{live("a"), s, live("c")}, t0)
	checkListed(t, d, true, "a=snapshot", "b=updated", "c=started")
}

// An exited session stays in the list while the source lists it, and leaves
// once the retention window passed and the source stopped listing it.
func TestListedKeepsExitedUntilDropped(t *testing.T) {
	d := started(t, live("a"))
	d.Next([]session.Session{exited(live("a"))}, t0)
	checkListed(t, d, true, "a=ended")
	d.Next([]session.Session{exited(live("a"))}, t0)
	checkListed(t, d, false, "a=ended")
	d.Next(nil, t0) // no event, but the list changed
	checkListed(t, d, true)
}

// A session the source stopped listing before it was seen as exited gets an
// ended event on the feed but is not in the list.
func TestListedDropsNoLongerListed(t *testing.T) {
	d := started(t, live("a"), live("b"))
	check(t, d.Next([]session.Session{live("a")}, t0), want{feed.TypeEnded, "b", []string{"status", "status_facts"}})
	checkListed(t, d, true, "a=snapshot")
}

func TestEndedWhenNoLongerListed(t *testing.T) {
	d := started(t, live("a"), live("b"))
	got := d.Next([]session.Session{live("a")}, t0)
	check(t, got, want{feed.TypeEnded, "b", []string{"status", "status_facts"}})
	notListed := []session.Fact{{Text: "No longer listed (source)"}}
	if got[0].Status != session.StatusExited || !slices.EqualFunc(got[0].StatusFacts, notListed, session.Fact.Equal) {
		t.Errorf("status %q facts %v, want exited with %v", got[0].Status, got[0].StatusFacts, notListed)
	}
	check(t, d.Next([]session.Session{live("a")}, t0))
}
