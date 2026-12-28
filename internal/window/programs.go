package window

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

// The oldest tmux and Neovim the window works with: the highest version
// that introduced a feature the window uses (ADR 0025, docs/tmux-and-neovim.md).
// docs/tui.md quotes them.
const (
	MinTmux = "3.2a"  // draws ## as one #; a window has a layout hook of its own; 3.2 draws the list wrongly
	MinNvim = "0.7.0" // vim.keymap.set, Lua autocommands, --server with --remote-expr
)

// extendedKeysTmux is the oldest tmux whose window passes extended keys on,
// the first that handles them correctly: tmux 3.2a to 3.4 drop shift-enter
// and ctrl-enter for a program that did not ask for them; 3.5 sends them as
// enter, but shift-backspace and alt-backspace as a character of its own to
// every program, which 3.5a mended (CHANGES "FROM 3.5 TO 3.5a"; tried
// 2026-12-28; draft ADR 0059, decision 2; requirement "Other keys arrive as
// before").
const extendedKeysTmux = "3.5a"

// versionRE finds a version such as 3.2a in `tmux -V` (tmux 3.2a, tmux
// next-3.7) or 0.11.6 in the first line of `nvim --version` (NVIM v0.11.6):
// its numbers and, as tmux names a release of fixes, one letter.
var versionRE = regexp.MustCompile(`(\d+(?:\.\d+)+)([a-z]?)`)

// nvimClient is nvim with args until ctx ends, run by aphelion itself
// rather than as the user's editor: its log goes to os.DevNull, because
// Neovim otherwise creates its log file even for --version (requirement
// "The TUI writes only its sockets"; `:help $NVIM_LOG_FILE` at Neovim
// 0.7.0).
func nvimClient(ctx context.Context, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "nvim", args...)
	cmd.Env = append(os.Environ(), "NVIM_LOG_FILE="+os.DevNull)
	return cmd
}

// CheckPrograms checks that tmux and nvim are on PATH and at least MinTmux
// and MinNvim, before anything starts, and returns the version of tmux it
// found. The error names every program that is missing or older, with the
// version it needs (requirement "The window needs tmux and Neovim"). tmux is
// asked with -S, as every tmux command of the window is, though -V reaches no
// server.
func (s Server) CheckPrograms() (tmux string, err error) {
	var missing []string
	for _, p := range []struct {
		name, need string
		cmd        *exec.Cmd
	}{
		{"tmux", MinTmux, s.Command("-V")},
		{"Neovim (nvim)", MinNvim, nvimClient(context.Background(), "--version")},
	} {
		found, why := tooOld(p.cmd, p.need)
		if why != "" {
			missing = append(missing, fmt.Sprintf("  %s %s or newer: %s", p.name, p.need, why))
		}
		if p.name == "tmux" {
			tmux = found
		}
	}
	if missing == nil {
		return tmux, nil
	}
	return "", errors.New("the window of aphelion tui needs these programs, which aphelion daemon does not:\n" +
		strings.Join(missing, "\n"))
}

// tooOld runs cmd, which prints a program's version on its first line, and
// returns that version and says why that program does not do, or "" when it
// is at least need.
func tooOld(cmd *exec.Cmd, need string) (found, why string) {
	if errors.Is(cmd.Err, exec.ErrNotFound) {
		return "", "not found on PATH"
	}
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Sprintf("%s failed: %v", strings.Join(cmd.Args, " "), err)
	}
	first, _, _ := strings.Cut(string(out), "\n")
	found = versionRE.FindString(first)
	if found == "" {
		return "", fmt.Sprintf("cannot tell its version from %q", first)
	}
	if !atLeast(found, need) {
		return found, "found " + strings.TrimSpace(first)
	}
	return found, ""
}

// atLeast says whether the version found is need or newer, both as versionRE
// finds them. A number that one of them lacks counts as 0, so 3.2 is 3.2.0;
// with the same numbers the letter decides, and none comes before a, so 3.2
// is older than 3.2a.
func atLeast(found, need string) bool {
	fv, nv := versionRE.FindStringSubmatch(found), versionRE.FindStringSubmatch(need)
	f, n := strings.Split(fv[1], "."), strings.Split(nv[1], ".")
	for i := range max(len(f), len(n)) {
		if a, b := part(f, i), part(n, i); a != b {
			return a > b
		}
	}
	return fv[2] >= nv[2]
}

// part is the i-th number of a split version, or 0 when it has none.
func part(parts []string, i int) int {
	if i >= len(parts) {
		return 0
	}
	v, _ := strconv.Atoi(parts[i]) // versionRE matched digits only
	return v
}
