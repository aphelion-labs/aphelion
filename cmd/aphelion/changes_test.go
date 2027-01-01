package main

// Tests of d, the page of a session's changes (issue #80, groups 4 and 5 of
// its tasks.md), each on tmux servers of its own with a real Neovim and a
// real git, or a stand-in for git where the test says so.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// noSystemGit keeps git of the test's window from the machine's own git
// configuration; HOME is the test's, so git reads no configuration of the
// user's either.
const noSystemGit = "GIT_CONFIG_NOSYSTEM=1"

// gitIn runs git with args in dir to set a test up, with the test's
// environment and a name for commits, and returns what it printed.
func gitIn(t *testing.T, e *windowEnv, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(e.environ(), noSystemGit,
		"GIT_AUTHOR_NAME=a", "GIT_AUTHOR_EMAIL=a@example.com", "GIT_COMMITTER_NAME=a", "GIT_COMMITTER_EMAIL=a@example.com")
	out, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			t.Fatalf("git %q: %v: %s", args, err, exit.Stderr)
		}
		t.Fatalf("git %q: %v", args, err)
	}
	return strings.TrimSpace(string(out))
}

// needGit skips the test without git on PATH, and fails it where CI is set.
func needGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		if os.Getenv("CI") != "" {
			t.Fatalf("this test of d needs git on PATH (%v)", err)
		}
		t.Skipf("skipped: this test of d needs git on PATH (%v)", err)
	}
}

// repo makes the git repository name below the test's folder on branch
// main, without a remote, writes files, name then content, commits them, and
// returns its folder.
func repo(t *testing.T, e *windowEnv, name string, files ...string) string {
	t.Helper()
	dir := e.folder(t, name)
	gitIn(t, e, dir, "init", "-q")
	gitIn(t, e, dir, "symbolic-ref", "HEAD", "refs/heads/main")
	writeFiles(t, dir, files...)
	gitIn(t, e, dir, "add", "-A")
	gitIn(t, e, dir, "commit", "-q", "--allow-empty", "-m", "c")
	return dir
}

