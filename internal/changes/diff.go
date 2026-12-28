package changes

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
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
	special, err := specialFiles(ctx, g)
	if err != nil {
		return nil, err
	}
	for _, name := range append(names(out), special...) {
		file := filepath.Join(g.dir, name)
		info, err := os.Lstat(file)
		if err != nil || (!info.Mode().IsRegular() && info.Mode()&os.ModeSymlink == 0) {
			// A pipe, a socket, a device or a repository of its own: git
			// would read a pipe until it ends, which may be never.
			lines = appendDiff(lines, file, "diff --git "+quoted("a/"+name)+" "+quoted("b/"+name)+
				"\nnew file that is not a regular file or a link, so its content is not read\n")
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

// specialFiles returns the names, as git writes them, of the files in the
// working tree that are not regular files, links or folders, such as pipes,
// and that git does not ignore. git lists no such file as new (tried with git
// 2.26, 2.36 and 2.53 on 2026-12-28), yet the page names them (changes
// requirement "The page shows committed, uncommitted and new files"), so
// this looks for them itself (findSpecial), then leaves out those that git
// ignores by a pattern for files, such as *.log.
func specialFiles(ctx context.Context, g *git) ([]string, error) {
	found, err := findSpecial(ctx, g)
	if err != nil || found == nil {
		return nil, err
	}
	out, err := g.runWith(ctx, nil, strings.Join(found, "\x00")+"\x00", "check-ignore", "-z", "--stdin")
	if err != nil && !exitedWith(err, 1) { // 1: none is ignored
		return nil, err
	}
	ignored := names(out)
	return slices.DeleteFunc(found, func(name string) bool { return slices.Contains(ignored, name) }), nil
}

// findSpecial returns the names of the files below the top folder that are
// not regular files, links or folders. It goes into no git directory, no
// folder that is a repository of its own, which git shows as one new name,
// and no folder that git ignores as a whole, such as node_modules, so that a
// large ignored folder costs no time: git names those with a / at the end
// in its list of ignored names, and goes into none of them itself.
func findSpecial(ctx context.Context, g *git) ([]string, error) {
	out, err := g.run(ctx, "ls-files", "--others", "--ignored", "--exclude-standard", "--directory", "-z")
	if err != nil {
		return nil, err
	}
	skip := map[string]bool{}
	for _, name := range names(out) {
		if strings.HasSuffix(name, "/") {
			skip[filepath.Join(g.dir, name)] = true
		}
	}
	var found []string
	err = filepath.WalkDir(g.dir, func(path string, d fs.DirEntry, err error) error {
		switch {
		case ctx.Err() != nil:
			return ctx.Err()
		case err != nil:
			return nil // a folder that cannot be read shows nothing, to git either
		case d.IsDir() && (d.Name() == ".git" || skip[path] || (path != g.dir && exists(filepath.Join(path, ".git")))):
			return fs.SkipDir
		case d.Type()&(fs.ModeNamedPipe|fs.ModeSocket|fs.ModeDevice|fs.ModeCharDevice|fs.ModeIrregular) != 0:
			rel, err := filepath.Rel(g.dir, path)
			if err != nil {
				return err
			}
			found = append(found, filepath.ToSlash(rel))
		}
		return nil
	})
	return found, err
}

// exists says whether anything is called path.
func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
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
// line of file that each stands for.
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
				l.Line, l.Change = next, true
				next++
				newLeft--
			case strings.HasPrefix(t, "-"):
				l.Line, l.Change = max(next, 1), true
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
			l.Line = max(next, 1)
			for _, i := range header {
				lines[i].Line = l.Line
			}
			header = nil
		default:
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
