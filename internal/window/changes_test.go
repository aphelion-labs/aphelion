package window

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// MessagePack of every size the window writes reads back the same.
func TestMessagePackRoundTrip(t *testing.T) {
	long := strings.Repeat("x", 1<<16+1)
	many := make([]int, 1<<16+1)
	for i := range many {
		many[i] = i - 3
	}
	for _, v := range []any{
		nil, true, false, 0, 127, 128, -1, -33, 1 << 40,
		"", "a", strings.Repeat("y", 31), strings.Repeat("y", 32), long, "\x00\n\x1b",
		[]string{},
		[]string{"a", "b"},
		many,
		[]any{"a", 1, []any{nil, true}},
	} {
		var buf bytes.Buffer
		w := bufio.NewWriter(&buf)
		if err := encode(w, v); err != nil {
			t.Fatal(err)
		}
		_ = w.Flush()
		got, err := decode(bufio.NewReader(&buf))
		if err != nil {
			t.Fatalf("decode %T: %v", v, err)
		}
		if want := plainValue(v); !reflect.DeepEqual(got, want) {
			t.Errorf("round trip of %.40v gave %.40v", v, got)
		}
	}
}

// plainValue is v as decode gives it back.
func plainValue(v any) any {
	switch v := v.(type) {
	case int:
		return int64(v)
	case []string:
		out := []any{}
		for _, s := range v {
			out = append(out, s)
		}
		return out
	case []int:
		out := []any{}
		for _, n := range v {
			out = append(out, int64(n))
		}
		return out
	case []any:
		out := []any{}
		for _, e := range v {
			out = append(out, plainValue(e))
		}
		return out
	}
	return v
}

// pageNvim starts a Neovim without a terminal, as the window starts one,
// with aphelion's Lua, in dir, and returns its socket once it answers. Its
// commands name a tmux server that does not run.
func pageNvim(t *testing.T, dir string, args ...string) string {
	t.Helper()
	needNvim(t)
	run, err := os.MkdirTemp("", "aphw")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(run) })
	sock := filepath.Join(run, "nvim.sock")
	cmd := exec.Command("nvim", append([]string{"--headless", "--clean", "--listen", sock, "--cmd", New(run).editorCmd("%1")}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "HOME="+run, "XDG_STATE_HOME="+run, "XDG_RUNTIME_DIR="+run, "NVIM_LOG_FILE="+os.DevNull)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	for {
		if v, err := callLua(t.Context(), sock, "return vim.v.vim_did_enter"); err == nil && v == int64(1) {
			return sock
		}
		select {
		case <-t.Context().Done():
			t.Fatal("Neovim did not answer")
		case <-time.After(10 * time.Millisecond):
		}
	}
}

// lua runs code with args in the Neovim on sock and returns its result.
func lua(t *testing.T, sock, code string, args ...any) any {
	t.Helper()
	v, err := callLua(t.Context(), sock, code, args...)
	if err != nil {
		t.Fatalf("%s: %v", code, err)
	}
	return v
}

// typeKeys types keys, in Neovim's notation, in normal mode, as a user does.
func typeKeys(t *testing.T, sock, keys string) {
	t.Helper()
	lua(t, sock, `vim.api.nvim_feedkeys(vim.api.nvim_replace_termcodes(..., true, false, true), "xt", false)`, keys)
}

// state is what a test sees of a Neovim: its tabs, each with its windows,
// each with its buffer's name, whether it holds unsaved edits and its
// cursor's line; the tab in front, from 1; the current buffer's lines and
// options; and the last message.
type state struct {
	Tabs []([]struct {
		Name     string `json:"name"`
		Modified bool   `json:"modified"`
		Line     int    `json:"line"`
	}) `json:"tabs"`
	Tab       int      `json:"tab"`
	Name      string   `json:"name"`
	Lines     []string `json:"lines"`
	Line      int      `json:"line"`
	Buftype   string   `json:"buftype"`
	Swapfile  bool     `json:"swapfile"`
	Modeline  bool     `json:"modeline"`
	Modify    bool     `json:"modifiable"`
	Shiftw    int      `json:"shiftwidth"`
	Message   string   `json:"message"`
	Buffers   int      `json:"buffers"`
	Listed    []string `json:"listed"`
	Insert    bool     `json:"insert"`
	PageBufs  int      `json:"pages"`
	MapsQ     string   `json:"mapq"`
	TextOfBuf string   `json:"text"`
}

