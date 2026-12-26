package session

import (
	"net/http"
	"time"
)

// Status values, in the order the status rules test them (spec requirement
// "Status rules apply in a fixed order", ADR 0008). Every status comes from an
// observed fact, never from a timeout or a guess; adapters record which fact
// in Session.StatusFacts.
const (
	// StatusWaitingPrefix starts every waiting status; an adapter appends an
	// observed wait reason verbatim (requirement "Other registry waits pass
	// through").
	StatusWaitingPrefix = "waiting: "
	// StatusWaitingQuestion: the agent asked the human a question and has no
	// answer yet (requirement "Waiting on a question").
	StatusWaitingQuestion = StatusWaitingPrefix + "question"
	// StatusWaitingPermission: the agent asked the human to approve a tool
	// call (requirement "Waiting on a permission").
	StatusWaitingPermission = StatusWaitingPrefix + "permission"
	// StatusWorking: the agent is in a turn (requirement "Working").
	StatusWorking = "working"
	// StatusIdleLong: idle, and the agent itself reported it has been idle
	// for about a minute (requirement "Idle and idle 60s+").
	StatusIdleLong = "idle 60s+"
	// StatusIdle: the turn ended and the agent waits for the next prompt
	// (requirement "Idle and idle 60s+").
	StatusIdle = "idle"
	// StatusExited: no live process backs the session (requirement "Exited
	// sessions stay listed for a retention window").
	StatusExited = "exited"
)

// Kind values (requirement "Session kind is derived from entrypoint then
// registry kind"). An adapter may pass another observed kind through verbatim.
const (
	// KindInteractive is a human-driven terminal or IDE session.
	KindInteractive = "interactive"
	// KindHeadless is a scripted, non-interactive run.
	KindHeadless = "headless"
)

// Session is one agent session as the daemon sees it.
type Session struct {
	ID          string // stable session id
	Agent       string // the adapter that produced it, e.g. "claude-code" (ADR 0009)
	Name        string // human-readable name
	Kind        string // a Kind value, or an observed kind passed through
	Status      string // a Status value, or an observed wait passed through
	StatusFacts []Fact // the observed facts behind Status, each naming its source
	Live        bool   // a live process backs this session
	PID         int

	CWD    string
	Branch string

	StartedAt      time.Time
	LastActivityAt time.Time

	Activity  Activity // the most recent, or still running, action
	Subagents int      // subagents this session has started

	// Raw holds adapter-specific details that do not fit the neutral fields
	// (ADR 0009).
	Raw map[string]any
}

// Fact is one observed fact behind a status (requirement "Every status
// carries its facts"). Text says it in plain words and ends with its source in
// brackets, for example "Busy (registry)"; it holds no time. At is when the
// source recorded the fact, zero and left out of JSON when it recorded none
// (requirement "Each fact carries its time as a field", draft ADR 0021).
type Fact struct {
	Text string    `json:"text"`
	At   time.Time `json:"at,omitzero"`
}

// Equal reports whether f and g hold the same text and the same instant.
func (f Fact) Equal(g Fact) bool { return f.Text == g.Text && f.At.Equal(g.At) }

// Activity is the agent's most recent action, e.g. {Action: "Read", Target:
// "main.go"} (requirement "Activity reports the latest action").
type Activity struct {
	Action  string    `json:"action"`
	Target  string    `json:"target,omitempty"`
	At      time.Time `json:"at"`
	Running bool      `json:"running"` // started, and no result recorded yet
}

// IsZero reports whether no activity has been seen.
func (a Activity) IsZero() bool { return a.Action == "" }

// Source produces snapshots of the sessions of one agent product; each
// adapter implements it (ADR 0013).
type Source interface {
	// Snapshot returns every session the source lists at now.
	Snapshot(now time.Time) ([]Session, error)
	// WatchPaths returns the paths whose changes should trigger a new
	// snapshot. The daemon reads it again after every snapshot, so it may grow.
	WatchPaths() []string
}

// MaxHookBody is the largest hook body the daemon takes, 10 MB read as
// 10,485,760 bytes; the hook command sends none larger. Owner decisions on
// issue #45: 10 MB, about 20 times the largest tool result in 208 local
// transcripts, to protect the daemon's memory (2026-12-24), meaning 10 << 20
// bytes (OD 3 (b), 2026-12-25); requirement "Hook bodies are limited in size".
const MaxHookBody = 10 << 20

// Starter is implemented by an adapter whose agent aphelion's window can
// start (design.md of change 10, D1; draft ADR 0036). The window looks the
// program up on PATH and starts it as an argument list, with no shell, in the
// folder the user chose; nothing from a session goes on its command line.
type Starter interface {
	// StartCommand returns the program, a name to look up on PATH, and its
	// arguments, which start the agent so that it sends its hooks through
	// aphelion, the absolute path of the aphelion binary, read once when the
	// list starts (D7).
	StartCommand(aphelion string) (program string, args []string)
}

// HookReceiver is implemented by a Source that receives its agent's hooks.
// The daemon checks each source for it and mounts HookHandler at
// POST /hooks/<Agent()> on its hook listener (ADR 0014).
type HookReceiver interface {
	// Agent names the adapter, as in Session.Agent, e.g. "claude-code".
	Agent() string
	// HookHandler handles one hook request. It never answers with a decision.
	HookHandler() http.Handler
}
