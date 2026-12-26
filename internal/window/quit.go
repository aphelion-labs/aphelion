package window

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Editor is one Neovim of the window.
type Editor struct {
	Name   string // the name of its session, as the code's title shows it
	Socket string // the path of its socket
}

// Editors lists the window's Neovims, the one beside the list first, then
// those out of sight (requirement "Quitting asks and closes everything").
func (s Server) Editors() ([]Editor, error) {
	out, err := s.Command("list-panes", "-s", "-t", sessionName,
		"-F", "#{pane_id} #{"+optSession+"} #{"+optTitle+"}").Output()
	if err != nil {
		return nil, fmt.Errorf("ask tmux for the panes: %w", err)
	}
	var eds []Editor
	for line := range strings.SplitSeq(strings.TrimSpace(string(out)), "\n") {
		pane, rest, _ := strings.Cut(line, " ")
		id, title, _ := strings.Cut(rest, " ")
		if id != "" { // only a Neovim's pane has a session
			eds = append(eds, Editor{Name: strings.ReplaceAll(title, "##", "#"), Socket: s.editorSocket(pane)})
		}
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
// question waits for no clock").
func (s Server) Unsaved(ctx context.Context, sock string) ([]string, error) {
	out, err := nvimClient(ctx, "--server", sock, "--remote-expr", "luaeval('Aphelion.unsaved()')").Output()
	if err != nil {
		return nil, fmt.Errorf("ask the Neovim on %s: %w", sock, err)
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
// not answer, so it is sent the keys quitKeys, which it reads even there,
// and is not waited for; ending the session ends what is left. The list
// runs in the session, so Close returns only when it fails.
func (s Server) Close(answered, others []Editor) error {
	ctx := context.Background()
	var wg sync.WaitGroup
	for _, e := range answered {
		wg.Go(func() { _ = nvimClient(ctx, "--server", e.Socket, "--remote-expr", "execute('qa!')").Run() })
	}
	for _, e := range others {
		wg.Go(func() { _ = nvimClient(ctx, "--server", e.Socket, "--remote-send", quitKeys).Run() })
	}
	wg.Wait()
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
