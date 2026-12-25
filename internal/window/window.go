// Package window runs aphelion's window: the session list beside the user's
// own Neovim, arranged by a tmux server of aphelion's own (ADR 0022, draft
// ADR 0023). Every tmux command goes to that server through its socket in
// the hub's private folder, never to the user's tmux.
package window

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// socketName is the file name of the window's tmux socket in the hub's
// folder, $XDG_RUNTIME_DIR/aphelion/ (design.md D1, draft ADR 0023).
const socketName = "tmux.sock"

// Server is aphelion's own tmux server, reached only through Socket.
type Server struct {
	Socket string // the path of the server's socket
}

// New returns the window's tmux server whose socket is in dir, the hub's
// folder.
func New(dir string) Server { return Server{Socket: filepath.Join(dir, socketName)} }

// Command is tmux with args on this server: `-S` names its socket, and TMUX
// and TMUX_PANE are removed from the environment, so the command can reach
// no other tmux server, also from inside the user's tmux (design.md D1).
func (s Server) Command(args ...string) *exec.Cmd {
	cmd := exec.Command("tmux", append([]string{"-S", s.Socket}, args...)...)
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "TMUX=") && !strings.HasPrefix(kv, "TMUX_PANE=") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	return cmd
}
