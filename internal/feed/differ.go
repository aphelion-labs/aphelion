package feed

import (
	"maps"
	"slices"
	"time"

	"github.com/aphelion-labs/aphelion/internal/session"
)

// factNotListed is the status fact of a session that ended because its
// source stopped listing it (requirement "Every status carries its facts").
const factNotListed = "No longer listed (source)"

// Differ remembers the last emitted state of each session and turns each new
// snapshot into the events to write. The zero value plus Machine is ready to
// use; it is not safe for concurrent use.
type Differ struct {
	Machine     string // the host name written into every event
	prev        map[string]session.Session
	last        map[string]Event // the last event of each session in prev
	listChanged bool             // the latest Next changed last
	started     bool
}

// Next compares a snapshot with the previous one and returns the events to
// write, ordered by session id. The first call returns one snapshot event per
// session (requirement "Event types describe the session lifecycle").
func (d *Differ) Next(sessions []session.Session, now time.Time) []Event {
	var out []Event
	next := make(map[string]session.Session, len(sessions))
	for _, s := range sessions {
		next[s.ID] = s
	}
	last := make(map[string]Event, len(next))
	for _, id := range slices.Sorted(maps.Keys(next)) {
		s := next[id]
		old, existed := d.prev[id]
		last[id] = d.last[id]
		before := len(out)
		switch {
		case !d.started:
			out = append(out, FromSession(d.Machine, TypeSnapshot, s, now))
		case !existed && s.Status == session.StatusExited:
			// A session never seen alive is reported once as ended.
			out = append(out, FromSession(d.Machine, TypeEnded, s, now))
		case !existed:
			out = append(out, FromSession(d.Machine, TypeStarted, s, now))
		default:
			if changed := changedFields(old, s); len(changed) > 0 {
				typ := TypeUpdated
				if s.Status == session.StatusExited && old.Status != session.StatusExited {
					typ = TypeEnded
				}
				ev := FromSession(d.Machine, typ, s, now)
				ev.Changed = changed
				out = append(out, ev)
			}
		}
		if len(out) > before {
			last[id] = out[len(out)-1]
		}
	}
	// Sessions the source stopped listing before they were seen as exited.
	// An exited session that drops off has passed its retention window and
	// gets no further event.
	dropped := false
	for _, id := range slices.Sorted(maps.Keys(d.prev)) {
		old := d.prev[id]
		if _, ok := next[id]; ok {
			continue
		}
		dropped = true
		if old.Status == session.StatusExited {
			continue
		}
		gone := old
		gone.Status, gone.StatusFacts, gone.Live = session.StatusExited, []session.Fact{{Text: factNotListed}}, false
		ev := FromSession(d.Machine, TypeEnded, gone, now)
		ev.Changed = changedFields(old, gone)
		out = append(out, ev)
	}
	d.listChanged = !d.started || len(out) > 0 || dropped
	d.prev, d.last, d.started = next, last, true
	return out
}

// Listed returns the last event of every session the latest snapshot
// listed, ordered by session id; a session the source no longer lists is not
// in it (requirement "Hub holds what the daemon lists now"). changed reports
// whether the latest call to Next changed the list: it was the first call,
// returned an event or dropped a session.
func (d *Differ) Listed() (evs []Event, changed bool) {
	evs = make([]Event, 0, len(d.last))
	for _, id := range slices.Sorted(maps.Keys(d.last)) {
		evs = append(evs, d.last[id])
	}
	return evs, d.listChanged
}

// changedFields lists the meaningful fields that differ between a and b
// (requirement "Events only on meaningful change"). last_activity_at and raw
// do not count, or every streamed token would be an event.
func changedFields(a, b session.Session) []string {
	var c []string
	add := func(name string, differs bool) {
		if differs {
			c = append(c, name)
		}
	}
	add("name", a.Name != b.Name)
	add("kind", a.Kind != b.Kind)
	add("status", a.Status != b.Status)
	add("status_facts", !slices.EqualFunc(a.StatusFacts, b.StatusFacts, session.Fact.Equal))
	add("cwd", a.CWD != b.CWD)
	add("branch", a.Branch != b.Branch)
	add("activity", a.Activity.Action != b.Activity.Action || a.Activity.Target != b.Activity.Target ||
		a.Activity.Running != b.Activity.Running || !a.Activity.At.Equal(b.Activity.At))
	add("subagents", a.Subagents != b.Subagents)
	return c
}
