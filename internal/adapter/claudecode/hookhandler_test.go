package claudecode

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func postHook(t *testing.T, h http.Handler, body string) *httptest.ResponseRecorder {
	t.Helper()
	return postHookAs(t, h, "application/json", body)
}

func postHookAs(t *testing.T, h http.Handler, contentType, body string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/hooks/claude-code", strings.NewReader(body))
	r.Header.Set("Content-Type", contentType)
	h.ServeHTTP(w, r)
	return w
}

// TestHookHandlerRequiresJSON: only application/json is accepted, because a
// web page can post every other type here without a CORS preflight.
func TestHookHandlerRequiresJSON(t *testing.T) {
	const body = `{"session_id":"s1","hook_event_name":"Stop"}`
	for contentType, want := range map[string]int{
		"application/json":                  http.StatusOK,
		"application/json; charset=utf-8":   http.StatusOK,
		"":                                  http.StatusUnsupportedMediaType,
		"text/plain":                        http.StatusUnsupportedMediaType,
		"text/plain;charset=UTF-8":          http.StatusUnsupportedMediaType,
		"application/x-www-form-urlencoded": http.StatusUnsupportedMediaType,
		"multipart/form-data; boundary=x":   http.StatusUnsupportedMediaType,
	} {
		dir := t.TempDir()
		if w := postHookAs(t, hookHandler{hooks: openHooks(t, dir)}, contentType, body); w.Code != want {
			t.Errorf("Content-Type %q: answer %d, want %d", contentType, w.Code, want)
		}
		if n := len(readHookLog(os.DirFS(dir), "s1")); (n == 1) != (want == http.StatusOK) {
			t.Errorf("Content-Type %q: %d records", contentType, n)
		}
	}
}

