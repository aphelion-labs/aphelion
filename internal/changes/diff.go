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
func changedLines(ctx context.Context, g *git, commit string) ([]Line, error) {
	out, err := g.run(ctx, append(append([]string{"diff"}, diffArgs...), "--name-only", "-z", commit, "--")...)
	if err != nil {
		return nil, err
	}
	var lines []Line
	if tracked := slices.Compact(names(out)); tracked != nil { // an unmerged file can be named twice
		text, err := g.run(ctx, append(append([]string{"diff"}, diffArgs...), commit, "--")...)
		if err != nil {
			return nil, err
		}
		if lines, err = appendDiff(lines, g.dir, tracked, text); err != nil {
			return nil, err
		}
	}
	out, err = g.run(ctx, "ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return nil, err
	}
	for _, name := range names(out) {
		file := filepath.Join(g.dir, name)
		info, err := os.Lstat(file)
		switch {
		case err == nil && info.IsDir(): // named with a / at its end, and not gone into
			lines, err = appendDiff(lines, g.dir, []string{name}, diffHeader(name, false)+
				"\nnew folder that is a git repository of its own, so its content is not shown\n")
			if err != nil {
				return nil, err
			}
			continue
		case err != nil || (!info.Mode().IsRegular() && info.Mode()&os.ModeSymlink == 0):
			// Gone since git listed it, or a pipe now, which git never lists
			// as new and would read until it ends, which may be never.
			continue
		}
		// git ends with 1 because the files differ, which is the point.
		text, err := g.run(ctx, append(append([]string{"diff"}, diffArgs...), "--no-index", "--", os.DevNull, name)...)
		if err != nil && !exitedWith(err, 1) {
			return nil, err
		}
		if lines, err = appendDiff(lines, g.dir, []string{name}, text); err != nil {
			return nil, err
		}
	}
	return lines, nil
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
// of a hunk, which its header counts, is never a file's first line. Any other
// line is one only when it is exactly the line that git writes first for one
// of names, built here from the name; no other line can be that line, as git
// writes a newline or other control character in a name with an escape, so a
// name cannot begin a line of its own, and two names never give the same
// line. A line outside a hunk that begins with "diff " and names none of
// names, or a first line that names none, is an error rather than a line of
// the wrong file. A name that git lists without a diff, as a file whose time
// changed but not its content, has no lines.
func appendDiff(lines []Line, top string, names []string, text string) ([]Line, error) {
	if text == "" {
		return lines, nil
	}
	files := map[string]string{} // by the line that begins its diff, the file
	for _, name := range names {
		// core.quotePath, which may be either, says whether git writes the
		// bytes of UTF-8 with escapes.
		files[diffHeader(name, true)] = filepath.Join(top, name)
		files[diffHeader(name, false)] = filepath.Join(top, name)
	}
	file := ""               // the file whose diff the lines are
	var header []int         // the header lines that wait for their first change
	next := 0                // the line of file that the next added or unchanged line is
	oldLeft, newLeft := 0, 0 // the lines of the hunk still to come, of each side
	for _, t := range strings.Split(strings.TrimSuffix(text, "\n"), "\n") {
		inHunk := oldLeft > 0 || newLeft > 0
		if f, ok := files[t]; ok && !inHunk {
			for _, i := range header {
				lines[i].Line = 1 // a file without a change of lines
			}
			file, header = f, nil
		} else if file == "" || (!inHunk && strings.HasPrefix(t, "diff ")) {
			return nil, fmt.Errorf("git's diff has a line that begins no file it listed: %q", t)
		}
		l := Line{Text: t, File: file}
		m := hunkRE.FindStringSubmatch(t)
		switch {
		case strings.HasPrefix(t, `\`): // "\ No newline at end of file" belongs to the line before
			l.Line, l.Change = lines[len(lines)-1].Line, lines[len(lines)-1].Change
		case inHunk:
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
	return lines, nil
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
