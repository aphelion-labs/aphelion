package claudecode

import (
	"fmt"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/aphelion-labs/aphelion/internal/session"
)

// Registry status values and the waitingFor value the status rules test
// (ADR 0008).
const (
	registryBusy    = "busy"
	registryIdle    = "idle"
	registryWaiting = "waiting"
	// waitingForPermission is the waitingFor of a permission prompt
	// (requirement "Waiting on a permission").
	waitingForPermission = "permission prompt"
)

// statusUnknown is the status of a live session whose registry entry has no
// status field (requirement "Registry statuses without a rule pass through").
const statusUnknown = "unknown"

// The sources a fact's text names in brackets at its end (requirement "Every
// status carries its facts").
const (
	sourceRegistry   = "registry"
	sourceTranscript = "transcript"
	sourceHook       = "hook"
)

// statusOf applies the ADR 0008 status rules to a live session, first match
// wins (requirement "Status rules apply in a fixed order"), and returns the
// status with the facts that produced it, each naming its source (requirement
// "Every status carries its facts"). question is the transcript's newest
// AskUserQuestion with no tool_result, or nil; h holds the facts still open
// (hookFactsOf). The rules take no clock and read no message text (requirement
// "No state depends on elapsed time").
func statusOf(e registryEntry, question *toolCall, h hookFacts) (string, []session.Fact) {
	changed := msTime(e.StatusUpdatedAt)
	waiting := e.Status == registryWaiting
	reg := registryFact(e)

	// 1. waiting: question (requirement "Waiting on a question").
	var facts []session.Fact
	if question != nil {
		facts = append(facts, fact("Asked a question, no answer yet", sourceTranscript, question.At))
	}
	if !h.questionAt.IsZero() {
		facts = append(facts, fact("Asked a question", sourceHook, h.questionAt))
	}
	if len(facts) > 0 {
		if waiting {
			facts = append(facts, reg)
		}
		return session.StatusWaitingQuestion, facts
	}

	// 2. waiting: permission (requirement "Waiting on a permission").
	if !h.permissionAt.IsZero() {
		text := "Asked for permission"
		if h.permissionTool != "" {
			text = "Asked to use " + h.permissionTool
		}
		facts = append(facts, fact(text, sourceHook, h.permissionAt))
	}
	if waiting && e.WaitingFor == waitingForPermission {
		facts = append(facts, reg)
	}
	if len(facts) > 0 {
		return session.StatusWaitingPermission, facts
	}

	switch {
	case waiting && e.WaitingFor != "":
		// 3. waiting: <value> (requirement "Other registry waits pass through").
		return session.StatusWaitingPrefix + e.WaitingFor, []session.Fact{reg}
	case e.Status == registryBusy:
		// 4. working, with no timeout (requirement "Working").
		return session.StatusWorking, []session.Fact{reg}
	case e.Status == registryIdle && h.idlePromptAt.After(changed):
		// 5. idle 60s+: Claude Code sends idle_prompt after about 60 s idle
		// (requirement "Idle and idle 60s+").
		return session.StatusIdleLong, []session.Fact{reg, fact("Reported idle", sourceHook, h.idlePromptAt)}
	case e.Status == registryIdle:
		// 6. idle (requirement "Idle and idle 60s+").
		return session.StatusIdle, []session.Fact{reg}
	case e.Status == "":
		return statusUnknown, []session.Fact{fact("No status", sourceRegistry, time.Time{})}
	default:
		// A registry status the rules do not know, or waiting with no
		// waitingFor, is passed through verbatim (requirement "Registry
		// statuses without a rule pass through").
		return e.Status, []session.Fact{reg}
	}
}

// clearedAt is when the last registry status seen that is not waiting began,
// in unix ms: the one in e, or else the one remembered in prev, the session's
// entry at the last snapshot. Facts older than it stay cleared when the
// registry says waiting again (requirement "Waiting facts are cleared by later
// observations"). It is the last one seen, not the one with the latest time,
// so a clock stepped back clears only until the next status change (owner
// decision, 2026-12-25, issue #45). A status that came and went between two
// snapshots was never seen, so it clears nothing.
func clearedAt(prev, e registryEntry) int64 {
	if e.Status == registryWaiting {
		return prev.ClearedAt
	}
	return e.StatusUpdatedAt
}

// exitedStatus is the status of a session with no live registry entry
// (requirement "Exited sessions stay listed for a retention window"), with a
// registry and a transcript fact (requirement "Every status carries its
// facts", scenarios "Exited event" and "Entry now names another session"). e
// is the session's registry entry, still on disk when present is true, or the
// last one seen live, or nil if none was seen; renamed is true when that
// process's entry on disk now names another session; written is when the
// transcript was last written, or zero if there is none.
func exitedStatus(e *registryEntry, present, renamed bool, written time.Time) (string, []session.Fact) {
	var reg session.Fact
	switch {
	case e == nil:
		reg = fact("No entry for this session", sourceRegistry, time.Time{})
	case present:
		reg = fact(fmt.Sprintf("Process %d is not live", e.PID), sourceRegistry, time.Time{})
	case renamed:
		reg = fact(fmt.Sprintf("Entry for process %d now names another session", e.PID), sourceRegistry, time.Time{})
	default:
		reg = fact(fmt.Sprintf("Entry for process %d was removed", e.PID), sourceRegistry, time.Time{})
	}
	transcript := fact("None found", sourceTranscript, time.Time{})
	if !written.IsZero() {
		transcript = fact("Last written", sourceTranscript, written)
	}
	return session.StatusExited, []session.Fact{reg, transcript}
}

// registryFact describes the registry's status of a session, at the time it
// last changed: the status with a capital first letter, then what it waits
// for, if anything (design.md of issue #72, "Status and facts").
func registryFact(e registryEntry) session.Fact {
	text := capitalise(e.Status)
	switch {
	case e.WaitingFor == "":
	case e.Status == registryWaiting:
		text += " for " + e.WaitingFor
	default:
		text += ", waiting for " + e.WaitingFor
	}
	return fact(text, sourceRegistry, msTime(e.StatusUpdatedAt))
}

// fact builds a status fact whose text ends with its source in brackets; at
// is zero when the source recorded no time (draft ADR 0021).
func fact(text, source string, at time.Time) session.Fact {
	return session.Fact{Text: text + " (" + source + ")", At: at}
}

// capitalise writes s with a capital first letter.
func capitalise(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	if n == 0 {
		return s
	}
	return string(unicode.ToUpper(r)) + s[n:]
}
