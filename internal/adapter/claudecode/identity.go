package claudecode

import (
	"path/filepath"
	"strings"

	"github.com/aphelion-labs/aphelion/internal/session"
)

// agentName names this adapter in the feed's agent field and its hook route
// (ADR 0009, ADR 0014).
const agentName = "claude-code"

// fallbackNamePrefix starts the name of a session with no registry name and no
// transcript title, followed by the first group of its id (requirement
// "Session identity and context fields", scenario "Unnamed session").
const fallbackNamePrefix = "claude-"

// identity fills the identity and context fields of a session from its
// registry entry and its transcript, either of which may be nil (requirement
// "Session identity and context fields"). Claude Code details that have no
// neutral field (entrypoint, version, file paths, tmux) go under Raw
// (requirement "Field names are agent-neutral"); dir is the Claude Code
// directory on disk, used only to write those paths. Status, StatusFacts,
// Live, Activity and Subagents are left to the caller.
func identity(dir string, e *registryEntry, t *transcript) session.Session {
	s := session.Session{Agent: agentName, Raw: map[string]any{}}
	var title string
	if e != nil {
		s.ID, s.Name, s.PID, s.CWD = e.SessionID, e.Name, e.PID, e.CWD
		s.Kind = kindOf(e.Entrypoint, e.Kind)
		s.StartedAt = msTime(e.StartedAt)
		s.LastActivityAt = msTime(e.StatusUpdatedAt)
		addRaw(s.Raw, map[string]string{
			"registry_file":        filepath.Join(dir, filepath.FromSlash(e.File)),
			"registry_kind":        e.Kind,
			"registry_status":      e.Status,
			"registry_waiting_for": e.WaitingFor,
			"entrypoint":           e.Entrypoint,
			"version":              e.Version,
			"tmux":                 e.Tmux,
			"name_source":          e.NameSource,
		})
	}
	if t != nil {
		title = t.title()
		if e == nil {
			s.ID = t.sessionID()
			s.Kind = kindOf(t.entrypoint, "")
			addRaw(s.Raw, map[string]string{"entrypoint": t.entrypoint, "version": t.version})
		}
		if s.CWD == "" {
			s.CWD = t.cwd
		}
		s.Branch = t.branch
		if t.lastRecordAt.After(s.LastActivityAt) {
			s.LastActivityAt = t.lastRecordAt
		}
		addRaw(s.Raw, map[string]string{"transcript": filepath.Join(dir, filepath.FromSlash(t.path))})
	}
	if s.Name == "" {
		s.Name = title
	}
	if s.Name == "" {
		s.Name = fallbackNamePrefix + firstGroup(s.ID)
	}
	return s
}

// firstGroup is the part of a UUID session id before its first '-'.
func firstGroup(id string) string {
	group, _, _ := strings.Cut(id, "-")
	return group
}

// addRaw copies the non-empty values of kv into raw.
func addRaw(raw map[string]any, kv map[string]string) {
	for k, v := range kv {
		if v != "" {
			raw[k] = v
		}
	}
}
