package claudecode

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// Hook log location (owner decision 4, requirement "Hook log stores no tool
// input and no prompt text"): $XDG_RUNTIME_DIR/aphelion/hooks/claude-code/,
// one <sessionId>.jsonl per session, never pruned. Without XDG_RUNTIME_DIR it
// falls back to aphelion-<uid>/hooks/claude-code/ under the system temp
// directory, as PoC 01 did (design.md "Owner decisions").
const (
	// runtimeDirEnv names the per-user runtime directory of the XDG Base
	// Directory specification.
	runtimeDirEnv = "XDG_RUNTIME_DIR"
	// productDir names aphelion under the runtime or temp directory.
	productDir = "aphelion"
	// hooksDir holds one folder of hook logs per adapter.
	hooksDir = "hooks"
	// hookLogExt ends every hook log file name.
	hookLogExt = ".jsonl"
	// hookDirPerm and hookLogPerm give only the owner access, as the XDG
	// Base Directory specification requires of $XDG_RUNTIME_DIR (mode 0700),
	// so the temp-directory fallback is no more open than the runtime one.
	hookDirPerm = 0o700
	hookLogPerm = 0o600
)

// DefaultHookDir is the Claude Code hook log directory: under
// $XDG_RUNTIME_DIR, or else under the system temp directory (owner decision
// 4).
func DefaultHookDir() string {
	if d := os.Getenv(runtimeDirEnv); d != "" {
		return filepath.Join(d, productDir, hooksDir, agentName)
	}
	return filepath.Join(os.TempDir(), productDir+"-"+strconv.Itoa(os.Getuid()), hooksDir, agentName)
}

// PrepareHookDir creates dir, the hook log directory as DefaultHookDir gives
// it, checks that no other user can reach it, and opens it. Each folder from
// aphelion, or aphelion-<uid>, down to dir must be a directory, not a symbolic
// link, owned by this user, with no permission for group or others; a missing
// one is created so. Otherwise the error names the folder (requirement "Hook
// log directory is private to the user", draft ADR 0026). The daemon reads
// and writes hook logs only through the returned folder, never through the
// path again, so a folder that is deleted while it runs and made again by
// someone else is never used (issue #94).
func PrepareHookDir(dir string) (*os.Root, error) {
	if err := prepareHookDir(dir, os.Getuid()); err != nil {
		return nil, err
	}
	return os.OpenRoot(dir)
}

// prepareHookDir is the check of PrepareHookDir for the user uid, so that a
// test can check folders against another user.
func prepareHookDir(dir string, uid int) error {
	hooks := filepath.Dir(dir)
	for _, d := range []string{filepath.Dir(hooks), hooks, dir} {
		if err := os.Mkdir(d, hookDirPerm); err != nil && !errors.Is(err, fs.ErrExist) {
			return err
		}
		fi, err := os.Lstat(d)
		if err != nil {
			return err
		}
		if err := checkHookFolder(d, fi, uid); err != nil {
			return err
		}
	}
	return nil
}

// checkHookFolder fails unless fi, the folder d, is a directory, not a
// symbolic link, owned by uid, with no permission for group or others.
func checkHookFolder(d string, fi fs.FileInfo, uid int) error {
	owner, known := fileOwner(fi)
	switch {
	case fi.Mode()&fs.ModeSymlink != 0:
		return fmt.Errorf("hook log directory: %s is a symbolic link", d)
	case !fi.IsDir():
		return fmt.Errorf("hook log directory: %s is not a directory", d)
	case !known:
		return fmt.Errorf("hook log directory: cannot tell who owns %s", d)
	case owner != uid:
		return fmt.Errorf("hook log directory: %s is owned by user %d, not %d", d, owner, uid)
	case fi.Mode().Perm()&^hookDirPerm != 0:
		return fmt.Errorf("hook log directory: %s has mode %v, open to group or others", d, fi.Mode().Perm())
	}
	return nil
}

// checkHookRoot checks again, before each use, that hooks, the open hook log
// directory, is still this user's with no permission for group or others, in
// case its mode was changed while the daemon runs (issue #94).
func checkHookRoot(hooks *os.Root) error {
	fi, err := hooks.Stat(".")
	if err != nil {
		return err
	}
	return checkHookFolder(hooks.Name(), fi, os.Getuid())
}

// hookRecord is one line of a session's hook log. It holds the five fields
// the requirement "Hook log stores no tool input and no prompt text" allows,
// and nothing else of the hook body.
type hookRecord struct {
	ReceivedAt       time.Time `json:"received_at"` // UTC
	Event            string    `json:"event"`       // hook_event_name
	SessionID        string    `json:"session_id"`
	ToolName         string    `json:"tool_name,omitempty"`
	NotificationType string    `json:"notification_type,omitempty"`
}

