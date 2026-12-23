package claudecode

import (
	"io"
	"io/fs"
	"testing"
	"testing/fstest"
	"time"
)

// Transcripts in testdata/claude (testdata/README.md).
const (
	permTranscript     = "projects/-home-dev-work-perm-demo/5b0f2c1e-8a4d-4c6b-9e21-3f7a1d2c4b55.jsonl"
	questionTranscript = "projects/-home-dev-work-question-demo/7c3e9a40-1d2b-4f6e-8a5c-9b0d4e2f1a63.jsonl"
	workerTranscript   = "projects/-home-dev-work-worker-a/2e8d4b17-6f3a-4c29-b1e0-5a7c9d3f8e42.jsonl"
	idleTranscript     = "projects/-home-dev-work-idle-demo-renamed/3d6b8e21-9c4f-4a07-b5d2-1e8f7a3c6b90.jsonl"

	// workerTail completes the half-written last line of workerTranscript.
	workerTail = `epDefs","content":"cli.py:3:def main():"}]},"uuid":"c0000000-0000-4000-8000-000000000005","timestamp":"2026-10-17T18:11:09.600Z"}` + "\n"
)

func at(t *testing.T, s string) time.Time {
	t.Helper()
	v, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func load(t *testing.T, claude fs.FS, p string) *transcript {
	t.Helper()
	tr := newTranscript(p)
	if err := tr.update(claude); err != nil {
		t.Fatal(err)
	}
	return tr
}

func appendTo(m fstest.MapFS, p, s string) {
	f := *m[p]
	f.Data = append(append([]byte(nil), f.Data...), s...)
	m[p] = &f
}

func openNames(tr *transcript) []string {
	var names []string
	for _, c := range tr.openToolCalls() {
		names = append(names, c.Name)
	}
	return names
}

// countingFS counts the bytes read through it.
type countingFS struct {
	fs fs.FS
	n  int
}

func (c *countingFS) Open(name string) (fs.File, error) {
	f, err := c.fs.Open(name)
	if err != nil {
		return nil, err
	}
	return &countingFile{File: f, c: c}, nil
}

type countingFile struct {
	fs.File
	c *countingFS
}

func (f *countingFile) Read(p []byte) (int, error) {
	n, err := f.File.Read(p)
	f.c.n += n
	return n, err
}

func (f *countingFile) Seek(off int64, whence int) (int64, error) {
	return f.File.(io.Seeker).Seek(off, whence)
}

// TestTranscriptUnknownAndMissing: unknown record types and a record with no
// timestamp, cwd or session id are ignored, and the other records apply.
func TestTranscriptUnknownAndMissing(t *testing.T) {
	tr := load(t, loadMapFS(t, testClaudeDir), permTranscript)
	if tr.cwd != "/home/dev/work/perm-demo" || tr.branch != "HEAD" || tr.entrypoint != "cli" || tr.version != "2.1.302" {
		t.Errorf("fields: cwd %q branch %q entrypoint %q version %q", tr.cwd, tr.branch, tr.entrypoint, tr.version)
	}
	if want := at(t, "2026-10-17T18:11:24.661Z"); !tr.lastRecordAt.Equal(want) {
		t.Errorf("lastRecordAt = %v, want %v", tr.lastRecordAt, want)
	}
	open := tr.openToolCalls()
	if len(open) != 1 || open[0].ID != "toolu_01PermBash" || open[0].Target != "touch approved.txt && ls -l approved.txt" {
		t.Errorf("open = %+v", open)
	}
	if tr.sessionID() != "5b0f2c1e-8a4d-4c6b-9e21-3f7a1d2c4b55" {
		t.Errorf("sessionID = %q", tr.sessionID())
	}
}

// TestTranscriptAppendedRecord: after the first read, only the appended bytes
// are read and the new record applies (scenario "Appended record").
func TestTranscriptAppendedRecord(t *testing.T) {
	m := loadMapFS(t, testClaudeDir)
	c := &countingFS{fs: m}
	tr := load(t, c, permTranscript)
	if c.n != len(m[permTranscript].Data) {
		t.Fatalf("first read: %d bytes, want the whole %d", c.n, len(m[permTranscript].Data))
	}
	line := `{"type":"user","timestamp":"2026-10-17T18:11:40.000Z","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"toolu_01PermBash","content":"ok"}]}}` + "\n"
	appendTo(m, permTranscript, line)
	c.n = 0
	if err := tr.update(c); err != nil {
		t.Fatal(err)
	}
	if c.n != len(line) {
		t.Errorf("second read: %d bytes, want %d", c.n, len(line))
	}
	if names := openNames(tr); len(names) != 0 {
		t.Errorf("open after tool_result: %v", names)
	}
	if want := at(t, "2026-10-17T18:11:40Z"); !tr.lastRecordAt.Equal(want) {
		t.Errorf("lastRecordAt = %v, want %v", tr.lastRecordAt, want)
	}
	c.n = 0
	if err := tr.update(c); err != nil || c.n != 0 {
		t.Errorf("unchanged file: read %d bytes, err %v", c.n, err)
	}
}

// TestTranscriptTruncatedLastLine: a half-written last line and a line that is
// not JSON are skipped, and the last line applies once completed (scenario
// "Truncated last line").
func TestTranscriptTruncatedLastLine(t *testing.T) {
	m := loadMapFS(t, testClaudeDir)
	tr := load(t, m, workerTranscript)
	if names := openNames(tr); len(names) != 1 || names[0] != "Grep" {
		t.Fatalf("open before completion = %v, want [Grep]", names)
	}
	if want := at(t, "2026-10-17T18:11:09Z"); !tr.lastRecordAt.Equal(want) {
		t.Errorf("lastRecordAt = %v, want %v", tr.lastRecordAt, want)
	}
	appendTo(m, workerTranscript, workerTail)
	if err := tr.update(m); err != nil {
		t.Fatal(err)
	}
	if names := openNames(tr); len(names) != 0 {
		t.Errorf("open after completion = %v", names)
	}
	if want := at(t, "2026-10-17T18:11:09.6Z"); !tr.lastRecordAt.Equal(want) {
		t.Errorf("lastRecordAt = %v, want %v", tr.lastRecordAt, want)
	}
	if tr.last.Name != "Grep" || tr.entrypoint != "sdk-cli" {
		t.Errorf("last %q entrypoint %q", tr.last.Name, tr.entrypoint)
	}
}

// TestTranscriptRewritten: a file that shrank is read again from the start.
func TestTranscriptRewritten(t *testing.T) {
	m := loadMapFS(t, testClaudeDir)
	tr := load(t, m, permTranscript)
	m[permTranscript] = m[questionTranscript]
	if err := tr.update(m); err != nil {
		t.Fatal(err)
	}
	if names := openNames(tr); len(names) != 1 || names[0] != askUserQuestionTool || tr.branch != "main" {
		t.Errorf("after rewrite: open %v branch %q", names, tr.branch)
	}
}

func TestTranscriptMissingFile(t *testing.T) {
	if err := newTranscript("projects/x/none.jsonl").update(fstest.MapFS{}); err == nil {
		t.Error("no error for a missing file")
	}
}

func TestPendingQuestion(t *testing.T) {
	m := loadMapFS(t, testClaudeDir)
	tr := load(t, m, questionTranscript)
	q, ok := tr.pendingQuestion()
	if !ok || q.ID != "toolu_01Question" || !q.At.Equal(at(t, "2026-10-17T18:11:22.3Z")) {
		t.Fatalf("pendingQuestion = %+v, %v", q, ok)
	}
	appendTo(m, questionTranscript, `{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"toolu_01Question","content":"Blue"}]}}`+"\n")
	if err := tr.update(m); err != nil {
		t.Fatal(err)
	}
	if q, ok := tr.pendingQuestion(); ok {
		t.Errorf("question still pending: %+v", q)
	}
	if _, ok := load(t, m, permTranscript).pendingQuestion(); ok {
		t.Error("a Bash call reads as a question")
	}
}

func TestTranscriptTitleAndSkippedRecords(t *testing.T) {
	const p = "projects/p/s.jsonl"
	m := fstest.MapFS{p: {Data: []byte(`{"type":"ai-title","aiTitle":"ai"}
{"type":"agent-name","agentName":"agent"}
{"type":"assistant","isSidechain":true,"message":{"content":[{"type":"tool_use","id":"side","name":"Read"}]}}
{"type":"assistant","isMeta":true,"message":{"content":[{"type":"tool_use","id":"meta","name":"Read"}]}}
{"type":"assistant","message":{"content":"plain text"}}
{"type":"assistant","message":{"content":[{"type":"tool_use"}]}}
`)}}
	tr := load(t, m, p)
	if tr.title() != "agent" {
		t.Errorf("title = %q, want agent", tr.title())
	}
	if open := tr.openToolCalls(); len(open) != 1 || open[0].Name != "" {
		t.Errorf("open = %+v, want one call with no name or id", open)
	}
	appendTo(m, p, `{"type":"custom-title","customTitle":"custom"}`+"\n")
	if err := tr.update(m); err != nil {
		t.Fatal(err)
	}
	if tr.title() != "custom" {
		t.Errorf("title = %q, want custom", tr.title())
	}
}

func TestOpenToolCallsOrder(t *testing.T) {
	const p = "projects/p/s.jsonl"
	m := fstest.MapFS{p: {Data: []byte(`{"type":"assistant","timestamp":"2026-10-17T18:00:00Z","message":{"content":[{"type":"tool_use","id":"a","name":"Read"},{"type":"tool_use","id":"b","name":"Grep"},{"type":"tool_use","id":"c","name":"Glob"}]}}
`)}}
	tr := load(t, m, p)
	for range 5 { // map order varies between calls
		if names := openNames(tr); len(names) != 3 || names[0] != "Read" || names[1] != "Grep" || names[2] != "Glob" {
			t.Fatalf("order = %v", names)
		}
	}
}

// TestFindTranscript covers the slug path and the search by session id
// (scenario "Slug mismatch").
func TestFindTranscript(t *testing.T) {
	m := loadMapFS(t, testClaudeDir)
	for _, c := range []struct {
		name, id, cwd, want string
		ok                  bool
	}{
		{"slug", "5b0f2c1e-8a4d-4c6b-9e21-3f7a1d2c4b55", "/home/dev/work/perm-demo", permTranscript, true},
		{"slug mismatch", "3d6b8e21-9c4f-4a07-b5d2-1e8f7a3c6b90", "/home/dev/work/idle-demo", idleTranscript, true},
		{"no cwd", "8b1e4f72-3a9c-4d26-9f05-7c2d1e6a4b83", "", "projects/-home-dev-work-misc/8b1e4f72-3a9c-4d26-9f05-7c2d1e6a4b83.jsonl", true},
		{"not written yet", "00000000-0000-4000-8000-000000000000", "/home/dev/work/perm-demo", "", false},
	} {
		got, ok := findTranscript(m, c.id, c.cwd)
		if got != c.want || ok != c.ok {
			t.Errorf("%s: findTranscript = %q, %v; want %q, %v", c.name, got, ok, c.want, c.ok)
		}
	}
}

func TestSlug(t *testing.T) {
	if got, want := slug("/home/dev/work/.worktrees/1-x_y"), "-home-dev-work--worktrees-1-x-y"; got != want {
		t.Errorf("slug = %q, want %q", got, want)
	}
}

// TestCountSubagents: two agent-*.jsonl transcripts beside their .meta.json
// files give 2 (requirement "Subagent count comes from subagent transcripts").
func TestCountSubagents(t *testing.T) {
	m := loadMapFS(t, testClaudeDir)
	if got := countSubagents(m, workerTranscript); got != 2 {
		t.Errorf("worker-a subagents = %d, want 2", got)
	}
	if got := countSubagents(m, permTranscript); got != 0 {
		t.Errorf("perm-demo subagents = %d, want 0", got)
	}
	if got, want := subagentDir(workerTranscript), "projects/-home-dev-work-worker-a/2e8d4b17-6f3a-4c29-b1e0-5a7c9d3f8e42/subagents"; got != want {
		t.Errorf("subagentDir = %q, want %q", got, want)
	}
}
