// Package changes reads what changed in a folder with git, for the page that
// `d` shows in a session's Neovim (changes capability; design.md of change 80,
// D 1 to D 3; draft ADR 0060). It is the only code of `d` that starts git
// (git.go), and it writes nothing. The window needs git only for `d` (ADR
// 0033): nothing else calls this package.
//
// The page's text is git's own unified diff, one string per line. No string
// holds a newline: git's output is cut at each one, git writes a name that
// holds a control character in quotes with escapes, and so does this package
// for a name it writes itself. Other control characters, as in a file's
// content, stay as they are; Neovim shows them as ^M or ^[ (design.md D 4).
// Each line also names the file and line it stands for, taken from git's -z
// lists of names and the hunk headers, never read back from the page's text.
package changes

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"
)

// Page is what changed in a folder, as `d` shows it.
type Page struct {
	// First is the page's first line: what it compares with, and why when
	// that is HEAD (changes requirements "The page compares with where the
	// branch left origin's default branch" and "The page shows what git
	// cannot compare with as it is").
	First string
	// Top is the folder at the top of the git working tree (design.md D 6).
	Top string
	// Lines are the page's lines below the first, git's diff text.
	Lines []Line
}

// Line is one line of the page and where it points.
type Line struct {
	Text string
	// File is the absolute path of the file the line stands for, Top joined
	// with git's name for it; "" for none.
	File string
	// Line is the line of File that the line stands for, from 1: for an
	// added or unchanged line its line in the file, for a removed line the
	// line where it was removed, for a file's header its first change
	// (changes requirement "enter on the page opens the file at that line").
	// A file without a change of lines, as an empty or a binary file or a
	// repository of its own, points at line 1. It is 0 when File is "".
	Line int
	// Kind is what the line is, for its colour (changes requirement "The
	// page tells its lines apart by the user's colours").
	Kind Kind
	// Change: the line is an added or a removed line of a hunk, or git's
	// "\ No newline at end of file" after one; a run of them is one change
	// of the page's ]c and [c (changes requirement "The page's keys").
	Change bool
}

// Kind is what a line of the page is, "" for an unchanged line and for
// git's "\ No newline at end of file".
type Kind string

// The kinds of lines that the page draws apart. Page.Kinds of
// internal/window hands them on to editor.lua, which names their colours.
const (
	Added   Kind = "added"
	Removed Kind = "removed"
	Place   Kind = "place" // the line that begins a place in a file, "@@ ..."
	Heading Kind = "file"  // a line of a file's heading, before its first place
)

// Reason is why there is no page (changes requirement "d says why it shows no
// page").
type Reason int

// The reasons.
const (
	NoGit      Reason = iota // git is not on PATH
	OldGit                   // git is older than MinGit
	FolderGone               // the folder does not exist
	NotGit                   // the folder is not in a git working tree
	NoChanges                // nothing changed since what the page compares with
	GitFailed                // git refused the folder for another reason
)

// NoPage is the error of Read when there is no page.
type NoPage struct {
	Reason Reason
	// Text says why, for the list's pane. It may hold git's own message and
	// names from the folder as they are, which the TUI cleans before it
	// shows them (tui requirement "Text from sessions cannot control the
	// terminal").
	Text string
}

func (e *NoPage) Error() string { return e.Text }

// Read reads what changed in folder. It returns the page, a *NoPage that says
// why there is none, or ctx's error when ctx ended first, which ends every git
// it started (design.md D 1, OD 6). It waits for no clock (ADR 0001).
func Read(ctx context.Context, folder string) (*Page, error) {
	if _, err := os.Stat(folder); errors.Is(err, fs.ErrNotExist) {
		return nil, &NoPage{Reason: FolderGone, Text: "the folder " + folder + " is gone"}
	}
	if err := checkVersion(ctx); err != nil {
		return nil, err
	}
	g := &git{dir: folder}
	top, err := topFolder(ctx, g, folder)
	if err != nil {
		return nil, err
	}
	g.dir = top
	if g.filters, err = folderFilters(ctx, g); err != nil {
		return nil, failed(err)
	}
	b, err := compareWith(ctx, g)
	if err != nil {
		return nil, failed(err)
	}
	page := &Page{First: b.first, Top: top}
	if page.Lines, err = changedLines(ctx, g, b.commit); err != nil {
		return nil, failed(err)
	}
	if page.Lines == nil {
		return nil, &NoPage{Reason: NoChanges, Text: b.nothing}
	}
	return page, nil
}

// failed is err as Read returns it: ctx's error, a *NoPage, or a *NoPage of
// GitFailed with git's own message.
func failed(err error) error {
	var g *gitError
	var n *NoPage
	switch {
	case errors.As(err, &n):
		return n
	case errors.As(err, &g):
		return &NoPage{Reason: GitFailed, Text: g.stderr}
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return err
	}
	return &NoPage{Reason: GitFailed, Text: err.Error()}
}

// topFolder returns the top folder of the working tree that folder is in.
// git's message is read in the C locale, where it says "not a git
// repository" outside one and "must be run in a work tree" in a git directory.
func topFolder(ctx context.Context, g *git, folder string) (string, error) {
	out, err := g.runWith(ctx, []string{"LC_ALL=C"}, "rev-parse", "--show-toplevel")
	var ge *gitError
	notGit := &NoPage{Reason: NotGit, Text: "the folder " + folder + " has no git, and d needs it"}
	switch {
	case errors.As(err, &ge) && (strings.Contains(ge.stderr, "not a git repository") ||
		strings.Contains(ge.stderr, "must be run in a work tree")):
		return "", notGit
	case err != nil:
		return "", failed(err)
	case out == "\n" || out == "":
		return "", notGit // no working tree to name
	}
	return strings.TrimSuffix(out, "\n"), nil
}

// folderFilters returns the names of the filters that the folder's own
// configuration defines, scope local or worktree; an included file has the
// scope of the file that includes it (design.md D 2). A name with "=" cannot
// be given to -c, which ends the name at the first "=", so d refuses such a
// folder rather than run its filter.
func folderFilters(ctx context.Context, g *git) ([]string, error) {
	out, err := g.run(ctx, "config", "-z", "--show-scope", "--name-only", "--get-regexp", `^filter\.`)
	if exitedWith(err, 1) {
		return nil, nil // no filter at all
	}
	if err != nil {
		return nil, err
	}
	var names []string
	fields := strings.Split(strings.TrimSuffix(out, "\x00"), "\x00")
	for i := 0; i+1 < len(fields); i += 2 {
		scope, key := fields[i], fields[i+1]
		if scope != "local" && scope != "worktree" {
			continue
		}
		first, last := strings.Index(key, "."), strings.LastIndex(key, ".")
		if first == last {
			continue // filter.<variable> names no filter
		}
		name := key[first+1 : last]
		if strings.Contains(name, "=") {
			return nil, &NoPage{Reason: GitFailed, Text: fmt.Sprintf(
				"the folder's git configuration defines a filter, %q, that d cannot switch off", name)}
		}
		if !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return names, nil
}
