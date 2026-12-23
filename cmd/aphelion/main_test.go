package main

import (
	"bytes"
	"net"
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
// loopback address only (requirement "Hook receiver never makes a decision"),
// with a 500 ms coalescing window and a 2 s rescan (requirement "Changes are
// noticed from file events and a rescan").
func TestDefaultDaemonEnv(t *testing.T) {
	env, err := defaultDaemonEnv()
	if err != nil {
		t.Fatal(err)
	}
	if host, _, err := net.SplitHostPort(env.hookAddr); err != nil || host != "127.0.0.1" {
		t.Errorf("hook address %q, want host 127.0.0.1", env.hookAddr)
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