const stateLua = `
local tabs = {}
for _, tab in ipairs(vim.api.nvim_list_tabpages()) do
  local wins = {}
  for _, w in ipairs(vim.api.nvim_tabpage_list_wins(tab)) do
    local b = vim.api.nvim_win_get_buf(w)
    table.insert(wins, { name = vim.api.nvim_buf_get_name(b), modified = vim.bo[b].modified, line = vim.api.nvim_win_get_cursor(w)[1] })
  end
  table.insert(tabs, wins)
end
local listed, pages = {}, 0
for _, b in ipairs(vim.api.nvim_list_bufs()) do
  if vim.bo[b].buflisted then table.insert(listed, vim.api.nvim_buf_get_name(b)) end
  if vim.bo[b].buftype == "nofile" and vim.api.nvim_buf_is_loaded(b) then pages = pages + 1 end
end
local b = vim.api.nvim_get_current_buf()
local msg = vim.fn.execute("messages")
return vim.fn.json_encode({
  tabs = tabs, tab = vim.fn.tabpagenr(), name = vim.api.nvim_buf_get_name(b),
  lines = vim.api.nvim_buf_get_lines(b, 0, -1, false), line = vim.api.nvim_win_get_cursor(0)[1],
  buftype = vim.bo[b].buftype, swapfile = vim.bo[b].swapfile, modeline = vim.bo[b].modeline,
  modifiable = vim.bo[b].modifiable, shiftwidth = vim.bo[b].shiftwidth,
  message = vim.v.statusmsg ~= "" and vim.v.statusmsg or msg, buffers = #vim.api.nvim_list_bufs(), listed = listed,
  insert = vim.api.nvim_get_mode().mode ~= "n", pages = pages, mapq = vim.fn.maparg("q", "n"),
  text = table.concat(vim.api.nvim_buf_get_lines(b, 0, -1, false), "\n"),
})`

// look returns the state of the Neovim on sock.
func look(t *testing.T, sock string) state {
	t.Helper()
	var s state
	out, _ := lua(t, sock, stateLua).(string)
	if err := json.Unmarshal([]byte(out), &s); err != nil {
		t.Fatalf("state %q: %v", out, err)
	}
	return s
}

// testPage is a page of two files: a.go with two changes and b.go, new,
// with one, and a deleted gone.go.
func testPage(dir string) Page {
	a, b, gone := filepath.Join(dir, "a.go"), filepath.Join(dir, "b.go"), filepath.Join(dir, "gone.go")
	return Page{
		Head: []string{"The changes since main left origin/main at 1a2b3c4, committed or not", "The changes in ~/app, where A works"},
		Lines: []string{
			"diff --git a/a.go b/a.go", "--- a/a.go", "+++ b/a.go", "@@ -1,3 +1,3 @@", "-one", "+uno", " two",
			"@@ -10,2 +10,3 @@", " ten", "+eleven", "+twelve",
			"diff --git a/b.go b/b.go", "new file mode 100644", "--- /dev/null", "+++ b/b.go", "@@ -0,0 +1 @@", "+bee",
			"diff --git a/gone.go b/gone.go", "deleted file mode 100644", "--- a/gone.go", "+++ /dev/null", "@@ -1 +0,0 @@", "-gone",
		},
		Files: []string{a, a, a, a, a, a, a, a, a, a, a, b, b, b, b, b, b, gone, gone, gone, gone, gone, gone},
		Rows:  []int{1, 1, 1, 1, 1, 1, 2, 10, 10, 11, 12, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1},
		Kinds: []string{
			"file", "file", "file", "place", "removed", "added", "", "place", "", "added", "added",
			"file", "file", "file", "file", "place", "added", "file", "file", "file", "file", "place", "removed",
		},
		// Starts: -one, +eleven, +bee and -gone.
		Starts: []int{5, 10, 17, 23},
	}
}

