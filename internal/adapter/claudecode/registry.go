package claudecode

import (
	"encoding/json"
	"io/fs"
	"path"
	"strings"
	"time"

	"github.com/aphelion-labs/aphelion/internal/session"
)

// Paths inside the Claude Code directory (normally ~/.claude). Every read goes
// through an fs.FS rooted there, so tests can prove which files are opened
// (requirement "Registry secret files are never opened").
const (
	// sessionsDir holds one <pid>.json registry entry per running session,
	// beside <pid>.<hex>.key secrets (requirement "Claude Code sessions are
	// discovered from the registry").
	sessionsDir = "sessions"
	// registryGlob matches registry entries and nothing else in sessionsDir;
	// the *.key files must never be opened (ADR 0008).
	registryGlob = "*.json"
)

// Registry values the kind derivation tests (requirement "Session kind is
// derived from entrypoint then registry kind").
const (
	// entrypointSDKPrefix starts the entrypoint of `claude -p` runs
	// ("sdk-cli") and other SDK clients.
	entrypointSDKPrefix = "sdk"
	// registryKindInteractive is the registry kind of terminal sessions, and
	// also of `claude -p` runs.
	registryKindInteractive = "interactive"
)

// registryEntry is one sessions/<pid>.json file. Claude Code writes one per
// running session and deletes it when the process exits. The format is
// internal, so every field is optional (requirement "Parsers tolerate unknown
// and malformed input").
type registryEntry struct {
	PID             int    `json:"pid"`
	SessionID       string `json:"sessionId"`
	CWD             string `json:"cwd"`
	StartedAt       int64  `json:"startedAt"` // unix ms
	ProcStart       string `json:"procStart"` // /proc/<pid>/stat field 22 at launch
	Version         string `json:"version"`
	Kind            string `json:"kind"`       // "interactive" (also for -p runs), "bg", ...
	Entrypoint      string `json:"entrypoint"` // "cli", "sdk-cli" (claude -p), ...
	Tmux            string `json:"tmux"`
	Name            string `json:"name"`
	NameSource      string `json:"nameSource"` // "derived", "auto" or "user"
	Status          string `json:"status"`     // "busy", "idle" or "waiting"
	WaitingFor      string `json:"waitingFor"` // with "waiting": "permission prompt", "input needed", ...
	StatusUpdatedAt int64  `json:"statusUpdatedAt"`

	// File is the entry's path inside the Claude Code directory, e.g.
	// "sessions/4266.json".
	File string `json:"-"`
}

// readRegistry returns every parseable entry in the registry of the Claude
// Code directory claude. It opens only *.json files: listing the directory
// names the *.key secrets beside them, but they are never opened, read or
// statted (requirement "Registry secret files are never opened"). Entries
// without a session id cannot be matched to anything and are skipped.
func readRegistry(claude fs.FS) []registryEntry {
	paths, err := fs.Glob(claude, path.Join(sessionsDir, registryGlob))
	if err != nil {
		return nil
	}
	var out []registryEntry
	for _, p := range paths {
		b, err := fs.ReadFile(claude, p)
		if err != nil {
			continue // removed between listing and reading: the session exited
		}
		var e registryEntry
		if json.Unmarshal(b, &e) != nil || e.SessionID == "" {
			continue // half-written, or a shape we do not know
		}
		e.File = p
		out = append(out, e)
	}
	return out
}

// kindOf derives the session kind (requirement "Session kind is derived from
// entrypoint then registry kind"). `claude -p` registers with kind
// "interactive" but entrypoint "sdk-cli", so the entrypoint is tested first.
func kindOf(entrypoint, registryKind string) string {
	switch {
	case strings.HasPrefix(entrypoint, entrypointSDKPrefix):
		return session.KindHeadless
	case registryKind == "" || registryKind == registryKindInteractive:
		return session.KindInteractive
	default:
		return registryKind
	}
}

// msTime converts a registry unix-millisecond time; zero or less means unset.
func msTime(ms int64) time.Time {
	if ms <= 0 {
		return time.Time{}
	}
	return time.UnixMilli(ms).UTC()
}
