package main

import (
	"bytes"
	"testing"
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

func TestNoOrUnknownCommand(t *testing.T) {
	for _, args := range [][]string{nil, {"nope"}} {
		if err := run(args, &bytes.Buffer{}); err == nil {
			t.Errorf("run(%q) succeeded, want an error", args)
		}
	}
}
