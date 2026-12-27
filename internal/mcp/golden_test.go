package mcp

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite the golden files in "+goldenDir)

// goldenDir holds the definition and an answer of each tool, and the
// server's instructions (AC3; draft ADR 0047, "Confirmation").
const goldenDir = "../../testdata/mcp"

// checkGolden compares got with the golden file name, or rewrites the file
// with -update.
func checkGolden(t *testing.T, name string, got []byte) {
	t.Helper()
	p := filepath.Join(goldenDir, name)
	if *update {
		if err := os.MkdirAll(goldenDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("%v; run go test ./internal/mcp -run Golden -update", err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("%s changed; if that is meant, run go test ./internal/mcp -run Golden -update and read the diff\ngot:\n%s\nwant:\n%s", p, got, want)
	}
}

// indented is the JSON b indented, its strings as they are.
func indented(t *testing.T, b []byte) []byte {
	t.Helper()
	var out bytes.Buffer
	if err := json.Indent(&out, b, "", "  "); err != nil {
		t.Fatalf("%s: %v", b, err)
	}
	return append(out.Bytes(), '\n')
}

// Each tool's definition, its name, description, annotations and input
// schema, and the server's instructions, as a client lists them (AC3).
func TestGoldenTools(t *testing.T) {
	tools := definitions(t)
	for _, name := range toolNames {
		b, err := json.Marshal(tools[name])
		if err != nil {
			t.Fatal(err)
		}
		checkGolden(t, name+".tool.json", indented(t, b))
	}
	cs := connect(t, Config{Folder: t.TempDir(), Caller: byID("s-1")})
	checkGolden(t, "instructions.txt", []byte(cs.InitializeResult().Instructions+"\n"))
}

// An answer of each tool, in a folder without git, with the folder and the
// times, which differ between runs, written as <folder> and <time> (AC3).
// Each is valid JSON of at most maxAnswer bytes (requirement "Answers stay
// within 10,000 bytes"), and no field name names an agent product
// (requirement "The tools reach the hub only", scenario "Field names").
func TestGoldenAnswers(t *testing.T) {
	t.Parallel()
	folder := realDir(t, filepath.Join(t.TempDir(), "notes"))
	h := newHub(t, session("s-1", folder))
	cs := connect(t, Config{Socket: h.sock, Folder: folder, Caller: byID("s-1")})
	for _, c := range []struct {
		tool   string
		args   map[string]any
		golden bool
	}{
		{"write", map[string]any{
			"label": "decision", "title": "Refunds take five days", "body": "The bank needs five working days.",
			"tags": []string{"#refunds"}, "files": []string{"src/refund.ts"},
		}, false},
		{"write", map[string]any{
			"title": "Refunds wait for the bank", "body": "A refund starts only when the bank approves it.",
			"about": []string{"Stripe"}, "links": []map[string]any{{"label": "depends on", "to": "dec-1"}},
		}, true},
		{"sessions", map[string]any{}, true},
		{"search", map[string]any{"q": []string{"refunds bank"}}, true},
		{"get", map[string]any{"id": "dec-1"}, true},
		{"neighbors", map[string]any{"id": "dec-1"}, true},
		// The hub numbers every node in one row, so the files and names
		// of the two writes above are thing-2 and thing-4.
		{"link", map[string]any{"from": "note-3", "label": "contradicts", "to": "dec-1"}, true},
		{"tag", map[string]any{"node": "note-3", "tags": []string{"#bank"}}, true},
		{"write", map[string]any{"label": "decision", "title": "Refunds take three days"}, false},
		{"supersede", map[string]any{"old": "dec-1", "new": "dec-5"}, true},
		{"retract", map[string]any{"node": "note-3"}, true},
	} {
		_, text := within(t, cs, c.tool, c.args)
		if !c.golden {
			continue
		}
		var v any
		_ = json.Unmarshal([]byte(text), &v)
		for _, name := range fieldNames(v) {
			for _, product := range []string{"claude", "opencode", "codex", "gemini", "cursor", "copilot", "aider"} {
				if strings.Contains(strings.ToLower(name), product) {
					t.Errorf("%s: the field %s names an agent product", c.tool, name)
				}
			}
		}
		text = strings.ReplaceAll(text, folder, "<folder>")
		checkGolden(t, c.tool+".answer.json", indented(t, []byte(times.ReplaceAllString(text, "<time>"))))
	}
}

// fieldNames is the names of every field of v, at any depth.
func fieldNames(v any) []string {
	var out []string
	switch v := v.(type) {
	case map[string]any:
		for k, e := range v {
			out = append(append(out, k), fieldNames(e)...)
		}
	case []any:
		for _, e := range v {
			out = append(out, fieldNames(e)...)
		}
	}
	return out
}