// TestHookHandlerStoresNoInputOrPrompt is AC8: the stored records hold the
// tool name but no part of tool_input or prompt, and each answer is an empty
// 2xx.
func TestHookHandlerStoresNoInputOrPrompt(t *testing.T) {
	dir := t.TempDir()
	h := hookHandler{hooks: openHooks(t, dir)}
	const id = "5b0f2c1e-8a4d-4c6b-9e21-3f7a1d2c4b55"
	for _, body := range []string{
		`{"session_id":"` + id + `","hook_event_name":"PreToolUse","tool_name":"Bash","tool_input":{"command":"echo SECRET-INPUT"},"cwd":"/home/dev/work","transcript_path":"/x.jsonl"}`,
		`{"session_id":"` + id + `","hook_event_name":"UserPromptSubmit","prompt":"SECRET-PROMPT please"}`,
	} {
		w := postHook(t, h, body)
		if w.Code != http.StatusOK || w.Body.Len() != 0 {
			t.Errorf("answer %d %q, want an empty 200", w.Code, w.Body.String())
		}
	}
	raw, err := os.ReadFile(filepath.Join(dir, id+".jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"SECRET", "command", "tool_input", "prompt\"", "cwd", "transcript"} {
		if strings.Contains(string(raw), secret) {
			t.Errorf("hook log holds %q:\n%s", secret, raw)
		}
	}
	got := readHookLog(os.DirFS(dir), id)
	if len(got) != 2 || got[0].Event != "PreToolUse" || got[0].ToolName != "Bash" || got[1].Event != "UserPromptSubmit" {
		t.Errorf("records %+v", got)
	}
}

// TestHookHandlerPermissionRequest is the scenario "PermissionRequest hook".
func TestHookHandlerPermissionRequest(t *testing.T) {
	dir := t.TempDir()
	w := postHook(t, hookHandler{hooks: openHooks(t, dir)}, `{"session_id":"s1","hook_event_name":"PermissionRequest","tool_name":"Bash"}`)
	if w.Code != http.StatusOK || w.Body.Len() != 0 {
		t.Errorf("answer %d %q", w.Code, w.Body.String())
	}
	got := readHookLog(os.DirFS(dir), "s1")
	if len(got) != 1 || got[0].Event != "PermissionRequest" || got[0].ToolName != "Bash" || got[0].ReceivedAt.Location().String() != "UTC" {
		t.Errorf("records %+v", got)
	}
}

// paddedHook is a valid Stop hook for s1 of exactly size bytes, padded with
// tool input.
func paddedHook(size int) string {
	const prefix, suffix = `{"session_id":"s1","hook_event_name":"Stop","tool_input":"`, `"}`
	return prefix + strings.Repeat("x", size-len(prefix)-len(suffix)) + suffix
}

// A body over maxHookBody, within the object or after it, gets 413 and is not
// recorded, and the next hook is answered; one of exactly maxHookBody bytes is
// recorded (requirement "Hook bodies are limited in size", scenarios "Body
// over the limit" and "Large body within the limit").
func TestHookHandlerBodyLimit(t *testing.T) {
	dir := t.TempDir()
	h := hookHandler{hooks: openHooks(t, dir)}
	for _, body := range []string{
		paddedHook(maxHookBody + 1),
		`{"session_id":"s1","hook_event_name":"Stop"}` + strings.Repeat(" ", maxHookBody),
	} {
		if w := postHook(t, h, body); w.Code != http.StatusRequestEntityTooLarge {
			t.Errorf("body of %d bytes: answer %d, want 413", len(body), w.Code)
		}
	}
	if es, _ := os.ReadDir(dir); len(es) != 0 {
		t.Errorf("recorded %v", es)
	}
	if w := postHook(t, h, paddedHook(maxHookBody)); w.Code != http.StatusOK {
		t.Errorf("body of exactly %d bytes: answer %d, want 200", maxHookBody, w.Code)
	}
	if got := readHookLog(os.DirFS(dir), "s1"); len(got) != 1 || got[0].Event != "Stop" {
		t.Errorf("records %+v, want the one Stop", got)
	}
}

// A hook whose log cannot be written gets 500, and the next hook is answered
// and recorded (scenario "Hook log cannot be written").
func TestHookHandlerLogNotWritable(t *testing.T) {
	dir := t.TempDir()
	// A folder where s1's log would be: no user, not even root, can open it
	// for writing.
	if err := os.Mkdir(filepath.Join(dir, hookLogName("s1")), 0o700); err != nil {
		t.Fatal(err)
	}
	h := hookHandler{hooks: openHooks(t, dir)}
	if w := postHook(t, h, `{"session_id":"s1","hook_event_name":"Stop"}`); w.Code != http.StatusInternalServerError {
		t.Errorf("answer %d, want 500", w.Code)
	}
	if w := postHook(t, h, `{"session_id":"s2","hook_event_name":"Stop"}`); w.Code != http.StatusOK {
		t.Errorf("next hook: answer %d, want 200", w.Code)
	}
	if got := readHookLog(os.DirFS(dir), "s2"); len(got) != 1 {
		t.Errorf("next hook: records %+v, want one", got)
	}
}

// TestHookHandlerRejectsMalformed is the scenario "Malformed hook body".
func TestHookHandlerRejectsMalformed(t *testing.T) {
	dir := t.TempDir()
	h := hookHandler{hooks: openHooks(t, dir)}
	for _, body := range []string{
		``,
		`not json`,
		`[{"session_id":"s1","hook_event_name":"Stop"}]`,
		`{"hook_event_name":"Stop"}`,
		`{"session_id":"s1"}`,
		`{"session_id":"","hook_event_name":"Stop"}`,
	} {
		if w := postHook(t, h, body); w.Code != http.StatusBadRequest {
			t.Errorf("%q: answer %d, want 400", body, w.Code)
		}
	}
	if es, _ := os.ReadDir(dir); len(es) != 0 {
		t.Errorf("recorded %v", es)
	}
}
