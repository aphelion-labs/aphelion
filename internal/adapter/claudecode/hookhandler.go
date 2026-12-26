package claudecode

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"os"
	"strconv"
	"time"
)

// hookBody is the part of a Claude Code http hook body that is kept. Every
// other field, tool_input and prompt included, is never decoded (requirement
// "Hook log stores no tool input and no prompt text").
type hookBody struct {
	SessionID        string `json:"session_id"`
	HookEventName    string `json:"hook_event_name"`
	ToolName         string `json:"tool_name"`
	NotificationType string `json:"notification_type"`
}

// maxHookBody is the largest hook body the receiver reads, 10 MB read as
// 10,485,760 bytes. Owner decisions on issue #45: 10 MB, about 20 times the
// largest tool result in 208 local transcripts, to protect the daemon's
// memory (2026-12-24), meaning 10 << 20 bytes (OD 3 (b), 2026-12-25);
// requirement "Hook bodies are limited in size".
const maxHookBody = 10 << 20

// hookHandler receives Claude Code http hooks and appends one record per hook
// to the session's hook log in hooks (ADR 0014). The daemon mounts it at
// POST /hooks/claude-code.
type hookHandler struct{ hooks *os.Root }

// ServeHTTP answers a valid hook with an empty 2xx body, which Claude Code
// reads as no decision, so a hook can never change what a session does. A
// body that is not application/json, or has no session id or event name, is a
// client error and is not recorded (requirement "Hook receiver never makes a
// decision"), and so is a body over maxHookBody, with 413. If the record cannot be written the answer is a server error,
// which Claude Code treats as a non-blocking hook error.
func (h hookHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// A web page can post other types here without a CORS preflight
	// (requirement "Hooks are accepted only as JSON").
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		http.Error(w, "expected Content-Type application/json", http.StatusUnsupportedMediaType)
		return
	}
	body := http.MaxBytesReader(w, r.Body, maxHookBody)
	var in hookBody
	err := json.NewDecoder(body).Decode(&in)
	if err == nil {
		// What follows the object counts towards the limit too.
		_, err = io.Copy(io.Discard, body)
	}
	if tooLarge := (*http.MaxBytesError)(nil); errors.As(err, &tooLarge) {
		http.Error(w, "hook body over "+strconv.Itoa(maxHookBody)+" bytes", http.StatusRequestEntityTooLarge)
		return
	}
	if err != nil || in.SessionID == "" || in.HookEventName == "" {
		http.Error(w, "expected a Claude Code hook JSON object with session_id and hook_event_name", http.StatusBadRequest)
		return
	}
	rec := hookRecord{
		ReceivedAt: time.Now().UTC(), Event: in.HookEventName, SessionID: in.SessionID,
		ToolName: in.ToolName, NotificationType: in.NotificationType,
	}
	if err := appendHookRecord(h.hooks, rec); err != nil {
		http.Error(w, "hook log: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}