// hookLogName is the file name of a session's hook log. The session id comes
// from a request body, so it is reduced to letters, digits and '-' and cannot
// name a path outside the hook log directory.
func hookLogName(sessionID string) string {
	return slug(sessionID) + hookLogExt
}

// appendHookRecord adds one record to its session's hook log in hooks, the
// hook log directory PrepareHookDir opened. The hook log directory is
// aphelion's own, outside the Claude Code directory, so it is written with os
// rather than through the read-only Claude fs.FS. It is never created again
// here, and a deleted one is not written to: creating a file in it fails
// (draft ADR 0026, issue #94).
func appendHookRecord(hooks *os.Root, r hookRecord) error {
	b, err := json.Marshal(r)
	if err != nil {
		return err
	}
	if err := checkHookRoot(hooks); err != nil {
		return err
	}
	f, err := hooks.OpenFile(hookLogName(r.SessionID), os.O_APPEND|os.O_CREATE|os.O_WRONLY, hookLogPerm)
	if err != nil {
		return err
	}
	_, err = f.Write(append(b, '\n'))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

// readHookLog returns the records of a session's hook log in hooks, the hook
// log directory. A missing log has no records; a line that does not parse,
// such as a half-written last line, is skipped (requirement "Parsers tolerate
// unknown and malformed input").
func readHookLog(hooks fs.FS, sessionID string) []hookRecord {
	b, err := fs.ReadFile(hooks, hookLogName(sessionID))
	if err != nil {
		return nil
	}
	var out []hookRecord
	for line := range bytes.Lines(b) {
		var r hookRecord
		if json.Unmarshal(line, &r) != nil || r.Event == "" {
			continue
		}
		out = append(out, r)
	}
	return out
}

// Hook event names and Notification types the status rules use (ADR 0008).
const (
	hookPreToolUse         = "PreToolUse"
	hookPermissionRequest  = "PermissionRequest"
	hookNotification       = "Notification"
	hookPostToolUse        = "PostToolUse"
	hookPostToolUseFailure = "PostToolUseFailure"
	hookStop               = "Stop"
	hookUserPromptSubmit   = "UserPromptSubmit"

	notePermissionPrompt = "permission_prompt"
	noteIdlePrompt       = "idle_prompt"
	noteAgentNeedsInput  = "agent_needs_input"
)

// hookFacts is what a session's hook log says now (ADR 0008).
type hookFacts struct {
	// An open AskUserQuestion: set by a PreToolUse or PermissionRequest hook
	// for that tool (requirement "Waiting on a question").
	questionAt time.Time

	// An open permission prompt: set by a PermissionRequest hook for any
	// other tool, or by a permission_prompt Notification while no question
	// or permission is open (requirement "Waiting on a permission").
	permissionAt   time.Time
	permissionTool string // empty when only the Notification was seen

	idlePromptAt time.Time // requirement "Idle and idle 60s+"
	needsInputAt time.Time // recorded under raw only (owner decision 8)
}

// hookFactsOf folds a session's hook records, oldest first. A PostToolUse,
// PostToolUseFailure, Stop or UserPromptSubmit hook clears every fact before
// it, and so does cleared, the start of the last registry status seen that was
// not waiting, for question and permission facts: approving a prompt flips the
// registry to busy long before the tool's PostToolUse (requirement "Waiting
// facts are cleared by later observations").
func hookFactsOf(records []hookRecord, cleared time.Time) hookFacts {
	var f hookFacts
	for _, r := range records {
		switch {
		case r.Event == hookPostToolUse || r.Event == hookPostToolUseFailure ||
			r.Event == hookStop || r.Event == hookUserPromptSubmit:
			f = hookFacts{}
		case r.Event == hookNotification && r.NotificationType == noteIdlePrompt:
			f.idlePromptAt = r.ReceivedAt
		case r.Event == hookNotification && r.NotificationType == noteAgentNeedsInput:
			f.needsInputAt = r.ReceivedAt
		case cleared.After(r.ReceivedAt):
			// A question or permission the registry has since cleared.
		case (r.Event == hookPreToolUse || r.Event == hookPermissionRequest) && r.ToolName == askUserQuestionTool:
			// Claude Code fires PermissionRequest, and later a
			// permission_prompt Notification, for AskUserQuestion too; the
			// tool name makes it a question (ADR 0008).
			if f.questionAt.IsZero() {
				f.questionAt = r.ReceivedAt
			}
		case r.Event == hookPermissionRequest:
			f.permissionAt, f.permissionTool = r.ReceivedAt, r.ToolName
		case r.Event == hookNotification && r.NotificationType == notePermissionPrompt:
			// The Notification names no tool, so it counts only when no
			// question or permission is open already.
			if f.questionAt.IsZero() && f.permissionAt.IsZero() {
				f.permissionAt = r.ReceivedAt
			}
		}
	}
	return f
}