// coloursLua returns, for each line of the page, the group that aphelion
// draws it in and whether over the whole row, "" for none.
const coloursLua = `
local ns = vim.api.nvim_get_namespaces().aphelion_changes
local out = {}
for i = 1, vim.api.nvim_buf_line_count(0) do out[i] = "" end
for _, m in ipairs(vim.api.nvim_buf_get_extmarks(0, ns, 0, -1, { details = true })) do
  local d = m[4]
  local whole = m[3] == 0 and d.end_row == m[2] + 1 and d.end_col == 0 and d.hl_eol
  out[m[2] + 1] = out[m[2] + 1] .. d.hl_group .. (whole and "" or " not over the whole row")
end
return out`

// The page draws added lines, removed lines, places and headings in groups
// of the user's colour scheme over the whole row, and nothing else, also
// without :syntax and with no file type, and d again draws only what the
// new page has (changes requirement "The page tells its lines apart by the
// user's colours").
func TestPageColours(t *testing.T) {
	dir := t.TempDir()
	files(t, dir)
	sock := pageNvim(t, dir, "--cmd", "syntax off", "hub.go")
	p := testPage(dir)
	groups := map[string]string{"added": "DiffAdd", "removed": "DiffDelete", "place": "Folded", "file": "Title", "": ""}
	check := func() {
		t.Helper()
		show(t, sock, p)
		s := look(t, sock)
		head := len(s.Lines) - len(p.Lines)
		got := lua(t, sock, coloursLua).([]any)
		for i, l := range s.Lines {
			want := ""
			if i >= head {
				want = groups[p.Kinds[i-head]]
			}
			if got[i] != want {
				t.Errorf("the page's line %q is drawn in %q, want %q", l, got[i], want)
			}
		}
	}
	check()
	if out := lua(t, sock, `return vim.bo.filetype .. vim.bo.syntax`); out != "" {
		t.Errorf("the page has the file type or syntax %q", out)
	}
	p.Lines, p.Files, p.Rows, p.Kinds, p.Starts = p.Lines[11:17], p.Files[11:17], p.Rows[11:17], p.Kinds[11:17], []int{6}
	check()
}

// pageName is the page's name (scenario "The name").
const pageName = "aphelion://changes"

