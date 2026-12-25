package main

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

func TestVersion(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"--version"}, &out); err != nil {
		t.Fatal(err)
	}
	if got, want := out.String(), "aphelion "+version+"\n"; got != want {
		t.Errorf("--version printed %q, want %q", got, want)
	}
}

// TestDefaultDaemonEnv pins the owner's values: hooks are received on the
// loopback address only, at port 18787 (requirement "Hook receiver never makes a
// decision"), with a 500 ms coalescing window and a 2 s rescan (requirement "Changes are
// noticed from file events and a rescan").
func TestDefaultDaemonEnv(t *testing.T) {
	env, err := defaultDaemonEnv()
	if err != nil {
		t.Fatal(err)
	}
	if want := "127.0.0.1:18787"; env.hookAddr != want {
		t.Errorf("hook address %q, want %q", env.hookAddr, want)
	}
	if env.coalesce != 500*time.Millisecond {
		t.Errorf("coalescing window %s, want 500ms", env.coalesce)
	}
	if env.rescan != 2*time.Second {
		t.Errorf("rescan interval %s, want 2s", env.rescan)
	}
}

func TestNoOrUnknownCommand(t *testing.T) {
	for _, args := range [][]string{nil, {"nope"}} {
		if err := run(args, &bytes.Buffer{}); err == nil {
			t.Errorf("run(%q) succeeded, want an error", args)
		}
	}
}

// aphelion with no command prints its usage, which names tui, and opens no
// list (requirement "One command opens the session list", scenario "No
// command").
func TestNoCommandPrintsUsageWithTUI(t *testing.T) {
	var err error
	got := stderrOf(t, func() { err = run(nil, &bytes.Buffer{}) })
	if err == nil {
		t.Error("run with no command succeeded, want an error")
	}
	if got != usage {
		t.Errorf("printed %q, want the usage %q", got, usage)
	}
	if !strings.Contains(usage, "\n  tui ") {
		t.Errorf("usage %q does not name the command tui", usage)
	}
}

// aphelion tui takes no arguments, and says so with its own usage before it
// opens anything.
func TestTUITakesNoArguments(t *testing.T) {
	var err error
	got := stderrOf(t, func() { err = run([]string{"tui", "extra"}, &bytes.Buffer{}) })
	if err == nil {
		t.Error("run(tui extra) succeeded, want an error")
	}
	if !strings.HasPrefix(got, "usage: aphelion tui\n") {
		t.Errorf("printed %q, want the usage of aphelion tui", got)
	}
}

// stderrOf runs f and returns what it wrote to os.Stderr.
func stderrOf(t *testing.T, f func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	saved := os.Stderr
	os.Stderr = w
	f()
	os.Stderr = saved
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}
