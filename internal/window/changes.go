package window

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// Page is a page of changes as a session's Neovim shows it (changes
// requirement "d shows what changed in a session's folder"; design.md of
// change 80, D 4).
type Page struct {
	Head  []string // its first lines: what it compares with, and who works in the folder
	Lines []string // git's diff, one string per line, none with a line break
	// Files and Rows: for each of Lines, the file it stands for, "" for
	// none, and the line of that file, from 1, 0 for none.
	Files []string
	Rows  []int
	// Kinds: for each of Lines, what it is, which gives it its colour
	// (colours of editor.lua): "added", "removed", "place", the line that
	// begins a place in a file, "file", a line of a file's heading, or "".
	Kinds []string
	// Starts are the indexes of Lines, from 1, where a change starts.
	Starts []int
}

// ShowChanges shows p in the Neovim e, in a tab of its own with the focus,
// or replaces the page that it shows, by one call of Aphelion.changes of
// editor.lua whose arguments are p's values, never text that Neovim reads
// as a command (design.md of change 80, D 4; draft ADR 0060). A Neovim that
// has not recorded its process yet, as one that has just started, is waited
// for until it has, and its socket takes calls. It waits until ctx ends,
// with no clock of its own (ADR 0001).
func (s Server) ShowChanges(ctx context.Context, e Editor, p Page) error {
	if e.Pid == 0 {
		if err := s.awaitRecorded(ctx, e.Pane); err != nil {
			return err
		}
	}
	_, err := callLua(ctx, e.Socket, "Aphelion.changes(...)", p.Head, p.Lines, p.Files, p.Rows, p.Kinds, p.Starts)
	return err
}

// CloseChanges closes the page of changes of the Neovim e, when it shows one
// (changes requirement "No page shows changes that are gone"; OD 7). A
// Neovim that has not recorded its process yet shows none.
func (s Server) CloseChanges(ctx context.Context, e Editor) error {
	if e.Pid == 0 {
		return nil
	}
	_, err := callLua(ctx, e.Socket, "Aphelion.closeChanges()")
	return err
}

// recordedChannel is the tmux channel of wait-for that the Neovim in pane
// signals once it has recorded its process (Aphelion.record of editor.lua).
func recordedChannel(pane string) string {
	return "aphelion-recorded-" + strings.TrimPrefix(pane, "%")
}

// awaitRecorded returns once the Neovim in pane has recorded its process,
// also when it did before awaitRecorded waits, because tmux keeps a signal
// that no one waits for yet (cmd-wait-for.c), or once ctx ends.
func (s Server) awaitRecorded(ctx context.Context, pane string) error {
	cmd := s.Command("wait-for", recordedChannel(pane))
	if out, err := withContext(ctx, cmd).CombinedOutput(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("wait for the Neovim in %s: %w: %s", pane, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// withContext is cmd, not started yet, as one that is killed when ctx ends.
func withContext(ctx context.Context, cmd *exec.Cmd) *exec.Cmd {
	c := exec.CommandContext(ctx, cmd.Path, cmd.Args[1:]...)
	c.Env = cmd.Env
	return c
}
