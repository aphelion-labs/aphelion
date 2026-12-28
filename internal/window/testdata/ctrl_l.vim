" The user's configuration of the tests in editor_test.go. It maps ctrl-l with
" the command $APHELION_TEST_MAPPING, or after the start with
" $APHELION_TEST_LATE, types each line of $APHELION_TEST_KEYS as a user
" would, and writes what each did to stdout, one line for each. The mappings
" call Rec, which keeps its argument in g:log.
let g:log = []
function! Rec(what)
  call add(g:log, a:what)
  return ''
endfunction
function! s:Local()
  return Rec('script-local')
endfunction
nnoremap <SID>local <Cmd>call Rec('script-local')<CR>
nnoremap <Plug>(users) <Cmd>call Rec('plug')<CR>
" x is mapped, so that a mapping that types x shows whether it is remapped.
nmap x <Cmd>call Rec('x remapped')<CR>
" F9 does nothing and ends a count, a register and a command that waits.
map <F9> <Cmd>let g:idle = 1<CR>
map! <F9> <Cmd>let g:idle = 1<CR>
execute $APHELION_TEST_MAPPING

lua << EOF
local keys = vim.split(vim.env.APHELION_TEST_KEYS, "\n")

local press

-- type types keys, and calls after once Neovim has taken them all and waits.
-- Neovim runs no timer right after a count or a mapping that comes to
-- nothing, so <F9> is typed after the keys. Neovim 0.13.0 runs one right
-- after the start before it takes the keys (issue 149): while state() says
-- keys wait, the timer runs again. Neovim 0.7.0 has no state().
local function type(typed, after)
  vim.api.nvim_feedkeys(vim.api.nvim_replace_termcodes(typed .. "<F9>", true, true, true), "mt", false)
  local function taken()
    if vim.fn.exists("*state") == 1 and vim.fn.state("m") ~= "" then
      vim.defer_fn(taken, 0)
    else
      after()
    end
  end
  vim.defer_fn(taken, 0)
end

-- did writes what the keys did and types the next ones.
local function did()
  local screen = ""
  for col = 1, vim.o.columns do
    screen = screen .. vim.fn.screenstring(vim.o.lines, col)
  end
  local line = {}
  for _, f in ipairs({
    { "keys", table.remove(keys, 1) },
    { "text", vim.api.nvim_buf_get_lines(0, 0, -1, true) },
    { "cursor", vim.api.nvim_win_get_cursor(0) },
    { "window", vim.fn.winnr() },
    { "log", vim.g.log },
    { "error", vim.v.errmsg },
    { "highlight", vim.v.hlsearch },
    { "mode", vim.fn.mode(1) },
    { "command", vim.fn.getcmdline() },
    { "register", vim.fn.getreg('"') },
    { "a", vim.fn.strtrans(vim.fn.getreg("a")) },
    { "last row", (screen:gsub(" +$", "")) },
  }) do
    table.insert(line, f[1] .. "=" .. vim.fn.json_encode(f[2]))
  end
  io.stdout:write(table.concat(line, " "), "\n")
  if #keys == 0 then
    vim.cmd("qa!")
  end
  type("<C-\\><C-n><C-\\><C-n>", press) -- twice for a command line opened from insert mode
end

press = function()
  vim.cmd("silent only | let g:log = [] | let v:errmsg = '' | let @\" = '' | let @a = '' | let @/ = 'abc'")
  vim.api.nvim_buf_set_lines(0, 0, -1, true, { "abc abc", "def", "ghi", "jkl", "mno" })
  vim.api.nvim_win_set_cursor(0, { 1, 0 })
  vim.cmd("let v:hlsearch = 1 | redraw! | echo ''")
  type(keys[1], did)
end

-- After aphelion's own VimEnter handler, which --cmd registers before this
-- file runs and which maps its keys in vim.schedule.
vim.api.nvim_create_autocmd("VimEnter", {
  callback = function()
    vim.schedule(function()
      vim.cmd(vim.env.APHELION_TEST_LATE or "")
      press()
    end)
  end,
})
EOF
