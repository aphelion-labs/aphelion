//go:build linux

// The recorded inputs need the fake /proc, which only Linux liveness reads.

package claudecode

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aphelion-labs/aphelion/internal/feed"
)

var update = flag.Bool("update", false, "rewrite the golden feed fixtures in "+goldenDir)

// goldenDir holds the golden feed fixtures that hub and TUI tests consume
// (requirement "Golden feed fixtures for the Claude Code adapter").
const goldenDir = "../../../testdata/feed/claude-code"

// goldenMachine is the fixed host name of the golden feed.
const goldenMachine = "golden-host"

// TestGoldenFeed runs the adapter and the differ over the recorded inputs
// with a fixed clock, machine name and time zone, and compares the feed with
// the golden fixtures (AC9):
//
//   - snapshot.ndjson: the first lines, one snapshot per session, covering
//     every status: waiting: question, waiting: permission, waiting: input
//     needed, working, idle 60s+, idle, unknown and exited.
//   - changes.ndjson: the lines that follow when worker-a's process is
//     killed with its registry file left: one ended event.
//
// The two files are one continuous feed. Run with -update to regenerate them.
func TestGoldenFeed(t *testing.T) {
	// A zone that is not UTC, so a time written in local time would show.
	local := time.Local
	time.Local = time.FixedZone("UTC+05:30", (5*60+30)*60)
	t.Cleanup(func() { time.Local = local })

	written := at(t, testWritten).In(time.Local)
	now := at(t, testWithin).In(time.Local)
	claude := loadMapFS(t, testClaudeDir)
	for _, f := range claude {
		f.ModTime = written
	}
	proc := loadMapFS(t, testProcDir)
	src := NewSource(claude, testDir, proc, testHooks(t))
	d := feed.Differ{Machine: goldenMachine}

	snap, err := src.Snapshot(now)
	if err != nil {
		t.Fatal(err)
	}
	checkGolden(t, "snapshot.ndjson", d.Next(snap, now))

	delete(proc, "4301/stat") // worker-a's process is gone; sessions/4301.json stays
	now = now.Add(time.Second)
	snap, err = src.Snapshot(now)
	if err != nil {
		t.Fatal(err)
	}
	checkGolden(t, "changes.ndjson", d.Next(snap, now))
}

// checkGolden compares evs, written as NDJSON, with the fixture name, or
// rewrites the fixture with -update.
func checkGolden(t *testing.T, name string, evs []feed.Event) {
	t.Helper()
	var b bytes.Buffer
	if err := feed.NewWriter(&b).Write(evs...); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(goldenDir, name)
	if *update {
		if err := os.MkdirAll(goldenDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, b.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("%v (run go test -run TestGoldenFeed -update to create it)", err)
	}
	got := strings.Split(b.String(), "\n")
	wantLines := strings.Split(string(want), "\n")
	for i := range max(len(got), len(wantLines)) {
		var g, w string
		if i < len(got) {
			g = got[i]
		}
		if i < len(wantLines) {
			w = wantLines[i]
		}
		if g != w {
			t.Errorf("%s line %d differs (rerun with -update if the change is deliberate)\n got %s\nwant %s", p, i+1, g, w)
			return
		}
	}
}
