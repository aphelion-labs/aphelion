package claudecode

import (
	"fmt"
	"time"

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

// unknownTime stands in for an unrecorded time in a status fact (requirement
// "Every status carries its facts").
const unknownTime = "unknown time"

// statusOf applies the ADR 0008 status rules to a live session, first match
// wins (requirement "Status rules apply in a fixed order"), and returns the
// status with the facts that produced it, each naming its source (requirement
// "Every status carries its facts"). question is the transcript's newest
// AskUserQuestion with no tool_result, or nil; h holds the facts still open
// (hookFactsOf). The rules take no clock and read no message text (requirement
// "No state depends on elapsed time").
func statusOf(e registryEntry, question *toolCall, h hookFacts) (string, []string) {
	changed := msTime(e.StatusUpdatedAt)
	waiting := e.Status == registryWaiting
	reg := registryFact(e)

	// 1. waiting: question (requirement "Waiting on a question").
	var facts []string
	if question != nil {
		facts = append(facts, fmt.Sprintf("transcript: %s at %s has no tool_result", askUserQuestionTool, factTime(question.At)))
	}
	if !h.questionAt.IsZero() {
		facts = append(facts, fmt.Sprintf("hook: %s for %s at %s", h.questionVia, askUserQuestionTool, factTime(h.questionAt)))
	}
	if len(facts) > 0 {
		if waiting {
			facts = append(facts, reg)
		}
		return session.StatusWaitingQuestion, facts
	}

	// 2. waiting: permission (requirement "Waiting on a permission").
	if !h.permissionAt.IsZero() {
		what := h.permissionVia
		if h.permissionTool != "" {
			what += " for " + h.permissionTool
		}
		facts = append(facts, fmt.Sprintf("hook: %s at %s", what, factTime(h.permissionAt)))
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
		return session.StatusWaitingPrefix + e.WaitingFor, []string{reg}
	case e.Status == registryBusy:
		// 4. working, with no timeout (requirement "Working").
		return session.StatusWorking, []string{reg}
	case e.Status == registryIdle && h.idlePromptAt.After(changed):
		// 5. idle 60s+: Claude Code sends idle_prompt after about 60 s idle
		// (requirement "Idle and idle 60s+").
		return session.StatusIdleLong, []string{reg, "hook: Notification " + noteIdlePrompt + " at " + factTime(h.idlePromptAt)}
	case e.Status == registryIdle:
		// 6. idle (requirement "Idle and idle 60s+").
		return session.StatusIdle, []string{reg}
	case e.Status == "":
		return statusUnknown, []string{"registry: no status field"}
	default:
		// A registry status the rules do not know, or waiting with no
		// waitingFor, is passed through verbatim (requirement "Registry
		// statuses without a rule pass through").
		return e.Status, []string{reg}
	}
}

// clearedAt is when the newest registry status seen that is not waiting
// began, in unix ms: the one in e, or else the one remembered in prev, the
// session's entry at the last snapshot. Facts older than it stay cleared when
// the registry says waiting again (requirement "Waiting facts are cleared by
// later observations"). A status that came and went between two snapshots was
// never seen, so it clears nothing.
func clearedAt(prev, e registryEntry) int64 {
	if e.Status == registryWaiting {
		return prev.ClearedAt
	}
	return max(prev.ClearedAt, e.StatusUpdatedAt)
}

// exitedStatus is the status of a session with no live registry entry
// (requirement "Exited sessions stay listed for a retention window"), with a
// registry and a transcript fact (requirement "Every status carries its
// facts", scenario "Exited event"). e is the session's registry entry, still
// on disk when present is true, or the last one seen live, or nil if none was
// seen; written is when the transcript was last written, or zero if there is
// none.
func exitedStatus(e *registryEntry, present bool, written time.Time) (string, []string) {
	var reg string
	switch {
	case e == nil:
		reg = "registry: no entry names this session"
	case present:
		reg = fmt.Sprintf("registry: entry for pid %d has no live process", e.PID)
	default:
		reg = fmt.Sprintf("registry: entry for pid %d removed", e.PID)
	}
	transcript := "transcript: none found"
	if !written.IsZero() {
		transcript = "transcript: last written " + factTime(written)
	}
	return session.StatusExited, []string{reg, transcript}
}

// registryFact describes the registry's status of a session.
func registryFact(e registryEntry) string {
	since := factTime(msTime(e.StatusUpdatedAt))
	if e.WaitingFor != "" {
		return fmt.Sprintf("registry: status %q, waitingFor %q since %s", e.Status, e.WaitingFor, since)
	}
	return fmt.Sprintf("registry: status %q since %s", e.Status, since)
}

// factTime writes a time in a status fact, in UTC so a fact does not depend
// on the machine's time zone.
func factTime(t time.Time) string {
	if t.IsZero() {
		return unknownTime
	}
	return t.UTC().Format(time.RFC3339)
}
