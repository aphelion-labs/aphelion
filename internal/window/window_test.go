package window

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The sockets of the window go only when tmux says that the window is gone.
// When it cannot tell, for example because tmux was upgraded while the
// server runs, or cannot start, they stay: without them, a window with
// unsaved edits could not be reached any more (requirement "Closing the
// terminal closes nothing"). The fake tmux knows no session at first, then
// "runs" the window, and then says says, or is gone itself.
func TestSocketsStayUnlessWindowGone(t *testing.T) {
	for _, c := range []struct {
		name, says string
		stay       bool
	}{
		{"server gone", "no server running on /run/tmux.sock", false},
		{"socket gone", "error connecting to /run/tmux.sock (No such file or directory)", false},
		{"session gone", "can't find session: aphelion", false},
		{"last session gone, server not yet", "no current target", false},
		{"server ends", "server exited unexpectedly", false},
		{"tmux upgraded", "protocol version mismatch (client 9, server 8)", true},
		{"no access", "error connecting to /run/tmux.sock (Permission denied)", true},
		{"tmux cannot start", "", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			bin, dir := t.TempDir(), t.TempDir()
			if err := os.Chmod(dir, dirPerm); err != nil {
				t.Fatal(err)
			}
			fakeProgram(t, bin, "nvim", "NVIM v"+MinNvim)
			ran := filepath.Join(bin, "ran")
			then := `: >"` + ran + `"`
			if c.says == "" {
				then = `/bin/rm "$0"`
			}
			script := "#!/bin/sh\ncase \"$*\" in\n*-V) echo 'tmux " + MinTmux + "' ;;\n*new-session*) " + then + " ;;\n" +
				"*has-session*) if [ -e \"" + ran + "\" ]; then echo \"" + c.says + "\" >&2; else echo \"can't find session: aphelion\" >&2; fi; exit 1 ;;\n" +
				"*) exit 1 ;;\nesac\n"
			if err := os.WriteFile(filepath.Join(bin, "tmux"), []byte(script), 0o700); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", bin)
			var socks []string
			for _, name := range []string{socketName, "nvim-1.sock"} {
				p := filepath.Join(dir, name)
				if err := os.WriteFile(p, nil, 0o600); err != nil {
					t.Fatal(err)
				}
				socks = append(socks, p)
			}
			err := Open(dir, []string{"list"})
			if (err != nil) != c.stay {
				t.Errorf("Open returns %v", err)
			}
			if c.stay && err != nil && !strings.Contains(err.Error(), c.says) {
				t.Errorf("the error %q does not say %q", err, c.says)
			}
			for _, p := range socks {
				if _, err := os.Stat(p); (err == nil) != c.stay {
					t.Errorf("%s is there: %v, want %v", filepath.Base(p), err == nil, c.stay)
				}
			}
		})
	}
}

// From tmux 3.5a on, and only then, the window's tmux turns extended keys on
// and takes every terminal to have them; it never sets extended-keys-format
// or anything of the kitty keyboard protocol (draft ADR 0059; requirement
// "The window passes on keys in their long form"; task 2.1 of change 137).
func TestExtendedKeysSettings(t *testing.T) {
	extended := [][]string{
		{"set-option", "-s", "extended-keys", "on"},
		{"set-option", "-as", "terminal-features", "*:extkeys"},
	}
	for tmux, on := range map[string]bool{"3.2a": false, "3.3a": false, "3.4": false, "3.5": false, "3.5a": true, "3.6": true, "3.7": true} {
		var got, want [][]string
		for _, c := range settings(tmux) {
			if line := strings.Join(c, " "); strings.Contains(line, "extended-keys") || strings.Contains(line, "terminal-features") || strings.Contains(line, "kitty") {
				got = append(got, c)
			}
		}
		if on {
			want = extended
		}
		if !slices.EqualFunc(got, want, slices.Equal) {
			t.Errorf("tmux %s: the settings have %q, want %q", tmux, got, want)
		}
	}
}

// TMUX of a terminal inside the window names the window's socket, also
// spelt another way; TMUX of another server, garbage or nothing does not
// (requirement "The window does not open inside itself").
func TestSurrounds(t *testing.T) {
	dir := t.TempDir()
	s := New(dir)
	other := filepath.Join(dir, "other.sock")
	for _, p := range []string{s.Socket, other} {
		if err := os.WriteFile(p, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	gone := filepath.Join(dir, "gone.sock")
	for tmux, want := range map[string]bool{
		s.Socket + ",1234,0":              true,
		dir + "/./" + socketName + ",1,2": true,
		s.Socket:                          true,
		other + ",1234,0":                 false,
		gone + ",1234,0":                  false,
		"garbage":                         false,
		",1234,0":                         false,
		"":                                false,
	} {
		if got := s.surrounds(tmux); got != want {
			t.Errorf("surrounds(%q) is %v, want %v", tmux, got, want)
		}
	}
	if err := os.Remove(s.Socket); err != nil {
		t.Fatal(err)
	}
	if s.surrounds(s.Socket + ",1234,0") {
		t.Error("TMUX names the window's socket path, but no socket is there, and surrounds says it is the window")
	}
}
