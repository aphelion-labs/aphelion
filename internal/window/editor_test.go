package window

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// ctrlLKeys are typed in each Neovim of TestCtrlLAsWithoutAphelion: ctrl-l
// alone, after a count and after a register, before another key, twice,
// recorded, and as one command from insert mode.
var ctrlLKeys = []string{"<C-l>", "3<C-l>", `"a<C-l>`, "3<C-l>j", "<C-l>.", "<C-l><C-l>", "qa<C-l>q", "i<C-o><C-l>z"}

// withAphelion starts a Neovim as the window does. Its commands name the
// socket of a server that does not run.
var withAphelion = []string{"--cmd", New("/nosuchfolder").editorCmd("%1")}

// In a Neovim with one split ctrl-l does what it does in the same Neovim
// without aphelion, with every kind of normal-mode mapping a user may have:
// each row runs both and compares the text, the cursor, the registers, the
// mode, the command line, the last row of the screen, errors and what the
// mapping called (requirement "ctrl-l in Neovim's rightmost split works as
// without aphelion"; review of #140).
func TestCtrlLAsWithoutAphelion(t *testing.T) {
	needNvim(t)
	for _, c := range []struct {
		name    string
		mapping string // the command of the user's configuration that maps ctrl-l
		then    string // the keys typed after each ctrl-l, "" for none
		want    string // what the first ctrl-l did without aphelion
	}{
		{"none", "nunmap <C-l>", "", `highlight=1`},
		{"Neovim's default", "", "", `highlight=0`},
		{
			// Neovim 0.13.0 reports replace_keycodes 0 for a mapping without the
			// flag, and 1 for one with it (issue 147).
			"Neovim's default with replace_keycodes 0", "lua local get = vim.api.nvim_get_keymap " +
				"vim.api.nvim_get_keymap = function(mode) local ms = get(mode) " +
				"for _, m in ipairs(ms) do m.replace_keycodes = m.replace_keycodes or 0 end return ms end",
			"", `highlight=0`,
		},
		{"nnoremap", "nnoremap <C-l> x", "", `text=["bc abc"`},
		{"nmap", "nmap <C-l> x", "", `log=["x remapped"]`},
		{"nmap of a plug", "nmap <C-l> <Plug>(users)", "", `log=["plug"]`},
		{"nmap that starts with ctrl-l", "nmap <C-l> <C-l>x", "", `log=["x remapped"]`},
		{"nmap expr that starts with ctrl-l", `nmap <expr> <C-l> v:hlsearch ? '<C-L>x' : 'x'`, "", `log=["x remapped"]`},
		{"nop", "nnoremap <C-l> <Nop>", "", `highlight=1`},
		{"cmd", "nnoremap <C-l> <Cmd>call Rec('count ' .. v:count)<CR>", "", `log=["count 0"]`},
		{"command", "nnoremap <C-l> :<C-u>call Rec('count ' .. v:count)<CR>", "", `log=["count 0"]`},
		{"command with the count as range", "nnoremap <C-l> :s/$/!<CR>", "", `text=["abc abc!"`},
		{"command and bar", "nnoremap <C-l> :call Rec('a')<Bar>call Rec('<lt>CR>')<CR>", "", `log=["a", "<CR>"]`},
		{"open command line", "nnoremap <C-l> :e ", "foo", `command="e foo"`},
		{"waits for a key", "nnoremap <C-l> f", "c", `cursor=[1, 2]`},
		{"expr with special keys", "nnoremap <expr> <C-l> v:hlsearch ? '<Cmd>noh<CR>' : '<C-L>'", "", `highlight=0`},
		{"expr with <", "nnoremap <expr> <C-l> v:count < 1 ? 'x' : 'G'", "", `text=["bc abc"`},
		{"expr with an empty result", "nnoremap <expr> <C-l> Rec('empty')", "", `log=["empty"]`},
		{"expr with an error", "nnoremap <expr> <C-l> nosuchvariable", "", `error="E`},
		{"Lua", "lua vim.keymap.set('n', '<C-l>', function() vim.fn.Rec('lua ' .. vim.v.count) end)", "", `log=["lua 0"]`},
		{"Lua expr", "lua vim.keymap.set('n', '<C-l>', function() return '<Cmd>noh<CR>' end, {expr = true})", "", `highlight=0`},
		{
			"Lua expr that keeps key codes", "lua vim.keymap.set('n', '<C-l>', function() return 'A!\\27' end, {expr = true, replace_keycodes = false})",
			"", `text=["abc abc!"`,
		},
		{"Lua expr with nothing", "lua vim.keymap.set('n', '<C-l>', function() vim.fn.Rec('nothing') end, {expr = true})", "", `log=["nothing"]`},
		{"Lua expr remapped", "lua vim.keymap.set('n', '<C-l>', function() return '<C-l>x' end, {expr = true, remap = true})", "", `log=["x remapped"]`},
		{"echoed", "nnoremap <C-l> :let g:a = 1<CR>", "", `last row=":let g:a = 1"`},
		{"silent", "nnoremap <silent> <C-l> :let g:a = 1<CR>", "", `last row=""`},
		{"script-local function", "nnoremap <C-l> :<C-u>call <SID>Local()<CR>", "", `log=["script-local"]`},
		{"script-local function in expr", "nnoremap <expr> <C-l> <SID>Local()", "", `log=["script-local"]`},
		{"script", "nnoremap <script> <C-l> <SID>localx", "", `log=["script-local"]`},
		{"longer mapping", "nnoremap <C-l> x| nnoremap <C-l>b <Cmd>call Rec('longer')<CR>", "b", `log=["longer"]`},
		{"only a longer mapping", "nunmap <C-l>| nnoremap <C-l>b <Cmd>call Rec('longer')<CR>", "b", `log=["longer"]`},
		{"nowait", "nnoremap <nowait> <C-l> x| nnoremap <C-l>b <Cmd>call Rec('longer')<CR>", "", `text=["bc abc"`},
		{
			"Lua expr that loads a plugin", "lua vim.keymap.set('n', '<C-l>', function() vim.keymap.del('n', '<C-l>') " +
				"vim.keymap.set('n', '<C-l>', function() vim.fn.Rec('plugin') end) " +
				"vim.api.nvim_feedkeys(vim.api.nvim_replace_termcodes('<Ignore><C-l>', true, true, true), 'i', false) end, {expr = true})",
			"", `log=["plugin"]`,
		},
		{"every mode", "noremap <C-l> x", "", `text=["bc abc"`},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			var keys []string
			for _, k := range ctrlLKeys {
				keys = append(keys, strings.ReplaceAll(k, "<C-l>", "<C-l>"+c.then))
			}
			// From the left split ctrl-l moves to the right one, before and after
			// it ran the user's mapping there; without aphelion ctrl-w l does.
			right := "<C-w>v<C-w>h%s<C-l>" + c.then + `<C-\><C-n><C-w>h%s`
			want := ctrlL(t, c.mapping, "", append(keys, fmt.Sprintf(right, "<C-w>l", "<C-w>l")))
			if !strings.Contains(want[0], c.want) {
				t.Errorf("without aphelion ctrl-l did\n%s\nwant %s", want[0], c.want)
			}
			got := ctrlL(t, c.mapping, "", append(keys, fmt.Sprintf(right, "<C-l>", "<C-l>")), withAphelion...)
			same(t, got, want)
		})
	}
}

