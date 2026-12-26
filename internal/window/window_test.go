package window

import (
	"os"
	"path/filepath"
	"testing"
)

// When tmux cannot say whether the window still runs, its sockets stay:
// without them, a window with unsaved edits could not be reached any more
// (requirement "Closing the terminal closes nothing"). The fake tmux knows
// no session, as before the first start, and is gone once it has "run" the
// window.
func TestSocketsStayWhenTmuxCannotTell(t *testing.T) {
	bin, dir := t.TempDir(), t.TempDir()
	if err := os.Chmod(dir, dirPerm); err != nil {
		t.Fatal(err)
	}
	fakeProgram(t, bin, "nvim", "NVIM v"+MinNvim)
	script := "#!/bin/sh\ncase \"$*\" in\n*-V) echo 'tmux " + MinTmux + "' ;;\n*new-session*) /bin/rm \"$0\" ;;\n*) exit 1 ;;\nesac\n"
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
	if err := Open(dir, []string{"list"}); err == nil {
		t.Error("Open does not say that tmux could not be asked")
	}
	for _, p := range socks {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("a socket is gone: %v", err)
		}
	}
}
