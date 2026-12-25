package feed

import (
	"time"

	"github.com/aphelion-labs/aphelion/internal/session"
)

// Schema names the event shape so a consumer can reject what it does not
// know (requirement "Feed events follow the aphelion.session.v0 schema"; how
// it is versioned after v0 is deferred by the owner).
const Schema = "aphelion.session.v0"

// Event types (requirement "Event types describe the session lifecycle").
const (
	// TypeSnapshot is a session listed when the feed starts.
	TypeSnapshot = "snapshot"
	// TypeStarted is a session first seen after the feed started.
	TypeStarted = "started"
	// TypeUpdated is a change to a listed session; Changed names the fields.
	TypeUpdated = "updated"
	// TypeEnded is a session that became exited or is no longer listed.
	TypeEnded = "ended"
)

// Event is one line of the feed, with exactly the ADR 0009 fields. Field
// names never refer to a specific agent; agent-specific values go under Raw.
// Times are UTC.
type Event struct {
	Schema         string            `json:"schema"`
	TS             time.Time         `json:"ts"`
	Machine        string            `json:"machine"`
	Type           string            `json:"type"`
	Agent          string            `json:"agent"`
	SessionID      string            `json:"session_id"`
	Name           string            `json:"name,omitempty"`
	Kind           string            `json:"kind,omitempty"`
	Status         string            `json:"status,omitempty"`
	StatusFacts    []session.Fact    `json:"status_facts,omitempty"`
	PID            int               `json:"pid,omitempty"`
	CWD            string            `json:"cwd,omitempty"`
	Branch         string            `json:"branch,omitempty"`
	Activity       *session.Activity `json:"activity,omitempty"`
	StartedAt      *time.Time        `json:"started_at,omitempty"`
	LastActivityAt *time.Time        `json:"last_activity_at,omitempty"`
	Subagents      int               `json:"subagents"`
	Changed        []string          `json:"changed,omitempty"`
	Raw            map[string]any    `json:"raw,omitempty"`
}

// FromSession builds a full event of type typ for s, observed on machine at now.
func FromSession(machine, typ string, s session.Session, now time.Time) Event {
	ev := Event{
		Schema: Schema, TS: now.UTC(), Machine: machine, Type: typ,
		Agent: s.Agent, SessionID: s.ID, Name: s.Name, Kind: s.Kind,
		Status: s.Status, PID: s.PID,
		CWD: s.CWD, Branch: s.Branch,
		StartedAt: utcPtr(s.StartedAt), LastActivityAt: utcPtr(s.LastActivityAt),
		Subagents: s.Subagents,
		Raw:       s.Raw,
	}
	for _, f := range s.StatusFacts {
		f.At = f.At.UTC()
		ev.StatusFacts = append(ev.StatusFacts, f)
	}
	if !s.Activity.IsZero() {
		a := s.Activity
		a.At = a.At.UTC()
		ev.Activity = &a
	}
	return ev
}

// utcPtr omits a zero time and converts the rest to UTC.
func utcPtr(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	t = t.UTC()
	return &t
}
