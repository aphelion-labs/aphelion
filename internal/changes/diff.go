package changes

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// changedLines returns the page's lines for every file that changed since
// commit, then for every new file that git does not track or ignore (changes
// requirement "The page shows committed, uncommitted and new files";
// design.md D 1). The files that git tracks are one diff, whatever their
// number, and every line's file comes from git's -z list of names (#153); a
// new file is a diff of its own, as git compares a file that it does not
// track only by --no-index, one at a time. nil when nothing changed.
//
// An agent may write in the folder all the while, and there is a page all the
// same (review of #154). The new files are listed first, so that a file that
// joins the index in between is on the page once rather than not at all.
func changedLines(ctx context.Context, g *git, commit string) ([]Line, error) {
	out, err := g.run(ctx, "ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return nil, err
	}
	fresh := names(out)
	lines, tracked, err := trackedLines(ctx, g, commit)
	if err != nil {
		return nil, err
	}
	shown := map[string]bool{}
	for _, name := range tracked {
		shown[name] = true
	}
	for _, name := range fresh {
		// A repository of its own is named with a / at its end, and not gone into.
		path, repo := strings.CutSuffix(name, "/")
		info, err := os.Lstat(filepath.Join(g.dir, name))
		switch {
		case err != nil || shown[path]:
			continue // gone, or in the index, since git listed it
		case repo && info.IsDir():
			lines = appendDiff(lines, g.dir, []string{name}, diffHeader(name, false)+
				"\nnew folder that is a git repository of its own, so its content is not shown\n")
			continue
		case !info.Mode().IsRegular() && info.Mode()&os.ModeSymlink == 0:
			// A folder now, or a pipe, which git never lists as new and would
			// read until it ends, which may be never.
			continue
		}
		// git ends with 1 because the files differ, which is the point, or
		// because the file is gone, and then without a diff.
		text, moved, err := g.diff(ctx, func(string) []string { return []string{name} }, "--no-index", "--", os.DevNull, name)
		if err != nil {
			return nil, err
		}
		if lines = appendDiff(lines, g.dir, []string{name}, text); moved {
			lines = appendStopped(lines, g.dir, []string{name})
		}
	}
	return lines, nil
}

// trackedLines returns the page's lines for the files that git tracks and
// that changed since commit, and the names of those that are in the folder.
// The names and the text are of one git, so that no change of the folder
// comes between them (review of #154).
func trackedLines(ctx context.Context, g *git, commit string) (lines []Line, here []string, err error) {
	present := func(out string) []string {
		_, here, _, _ := cutRaw(out)
		return here
	}
	out, moved, err := g.diff(ctx, present, "--patch-with-raw", "-z", commit, "--")
	if err != nil {
		return nil, nil, err
	}
	all, here, text, whole := cutRaw(out)
	if !moved {
		return appendDiff(nil, g.dir, all, text), here, nil
	}
	if !whole {
		// A signal ended git before it had written all names. The list alone
		// reads no file, so no change of one ends it.
		if out, err = g.run(ctx, slices.Concat([]string{"diff"}, diffArgs, []string{"--raw", "-z", commit, "--"})...); err != nil {
			return nil, nil, err
		}
		all, here, _, _ = cutRaw(out)
	}
	return appendStopped(appendDiff(nil, g.dir, all, text), g.dir, all), here, nil
}

// stopped is the page's line where git's diff ends before its end, because
// files changed while git read them.
const stopped = "Files changed while git read them, so changes may be missing from here on; d reads them again"

// appendStopped adds to lines, whose last ones are the diff of files of
// names, a list in the order of git's diff, that this diff stopped, and the
// heading of each file that it did not come to.
func appendStopped(lines []Line, top string, names []string) []Line {
	last := -1 // the last of names that has lines
	if len(lines) > 0 {
		last = slices.IndexFunc(names, func(name string) bool { return filepath.Join(top, name) == lines[len(lines)-1].File })
	}
	lines = append(lines, Line{Text: stopped, Kind: Heading})
	for _, name := range names[last+1:] {
		lines = appendDiff(lines, top, []string{name}, diffHeader(name, false)+"\n")
	}
	return lines
}

// cutRaw splits what git diff --patch-with-raw -z writes: for each file
// ":<old mode> <mode> <old object> <object> <status>" and its name as it is,
// each with a NUL after it; then, when there is a file, a NUL and the diff,
// in the order of the list and with its names quoted as without -z (tried
// with git 2.26.0 to 2.98.0, 2026-12-28). all are the names, here those of
// files that were in the folder. whole says that git wrote the whole list;
// otherwise there is no text.
func cutRaw(out string) (all, here []string, text string, whole bool) {
	for strings.HasPrefix(out, ":") {
		meta, rest, _ := strings.Cut(out, "\x00")
		name, rest, ok := strings.Cut(rest, "\x00")
		if !ok {
			return all, here, "", false
		}
		all = append(all, name)
		if !strings.HasSuffix(meta, " D") { // not deleted
			here = append(here, name)
		}
		out = rest
	}
	text, whole = strings.CutPrefix(out, "\x00")
	return all, here, text, whole
}

// names splits git's -z list of names.
func names(out string) []string {
	if out == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(out, "\x00"), "\x00")
}

