package mcp

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// times are the times in an answer, which differ between two runs.
var times = regexp.MustCompile(`\d{4}-\d\d-\d\dT[0-9:.]+Z`)

// calls is every call, after a first write, so that note-1 and note-2 exist
// for the calls that need them.
func calls() []struct {
	tool string
	args map[string]any
} {
	return slices.Concat(everyCall[4:5], everyCall)
}

// answers runs every tool in turn against a new hub that lists the session
// s-1 in folder, and returns each answer with its times left out, and
// whether it was an error.
func answers(t *testing.T, folder string) []string {
	t.Helper()
	h := newHub(t, session("s-1", folder))
	cs := connect(t, Config{Socket: h.sock, Folder: folder, Caller: byID("s-1")})
	var got []string
	for _, c := range calls() {
		text, isErr := call(t, cs, c.tool, c.args)
		if isErr {
			text = "error: " + text
		}
		got = append(got, times.ReplaceAllString(text, "<time>"))
	}
	return got
}

// Requirement "The tools reach the hub only", scenario "No agent files": with
// an empty agent configuration folder that cannot be read, every tool
// answers as with a readable one (ADR 0013).
func TestNoAgentFiles(t *testing.T) {
	folder := realDir(t, t.TempDir())
	readable := answers(t, folder)
	// Only retract is refused, because supersede has closed note-1 already;
	// the others are the hub's answers.
	for i, c := range calls()[:len(readable)-1] {
		if strings.HasPrefix(readable[i], "error: ") {
			t.Fatalf("%s with a readable agent folder: %s", c.tool, readable[i])
		}
	}

	home := t.TempDir()
	for _, dir := range []string{".claude", ".config"} {
		p := filepath.Join(home, dir)
		if err := os.Mkdir(p, 0o000); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(p, 0o700) }) // so that the test can remove it
	}
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	unreadable := answers(t, folder)

	for i, c := range calls() {
		if unreadable[i] != readable[i] {
			t.Errorf("%s: %q with an unreadable agent folder, %q with a readable one", c.tool, unreadable[i], readable[i])
		}
	}
}
