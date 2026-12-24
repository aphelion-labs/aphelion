package claudecode

import (
	"strings"
	"testing"
	"testing/fstest"
	"unicode/utf8"

	"github.com/aphelion-labs/aphelion/internal/session"
)

// TestActivityRunningThenFinished covers the scenarios "Running tool" and
// "Finished tool" of requirement "Activity reports the latest action".
func TestActivityRunningThenFinished(t *testing.T) {
	const p = "projects/-w/s.jsonl"
	m := fstest.MapFS{p: {Data: []byte(`{"type":"assistant","cwd":"/w","timestamp":"2026-10-17T18:00:01Z","message":{"content":[{"type":"tool_use","id":"t1","name":"Read","input":{"file_path":"/w/main.go"}}]}}
`)}}
	tr := load(t, m, p)
	want := session.Activity{Action: "Read", Target: "main.go", At: at(t, "2026-10-17T18:00:01Z"), Running: true}
	if got := activityOf(tr); got != want {
		t.Errorf("running: got %+v, want %+v", got, want)
	}
	appendTo(m, p, `{"type":"user","timestamp":"2026-10-17T18:00:02Z","message":{"content":[{"type":"tool_result","tool_use_id":"t1","content":"package main"}]}}`+"\n")
	if err := tr.update(m); err != nil {
		t.Fatal(err)
	}
	want.Running = false
	if got := activityOf(tr); got != want {
		t.Errorf("finished: got %+v, want %+v", got, want)
	}
}

// TestActivityNewestOpenCall: an open call wins over a newer finished one.
func TestActivityNewestOpenCall(t *testing.T) {
	m := loadMapFS(t, testClaudeDir)
	tr := load(t, m, workerTranscript)
	want := session.Activity{Action: "Grep", Target: "^def", At: at(t, "2026-10-17T18:11:09Z"), Running: true}
	if got := activityOf(tr); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
	const p = "projects/p/s.jsonl"
	m = fstest.MapFS{p: {Data: []byte(`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"a","name":"Bash","input":{"command":"sleep 100"}},{"type":"tool_use","id":"b","name":"Read","input":{"file_path":"/x"}}]}}
{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"b"}]}}
`)}}
	if got := activityOf(load(t, m, p)); got.Action != "Bash" || !got.Running {
		t.Errorf("got %+v, want Bash running", got)
	}
}

func TestActivityNone(t *testing.T) {
	if got := activityOf(nil); !got.IsZero() {
		t.Errorf("nil transcript: %+v", got)
	}
	m := loadMapFS(t, testClaudeDir)
	const p = "projects/-home-dev-work-misc/8b1e4f72-3a9c-4d26-9f05-7c2d1e6a4b83.jsonl"
	if got := activityOf(load(t, m, p)); !got.IsZero() {
		t.Errorf("no tool calls: %+v", got)
	}
}

// TestToolTargetExcerptCap: every non-path input is cut to 60 runes
// (owner decision 6); paths are not cut.
func TestToolTargetExcerptCap(t *testing.T) {
	long := strings.Repeat("é", 100)
	longPath := "/elsewhere/" + strings.Repeat("d/", 50) + "f.go"
	for _, c := range []struct {
		name  string
		input map[string]any
		want  string
	}{
		{"command", map[string]any{"command": long}, strings.Repeat("é", 59) + "…"},
		{"pattern", map[string]any{"pattern": long}, strings.Repeat("é", 59) + "…"},
		{"prompt", map[string]any{"prompt": long}, strings.Repeat("é", 59) + "…"},
		{"unknown tool", map[string]any{"zeta": "z", "alpha": long, "n": 3}, strings.Repeat("é", 59) + "…"},
		{"exactly the cap", map[string]any{"command": strings.Repeat("x", 60)}, strings.Repeat("x", 60)},
		{"whitespace", map[string]any{"command": "  go\n\ttest   ./... "}, "go test ./..."},
		{"path inside cwd", map[string]any{"file_path": "/w/internal/x.go"}, "internal/x.go"},
		{"path outside cwd", map[string]any{"file_path": longPath}, longPath},
		{"path is cwd", map[string]any{"path": "/w"}, "."},
		{"notebook", map[string]any{"notebook_path": "/w/n.ipynb"}, "n.ipynb"},
		{"no string field", map[string]any{"questions": []any{"q"}}, ""},
		{"empty", nil, ""},
	} {
		got := toolTarget(c.input, "/w")
		if got != c.want {
			t.Errorf("%s: toolTarget = %q, want %q", c.name, got, c.want)
		}
		if _, isPath := c.input["file_path"]; !isPath && utf8.RuneCountInString(got) > targetExcerptRunes {
			t.Errorf("%s: %d runes, over the cap", c.name, utf8.RuneCountInString(got))
		}
	}
}

func TestRelPathWithoutCWD(t *testing.T) {
	if got := relPath("/a/b", ""); got != "/a/b" {
		t.Errorf("relPath = %q", got)
	}
	if got := relPath("/w2/x", "/w"); got != "/w2/x" {
		t.Errorf("sibling folder: relPath = %q", got)
	}
}
