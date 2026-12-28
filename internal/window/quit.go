package window

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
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
// 0.9.2 on and on stderr before (docs/tmux-and-neovim.md).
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

// quitCmd ends a Neovim with its unsaved edits. silent! keeps an error while
// it ends, such as E137 or E138 when it cannot write its ShaDa file, from
// leaving it at "Press ENTER", which getout() shows after an error that was
// not silent (`:help :silent!`; design.md of change 111, "No Press-ENTER at
// exit").
const quitCmd = "silent! qa!"

// quitKeys end a Neovim in any mode and in a prompt that waits for a key:
// ctrl-\ ctrl-n goes to normal mode, and quitCmd ends it (`:help
// CTRL-\_CTRL-N`).
const quitKeys = `<C-\><C-N>:` + quitCmd + `<CR>`

// End ends the Neovim e by itself, with quitCmd over its socket, so that it
// writes its ShaDa file and removes its swap files, and returns only once
// its process has ended (requirements "Quitting lets each Neovim end by
// itself" and "Neovims end one after another"). A Neovim that waits, because
// it did not answer the quit question and may wait in a prompt, is first
// sent the keys quitKeys, which it reads even there; then quitCmd runs as an
// expression. That returns also when Neovim refuses to quit, for example
// because an autocommand stops it, so End first opens a connection of its
// own to the socket, sends nothing on it, and reads it until Neovim closes
// it, which it does only as its process ends, after it has written its
// ShaDa file (design.md of change 111, "When a Neovim has ended"). A
// Neovim whose socket takes no connection has ended already. One busy in a
// loop reads nothing, and End then returns only once Kill or Close has
// killed it: no clock decides that it hangs, the user does (requirement
// "The quit question waits for no clock").
func (s Server) End(e Editor, waits bool) {
	conn, err := net.Dial("unix", e.Socket)
	if err != nil {
		return
	}
	defer func() { _ = conn.Close() }()
	ctx := context.Background()
	if waits {
		_ = nvimClient(ctx, "--server", e.Socket, "--remote-send", quitKeys).Run()
	}
	_ = nvimClient(ctx, "--server", e.Socket, "--remote-expr", "execute('"+quitCmd+"')").Run()
	_, _ = io.Copy(io.Discard, conn) // what Neovim sends to every channel, until it closes this one
}

// Kill ends the Neovim e by its process, the one with the buffers that it
// recorded, or, before it has recorded it, by killing its pane; its End then
// returns (requirement "Quitting lets each Neovim end by itself"). A process
// that has ended already is no error.
func (s Server) Kill(e Editor) error {
	if e.Pid == 0 {
		return s.run("kill-pane", "-t", e.Pane)
	}
	p, err := os.FindProcess(e.Pid)
	if err == nil {
		err = p.Kill()
	}
	if errors.Is(err, os.ErrProcessDone) {
		return nil
	}
	return err
}

// EndAgent asks the agent a to end with SIGTERM, because aphelion types
// nothing into it, and returns only once its process has ended, by itself
// or because KillAgent or Close killed it (requirement "Quitting lets each
// agent end by itself"; design.md of change 10, D6). It waits as AwaitAgent
// does, so nothing polls and no clock decides that the agent hangs. It also
// returns when tmux no longer answers, as when Close has ended the window.
func (s Server) EndAgent(a Agent) {
	p, err := os.FindProcess(a.Pid) // before dead, so that it is the agent's process and none with its number later
	if err != nil || s.dead(a.Pane) || p.Signal(syscall.SIGTERM) != nil || awaitEnd(p) {
		return
	}
	_ = s.awaitDied(a.Pane, quitWaits)
}

// AwaitAgent returns once the process of the agent a has ended, also when it
// has already, so that the list hears of it with no daemon and no key press
// (requirement "A started agent keeps a row"; design.md of change 10, D5).
// It waits on the process itself (awaitEnd). tmux is not asked, because it
// tells of a program's end in a pane that stays only with its hook
// pane-died, and up to 3.5a one built with utempter, as Debian and Ubuntu
// build it, can miss the end and then never runs that hook (docs/tmux-and-neovim.md).
// Only where the system cannot wait on a process, the hook tells. The error
// says that tmux no longer answers, as when the window has ended.
func (s Server) AwaitAgent(a Agent) error {
	p, err := os.FindProcess(a.Pid) // before dead, as in EndAgent
	if err != nil {
		return err
	}
	if s.dead(a.Pane) || awaitEnd(p) {
		return nil
	}
	return s.awaitDied(a.Pane, listWaits)
}

// The places in the hook pane-died of an agent's pane, a list in tmux, of
// AwaitAgent and of EndAgent, which can wait at the same time: each has its
// own channel, because the first to wait takes a signal that tmux kept.
const (
	listWaits = "0"
	quitWaits = "1"
)

// awaitDied returns once the program of pane has ended, told by tmux's hook
// pane-died, which signals a channel of wait-for. The hook is set at place
// before awaitDied looks whether the program has ended, and tmux keeps a
// signal that no one waits for yet (cmd-wait-for.c), so an end in between is
// not missed. The error says that tmux no longer answers.
func (s Server) awaitDied(pane, place string) error {
	ch := "aphelion-died-" + strings.TrimPrefix(pane, "%") + "-" + place
	if err := s.run("set-hook", "-p", "-t", pane, "pane-died["+place+"]", "wait-for -S "+ch); err != nil {
		return err
	}
	for !s.dead(pane) {
		if err := s.run("wait-for", ch); err != nil {
			return err
		}
	}
	return nil
}

// dead says whether the program of pane has ended, or tmux cannot tell,
// because the pane or the window is gone.
func (s Server) dead(pane string) bool {
	out, err := s.Command("display-message", "-p", "-t", pane, "#{pane_dead}").Output()
	return err != nil || strings.TrimSpace(string(out)) != "0"
}

// KillAgent ends the agent a by its process, the pane's first; its EndAgent
// then returns (requirement "Quitting lets each agent end by itself"). A
// process that has ended already is no error.
func (s Server) KillAgent(a Agent) error {
	p, err := os.FindProcess(a.Pid)
	if err == nil {
		err = p.Kill()
	}
	if errors.Is(err, os.ErrProcessDone) {
		return nil
	}
	return err
}

// Close ends what is left of the window: it kills each Neovim whose pane is
// still there, such as one that End could not end, by the process id it
// recorded (Aphelion.record of editor.lua), and each agent that still runs,
// by its process, and then ends the window's tmux session, so that the
// server, which then has none, ends too (requirement "Nothing of the window
// runs after quitting"). Ending the session alone is not enough, because
// from Neovim 0.10 on, the process with the buffers, which the TUI in the
// pane starts, can outlive its pane: told by its TUI to end, it may wait for
// a key that no one can send any more; and tmux signals only a pane's first
// process, with SIGHUP, which an agent may ignore (design.md of change 10,
// "What was tried and what was read", item 2). The list runs in the
// session, so Close returns only when it fails, and kills before it ends
// the session.
func (s Server) Close() error {
	left, _ := s.Editors() // read now, so no id is of a Neovim that ended long ago
	for _, e := range left {
		if e.Pid == 0 {
			continue
		}
		if p, err := os.FindProcess(e.Pid); err == nil {
			_ = p.Kill()
		}
	}
	agents, _ := s.Agents()
	for _, a := range agents {
		if !a.Dead {
			_ = s.KillAgent(a)
		}
	}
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
