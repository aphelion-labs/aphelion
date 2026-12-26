package window

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

// Editor is one Neovim of the window.
type Editor struct {
	Session        // the session its code belongs to
	Pane    string // its pane's number in tmux
	Socket  string // the path of its socket
	Pid     int    // the id of its process with the buffers; 0 until Neovim has recorded it
}

// Editors lists the window's Neovims, the one beside the list first, then
// those out of sight (requirements "Open code keeps a row" and "Quitting
// asks and closes everything").
func (s Server) Editors() ([]Editor, error) {
	out, err := s.Command("list-panes", "-s", "-t", sessionName, "-F", editorFormat).Output()
	if err != nil {
		return nil, fmt.Errorf("ask tmux for the panes: %w", err)
	}
	var eds []Editor
	for line := range strings.SplitSeq(strings.TrimRight(string(out), "\n"), "\n") {
		f := strings.Split(line, " ")
		if len(f) != editorFields || f[3] == "" { // only a Neovim's pane has a session
			continue
		}
		e := Editor{Pane: f[0], Socket: s.editorSocket(f[0])}
		e.Pid, _ = strconv.Atoi(f[1]) // empty until Neovim has recorded it
		e.AgentPID, _ = strconv.Atoi(f[2])
		for i, field := range []*string{&e.ID, &e.Name, &e.Folder} {
			text, err := hex.DecodeString(f[3+i])
			if err != nil {
				return nil, fmt.Errorf("the session in pane %s: %w", e.Pane, err)
			}
			*field = string(text)
		}
		eds = append(eds, e)
	}
	return eds, nil
}

// editorSocket is the socket of the Neovim in pane, named after the pane's
// number, which tmux chooses (requirement "Socket names never come from
// sessions").
func (s Server) editorSocket(pane string) string {
	return filepath.Join(filepath.Dir(s.Socket), "nvim-"+strings.TrimPrefix(pane, "%")+".sock")
}

// Unsaved asks the Neovim on sock for the names of its buffers with unsaved
// edits, through the function unsaved of editor.lua, and waits for its
// answer until ctx ends, with no clock of its own (requirement "The quit
// question waits for no clock"). Neovim prints the answer on stdout from
// 0.9.2 on and on stderr before (draft ADR 0025).
func (s Server) Unsaved(ctx context.Context, sock string) ([]string, error) {
	cmd := nvimClient(ctx, "--server", sock, "--remote-expr", "luaeval('Aphelion.unsaved()')")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("ask the Neovim on %s: %w", sock, err)
	}
	out := stdout.Bytes()
	if len(out) == 0 {
		out = stderr.Bytes()
	}
	var names []string
	if err := json.Unmarshal(out, &names); err != nil {
		return nil, fmt.Errorf("the Neovim on %s answers %q: %w", sock, out, err)
	}
	return names, nil
}

// quitKeys end a Neovim in any mode and in a prompt that waits for a key:
// ctrl-\ ctrl-n goes to normal mode, and :qa! ends it with its unsaved edits
// (`:help CTRL-\_CTRL-N`).
const quitKeys = `<C-\><C-N>:qa!<CR>`

// Close ends every Neovim of the window with :qa! over its socket, and then
// the window's tmux session, so that the server, which then has none, ends
// too (requirement "Nothing of the window runs after quitting"). Each of
// answered, which answered the quit question, runs :qa! as an expression,
// which returns once it has ended. Each of others may wait in a prompt and
// not answer, so it is sent the keys quitKeys, which it reads even there;
// one busy in a loop reads nothing. Then each Neovim whose pane is still
// there is killed by the process id it recorded (Aphelion.record of
// editor.lua): ending the session alone is not enough, because from Neovim
// 0.10 on, the process with the buffers, which the TUI in the pane starts,
// can outlive its pane: told by its TUI to end, it may wait for a key that
// no one can send any more. The list runs in the session, so Close returns
// only when it fails, and kills before it ends the session.
func (s Server) Close(answered, others []Editor) error {
	ctx := context.Background()
	var qa, keys sync.WaitGroup
	for _, e := range answered {
		qa.Go(func() { _ = nvimClient(ctx, "--server", e.Socket, "--remote-expr", "execute('qa!')").Run() })
	}
	for _, e := range others {
		keys.Go(func() { _ = nvimClient(ctx, "--server", e.Socket, "--remote-send", quitKeys).Run() })
	}
	qa.Wait()
	left, _ := s.Editors() // read now, so no id is of a Neovim that ended long ago
	for _, e := range left {
		if e.Pid == 0 {
			continue
		}
		if p, err := os.FindProcess(e.Pid); err == nil {
			_ = p.Kill()
		}
	}
	keys.Wait() // each ends once its Neovim has read the keys or was killed
	return s.run("kill-session", "-t", sessionName)
}

// removeSockets removes the window's tmux socket and any Neovim socket left
// in the hub's folder, once the window has ended (requirement "Nothing of
// the window runs after quitting").
func (s Server) removeSockets() error {
	socks, err := filepath.Glob(s.editorSocket("*"))
	if err != nil {
		return err
	}
	var errs []error
	for _, p := range append(socks, s.Socket) {
		if err := os.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
