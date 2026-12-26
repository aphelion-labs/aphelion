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

// sessionName names the one tmux session that holds the window; a second
// `aphelion tui` attaches to it (requirement "Closing the terminal closes
// nothing").
const sessionName = "aphelion"

// Server is aphelion's own tmux server, reached only through Socket.
type Server struct {
	Socket string // the path of the server's socket
}

// New returns the window's tmux server whose socket is in dir, the hub's
// folder.
func New(dir string) Server { return Server{Socket: filepath.Join(dir, socketName)} }

// Open shows the window on this terminal until the terminal leaves it. It
// first checks for tmux and Neovim and the private folder dir, then attaches
// to the window when it already runs, and otherwise starts the server with
// list, a program and its arguments, in the window's first pane
// (requirement "The window runs on a tmux server of aphelion's own").
func Open(dir string, list []string) error {
	s := New(dir)
	if err := s.CheckPrograms(); err != nil {
		return err
	}
	if err := PrepareDir(dir); err != nil {
		return err
	}
	if s.Command("has-session", "-t", sessionName).Run() == nil {
		return onTerminal(s.Command("attach-session", "-t", sessionName))
	}
	return onTerminal(s.Command(startArgs(list)...))
}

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

// settings are aphelion's tmux settings, given as commands when the server
// starts, so that no settings file is written (design.md D1). With no prefix
// key and none of tmux's default keys, in any of its key tables, every key
// reaches the program in the pane, and the user's own prefix reaches the
// user's tmux when the window runs inside it (ADR 0022). `focus-events on`
// lets Neovim notice files that change on disk. The line above each pane
// shows the title of its pane option optTitle, which only the code has
// (requirement "The code's title names its session").
func settings() [][]string {
	return [][]string{
		{"set-option", "-g", "prefix", "None"},
		{"unbind-key", "-a", "-T", "prefix"},
		{"unbind-key", "-a", "-T", "root"},
		{"unbind-key", "-a", "-T", "copy-mode"},
		{"unbind-key", "-a", "-T", "copy-mode-vi"},
		{"set-option", "-g", "focus-events", "on"},
		{"set-option", "-g", "pane-border-status", "top"},
		{"set-option", "-g", "pane-border-format", "#{?" + optTitle + ", #{" + optTitle + "} ,}"},
	}
}

// startArgs starts the server without reading any configuration file
// (`-f /dev/null`), applies settings and opens the window's session on this
// terminal with list as the program of its first pane, given as an argument
// list so no shell runs (design.md D4).
func startArgs(list []string) []string {
	args := []string{"-f", os.DevNull}
	for _, c := range settings() {
		args = append(append(args, c...), ";")
	}
	return append(append(args, "new-session", "-s", sessionName, "--"), list...)
}

// onTerminal runs cmd on this process's terminal.
func onTerminal(cmd *exec.Cmd) error {
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}
