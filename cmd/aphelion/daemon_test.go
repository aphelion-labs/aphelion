//go:build linux

// The recorded inputs need the fake /proc, which only Linux liveness reads.

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aphelion-labs/aphelion/internal/daemon"
	"github.com/aphelion-labs/aphelion/internal/feed"
)

// recorded is the Claude Code adapter's recorded inputs
// (internal/adapter/claudecode/testdata/README.md).
const recorded = "../../internal/adapter/claudecode/testdata"

// recordedSessions is how many sessions the recorded inputs list: seven
// live, and the crashed, reused-PID and unregistered sessions as exited.
const recordedSessions = 10

// waitFor bounds how long a test waits for the daemon's output.
const waitFor = 10 * time.Second

// syncBuffer is a bytes.Buffer safe for the daemon and the test at once.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// copyRecorded copies the recorded Claude Code directory and hook logs into
// temporary directories, so the run cannot change testdata.
func copyRecorded(t *testing.T) (claudeDir, hookDir string) {
	t.Helper()
	claudeDir, hookDir = t.TempDir(), t.TempDir()
	if err := os.CopyFS(claudeDir, os.DirFS(filepath.Join(recorded, "claude"))); err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(hookDir, os.DirFS(filepath.Join(recorded, "hooks"))); err != nil {
		t.Fatal(err)
	}
	return claudeDir, hookDir
}

// runRecorded runs aphelion daemon over a copy of the recorded inputs until
// it has written the snapshot lines, interrupts it as a terminal's Ctrl-C
// would, and returns everything it wrote.
func runRecorded(t *testing.T, claudeDir, hookDir string) string {
	t.Helper()
	env := daemonEnv{
		claudeDir: claudeDir, proc: os.DirFS(filepath.Join(recorded, "proc")), hookDir: hookDir,
		machine: "test", now: time.Now,
		hookAddr: "127.0.0.1:0", coalesce: daemon.Coalesce, rescan: daemon.Rescan,
	}
	var out syncBuffer
	done := make(chan error, 1)
	go func() { done <- runDaemon(context.Background(), nil, &out, env) }()

	deadline := time.Now().Add(waitFor)
	for strings.Count(out.String(), "\n") < recordedSessions {
		select {
		case err := <-done:
			t.Fatalf("daemon stopped before its snapshot: %v", err)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatalf("no %d snapshot lines within %s; got %q", recordedSessions, waitFor, out.String())
		}
		time.Sleep(10 * time.Millisecond)
	}
	self, err := os.FindProcess(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	if err := self.Signal(os.Interrupt); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("daemon exit after interrupt: %v", err)
		}
	case <-time.After(waitFor):
		t.Fatalf("daemon still running %s after interrupt", waitFor)
	}
	return out.String()
}

// events parses every line of out, failing on a partial or malformed line.
func events(t *testing.T, out string) []feed.Event {
	t.Helper()
	if !strings.HasSuffix(out, "\n") {
		t.Fatalf("output ends in a partial line: %q", out)
	}
	var evs []feed.Event
	for line := range strings.SplitSeq(strings.TrimSuffix(out, "\n"), "\n") {
		var ev feed.Event
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			t.Fatalf("line %q: %v", line, err)
		}
		evs = append(evs, ev)
	}
	return evs
}

// The daemon writes one snapshot line per session before any other line, and
// exits cleanly on an interrupt with no partial line (requirement "Daemon
// command writes the feed to stdout").
func TestDaemonSnapshotThenInterrupt(t *testing.T) {
	claudeDir, hookDir := copyRecorded(t)
	evs := events(t, runRecorded(t, claudeDir, hookDir))
	if len(evs) < recordedSessions {
		t.Fatalf("%d lines, want at least %d", len(evs), recordedSessions)
	}
	seen := map[string]bool{}
	for i, ev := range evs[:recordedSessions] {
		if ev.Type != feed.TypeSnapshot || ev.Schema != feed.Schema || ev.Agent != "claude-code" {
			t.Errorf("line %d: type %q schema %q agent %q, want a claude-code snapshot", i, ev.Type, ev.Schema, ev.Agent)
		}
		seen[ev.SessionID] = true
	}
	if len(seen) != recordedSessions {
		t.Errorf("snapshot names %d sessions, want %d", len(seen), recordedSessions)
	}
}

// Every event from the recorded inputs carries its facts (AC4, requirement
// "Every status carries its facts").
func TestDaemonEventsCarryFacts(t *testing.T) {
	claudeDir, hookDir := copyRecorded(t)
	for _, ev := range events(t, runRecorded(t, claudeDir, hookDir)) {
		if len(ev.StatusFacts) == 0 {
			t.Errorf("session %s (%s): empty status_facts", ev.SessionID, ev.Status)
		}
	}
}

// The daemon creates, changes and deletes nothing under the Claude Code
// directory (requirement "Observation never controls a session").
func TestDaemonLeavesClaudeDirUntouched(t *testing.T) {
	claudeDir, hookDir := copyRecorded(t)
	before := hashTree(t, claudeDir)
	runRecorded(t, claudeDir, hookDir)
	if after := hashTree(t, claudeDir); after != before {
		t.Errorf("Claude Code directory changed during the run:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

// hashTree lists every file and directory under dir with its mode, time and
// content hash.
func hashTree(t *testing.T, dir string) string {
	t.Helper()
	var b strings.Builder
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		sum := ""
		if !d.IsDir() {
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			sum = fmt.Sprintf("%x", sha256.Sum256(data))
		}
		fmt.Fprintf(&b, "%s %s %s %s\n", p, info.Mode(), info.ModTime().UTC().Format(time.RFC3339Nano), sum)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}