// A mapping of ctrl-l that the user's Neovim makes in one buffer or once it
// runs, as a plugin that loads late does, keeps the key in every split, as
// without aphelion.
func TestCtrlLNotAphelions(t *testing.T) {
	needNvim(t)
	keys := append([]string{"<C-w>v<C-w>h<C-l>"}, ctrlLKeys...)
	for _, c := range []struct{ name, mapping, late string }{
		{"buffer-local", "nnoremap <buffer> <C-l> x", ""},
		{"late", "", "nnoremap <C-l> x"},
		{"late nmap", "", "nmap <C-l> <C-l>x"},
		{"late Lua", "", "lua vim.keymap.set('n', '<C-l>', function() vim.fn.Rec('lua ' .. vim.v.count) end)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			same(t, ctrlL(t, c.mapping, c.late, keys, withAphelion...), ctrlL(t, c.mapping, c.late, keys))
		})
	}
}

// same checks that the keys did with aphelion, got, what they did without,
// want.
func same(t *testing.T, got, want []string) {
	t.Helper()
	for i := range want {
		_, g, _ := strings.Cut(got[i], " text=")
		if _, w, _ := strings.Cut(want[i], " text="); g != w {
			t.Errorf("with aphelion\n%s\nwithout\n%s", got[i], want[i])
		}
	}
}

// ctrlL runs a Neovim with args whose user maps ctrl-l with the Vim command
// mapping, types each of keys, and returns what each did, a line of
// testdata/ctrl_l.vim.
func ctrlL(t *testing.T, mapping, late string, keys []string, args ...string) []string {
	t.Helper()
	ctx := t.Context()
	if deadline, ok := t.Deadline(); ok {
		// A mapping that calls itself without end keeps Neovim busy: it ends
		// here, while the test still runs, and does not outlive it.
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Until(deadline)/2)
		defer cancel()
	}
	home := t.TempDir()
	cmd := exec.CommandContext(ctx, "nvim", append([]string{"--headless", "--clean", "-u", filepath.Join("testdata", "ctrl_l.vim")}, args...)...)
	cmd.Env = append(os.Environ(), "HOME="+home, "XDG_STATE_HOME="+home, "XDG_RUNTIME_DIR="+home, "TMPDIR="+home,
		"NVIM_LOG_FILE="+os.DevNull,
		"APHELION_TEST_MAPPING="+mapping, "APHELION_TEST_LATE="+late, "APHELION_TEST_KEYS="+strings.Join(keys, "\n"))
	var messages strings.Builder
	cmd.Stderr = &messages
	out, err := cmd.Output()
	did := strings.Split(strings.TrimSpace(string(out)), "\n")
	if err != nil || len(did) != len(keys) {
		t.Fatalf("nvim with %q: %v: did\n%s\nand wrote\n%s", mapping, err, out, messages.String())
	}
	return did
}

// needNvim skips the test without nvim on PATH. CI installs Neovim, so it
// never skips there (task 6.2 of change 79).
func needNvim(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("nvim"); err != nil {
		if os.Getenv("CI") != "" {
			t.Fatalf("this test needs nvim on PATH (%v)", err)
		}
		t.Skipf("skipped: this test needs nvim on PATH (%v)", err)
	}
}
