package claudecode

import (
	"encoding/json"
	"errors"
	"io/fs"
	"path"
	"slices"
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
	// ClearedAt is when the newest status that is not "waiting" began, as far
	// as Source has seen (clearedAt), in unix ms.
	ClearedAt int64 `json:"-"`
}

// readRegistry returns every entry in the registry of the Claude Code
// directory claude. It opens only *.json files: listing the directory names
// the *.key secrets beside them, but they are never opened, read or statted
// (requirement "Registry secret files are never opened"). Claude Code rewrites
// entries in place, so a file that is there but cannot be read or parsed keeps
// its entry in last, the previous result (requirement "Claude Code sessions
// are discovered from the registry"). Entries without a session id cannot be
// matched to anything and count as unparseable.
func readRegistry(claude fs.FS, last []registryEntry) ([]registryEntry, error) {
	files, err := readDir(claude, sessionsDir)
	if err != nil {
		return nil, err
	}
	var out []registryEntry
	for _, f := range files {
		if ok, _ := path.Match(registryGlob, f.Name()); !ok {
			continue
		}
		p := path.Join(sessionsDir, f.Name())
		b, err := fs.ReadFile(claude, p)
		if errors.Is(err, fs.ErrNotExist) {
			continue // removed between listing and reading: the session exited
		}
		var e registryEntry
		if err == nil {
			err = json.Unmarshal(b, &e)
		}
		// A field that changed its type reads as missing; the others are set.
		var typeErr *json.UnmarshalTypeError
		if err != nil && !errors.As(err, &typeErr) || e.SessionID == "" {
			i := slices.IndexFunc(last, func(l registryEntry) bool { return l.File == p })
			if i < 0 {
				continue // never parsed: half-written, or a shape we do not know
			}
			e = last[i]
		}
		e.File = p
		out = append(out, e)
	}
	return out, nil
}

// readDir lists dir, which has no entries if it does not exist. Any other
// error is returned, so that a failed read is not taken for a missing file.
func readDir(claude fs.FS, dir string) ([]fs.DirEntry, error) {
	entries, err := fs.ReadDir(claude, dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return entries, err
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