// hunkRE reads a hunk header, "@@ -old,count +new,count @@"; a count that is
// left out is 1 (git's diff format, "Unified format").
var hunkRE = regexp.MustCompile(`^@@ -\d+(?:,(\d+))? \+(\d+)(?:,(\d+))? @@`)

// appendDiff adds the lines of text, git's diff of the files called names in
// folder top, to lines, with the file and line that each stands for and its
// kind.
//
// The text is not trusted to tell where a file's diff begins (#153). A line
// is a file's first one only when it is exactly the line that git writes
// first for one of names, built here from the name. No other line can be that
// line: git writes a "+", "-" or space before each line of a file, and a
// newline or other control character in a name with an escape, so that a name
// cannot begin a line of its own; and two names never give the same line. A
// line that begins with "diff " and names none of names begins lines that
// stand for no file, rather than for the wrong one. A name that git lists
// without a diff, as a file whose time changed but not its content, has no
// lines. A text that a signal cut in the middle of a line ends before it.
func appendDiff(lines []Line, top string, names []string, text string) []Line {
	files := map[string]string{} // by the line that begins its diff, the file
	for _, name := range names {
		// core.quotePath, which may be either, says whether git writes the
		// bytes of UTF-8 with escapes.
		files[diffHeader(name, true)] = filepath.Join(top, name)
		files[diffHeader(name, false)] = filepath.Join(top, name)
	}
	file := ""               // the file whose diff the lines are, "" for none
	var header []int         // the header lines that wait for their first change
	next := 0                // the line of file that the next added or unchanged line is
	oldLeft, newLeft := 0, 0 // the lines of the hunk still to come, of each side
	for t := range strings.Lines(text) {
		t, whole := strings.CutSuffix(t, "\n")
		if !whole {
			break
		}
		if strings.HasPrefix(t, "diff ") {
			for _, i := range header {
				lines[i].Line = 1 // a file without a change of lines
			}
			// A file that changed while git wrote its hunk can leave the
			// counts too high.
			file, header, oldLeft, newLeft = files[t], nil, 0, 0
		}
		if file == "" {
			lines = append(lines, Line{Text: t, Kind: Heading})
			continue
		}
		l := Line{Text: t, File: file}
		m := hunkRE.FindStringSubmatch(t)
		switch {
		case strings.HasPrefix(t, `\`): // "\ No newline at end of file" belongs to the line before
			l.Line, l.Change = lines[len(lines)-1].Line, lines[len(lines)-1].Change
		case oldLeft > 0 || newLeft > 0:
			switch {
			case strings.HasPrefix(t, "+"):
				l.Line, l.Kind, l.Change = next, Added, true
				next++
				newLeft--
			case strings.HasPrefix(t, "-"):
				l.Line, l.Kind, l.Change = max(next, 1), Removed, true
				oldLeft--
			default: // an unchanged line, "" with diff.suppressBlankEmpty
				l.Line = next
				next++
				oldLeft--
				newLeft--
			}
		case m != nil:
			oldLeft, next, newLeft = count(m[1]), count(m[2]), count(m[3])
			if newLeft == 0 {
				next++ // git names the line before the removed ones
			}
			l.Line, l.Kind = max(next, 1), Place
			for _, i := range header {
				lines[i].Line = l.Line
			}
			header = nil
		default:
			l.Kind = Heading
			header = append(header, len(lines))
		}
		lines = append(lines, l)
	}
	for _, i := range header {
		lines[i].Line = 1 // a file without a change of lines
	}
	return lines
}

// count is a number of a hunk header, 1 when it is left out.
func count(s string) int {
	if s == "" {
		return 1
	}
	n, _ := strconv.Atoi(s) // hunkRE matched digits
	return n
}

// diffHeader is the line that git writes first in the diff of the file called
// name, with the prefixes that diffArgs set; full is core.quotePath.
func diffHeader(name string, full bool) string {
	return "diff --git " + gitQuoted("a/"+name, full) + " " + gitQuoted("b/"+name, full)
}

// gitQuoted is name as git writes it in a diff header (quote_c_style of git's
// quote.c, the same from 2.26.0 to 2.98.0): as it is, unless it holds a
// control character, `"` or `\`, or, when full, a byte of UTF-8 beyond ASCII;
// then in quotes, with \a to \r, \" and \\ for those, and three octal digits
// for any other. So a name cannot start a line of the page.
func gitQuoted(name string, full bool) string {
	quote := func(c byte) bool {
		return c < ' ' || c == '"' || c == '\\' || c == '\x7f' || (full && c >= utf8.RuneSelf)
	}
	if !slices.ContainsFunc([]byte(name), quote) {
		return name
	}
	var b strings.Builder
	b.WriteByte('"')
	for i := range len(name) {
		switch c := name[i]; {
		case !quote(c):
			b.WriteByte(c)
		case c == '"' || c == '\\':
			b.WriteString(`\` + string(c))
		case '\a' <= c && c <= '\r':
			b.WriteString(`\` + string("abtnvfr"[c-'\a']))
		default:
			fmt.Fprintf(&b, `\%03o`, c)
		}
	}
	b.WriteByte('"')
	return b.String()
}
