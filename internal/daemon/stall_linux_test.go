//go:build linux

// PIPE_BUF and F_GETPIPE_SZ are Linux's (pipe(7), fcntl(2)).

package daemon

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/session"
)

// pipeBuf is PIPE_BUF on Linux: a pipe takes a write of up to this many bytes
// whole or not at all (pipe(7); requirement "A stalled reader does not hold
// the daemon at exit").
const pipeBuf = 4096

// stalledPipe returns a pipe that nobody reads yet, and how many bytes it
// holds. Its size is set to one page, the smallest a pipe can be
// (F_SETPIPE_SZ, fcntl(2)), so it holds one buffer and a write blocks exactly
// when its bytes do not fit. The size is set through the read end: Fd puts a
// file in blocking mode, and a blocked write to the write end must still end
// when that end is closed.
func stalledPipe(t *testing.T) (r, w *os.File, capacity int) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = r.Close(), w.Close() })
	n, _, errno := syscall.Syscall(syscall.SYS_FCNTL, r.Fd(), syscall.F_SETPIPE_SZ, uintptr(os.Getpagesize()))
	if errno != 0 {
		t.Fatal(errno)
	}
	return r, w, int(n)
}

// fullWriter passes writes on to w and closes full once a write begins that
// would put more than capacity bytes into the pipe in all, which it cannot
// hold while nobody reads it.
type fullWriter struct {
	w        io.Writer
	capacity int
	written  int
	full     chan struct{}
	once     sync.Once
}

func (f *fullWriter) Write(p []byte) (int, error) {
	if f.written+len(p) > f.capacity {
		f.once.Do(func() { close(f.full) })
	}
	n, err := f.w.Write(p)
	f.written += n
	return n, err
}

// stopStalled runs the daemon over src with its feed going to w, interrupts
// it once a write that the stalled pipe cannot take has begun, and checks
// that it returns without waiting for the reader. It then closes w, as the
// daemon's exit would, which ends the abandoned write.
func stopStalled(t *testing.T, src session.Source, w *os.File, capacity int) {
	t.Helper()
	out := &fullWriter{w: w, capacity: capacity, full: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- Run(ctx, Config{
			Sources: []session.Source{src}, Out: out, Machine: "test", Now: time.Now,
			// The abandoned write outlives Run, so the daemon must not log
			// through t.
			Logf:     func(string, ...any) {},
			HookAddr: "127.0.0.1:0", Coalesce: testCoalesce, Rescan: testRescan,
		})
	}()
	receive(t, out.full, "a write the stalled pipe cannot take")
	cancel()
	if err := receive(t, done, "the daemon's exit"); err != nil {
		t.Errorf("Run: %v", err)
	}
	_ = w.Close()
}

// padded is a session whose fact text is n bytes long, so that its feed line
// is n bytes plus the rest of the event.
func padded(id string, n int) session.Session {
	return session.Session{
		ID: id, Agent: "fake", Status: session.StatusIdle,
		StatusFacts: []session.Fact{{Text: strings.Repeat("x", n)}},
	}
}

// wholeLines parses every line of out that ends in a newline, and returns
// them with what follows the last newline.
func wholeLines(t *testing.T, out []byte) (evs []feed.Event, rest []byte) {
	t.Helper()
	for {
		line, after, ok := bytes.Cut(out, []byte("\n"))
		if !ok {
			return evs, out
		}
		var ev feed.Event
		if err := json.Unmarshal(line, &ev); err != nil {
			t.Fatalf("line of %d bytes is not whole: %v", len(line), err)
		}
		if len(line)+len("\n") > pipeBuf {
			t.Fatalf("line of %d bytes is longer than PIPE_BUF", len(line)+len("\n"))
		}
		evs, out = append(evs, ev), after
	}
}

// Scenario "Stalled reader, short line": interrupted while a write of a line
// no longer than PIPE_BUF is blocked, the daemon exits, and the reader later
// finds only whole lines.
func TestStalledReaderShortLines(t *testing.T) {
	r, w, capacity := stalledPipe(t)
	// Lines of about half PIPE_BUF, enough to fill the pipe twice over.
	var ss []session.Session
	for i := range 2 * capacity / (pipeBuf / 2) {
		ss = append(ss, padded(fmt.Sprintf("s%04d", i), pipeBuf/2))
	}
	src := &fakeSource{}
	src.set(ss...)
	stopStalled(t, src, w, capacity)

	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	evs, rest := wholeLines(t, out)
	if len(rest) != 0 {
		t.Errorf("the reader finds %d bytes of a partial line", len(rest))
	}
	if len(evs) == 0 || len(evs) >= len(ss) {
		t.Errorf("%d whole lines of %d, want some but not all", len(evs), len(ss))
	}
}

// Scenario "Stalled reader, long line": interrupted while a write of a line
// longer than PIPE_BUF, here longer than the pipe holds, is blocked, the
// daemon exits without waiting for the reader, and every line before it is
// whole. The long line itself is cut or missing, the limit the owner accepted
// (OD 2 (a), issue #45, 2026-12-25).
func TestStalledReaderLongLine(t *testing.T) {
	r, w, capacity := stalledPipe(t)
	src := &fakeSource{}
	// The feed orders snapshot lines by session id: a's, then b's long one.
	src.set(padded("a", 0), padded("b", capacity))
	stopStalled(t, src, w, capacity)

	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	evs, _ := wholeLines(t, out)
	if len(evs) != 1 || evs[0].SessionID != "a" {
		t.Errorf("whole lines %+v, want only a's", evs)
	}
}
