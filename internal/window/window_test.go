package window

import (
	"os"
	"path/filepath"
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