// The page has a name that no file has: Neovim neither reads nor writes a
// file by it, also when one is there, and does not keep it among the files
// that were open (changes requirement "The page has a name of its own").
func TestPageName(t *testing.T) {
	dir := t.TempDir()
	files(t, dir)
	if err := os.MkdirAll(filepath.Join(dir, "aphelion:"), 0o700); err != nil {
		t.Fatal(err)
	}
	named := filepath.Join(dir, "aphelion:", "changes")
	if err := os.WriteFile(named, []byte("on the disk\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	shada := filepath.Join(dir, "shada")
	sock := pageNvim(t, dir, "-i", shada, "hub.go")
	show(t, sock, testPage(dir))
	s := look(t, sock)
	if s.Name != pageName || strings.Contains(s.TextOfBuf, "on the disk") {
		t.Errorf("the page is called %q, want %q:\n%s", s.Name, pageName, s.TextOfBuf)
	}
	typeKeys(t, sock, ":silent! write<CR>:silent! write!<CR>")
	if b, err := os.ReadFile(named); err != nil || string(b) != "on the disk\n" {
		t.Errorf("%s now holds %q (%v)", named, b, err)
	}
	if slices.Contains(s.Listed, pageName) {
		t.Errorf("the page is among the listed buffers: %q", s.Listed)
	}
	for range 2 { // the name is free again after q
		typeKeys(t, sock, "q")
		show(t, sock, testPage(dir))
	}
	typeKeys(t, sock, "Gix<Esc>]c")                     // a jump, and a change that the page refuses
	_, _ = callLua(t.Context(), sock, `vim.cmd("qa!")`) // Neovim ends before it answers
	var b []byte
	for len(b) == 0 { // written whole under another name, then renamed
		if t.Context().Err() != nil {
			t.Fatal("Neovim wrote no record of files")
		}
		time.Sleep(10 * time.Millisecond)
		b, _ = os.ReadFile(shada)
	}
	if !strings.Contains(string(b), "hub.go") || strings.Contains(string(b), pageName) {
		t.Errorf("Neovim's record of files does not hold hub.go, or holds the page:\n%q", b)
	}
}

// files writes a.go of twelve lines and b.go in dir.
func files(t *testing.T, dir string) {
	t.Helper()
	var twelve []string
	for i := range 12 {
		twelve = append(twelve, "line "+string(rune('a'+i)))
	}
	for name, text := range map[string]string{"a.go": strings.Join(twelve, "\n") + "\n", "b.go": "bee\n", "hub.go": strings.Repeat("hub\n", 20)} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// show sends p as the window does to the Neovim on sock, which has recorded
// its process.
func show(t *testing.T, sock string, p Page) {
	t.Helper()
	if err := New("/nosuchfolder").ShowChanges(t.Context(), Editor{Socket: sock, Pid: 1}, p); err != nil {
		t.Fatal(err)
	}
}

// The page opens in a tab of its own with the focus, as a buffer with no
// file, no swap file and no modeline that cannot be changed, and the tabs,
// splits, cursors and unsaved edits of the Neovim stay as they were; d again
// replaces the page's lines, with no second page (changes requirements "d
// shows what changed in a session's folder", scenario "Open files stay as
// they are", "d again reads the changes again" and "Reading the changes
// writes nothing"; AC3).
func TestPageInATabOfItsOwn(t *testing.T) {
	dir := t.TempDir()
	files(t, dir)
	sock := pageNvim(t, dir, "hub.go")
	typeKeys(t, sock, ":vsplit a.go<CR><C-w>l12GAedit<Esc>")
	before := look(t, sock)
	p := testPage(dir)
	show(t, sock, p)
	s := look(t, sock)
	if len(s.Tabs) != 2 || s.Tab != 2 || len(s.Tabs[1]) != 1 {
		t.Fatalf("want the page alone in a second tab in front, got %+v", s.Tabs)
	}
	if !reflect.DeepEqual(s.Tabs[0], before.Tabs[0]) {
		t.Errorf("the first tab was %+v and is %+v", before.Tabs[0], s.Tabs[0])
	}
	if !s.Tabs[0][1].Modified || s.Tabs[0][1].Line != 12 || !strings.HasSuffix(s.Tabs[0][1].Name, "hub.go") {
		t.Errorf("hub.go lost its unsaved edit or its cursor: %+v", s.Tabs[0])
	}
	if s.Name != pageName || s.Buftype != "nofile" || s.Swapfile || s.Modeline || s.Modify {
		t.Errorf("the page's buffer: name %q, buftype %q, swapfile %v, modeline %v, modifiable %v", s.Name, s.Buftype, s.Swapfile, s.Modeline, s.Modify)
	}
	if s.Lines[0] != p.Head[0] || s.Lines[1] != p.Head[1] || !slices.Contains(s.Lines, p.Lines[0]) || s.Line != 1 {
		t.Errorf("the page reads, cursor on %d:\n%s", s.Line, strings.Join(s.Lines, "\n"))
	}
	if !strings.Contains(s.TextOfBuf, "Edits that are not saved are not on this page: hub.go") {
		t.Errorf("the page does not name hub.go as unsaved:\n%s", s.TextOfBuf)
	}
	if !strings.Contains(s.TextOfBuf, "]c next change · [c previous change · enter open the file at that line · q close this page") {
		t.Errorf("the page does not name its keys:\n%s", s.TextOfBuf)
	}

	p.Lines[0] = "diff --git a/x.go b/x.go"
	typeKeys(t, sock, "gT")
	show(t, sock, p)
	again := look(t, sock)
	if len(again.Tabs) != 2 || again.Tab != 2 || again.PageBufs != 1 || !slices.Contains(again.Lines, p.Lines[0]) {
		t.Errorf("d again: tabs %+v, front %d, %d pages:\n%s", again.Tabs, again.Tab, again.PageBufs, again.TextOfBuf)
	}
}

// Without unsaved edits the page says nothing about them (changes
// requirement "The page says that unsaved edits are not on it", scenario
// "Everything saved").
func TestPageEverythingSaved(t *testing.T) {
	dir := t.TempDir()
	files(t, dir)
	sock := pageNvim(t, dir, "hub.go")
	show(t, sock, testPage(dir))
	if s := look(t, sock); strings.Contains(s.TextOfBuf, "not saved") {
		t.Errorf("the page speaks of unsaved edits:\n%s", s.TextOfBuf)
	}
}

// ]c and [c move from change to change and stay at the last and the first,
// q closes the page and shows the tab in front before, and q elsewhere is
// Neovim's own (changes requirement "The page's keys").
func TestPageKeys(t *testing.T) {
	dir := t.TempDir()
	files(t, dir)
	sock := pageNvim(t, dir, "hub.go")
	typeKeys(t, sock, ":tabnew a.go<CR>gT") // the tab in front before d is the first of two
	p := testPage(dir)
	show(t, sock, p)
	top := look(t, sock)
	head := slices.Index(top.Lines, p.Lines[0]) // the page's lines before git's
	for _, step := range []struct {
		keys string
		want int // the line of p.Lines
	}{{"]c", 5}, {"]c", 10}, {"[c", 5}, {"]c]c]c", 23}, {"]c", 23}, {"[c[c[c", 5}, {"[c", 5}} {
		typeKeys(t, sock, step.keys)
		if got := look(t, sock).Line - head; got != step.want {
			t.Errorf("after %s the cursor is on the page's line %d of git's, want %d", step.keys, got, step.want)
		}
	}
	typeKeys(t, sock, "q")
	s := look(t, sock)
	if len(s.Tabs) != 2 || s.Tab != 1 || s.PageBufs != 0 || !strings.HasSuffix(s.Name, "hub.go") {
		t.Errorf("after q: tabs %+v, front %d, %d pages, buffer %q", s.Tabs, s.Tab, s.PageBufs, s.Name)
	}
	if s.MapsQ != "" {
		t.Errorf("q in hub.go is mapped to %q", s.MapsQ)
	}
	typeKeys(t, sock, "qaq") // records an empty macro, as without aphelion
	if s := look(t, sock); len(s.Tabs) != 2 || s.Insert {
		t.Errorf("q elsewhere changed the tabs to %+v", s.Tabs)
	}
}

// enter opens the file of a line at that line in the window that had the
// focus last, keeps the page in its tab, goes to the window that shows a
// file already, which keeps its unsaved edits, and says that a deleted file
// or a pipe is not opened (changes requirements "enter on the page opens the
// file at that line" and "enter on the page keeps open files as they are";
// AC2, AC3).
func TestPageEnter(t *testing.T) {
	dir := t.TempDir()
	files(t, dir)
	if err := syscall.Mkfifo(filepath.Join(dir, "fifo"), 0o600); err != nil {
		t.Fatal(err)
	}
	sock := pageNvim(t, dir, "hub.go")
	typeKeys(t, sock, ":vsplit a.go<CR>Gochanged<Esc>") // a.go with an unsaved edit, on the left, with the focus
	p := testPage(dir)
	p.Lines = append(p.Lines, "diff --git a/fifo b/fifo")
	p.Files = append(p.Files, filepath.Join(dir, "fifo"))
	p.Rows = append(p.Rows, 1)
	p.Kinds = append(p.Kinds, "file")
	show(t, sock, p)
	head := slices.Index(look(t, sock).Lines, p.Lines[0])
	at := func(i int) string { return ":" + strconv.Itoa(head+i) + "<CR>" } // the page's line of p.Lines[i-1]

	typeKeys(t, sock, at(17)+"<CR>") // +bee of b.go, which no window shows
	s := look(t, sock)
	if !strings.HasSuffix(s.Name, "/b.go") || s.Line != 1 || s.Tab != 1 || s.Insert {
		t.Fatalf("enter on +bee shows %q at line %d in tab %d", s.Name, s.Line, s.Tab)
	}
	if len(s.Tabs) != 2 || len(s.Tabs[0]) != 2 || !strings.HasSuffix(s.Tabs[0][0].Name, "/b.go") || !strings.HasSuffix(s.Tabs[0][1].Name, "hub.go") {
		t.Errorf("b.go is not in the window that had the focus last: %+v", s.Tabs)
	}
	if !slices.ContainsFunc(s.Listed, func(n string) bool { return strings.HasSuffix(n, "/b.go") }) {
		t.Errorf("b.go is not listed: %v", s.Listed)
	}

	typeKeys(t, sock, ":edit #<CR>") // a.go back, with its edit
	typeKeys(t, sock, ":2tabnext<CR>"+at(11)+"<CR>")
	s = look(t, sock)
	if !strings.HasSuffix(s.Name, "/a.go") || s.Line != 12 || s.Tab != 1 {
		t.Errorf("enter on +twelve shows %q at line %d in tab %d", s.Name, s.Line, s.Tab)
	}
	if !strings.Contains(s.TextOfBuf, "changed") {
		t.Errorf("a.go was read again and lost its edit:\n%s", s.TextOfBuf)
	}

	// The page stays in its tab, and a window that shows the file in any
	// tab is the one that enter goes to.
	typeKeys(t, sock, ":2tabnext<CR>:vsplit hub.go<CR><C-w>l"+at(5)+"<CR>")
	s = look(t, sock)
	if s.Tab != 1 || !strings.HasSuffix(s.Name, "/a.go") || s.Line != 1 {
		t.Errorf("enter on -one shows %q at line %d in tab %d", s.Name, s.Line, s.Tab)
	}

	buffers := look(t, sock).Buffers
	for _, c := range []struct {
		line int
		says string
	}{{23, "The file is gone: gone.go"}, {24, "Not a regular file, so enter does not open it: fifo"}} {
		typeKeys(t, sock, ":2tabnext<CR>"+at(c.line)+"<CR>")
		s = look(t, sock)
		if s.Tab != 2 || !strings.Contains(s.Message, c.says) || s.Buffers != buffers {
			t.Errorf("enter on line %d: tab %d, message %q, %d buffers, want %d", c.line, s.Tab, s.Message, s.Buffers, buffers)
		}
	}
}

// modeIs waits until the Neovim on sock is in the mode whose name, that of
// mode() of Vim, begins with mode. Neovim 0.9.5 on a busy machine can close a
// connection without an answer while it starts a terminal, and runs on, so
// modeIs then asks again (issue #159).
func modeIs(t *testing.T, sock, mode string) {
	t.Helper()
	for {
		v, err := callLua(t.Context(), sock, "return vim.api.nvim_get_mode().mode")
		if err != nil && !errors.Is(err, io.EOF) {
			t.Fatal(err)
		}
		now, _ := v.(string)
		if strings.HasPrefix(now, mode) {
			return
		}
		if t.Context().Err() != nil {
			t.Fatalf("Neovim is in mode %q, want %q", now, mode)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// The page's keys work whatever mode the user left the Neovim in, and none
// of them ends in the window that they were in, which keeps its text and its
// line, as the other window does (changes requirement "The page opens in
// normal mode"; second review of #141).
func TestPageInNormalMode(t *testing.T) {
	for _, c := range []struct {
		name, keys, mode string
		text             string // the first line of the window that the user was in
	}{
		{"normal", "", "n", "hub"},
		{"insert", "iab ", "i", "ab hub"},
		{"insert at the end", "A ab", "i", "hub ab"},
		{"replace", "Rx", "R", "xub"},
		{"visual", "v", "v", "hub"},
		{"visual by lines", "Vj", "V", "hub"},
		{"visual by blocks", "<C-v>", "\x16", "hub"},
		{"select", "gh", "s", "hub"},
		{"an operator that waits", "d", "no", "hub"},
		{"a command being typed", ":s/hub/x/", "c", "hub"},
		{"a terminal", ":terminal cat<CR>i", "t", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			files(t, dir)
			sock := pageNvim(t, dir, "hub.go")
			typeKeys(t, sock, ":split a.go<CR>5G<C-w>j3G") // hub.go below a.go, with the focus
			lua(t, sock, "vim.api.nvim_input(...)", c.keys)
			modeIs(t, sock, c.mode)

			p := testPage(dir)
			show(t, sock, p)
			modeIs(t, sock, "n")
			s := look(t, sock)
			if s.Name != pageName || s.Tab != 2 || len(s.Tabs) != 2 {
				t.Fatalf("in front is %q in tab %d of %d", s.Name, s.Tab, len(s.Tabs))
			}
			head := slices.Index(s.Lines, p.Lines[0])
			lua(t, sock, "vim.api.nvim_input(...)", "]c")
			for look(t, sock).Line != head+p.Starts[0] {
				if t.Context().Err() != nil {
					t.Fatalf("after ]c the cursor is on line %d, want %d", look(t, sock).Line, head+p.Starts[0])
				}
				time.Sleep(10 * time.Millisecond)
			}
			lua(t, sock, "vim.api.nvim_input(...)", "q")
			for len(look(t, sock).Tabs) != 1 {
				if t.Context().Err() != nil {
					t.Fatal("q did not close the page")
				}
				time.Sleep(10 * time.Millisecond)
			}
			modeIs(t, sock, "n")
			s = look(t, sock)
			if len(s.Tabs[0]) != 2 || !strings.HasSuffix(s.Tabs[0][0].Name, "/a.go") || s.Tabs[0][0].Line != 5 || s.Tabs[0][0].Modified {
				t.Errorf("the other window of the tab changed: %+v", s.Tabs[0])
			}
			if c.mode == "t" {
				if s.Buftype != "terminal" {
					t.Errorf("after q the window shows a buffer of type %q, want the terminal", s.Buftype)
				}
				return
			}
			line := 3
			if c.name == "visual by lines" {
				line = 4
			}
			if s.Line != line || s.Lines[2] != c.text || len(s.Lines) != 20 {
				t.Errorf("the user's window: line %d reads %q of %d lines, want line %d and %q", s.Line, s.Lines[2], len(s.Lines), line, c.text)
			}
		})
	}
}

// Lines that look like commands, a modeline among them, and names that are
// commands elsewhere are only text: enter opens each file as it is called,
// and nothing runs (changes requirement "File names and contents are only
// text to Neovim"; AC5).
func TestPageOnlyText(t *testing.T) {
	dir := t.TempDir()
	files(t, dir)
	pwned := filepath.Join(t.TempDir(), "pwned")
	names := []string{
		"a|!touch " + pwned, "`touch " + pwned + "`", "$(touch " + pwned + ")",
		"x'); os.execute('touch " + pwned + "') --", "%", "#", "*", "a\x1b[31mb",
	}
	sock := pageNvim(t, dir)
	before := look(t, sock).Shiftw // of a buffer without a file type
	p := Page{Head: []string{"x'); os.execute('touch " + pwned + "') --"}}
	for _, n := range names {
		file := filepath.Join(dir, n) // a / in a name makes a folder
		if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte("text\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		p.Lines = append(p.Lines, "+++ b/"+n, "+vim: set shiftwidth=1 :", "+]] | !touch "+pwned)
		p.Files = append(p.Files, file, file, file)
		p.Rows = append(p.Rows, 1, 1, 1)
		p.Kinds = append(p.Kinds, "file", "added", "added")
	}
	show(t, sock, p)
	if s := look(t, sock); s.Shiftw != before {
		t.Errorf("the page's shiftwidth is %d, was %d", s.Shiftw, before)
	}
	head := slices.Index(look(t, sock).Lines, p.Lines[0])
	for i, n := range names {
		typeKeys(t, sock, ":2tabnext<CR>:"+strconv.Itoa(head+1+3*i)+"<CR><CR>")
		if s := look(t, sock); s.Name != filepath.Join(dir, n) || s.Shiftw != before {
			t.Errorf("enter on %q opened %q with shiftwidth %d", n, s.Name, s.Shiftw)
		}
	}
	if _, err := os.Stat(pwned); err == nil {
		t.Errorf("%s exists", pwned)
	}
}

// closeChanges closes the page that is open, and does nothing without one
// (changes requirement "No page shows changes that are gone").
func TestCloseChanges(t *testing.T) {
	dir := t.TempDir()
	files(t, dir)
	sock := pageNvim(t, dir, "hub.go")
	srv := New("/nosuchfolder")
	e := Editor{Socket: sock, Pid: 1}
	if err := srv.CloseChanges(t.Context(), e); err != nil {
		t.Fatal(err)
	}
	show(t, sock, testPage(dir))
	typeKeys(t, sock, "gT")
	if err := srv.CloseChanges(t.Context(), e); err != nil {
		t.Fatal(err)
	}
	if s := look(t, sock); len(s.Tabs) != 1 || s.PageBufs != 0 || !strings.HasSuffix(s.Name, "hub.go") {
		t.Errorf("after closeChanges: tabs %+v, %d pages, buffer %q", s.Tabs, s.PageBufs, s.Name)
	}
}
