package window

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeProgram writes a program name into dir that prints out, as `tmux -V`
// or `nvim --version` would.
func fakeProgram(t *testing.T, dir, name, out string) {
	t.Helper()
	script := "#!/bin/sh\nprintf '%s\\n' '" + out + "'\n"
	if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
}

// The check takes each program at the version of ADR 0025 and refuses
// it one version below, naming the program, what it found and what it
// needs; a missing program is named as not on PATH (requirement "The window
// needs tmux and Neovim"; ADR 0025, Confirmation). A check that passes
// returns the version of tmux it found, from which the window's settings
// follow (draft ADR 0059).
func TestCheckPrograms(t *testing.T) {
	const (
		tmuxOK = "tmux 3.2a"
		nvimOK = "NVIM v0.7.0"
	)
	for _, c := range []struct {
		name       string
		tmux, nvim string // what each prints; "" leaves it off PATH
		want       []string
		notWant    []string
	}{
		{name: "both at the minimum", tmux: tmuxOK, nvim: nvimOK},
		{name: "newer by its letter", tmux: "tmux 3.2b", nvim: "NVIM v0.11.6"},
		{name: "newer by its number, without a letter", tmux: "tmux 3.3", nvim: nvimOK},
		{name: "newer by its number, with a letter", tmux: "tmux 3.3a", nvim: nvimOK},
		{name: "Ubuntu 24.04's", tmux: "tmux 3.4", nvim: "NVIM v0.9.5"},
		{name: "the newest", tmux: "tmux 3.6", nvim: "NVIM v0.11.6"},
		{name: "a tmux built from git", tmux: "tmux next-3.7", nvim: nvimOK},
		{name: "tmux just below", tmux: "tmux 3.2", nvim: nvimOK, want: []string{"tmux 3.2a or newer: found tmux 3.2"}, notWant: []string{"Neovim"}},
		{name: "a candidate of the one just below", tmux: "tmux 3.2-rc4", nvim: nvimOK, want: []string{"tmux 3.2a or newer: found tmux 3.2-rc4"}},
		{name: "an older tmux with a later letter", tmux: "tmux 3.1c", nvim: nvimOK, want: []string{"tmux 3.2a or newer: found tmux 3.1c"}},
		{name: "nvim just below", tmux: tmuxOK, nvim: "NVIM v0.6.1", want: []string{"Neovim (nvim) 0.7.0 or newer: found NVIM v0.6.1"}, notWant: []string{"tmux 3.2a"}},
		{name: "no tmux", nvim: nvimOK, want: []string{"tmux 3.2a or newer: not found on PATH"}, notWant: []string{"Neovim"}},
		{name: "no nvim", tmux: tmuxOK, want: []string{"Neovim (nvim) 0.7.0 or newer: not found on PATH"}, notWant: []string{"tmux 3.2a"}},
		{name: "neither", want: []string{"tmux 3.2a or newer: not found", "Neovim (nvim) 0.7.0 or newer: not found"}},
		{name: "no version", tmux: "tmux master", nvim: nvimOK, want: []string{`cannot tell its version from "tmux master"`}},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			if c.tmux != "" {
				fakeProgram(t, dir, "tmux", c.tmux)
			}
			if c.nvim != "" {
				fakeProgram(t, dir, "nvim", c.nvim)
			}
			t.Setenv("PATH", dir)
			tmux, err := New(t.TempDir()).CheckPrograms()
			if c.want == nil {
				if err != nil {
					t.Fatalf("check refused: %v", err)
				}
				if want := versionRE.FindString(c.tmux); tmux != want {
					t.Errorf("check found tmux %q, want %q", tmux, want)
				}
				return
			}
			if err == nil {
				t.Fatal("check passed, want an error")
			}
			for _, w := range c.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("error %q does not say %q", err, w)
				}
			}
			for _, w := range c.notWant {
				if strings.Contains(err.Error(), w) {
					t.Errorf("error %q names %q, which is fine", err, w)
				}
			}
		})
	}
}
