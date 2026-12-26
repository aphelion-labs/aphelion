package window

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// The answer about unsaved files counts wherever Neovim prints it: on
// stdout, or on stderr as versions before 0.9.2 do (requirement "Quitting
// asks and closes everything"; draft ADR 0025). What a newer Neovim says on
// stderr beside its answer is not part of it. A fake nvim stands in.
func TestUnsavedReadsBothOutputs(t *testing.T) {
	for name, script := range map[string]string{
		"stdout":             `echo '["hub.go"]'`,
		"stderr":             `echo '["hub.go"]' >&2`,
		"stdout and warning": `echo 'a warning' >&2; echo '["hub.go"]'`,
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "nvim"), []byte("#!/bin/sh\n"+script+"\n"), 0o700); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", dir)
			got, err := New(dir).Unsaved(t.Context(), "nvim.sock")
			if err != nil || !slices.Equal(got, []string{"hub.go"}) {
				t.Errorf("Unsaved is %q, %v, want hub.go", got, err)
			}
		})
	}
}
