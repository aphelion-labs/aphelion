package claudecode

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"path"
	"slices"
	"strings"
	"time"
)

// askUserQuestionTool is the tool Claude Code uses to put a question to the
// human; its tool_result is written once the human has answered (requirement
// "Waiting on a question").
const askUserQuestionTool = "AskUserQuestion"

var errNotSeekable = errors.New("claudecode: transcript file cannot seek")

// toolCall is one tool_use the assistant made.
type toolCall struct {
	ID     string
	Name   string
	Target string    // excerpt of the main input (toolTarget)
	At     time.Time // the record's timestamp
	seq    int       // position in the transcript, for a stable order
}

// transcript is what the adapter knows from one
// projects/<slug>/<sessionId>.jsonl file. update reads the whole file once,
// then only the bytes appended since (requirement "Transcripts are read whole
// once, then by appended bytes"). The format is internal: unknown record
// types, lines that do not parse and missing fields are ignored (requirement
// "Parsers tolerate unknown and malformed input").
type transcript struct {
	path    string // inside the Claude Code directory
	offset  int64  // bytes consumed, always just after a '\n'
	modTime time.Time

	cwd          string
	branch       string // the last gitBranch seen
	entrypoint   string
	version      string
	lastRecordAt time.Time // newest user or assistant record

	last   toolCall            // newest tool call; Name is empty if none
	open   map[string]toolCall // tool calls with no tool_result yet, by id
	seq    int
	titles struct{ custom, agent, ai string }
}

func newTranscript(p string) *transcript { return &transcript{path: p} }

// sessionID is the transcript's file name without its extension.
func (t *transcript) sessionID() string {
	return strings.TrimSuffix(path.Base(t.path), transcriptExt)
}

// title is the session title the transcript records: a custom title, else an
// agent name, else an AI title.
func (t *transcript) title() string {
	switch {
	case t.titles.custom != "":
		return t.titles.custom
	case t.titles.agent != "":
		return t.titles.agent
	default:
		return t.titles.ai
	}
}

// openToolCalls returns the tool calls with no tool_result yet, oldest first.
func (t *transcript) openToolCalls() []toolCall {
	out := make([]toolCall, 0, len(t.open))
	for _, c := range t.open {
		out = append(out, c)
	}
	slices.SortFunc(out, func(a, b toolCall) int { return a.seq - b.seq })
	return out
}

// pendingQuestion returns the newest AskUserQuestion with no tool_result.
func (t *transcript) pendingQuestion() (toolCall, bool) {
	var q toolCall
	found := false
	for _, c := range t.open {
		if c.Name == askUserQuestionTool && (!found || c.seq > q.seq) {
			q, found = c, true
		}
	}
	return q, found
}

// update reads what was appended since the last call. A last line without
// '\n' is still being written and is read again next time. If the file shrank
// it was rewritten, and is read again from the start.
func (t *transcript) update(claude fs.FS) error {
	f, err := claude.Open(t.path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	st, err := f.Stat()
	if err != nil {
		return err
	}
	if st.Size() < t.offset {
		*t = transcript{path: t.path}
	}
	t.modTime = st.ModTime()
	if st.Size() == t.offset {
		return nil
	}
	s, ok := f.(io.Seeker)
	if !ok {
		return errNotSeekable
	}
	if _, err := s.Seek(t.offset, io.SeekStart); err != nil {
		return err
	}
	buf, err := io.ReadAll(f)
	if err != nil {
		return err
	}
	if t.open == nil {
		t.open = map[string]toolCall{}
	}
	for {
		i := bytes.IndexByte(buf, '\n')
		if i < 0 {
			return nil // a half-written last line
		}
		if line := bytes.TrimSpace(buf[:i]); len(line) > 0 {
			t.line(line)
		}
		t.offset += int64(i + 1)
		buf = buf[i+1:]
	}
}

// record is the part of a transcript line the adapter uses.
type record struct {
	Type        string          `json:"type"`
	Timestamp   string          `json:"timestamp"`
	CWD         string          `json:"cwd"`
	GitBranch   string          `json:"gitBranch"`
	Version     string          `json:"version"`
	Entrypoint  string          `json:"entrypoint"`
	IsSidechain bool            `json:"isSidechain"`
	IsMeta      bool            `json:"isMeta"`
	CustomTitle string          `json:"customTitle"`
	AgentName   string          `json:"agentName"`
	AITitle     string          `json:"aiTitle"`
	Message     json.RawMessage `json:"message"`
}

type message struct {
	Content json.RawMessage `json:"content"` // a string or a list of blocks
}

type block struct {
	Type      string         `json:"type"` // text, tool_use, tool_result, thinking, ...
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Input     map[string]any `json:"input"`
	ToolUseID string         `json:"tool_use_id"`
}

func (t *transcript) line(b []byte) {
	var rec record
	if json.Unmarshal(b, &rec) != nil {
		return
	}
	switch rec.Type {
	case "custom-title":
		t.titles.custom = rec.CustomTitle
	case "agent-name":
		t.titles.agent = rec.AgentName
	case "ai-title":
		t.titles.ai = rec.AITitle
	case "user", "assistant":
		// Sidechain records are subagent traffic, and meta records are
		// injected context rather than something the session did.
		if !rec.IsSidechain && !rec.IsMeta {
			t.conversation(&rec)
		}
	}
}

func (t *transcript) conversation(rec *record) {
	setIf(&t.cwd, rec.CWD)
	setIf(&t.branch, rec.GitBranch)
	setIf(&t.entrypoint, rec.Entrypoint)
	setIf(&t.version, rec.Version)
	at, _ := time.Parse(time.RFC3339Nano, rec.Timestamp)
	if at.After(t.lastRecordAt) {
		t.lastRecordAt = at
	}

	var msg message
	if json.Unmarshal(rec.Message, &msg) != nil {
		return
	}
	var blocks []block
	if json.Unmarshal(msg.Content, &blocks) != nil {
		return // plain text content holds no tool calls
	}
	for _, bl := range blocks {
		switch bl.Type {
		case "tool_use":
			t.seq++
			c := toolCall{ID: bl.ID, Name: bl.Name, Target: toolTarget(bl.Input, t.cwd), At: at, seq: t.seq}
			t.open[bl.ID] = c
			t.last = c
		case "tool_result":
			delete(t.open, bl.ToolUseID)
		}
	}
}

func setIf(dst *string, v string) {
	if v != "" {
		*dst = v
	}
}