// writeFiles writes each file of files below dir, name then content, with
// the folders it is in.
func writeFiles(t *testing.T, dir string, files ...string) {
	t.Helper()
	for i := 0; i+1 < len(files); i += 2 {
		p := filepath.Join(dir, files[i])
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(files[i+1]), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// lines are n lines, "line 1" to "line n".
func lines(n int) string {
	var b strings.Builder
	for i := 1; i <= n; i++ {
		b.WriteString("line " + strconv.Itoa(i) + "\n")
	}
	return b.String()
}

// nvimState is what a test sees of a Neovim: its tabs, the tab in front,
// the current buffer's name, type, lines, cursor's line, whether it holds
// unsaved edits and its shiftwidth, the global shiftwidth, and the windows
// of the first tab, each its buffer's name, whether that holds unsaved edits
// and its cursor's line.
type nvimState struct {
	Tabs     int        `json:"tabs"`
	Tab      int        `json:"tab"`
	Name     string     `json:"name"`
	Buftype  string     `json:"buftype"`
	Lines    []string   `json:"lines"`
	Line     int        `json:"line"`
	Modified int        `json:"modified"`
	SW       int        `json:"sw"`
	GlobalSW int        `json:"gsw"`
	First    [][]string `json:"first"`
}

// stateExpr is the Vim expression of nvimState. It names no file.
const stateExpr = `json_encode({'tabs': tabpagenr('$'), 'tab': tabpagenr(), ` +
	`'name': luaeval('vim.api.nvim_buf_get_name(0)'), 'buftype': &buftype, 'lines': getline(1, '$'), ` +
	`'line': line('.'), 'modified': &modified, 'sw': &l:shiftwidth, 'gsw': &g:shiftwidth, ` +
	`'first': map(gettabinfo(1)[0].windows, {_, w -> [luaeval('vim.api.nvim_buf_get_name(_A)', winbufnr(w)), ` +
	`string(getbufvar(winbufnr(w), '&modified')), string(line('.', w))]})})`

// stateText is nvimState as the Neovim on sock writes it, over a file:
// Neovim 0.7.0 cuts what --remote-expr prints to some 1,900 characters (tried
// on 2026-12-28).
func stateText(e *windowEnv, sock string) (string, error) {
	file := filepath.Join(e.base, "nvim-state")
	if out, err := nvimExpr(e, sock, "writefile(["+stateExpr+"], '"+file+"')"); err != nil || out != "0" {
		return out, fmt.Errorf("Neovim wrote no state: %q, %w", out, err)
	}
	b, err := os.ReadFile(file)
	return string(b), err
}

// stateOf returns the state of the Neovim on sock.
func stateOf(t *testing.T, e *windowEnv, sock string) nvimState {
	t.Helper()
	var s nvimState
	out, err := stateText(e, sock)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(out), &s); err != nil {
		t.Fatalf("the state of the Neovim on %s: %v", sock, err)
	}
	return s
}

// stateIs waits until the state of the Neovim on sock meets ok, and returns
// it.
func stateIs(t *testing.T, e *windowEnv, sock, what string, ok func(nvimState) bool) nvimState {
	t.Helper()
	var s nvimState
	waitUntil(t, what, func() (bool, string) {
		out, err := stateText(e, sock)
		s = nvimState{}
		if err != nil || json.Unmarshal([]byte(out), &s) != nil {
			return false, out
		}
		return ok(s), out
	})
	return s
}

// onPage says whether s is the page in a tab of its own, in front.
func onPage(s nvimState) bool { return s.Buftype == "nofile" && s.Tab > 1 }

// pageShows waits until the Neovim on sock shows the page with a line that
// is text, and returns its state.
func pageShows(t *testing.T, e *windowEnv, sock, text string) nvimState {
	t.Helper()
	return stateIs(t, e, sock, "the page shows "+text, func(s nvimState) bool { return onPage(s) && slices.Contains(s.Lines, text) })
}

// lineOf is the line, from 1, of the page s that is text, or 0.
func lineOf(s nvimState, text string) int { return slices.Index(s.Lines, text) + 1 }

// enterOn presses enter in the code on the page's line that is text.
func enterOn(t *testing.T, e *windowEnv, priv tmuxServer, sock string, s nvimState, text string) {
	t.Helper()
	n := lineOf(s, text)
	if n == 0 {
		t.Fatalf("the page has no line %q:\n%s", text, strings.Join(s.Lines, "\n"))
	}
	mustExpr(t, e, sock, "cursor("+strconv.Itoa(n)+", 1)")
	priv.run("send-keys", "-t", codePane, "Enter")
}

// pressD presses d in the list, with the focus there, as a user has it.
func pressD(priv tmuxServer) {
	priv.run("select-pane", "-t", listPane, ";", "send-keys", "-t", listPane, "d")
}

// d on a session whose code was never opened starts its Neovim in its
// folder beside the list with the focus and shows the page in a tab of its
// own; the page says what it compares with and who works there, shows no
// change that came after d until d again, which replaces it, with one page
// (changes requirements "d shows what changed in a session's folder",
// scenario "First d", "d again reads the changes again", "The page of
// several sessions' folder says so", scenario "One session", and "The
// page shows what git cannot compare with as it is"; task 4.1).
func TestDFirstAndAgain(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	needGit(t)
	e := newWindowEnv(t)
	e.tuiEnv = []string{noSystemGit}
	dir := repo(t, e, "a", "x.go", "one\n")
	writeFiles(t, dir, "x.go", "uno\n")
	serveHub(t, e, codeSession(t, "a", "session-a", dir))
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")

	sock := codeAfter(t, e, priv, func() { pressD(priv) })
	focusIs(t, priv, "1")
	if got := priv.format(codePane, "#{pane_current_path}"); got != dir {
		t.Errorf("the Neovim runs in %s, want %s", got, dir)
	}
	s := pageShows(t, e, sock, "+uno")
	if s.Tabs != 2 || s.Tab != 2 || s.Name != "aphelion://changes" || !slices.Contains(s.Lines, "-one") {
		t.Errorf("the page: %d tabs, in front %d, named %q:\n%s", s.Tabs, s.Tab, s.Name, strings.Join(s.Lines, "\n"))
	}
	if want := "This folder has no remote origin, so the page shows what is not committed, since HEAD"; s.Lines[0] != want {
		t.Errorf("the page's first line is %q, want %q", s.Lines[0], want)
	}
	if !slices.ContainsFunc(s.Lines, func(l string) bool { return strings.HasSuffix(l, ", where session-a works") }) {
		t.Errorf("the page does not name session-a:\n%s", strings.Join(s.Lines, "\n"))
	}

	writeFiles(t, dir, "x.go", "dos\n")
	typeKeys(user, "M-w")
	focusIs(t, priv, "0")
	waitUntil(t, "the list draws", priv.listShows("session-a"))
	if s := stateOf(t, e, sock); slices.Contains(s.Lines, "+dos") || !slices.Contains(s.Lines, "+uno") {
		t.Errorf("the page changed without d:\n%s", strings.Join(s.Lines, "\n"))
	}
	pressD(priv)
	s = pageShows(t, e, sock, "+dos")
	if s.Tabs != 2 || slices.Contains(s.Lines, "+uno") {
		t.Errorf("after d again: %d tabs:\n%s", s.Tabs, strings.Join(s.Lines, "\n"))
	}
	focusIs(t, priv, "1")
}

// With two splits, one of them a file with an unsaved edit, d shows the page
// in a tab of its own and leaves the splits, the edit and the cursor as they
// were; the page names the file with the edit and does not show it; ]c goes
// to a change; enter on a line of the file with the edit goes to its window
// and does not read it again, enter on a file that no window shows opens it
// in the window that had the focus last, and q closes the page and shows the
// first tab again (changes requirements "d shows what changed in a
// session's folder", scenario "Open files stay as they are", "The page says
// that unsaved edits are not on it", "The page's keys", "enter on the page
// opens the file at that line" and "enter on the page keeps open files as
// they are"; AC2, AC3, tasks 4.1 to 4.4).
func TestDKeepsOpenFiles(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	needGit(t)
	e := newWindowEnv(t)
	e.tuiEnv = []string{noSystemGit}
	dir := repo(t, e, "a", "hub.go", lines(20), "a.go", lines(3), "b.go", lines(50))
	writeFiles(t, dir, "hub.go", strings.Replace(lines(20), "line 3\n", "line three\n", 1),
		"b.go", strings.Replace(lines(50), "line 42\n", "line forty-two\n", 1))
	serveHub(t, e, codeSession(t, "a", "session-a", dir))
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	sock := openCode(t, e, priv)
	// a.go on the left, hub.go on the right with an unsaved edit on line 5
	// and the cursor on line 12, and then the focus on a.go.
	mustExpr(t, e, sock, "execute('edit hub.go') .. execute('vsplit a.go') .. execute('wincmd l') .. "+
		"setline(5, 'unsaved') .. cursor(12, 1) .. execute('wincmd h')")
	before := stateOf(t, e, sock).First
	typeKeys(user, "M-w")
	focusIs(t, priv, "0")

	pressD(priv)
	s := pageShows(t, e, sock, "+line three")
	if !slices.Equal(flat(s.First), flat(before)) {
		t.Errorf("the first tab was %q and is %q", before, s.First)
	}
	if !slices.Contains(s.Lines, "Edits that are not saved are not on this page: hub.go") || slices.Contains(s.Lines, "+unsaved") {
		t.Errorf("the page does not name hub.go as unsaved, or shows its edit:\n%s", strings.Join(s.Lines, "\n"))
	}
	if !slices.Contains(s.Lines, "]c next change · [c previous change · enter open the file at that line · q close this page") {
		t.Errorf("the page does not name its keys:\n%s", strings.Join(s.Lines, "\n"))
	}
	priv.run("send-keys", "-t", codePane, "]c")
	stateIs(t, e, sock, "]c on the first change", func(s nvimState) bool { return s.Line == lineOf(s, "-line 42") })

	enterOn(t, e, priv, sock, s, "+line three")
	s = stateIs(t, e, sock, "hub.go at line 3", func(s nvimState) bool { return strings.HasSuffix(s.Name, "/hub.go") && s.Line == 3 })
	if s.Tab != 1 || s.Modified != 1 || !slices.Contains(s.Lines, "unsaved") || len(s.First) != 2 {
		t.Errorf("enter on hub.go: tab %d, modified %d, %d windows:\n%s", s.Tab, s.Modified, len(s.First), strings.Join(s.Lines, "\n"))
	}
	mustExpr(t, e, sock, "execute('wincmd h') .. execute('tabnext 2')") // the focus was on a.go last
	s = stateIs(t, e, sock, "the page again", onPage)
	enterOn(t, e, priv, sock, s, "+line forty-two")
	s = stateIs(t, e, sock, "b.go at line 42", func(s nvimState) bool { return strings.HasSuffix(s.Name, "/b.go") && s.Line == 42 })
	if s.Tab != 1 || s.Tabs != 2 || len(s.First) != 2 || !strings.HasSuffix(s.First[0][0], "/b.go") || !strings.HasSuffix(s.First[1][0], "/hub.go") {
		t.Errorf("enter on b.go: tab %d of %d, first tab %q", s.Tab, s.Tabs, s.First)
	}

	mustExpr(t, e, sock, "execute('tabnext 2')")
	stateIs(t, e, sock, "the page again", onPage)
	priv.run("send-keys", "-t", codePane, "q")
	s = stateIs(t, e, sock, "the page closed", func(s nvimState) bool { return s.Tabs == 1 })
	if !strings.HasSuffix(s.Name, "/b.go") || s.First[1][1] != "1" {
		t.Errorf("after q: %q in front, first tab %q", s.Name, s.First)
	}
}

// flat is the windows of a tab, each its name, modified and line, one after
// another.
func flat(wins [][]string) []string { return slices.Concat(wins...) }

// d works on the row of open code that the hub no longer lists, in that
// code's Neovim, and the page of a folder in which two sessions work names
// both (changes requirements "d works on every row with a folder", scenario
// "A row of open code", and "The page of several sessions' folder says so",
// scenario "Two sessions in one folder"; task 4.4).
func TestDOnOpenCodeOfASharedFolder(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	needGit(t)
	e := newWindowEnv(t)
	e.tuiEnv = []string{noSystemGit}
	dir := repo(t, e, "app", "x.go", "one\n", filepath.Join("sub", "y.go"), "y\n")
	writeFiles(t, dir, "x.go", "uno\n")
	a, b := codeSession(t, "a", "session-a", dir), codeSession(t, "b", "session-b", filepath.Join(dir, "sub"))
	h := serveHub(t, e, a, b)
	_, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	sock := openCode(t, e, priv)
	nvim := priv.format(codePane, "#{pane_pid}")
	publish(t, h, b)
	rowReads(t, priv, "session-a", "code open")
	priv.run("send-keys", "-t", listPane, "j") // session-a's row stands last
	waitUntil(t, "session-a selected", func() (bool, string) { return showsWrapped(priv, "The daemon no longer lists this session.") })

	pressD(priv)
	s := pageShows(t, e, sock, "+uno")
	if got := priv.format(codePane, "#{pane_pid}"); got != nvim {
		t.Errorf("the page is in Neovim %s, want session-a's %s", got, nvim)
	}
	if !slices.ContainsFunc(s.Lines, func(l string) bool { return strings.HasSuffix(l, ", where session-a and session-b work") }) {
		t.Errorf("the page does not name both sessions:\n%s", strings.Join(s.Lines, "\n"))
	}
}

// Names that are commands elsewhere are shown as they are called, and enter
// opens each of them; a modeline on the page changes no option; a name with
// a newline starts no line of the page; and nothing makes /tmp/aphelion-pwned
// (changes requirement "File names and contents are only text to Neovim";
// AC5, task 4.5).
func TestDNamesAreOnlyText(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	needGit(t)
	e := newWindowEnv(t)
	e.tuiEnv = []string{noSystemGit}
	if _, err := os.Lstat(pwned); err == nil {
		t.Fatalf("%s exists before the test; remove it", pwned)
	}
	names := []string{
		"a|!touch " + pwned, "`touch " + pwned + "`", "$(touch " + pwned + ")",
		"x'); os.execute('touch " + pwned + "') --", "%", "#",
	}
	dir := repo(t, e, "a", "m.txt", "x\n")
	files := []string{"m.txt", "vim: set shiftwidth=1 :\n", "new\nline", "after the newline\n"}
	for _, n := range names {
		files = append(files, n, "text\n")
	}
	writeFiles(t, dir, files...)
	serveHub(t, e, codeSession(t, "a", "session-a", dir))
	_, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")

	sock := codeAfter(t, e, priv, func() { pressD(priv) })
	s := pageShows(t, e, sock, "+vim: set shiftwidth=1 :")
	if s.SW != s.GlobalSW || s.SW == 1 {
		t.Errorf("the page's shiftwidth is %d, the global one %d", s.SW, s.GlobalSW)
	}
	if !slices.Contains(s.Lines, "+after the newline") || slices.Contains(s.Lines, "line") ||
		!slices.ContainsFunc(s.Lines, func(l string) bool { return strings.Contains(l, `new\nline`) }) {
		t.Errorf("the name with a newline starts a line of the page:\n%s", strings.Join(s.Lines, "\n"))
	}
	for _, n := range names {
		header := "diff --git a/" + n + " b/" + n
		enterOn(t, e, priv, sock, s, header)
		opened := stateIs(t, e, sock, "enter opens "+n, func(s nvimState) bool { return s.Name == filepath.Join(dir, n) })
		if opened.SW == 1 {
			t.Errorf("%s has shiftwidth 1", n)
		}
		mustExpr(t, e, sock, "execute('tabnext 2')")
		s = stateIs(t, e, sock, "the page again", onPage)
	}
	if _, err := os.Lstat(pwned); err == nil {
		t.Errorf("%s exists", pwned)
	}
}

// A user who types in the code, goes to the list with alt-w and presses d
// gets a page whose keys work, and q brings back their text (changes
// requirement "The page opens in normal mode").
func TestDFromInsertMode(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	needGit(t)
	e := newWindowEnv(t)
	e.tuiEnv = []string{noSystemGit}
	dir := repo(t, e, "a", "x.go", "one\n")
	writeFiles(t, dir, "x.go", "uno\n")
	serveHub(t, e, codeSession(t, "a", "session-a", dir))
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	sock := openCode(t, e, priv)
	keysMapped(t, e, sock)
	typeKeys(user, "i", "typed")
	waitUntil(t, "insert mode", func() (bool, string) {
		out, err := nvimExpr(e, sock, "mode() . getline(1)")
		return err == nil && out == "ityped", out
	})
	typeKeys(user, "M-w")
	focusIs(t, priv, "0")
	typeKeys(user, "d")
	pageShows(t, e, sock, "+uno")
	focusIs(t, priv, "1")
	typeKeys(user, "q")
	s := stateIs(t, e, sock, "the page closed", func(s nvimState) bool { return s.Tabs == 1 })
	if mode := mustExpr(t, e, sock, "mode()"); mode != "n" || !slices.Equal(s.Lines, []string{"typed"}) || s.Modified != 1 {
		t.Errorf("after q: mode %q, lines %q, modified %d", mode, s.Lines, s.Modified)
	}
}

// The page's lines are on the screen in the colours of the user's scheme,
// from the first cell of the row to its last, in a Neovim whose
// configuration switched :syntax off, and nothing for a file type runs on
// the page (changes requirement "The page tells its lines apart by the
// user's colours").
func TestPageColoursOnTheScreen(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	needGit(t)
	e := newWindowEnv(t)
	e.tuiEnv = []string{noSystemGit}
	e.nvimInit = `vim.cmd("syntax off")
vim.o.termguicolors = true
vim.cmd("hi DiffAdd guibg=#010203 | hi DiffDelete guibg=#040506 | hi Folded guibg=#070809 | hi Title guibg=#0a0b0c")
vim.g.filetypes = 0
vim.api.nvim_create_autocmd({ "FileType", "Syntax" }, { callback = function() vim.g.filetypes = vim.g.filetypes + 1 end })
`
	dir := repo(t, e, "a", "x.txt", "one\ntwo\n")
	writeFiles(t, dir, "x.txt", "uno\ntwo\n")
	serveHub(t, e, codeSession(t, "a", "session-a", dir))
	_, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	sock := codeAfter(t, e, priv, func() { pressD(priv) })
	pageShows(t, e, sock, "+uno")
	width, err := strconv.Atoi(priv.format(codePane, "#{pane_width}"))
	if err != nil {
		t.Fatal(err)
	}
	colours := map[string]string{
		"+uno": "48;2;1;2;3", "-one": "48;2;4;5;6", "@@ -1,2 +1,2 @@": "48;2;7;8;9", "diff --git a/x.txt": "48;2;10;11;12", " two": "",
	}
	for text, colour := range colours {
		waitUntil(t, "the row of "+text+" in "+colour, func() (bool, string) {
			out := priv.run("capture-pane", "-p", "-e", "-N", "-t", codePane)
			for row := range strings.SplitSeq(out, "\n") {
				if strings.HasPrefix(sgr.ReplaceAllString(row, ""), text) {
					if colour != "" {
						return paintedCells(row) >= width && strings.Contains(row, colour), row
					}
					for _, c := range colours { // an unchanged line has none of them
						if c != "" && strings.Contains(row, c) {
							return false, row
						}
					}
					return true, row
				}
			}
			return false, out
		})
	}
	if n := mustExpr(t, e, sock, "g:filetypes"); n != "0" {
		t.Errorf("%s autocommands for a file type or a syntax ran on the page", n)
	}
}

// fileStates are the content and modification time of every file below dir,
// and the modification time of every folder, by path.
func fileStates(t *testing.T, dir string) map[string]fileState {
	t.Helper()
	states := map[string]fileState{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		fi, err := d.Info()
		if err != nil {
			return err
		}
		st := fileState{mtime: fi.ModTime()}
		if d.Type().IsRegular() {
			if st.content, err = os.ReadFile(p); err != nil {
				return err
			}
		}
		states[p] = st
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return states
}

// d and then q on the page write no file of the folder or its git
// directory, its index included, and change no modification time (changes
// requirement "Reading the changes writes nothing", scenario "Nothing
// written"; task 3.5).
func TestDWritesNothing(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	needGit(t)
	e := newWindowEnv(t)
	e.tuiEnv = []string{noSystemGit}
	dir := repo(t, e, "a", "x.go", "one\n", "y.go", "y\n")
	writeFiles(t, dir, "x.go", "uno\n", "new.go", "new\n")
	gitIn(t, e, dir, "add", "y.go") // the index records y.go's time
	// A file whose time changed but not its content: git diff would write
	// the index for it (draft ADR 0060).
	if err := os.Chtimes(filepath.Join(dir, "y.go"), time.Now(), time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	serveHub(t, e, codeSession(t, "a", "session-a", dir))
	_, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	before := fileStates(t, dir)

	sock := codeAfter(t, e, priv, func() { pressD(priv) })
	pageShows(t, e, sock, "+uno")
	priv.run("send-keys", "-t", codePane, "q")
	stateIs(t, e, sock, "the page closed", func(s nvimState) bool { return s.Tabs == 1 })

	after := fileStates(t, dir)
	for p, b := range before {
		if a, ok := after[p]; !ok || !slices.Equal(a.content, b.content) || !a.mtime.Equal(b.mtime) {
			t.Errorf("%s changed", p)
		}
	}
	for p := range after {
		if _, ok := before[p]; !ok {
			t.Errorf("%s is new", p)
		}
	}
}

// standInGit puts a program named git first on PATH that runs script, a
// shell script, after it noted its process id in the file it returns.
func standInGit(t *testing.T, e *windowEnv, script string) string {
	t.Helper()
	pids := filepath.Join(e.base, "git-pids")
	e.write(t, filepath.Join("bin", "git"), "#!/bin/sh\necho $$ >> '"+pids+"'\n"+script+"\n", 0o700)
	return pids
}

// gitPids are the processes of the stand-in git so far.
func gitPids(t *testing.T, file string) []string {
	t.Helper()
	b, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Fields(string(b))
}

// reading is what the list says while it reads the changes of session name.
func reading(name string) string { return "Reading the changes of " + name + "…" }

// With a git that never ends and has a child, which holds its output open,
// the list says that it reads, selects the next session, opens its code and
// comes back with ctrl-h; d again ends that git and starts another, and
// quitting ends every git that d started, and its child (changes requirement
// "A slow git leaves the window usable"; OD 6, task 5.2; review of #141).
func TestDWithSlowGit(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	children := filepath.Join(e.base, "git-children")
	pids := standInGit(t, e, "tail -f /dev/null &\necho $! >> '"+children+"'\nwait")
	serveHub(t, e, codeSession(t, "a", "session-a", e.folder(t, "a")), codeSession(t, "b", "session-b", e.folder(t, "b")))
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
	keepDeadPanes(user)

	pressD(priv)
	lastLineSays(t, priv, reading("session-a"))
	waitUntil(t, "a git runs", func() (bool, string) { n := gitPids(t, pids); return len(n) == 1, strings.Join(n, " ") })
	pressD(priv)
	waitUntil(t, "a second git runs", func() (bool, string) { n := gitPids(t, pids); return len(n) == 2, strings.Join(n, " ") })
	gone(t, gitPids(t, pids)[0])

	priv.run("send-keys", "-t", listPane, "j")
	waitUntil(t, "session-b selected", func() (bool, string) { return showsWrapped(priv, "session-b") })
	sock := codeAfter(t, e, priv, func() { priv.run("send-keys", "-t", listPane, "Enter") })
	titleReads(t, user, "session-b")
	keysMapped(t, e, sock)
	typeKeys(user, "C-h")
	focusIs(t, priv, "0")
	lastLineSays(t, priv, reading("session-a"))

	asks(t, priv)
	priv.run("send-keys", "-t", listPane, "y")
	tuiExits(t, user)
	for _, pid := range append(gitPids(t, pids), gitPids(t, children)...) {
		gone(t, pid)
	}
}

// A page that comes back while the user answers the folder question, or is in
// another session's code, takes no focus and no key: what is typed goes on
// where the user is, the list says that the changes are read, and d shows
// them (changes requirement "The page never takes the focus from where the
// user is"; review of #141).
func TestALatePageKeepsTheFocus(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	needGit(t)
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	e := newWindowEnv(t)
	e.write(t, filepath.Join("bin", "claude"), "#!/bin/sh\n", 0o700) // for the folder question; never started
	e.tuiEnv = []string{noSystemGit}
	dir := repo(t, e, "a", "x.go", "one\n")
	writeFiles(t, dir, "x.go", "uno\n")
	// A git that waits until the test lets it go, and says when the last
	// command of d has ended.
	hold, last := filepath.Join(e.base, "git-hold"), filepath.Join(e.base, "git-last")
	standInGit(t, e, "while [ -e '"+hold+"' ]; do sleep 0.01; done\n'"+git+"' \"$@\"\ncode=$?\n"+
		"case \"$*\" in *ls-files*) touch '"+last+"' ;; esac\nexit $code")
	slowly := func(user func()) {
		t.Helper()
		_ = os.Remove(last)
		writeFiles(t, e.base, "git-hold", "")
		user()
		if err := os.Remove(hold); err != nil {
			t.Fatal(err)
		}
		waitUntil(t, "git has read the changes", func() (bool, string) { _, err := os.Stat(last); return err == nil, "it reads" })
	}
	serveHub(t, e, codeSession(t, "a", "session-a", dir), codeSession(t, "b", "session-b", e.folder(t, "b")))
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")

	slowly(func() {
		pressD(priv)
		lastLineSays(t, priv, reading("session-a"))
		typeKeys(user, "a")
		folderQuestion(t, priv)
		typeKeys(user, "C-u", "~/ne")
	})
	for _, typed := range []struct{ keys, reads string }{{"w", "~/new"}, {"dd", "~/newdd"}} {
		typeKeys(user, typed.keys)
		lastLineSays(t, priv, typed.reads)
	}
	focusIs(t, priv, "0")
	if n := neovims(priv); n != 0 {
		t.Errorf("%d Neovims started behind the question", n)
	}
	typeKeys(user, "Escape")
	read := "The changes of session-a are read: d shows them."
	lastLineSays(t, priv, read)
	sock := codeAfter(t, e, priv, func() { typeKeys(user, "d") })
	pageShows(t, e, sock, "+uno")
	focusIs(t, priv, "1")

	typeKeys(user, "M-w")
	focusIs(t, priv, "0")
	slowly(func() {
		typeKeys(user, "d")
		lastLineSays(t, priv, reading("session-a"))
		typeKeys(user, "j", "Enter")
		titleReads(t, user, "session-b")
		focusIs(t, priv, "1")
	})
	lastLineSays(t, priv, read)
	focusIs(t, priv, "1")
	titleReads(t, user, "session-b")
	typeKeys(user, "M-w")
	focusIs(t, priv, "0")
	typeKeys(user, "k", "d")
	titleReads(t, user, "session-a")
	focusIs(t, priv, "1")
}

// says waits until the list's pane says text.
func says(t *testing.T, priv tmuxServer, text string) {
	t.Helper()
	lastLineSays(t, priv, text)
}

// Without a page d says why in the list's pane, starts no Neovim and opens
// no page: in a folder without git, in one without changes, for a session
// of another machine; and a page that is open closes when nothing changed
// any more (changes requirements "d says why it shows no page" and "No page
// shows changes that are gone"; OD 7, task 5.3).
func TestDSaysWhy(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	needGit(t)
	e := newWindowEnv(t)
	e.tuiEnv = []string{noSystemGit}
	plain := e.folder(t, "plain")
	clean := repo(t, e, "clean", "x.go", "x\n")
	other := codeSession(t, "c", "session-c", plain)
	other.Machine = "laptop-b"
	h := serveHub(t, e, codeSession(t, "a", "session-a", plain), codeSession(t, "b", "session-b", clean), other)
	_, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")

	for _, c := range []struct {
		down int
		says string
	}{
		{0, "session-a: the folder " + plain + " has no git, and d needs it"},
		{1, "session-b: Nothing changed since HEAD. This folder has no remote origin"},
		{1, "session-c runs on laptop-b, so its folder is not on this machine."},
	} {
		for range c.down {
			priv.run("send-keys", "-t", listPane, "j")
		}
		pressD(priv)
		says(t, priv, c.says)
		if n := neovims(priv); n != 0 {
			t.Errorf("after d %d Neovims run", n)
		}
	}

	changed := repo(t, e, "changed", "x.go", "x\n")
	writeFiles(t, changed, "x.go", "y\n")
	publish(t, h, codeSession(t, "d", "session-d", changed))
	waitUntil(t, "the list shows session-d", priv.listShows("session-d"))
	sock := codeAfter(t, e, priv, func() { pressD(priv) })
	pageShows(t, e, sock, "+y")
	gitIn(t, e, changed, "commit", "-q", "-am", "y")
	pressD(priv)
	says(t, priv, "session-d: Nothing changed since HEAD.")
	stateIs(t, e, sock, "the page closed", func(s nvimState) bool { return s.Tabs == 1 && s.Buftype == "" })
}

// onlyWindowPrograms makes PATH a folder with only tmux, nvim and the
// programs the test itself runs in the window, so no git.
func onlyWindowPrograms(t *testing.T, e *windowEnv) {
	t.Helper()
	only := e.folder(t, "only")
	for _, p := range []string{"tmux", "nvim", "sh", "env", "cat"} {
		path, err := exec.LookPath(p)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(path, filepath.Join(only, p)); err != nil {
			t.Fatal(err)
		}
	}
	e.path = only
}

// Without git on PATH, with a git older than draft ADR 0060 says and with a
// git that fails with an escape character in its message, the window opens,
// a session's code opens, and d says why there is no page, git's message
// cleaned (changes requirements "The window needs git only for d" and "No
// page shows changes that are gone", scenario "git fails"; ADR 0033, task
// 5.4).
func TestDWithoutGit(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	for _, c := range []struct {
		name  string
		setup func(t *testing.T, e *windowEnv)
		says  string
	}{
		{"no git on PATH", onlyWindowPrograms, "session-a: d needs git, which is not on PATH"},
		{"an old git", func(t *testing.T, e *windowEnv) {
			standInGit(t, e, `[ "$1" = version ] && echo 'git version 2.25.5'`)
		}, `session-a: d needs git 2.26.0 or newer, and found "git version 2.25.5"`},
		{"git fails", func(t *testing.T, e *windowEnv) {
			standInGit(t, e, `if [ "$1" = version ]; then echo 'git version 2.53.0'; else printf 'fatal: \033[31mbroken\n' >&2; exit 128; fi`)
		}, "session-a: fatal: \ufffd[31mbroken"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			e := newWindowEnv(t)
			c.setup(t, e)
			serveHub(t, e, codeSession(t, "a", "session-a", e.folder(t, "a")))
			_, priv := openWindow(t, e, tmux, termWidth, termHeight, "session-a")
			sock := openCode(t, e, priv)
			priv.run("select-pane", "-t", listPane)
			pressD(priv)
			says(t, priv, c.says)
			if s := stateOf(t, e, sock); s.Tabs != 1 {
				t.Errorf("d opened a page: %d tabs", s.Tabs)
			}
		})
	}
}
