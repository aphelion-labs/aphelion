package changes

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// changedLines returns the page's lines for every file that changed since
// commit, then for every new file that git does not track or ignore (changes
// requirement "The page shows committed, uncommitted and new files";
// design.md D 1). Each file is its own diff, so that every line's file comes
// from git's -z list of names; nil when nothing changed.
func changedLines(ctx context.Context, g *git, commit string) ([]Line, error) {
	out, err := g.run(ctx, append(append([]string{"diff"}, diffArgs...), "--name-only", "-z", commit, "--")...)
	if err != nil {
		return nil, err
	}
	var lines []Line
	seen := map[string]bool{} // an unmerged file can be named twice
	for _, name := range names(out) {
		if seen[name] {
			continue
		}
		seen[name] = true
		// :(literal): the name is only a name, also with * or a colon.
		text, err := g.run(ctx, append(append([]string{"diff"}, diffArgs...), commit, "--", ":(literal)"+name)...)
		if err != nil {
			return nil, err
		}
		lines = appendDiff(lines, filepath.Join(g.dir, name), text)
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
			lines = appendDiff(lines, file, "diff --git "+quoted("a/"+name)+" "+quoted("b/"+name)+
				"\nnew folder that is a git repository of its own, so its content is not shown\n")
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
		lines = appendDiff(lines, file, text)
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

// appendDiff adds the lines of text, git's diff of file, to lines, with the
// line of file that each stands for and its kind.
func appendDiff(lines []Line, file, text string) []Line {
	if text == "" {
		return lines
	}
	var header []int         // the header lines that wait for their first change
	next := 0                // the line of file that the next added or unchanged line is
	oldLeft, newLeft := 0, 0 // the lines of the hunk still to come, of each side
	for _, t := range strings.Split(strings.TrimSuffix(text, "\n"), "\n") {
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

// quoted is a name as git writes it in a diff header when it holds a
// character that git quotes there, a control character, `"` or `\`: in
// quotes, with escapes, so that it cannot start a line of the page. Go's
// escapes differ from git's for a few characters; both are only text.
func quoted(name string) string {
	if strings.ContainsFunc(name, func(r rune) bool { return r < ' ' || r == '"' || r == '\\' || r == '\x7f' }) {
		return strconv.Quote(name)
	}
	return name
}
