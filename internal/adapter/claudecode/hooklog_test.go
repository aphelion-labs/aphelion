package claudecode

import (
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"testing"
	"time"
)

// testHookDir is the recorded hook log directory (testdata/README.md).
const testHookDir = "testdata/hooks"

// TestReadHookLogReplay replays every recorded hook log (AC3): each complete
// record is read, and a line that is not JSON or is half-written is skipped.
func TestReadHookLogReplay(t *testing.T) {
	hooks := os.DirFS(testHookDir)
	for id, want := range map[string]int{
		"2e8d4b17-6f3a-4c29-b1e0-5a7c9d3f8e42": 4,
		"3d6b8e21-9c4f-4a07-b5d2-1e8f7a3c6b90": 5,
		"5b0f2c1e-8a4d-4c6b-9e21-3f7a1d2c4b55": 4,
		"6f2a9d14-8e3b-4c71-a6d0-2b9e5f8c1a37": 5, // 6 lines, the last half-written
		"7c3e9a40-1d2b-4f6e-8a5c-9b0d4e2f1a63": 4,
		"9a4f1c63-2b7e-4d85-a0c9-6e3b8f1d2c74": 6, // 7 lines, one not a hook record
	} {
		got := readHookLog(hooks, id)
		if len(got) != want {
			t.Errorf("%s: %d records, want %d", id, len(got), want)
		}
		for _, r := range got {
			if r.SessionID != id || r.ReceivedAt.IsZero() {
				t.Errorf("%s: bad record %+v", id, r)
			}
		}
	}
	if got := readHookLog(hooks, "no-such-session"); got != nil {
		t.Errorf("missing log: %v", got)
	}
}

// TestReadHookLogFields checks the five fields of a recorded record.
func TestReadHookLogFields(t *testing.T) {
	got := readHookLog(os.DirFS(testHookDir), "9a4f1c63-2b7e-4d85-a0c9-6e3b8f1d2c74")
	want := hookRecord{
		ReceivedAt: at(t, "2026-10-17T18:12:40.02Z"), Event: "Notification",
		SessionID: "9a4f1c63-2b7e-4d85-a0c9-6e3b8f1d2c74", NotificationType: "idle_prompt",
	}
	if got[4] != want {
		t.Errorf("got %+v, want %+v", got[4], want)
	}
}

// TestHookFactsReplay folds the recorded hook logs into facts.
func TestHookFactsReplay(t *testing.T) {
	hooks := os.DirFS(testHookDir)
	for id, want := range map[string]hookFacts{
		// PermissionRequest for Bash; the later permission_prompt adds nothing.
		"5b0f2c1e-8a4d-4c6b-9e21-3f7a1d2c4b55": {
			permissionAt: at(t, "2026-10-17T18:11:24.69Z"), permissionTool: "Bash", permissionVia: "PermissionRequest",
		},
		// PreToolUse then PermissionRequest for AskUserQuestion, then
		// permission_prompt: one question, no permission.
		"7c3e9a40-1d2b-4f6e-8a5c-9b0d4e2f1a63": {questionAt: at(t, "2026-10-17T18:11:22.31Z"), questionVia: "PreToolUse"},
		// PermissionRequest cleared by PostToolUseFailure.
		"6f2a9d14-8e3b-4c71-a6d0-2b9e5f8c1a37": {},
		// idle_prompt cleared by the next UserPromptSubmit.
		"3d6b8e21-9c4f-4a07-b5d2-1e8f7a3c6b90": {},
		// idle_prompt and agent_needs_input after Stop.
		"9a4f1c63-2b7e-4d85-a0c9-6e3b8f1d2c74": {
			idlePromptAt: at(t, "2026-10-17T18:12:40.02Z"), needsInputAt: at(t, "2026-10-17T18:12:45.03Z"),
		},
	} {
		if got := hookFactsOf(readHookLog(hooks, id), time.Time{}); got != want {
			t.Errorf("%s:\n got %+v\nwant %+v", id, got, want)
		}
	}
}

// TestAppendHookRecordRoundTrip writes records with the writer and reads them
// back with the reader.
func TestAppendHookRecordRoundTrip(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "hooks", "claude-code")
	want := []hookRecord{
		{ReceivedAt: at(t, "2026-10-17T18:11:24.68Z"), Event: "PreToolUse", SessionID: "s1", ToolName: "Bash"},
		{ReceivedAt: at(t, "2026-10-17T18:11:30.7Z"), Event: "Notification", SessionID: "s1", NotificationType: "permission_prompt"},
	}
	for _, r := range want {
		if err := appendHookRecord(dir, r); err != nil {
			t.Fatal(err)
		}
	}
	if got := readHookLog(os.DirFS(dir), "s1"); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	for p, want := range map[string]os.FileMode{dir: 0o700, filepath.Join(dir, "s1.jsonl"): 0o600} {
		st, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if got := st.Mode().Perm(); got != want {
			t.Errorf("%s: mode %v, want %v", p, got, want)
		}
	}
}

// TestHookLogNameStaysInDir: a session id from a request body cannot name a
// file outside the hook log directory.
func TestHookLogNameStaysInDir(t *testing.T) {
	if got := hookLogName("../../etc/passwd"); got != "------etc-passwd.jsonl" {
		t.Errorf("got %q", got)
	}
}

func TestDefaultHookDir(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", "/run/user/1000")
	if got := DefaultHookDir(); got != "/run/user/1000/aphelion/hooks/claude-code" {
		t.Errorf("with XDG_RUNTIME_DIR: %q", got)
	}
	t.Setenv("XDG_RUNTIME_DIR", "")
	want := filepath.Join(os.TempDir(), "aphelion-"+strconv.Itoa(os.Getuid()), "hooks", "claude-code")
	if got := DefaultHookDir(); got != want {
		t.Errorf("fallback: %q, want %q", got, want)
	}
}
