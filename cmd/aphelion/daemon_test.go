//go:build linux

// The recorded inputs need the fake /proc, which only Linux liveness reads.

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/aphelion-labs/aphelion/internal/adapter/claudecode"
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
	claudeDir = t.TempDir()
	hookDir = filepath.Join(t.TempDir(), "aphelion", "hooks", "claude-code")
	if err := os.CopyFS(claudeDir, os.DirFS(filepath.Join(recorded, "claude"))); err != nil {
		t.Fatal(err)
	}
	copyHooks(t, hookDir)
	return claudeDir, hookDir
}

// copyHooks copies the recorded hook logs into hookDir, whose folders from
// aphelion down it first creates with mode 0700, as the daemon requires
// (requirement "Hook log directory is private to the user").
func copyHooks(t *testing.T, hookDir string) {
	t.Helper()
	if err := os.MkdirAll(hookDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(hookDir, os.DirFS(filepath.Join(recorded, "hooks"))); err != nil {
		t.Fatal(err)
	}
}

// recordedEnv is the environment of aphelion daemon over a copy of the
// recorded inputs, with the hub off.
func recordedEnv(claudeDir, hookDir string) daemonEnv {
	return daemonEnv{
		claudeDir: claudeDir, proc: os.DirFS(filepath.Join(recorded, "proc")), hookDir: hookDir,
		machine: "test", now: time.Now,
		hookAddr: "127.0.0.1:0", coalesce: daemon.Coalesce, rescan: daemon.Rescan,
	}
}

// startRecorded starts aphelion daemon over a copy of the recorded inputs,
// writing to out, and returns the channel its result arrives on.
func startRecorded(claudeDir, hookDir string, out io.Writer) <-chan error {
	return startEnv(recordedEnv(claudeDir, hookDir), out)
}

// startEnv starts aphelion daemon in env, writing to out, and returns the
// channel its result arrives on.
func startEnv(env daemonEnv, out io.Writer) <-chan error {
	done := make(chan error, 1)
	go func() { done <- runDaemon(context.Background(), nil, out, env) }()
	return done
}

// waitLines waits until out holds n lines.
func waitLines(t *testing.T, out *syncBuffer, n int, done <-chan error) {
	t.Helper()
	deadline := time.Now().Add(waitFor)
	for strings.Count(out.String(), "\n") < n {
		select {
		case err := <-done:
			t.Fatalf("daemon stopped before writing %d lines: %v", n, err)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatalf("no %d lines within %s; got %q", n, waitFor, out.String())
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// runRecorded runs aphelion daemon over a copy of the recorded inputs until
// it has written the snapshot lines, interrupts it, and returns everything it
// wrote.
func runRecorded(t *testing.T, claudeDir, hookDir string) string {
	t.Helper()
	var out syncBuffer
	done := startRecorded(claudeDir, hookDir, &out)
	waitLines(t, &out, recordedSessions, done)
	interrupt(t, done)
	return out.String()
}

// interrupt interrupts the daemon as a terminal's Ctrl-C would and waits for
// it to stop.
func interrupt(t *testing.T, done <-chan error) {
	t.Helper()
	stopWith(t, done, os.Interrupt)
}

// stopWith sends sig to the daemon and waits for it to stop with success.
func stopWith(t *testing.T, done <-chan error, sig os.Signal) {
	t.Helper()
	self, err := os.FindProcess(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	if err := self.Signal(sig); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("daemon exit after %v: %v", sig, err)
		}
	case <-time.After(waitFor):
		t.Fatalf("daemon still running %s after %v", waitFor, sig)
	}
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

// An interrupt stops the daemon while a write is blocked on a reader of its
// stdout that has stalled.
func TestDaemonInterruptWhileStdoutStalls(t *testing.T) {
	claudeDir, hookDir := copyRecorded(t)
	out, stdout := io.Pipe()
	t.Cleanup(func() { _ = out.Close() })
	done := startRecorded(claudeDir, hookDir, stdout)
	// One byte read: the write of the first line has begun and cannot end.
	if _, err := io.ReadFull(out, make([]byte, 1)); err != nil {
		t.Fatal(err)
	}
	interrupt(t, done)
}

// SIGTERM stops the daemon as an interrupt does: it exits with success and
// writes no partial line (requirement "Termination stops the daemon like an
// interrupt", scenario "SIGTERM").
func TestDaemonStopsOnSIGTERM(t *testing.T) {
	claudeDir, hookDir := copyRecorded(t)
	var out syncBuffer
	done := startRecorded(claudeDir, hookDir, &out)
	waitLines(t, &out, recordedSessions, done)
	stopWith(t, done, syscall.SIGTERM)
	events(t, out.String())
}

// The daemon refuses a hook log directory open to others that holds a link
// named after a session, item 1 of issue #45, before it serves anything: the
// error names the folder, so aphelion exits with status 1, the taken hook
// address is never tried, and the link's target is unchanged (requirement
// "Hook log directory is private to the user").
func TestDaemonRefusesOpenHookDir(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	t.Setenv("XDG_RUNTIME_DIR", "")
	hookDir := claudecode.DefaultHookDir()
	if err := os.MkdirAll(hookDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(hookDir, 0o777); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "victim")
	const content = "the victim's file\n"
	if err := os.WriteFile(target, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(hookDir, permDemo+".jsonl")); err != nil {
		t.Fatal(err)
	}
	// Had the daemon listened first, its error would name this address.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	claudeDir, _ := copyRecorded(t)
	env := recordedEnv(claudeDir, hookDir)
	env.hookAddr = ln.Addr().String()

	err = runDaemon(context.Background(), nil, io.Discard, env)
	if err == nil || !strings.Contains(err.Error(), " "+hookDir+" ") {
		t.Errorf("daemon error %v, want one that names %s", err, hookDir)
	}
	if got, err := os.ReadFile(target); err != nil || string(got) != content {
		t.Errorf("link target holds %q (%v), want %q", got, err, content)
	}
}

// While the registry cannot be read the daemon logs it and writes nothing, and
// a session that exits once it can be read again is the only one to end.
func TestDaemonReadErrorIsNoExit(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read a directory without permissions")
	}
	var logs syncBuffer
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	claudeDir, hookDir := copyRecorded(t)
	sessions := filepath.Join(claudeDir, "sessions")
	var out syncBuffer
	done := startRecorded(claudeDir, hookDir, &out)
	waitLines(t, &out, recordedSessions, done)

	if err := os.Chmod(sessions, 0); err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(waitFor); !strings.Contains(logs.String(), "snapshot: ") && time.Now().Before(deadline); {
		time.Sleep(10 * time.Millisecond)
	}
	if err := os.Chmod(sessions, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(sessions, "4266.json")); err != nil {
		t.Fatal(err)
	}
	waitLines(t, &out, recordedSessions+1, done)
	interrupt(t, done)

	if !strings.Contains(logs.String(), "snapshot: ") {
		t.Errorf("the read error was not logged; log %q", logs.String())
	}
	for i, ev := range events(t, out.String())[recordedSessions:] {
		if i > 0 || ev.Type != feed.TypeEnded || ev.Name != "perm-demo" {
			t.Errorf("line %d after the snapshot: %s %s %v", i+1, ev.Type, ev.Name, ev.StatusFacts)
		}
	}
}

// Every event from the recorded inputs carries its facts, each ending with
// its source in brackets (AC4, requirement "Every status carries its facts").
func TestDaemonEventsCarryFacts(t *testing.T) {
	claudeDir, hookDir := copyRecorded(t)
	for _, ev := range events(t, runRecorded(t, claudeDir, hookDir)) {
		if len(ev.StatusFacts) == 0 {
			t.Errorf("session %s (%s): empty status_facts", ev.SessionID, ev.Status)
		}
		for _, f := range ev.StatusFacts {
			if !strings.HasSuffix(f.Text, " (registry)") && !strings.HasSuffix(f.Text, " (transcript)") &&
				!strings.HasSuffix(f.Text, " (hook)") && !strings.HasSuffix(f.Text, " (source)") {
				t.Errorf("session %s: fact %q names no source", ev.SessionID, f.Text)
			}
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
