-- aphelion's part of each Neovim the window starts. The binary holds this
-- file and gives it to Neovim with --cmd, before the user's configuration
-- loads, so nothing is written into that configuration (design.md D3 of
-- change 79, ADR 0023). The question about unsaved buffers and the
-- record of the process's id are added to the table Aphelion.
Aphelion = {}

-- keys maps each of keys, {lhs, split, desc}, in normal mode: it moves to
-- Neovim's split in the direction split, from the last split that way to
-- the pane beside this Neovim's in tmux's shown window, and with none there
-- gives the key back (giveBack). tmux is the command that reaches the
-- window's tmux server, and pane this Neovim's pane. The mappings are made
-- once the user's configuration and every other VimEnter handler have run,
-- so they replace the user's own normal-mode mappings of these keys and no
-- other mode's (requirements "ctrl-h and ctrl-l in Neovim go through its
-- splits first" and "ctrl-l in Neovim's rightmost split works as without
-- aphelion"; draft ADRs 0058 and 0061, OD 6).
function Aphelion.keys(keys, tmux, pane)
  local function last(k)
    return vim.fn.winnr() == vim.fn.winnr(k.split)
  end
  local function call(args)
    return vim.fn.system(vim.list_extend(vim.deepcopy(tmux), args))
  end
  -- beside is the pane right beside pane in the direction split, h or l, in
  -- the layout of tmux's shown window, the upper one where two stand there:
  -- the list, or the code of a session on screen, or its agent where it
  -- shows no code; nil where none stands. tmux writes each pane's cell in
  -- the layout as WxH,X,Y,N, its size, its place and the pane's number, a
  -- line between cells beside each other, and while one pane fills the
  -- window the layout before that (layout_dump in tmux's layout-custom.c,
  -- window_layout in format.c).
  local function beside(split)
    local cells, mine = {}, nil
    for w, h, x, y, n in call({ "display-message", "-p", "-t", pane, "#{window_layout}" }):gmatch("(%d+)x(%d+),(%d+),(%d+),(%d+)") do
      local c = { w = tonumber(w), h = tonumber(h), x = tonumber(x), y = tonumber(y), pane = "%" .. n }
      if c.pane == pane then
        mine = c
      else
        table.insert(cells, c)
      end
    end
    if not mine then
      return nil
    end
    local best
    for _, c in ipairs(cells) do
      local touches = (split == "l" and c.x == mine.x + mine.w + 1) or (split == "h" and c.x + c.w + 1 == mine.x)
      if touches and c.y < mine.y + mine.h and mine.y < c.y + c.h and (best == nil or c.y < best.y) then
        best = c
      end
    end
    return best and best.pane
  end
  -- again maps lhs as m does, a mapping of nvim_get_keymap: its right-hand
  -- side and its script-local names are written so that Neovim reads them
  -- back the same.
  local function again(lhs, m)
    vim.api.nvim_set_keymap("n", lhs, m.rhs or "", {
      callback = m.callback,
      desc = m.desc,
      expr = m.expr == 1,
      noremap = m.noremap == 1,
      nowait = m.nowait == 1,
      -- Unknown to 0.7.0; 0.13.0 reports 0 for a mapping without the flag,
      -- and 0 is true in Lua, so only 1 is handed on (issue 147).
      replace_keycodes = m.replace_keycodes == 1 or nil,
      script = m.script == 1,
      silent = m.silent == 1,
    })
  end
  -- giveBack maps k.lhs so that in the last split with no pane beside it
  -- Neovim itself runs users, the global mapping that aphelion's replaces,
  -- or its own key without one. For that aphelion's mapping types plug, which puts users back in
  -- its place and types k.lhs again. As soon as Neovim has resolved the
  -- key, take makes aphelion's mapping again. users must run in its place,
  -- because Neovim does not map the start of a right-hand side again where
  -- it is the mapping's own left-hand side (:help recursive_mapping). Both
  -- mappings are <expr>, so that a count or a register typed before the key
  -- holds for users too.
  local function giveBack(k)
    local plug = "<Plug>(aphelion-" .. k.lhs:gsub("[<>]", "") .. ")"
    local resolved = vim.api.nvim_create_namespace(plug)
    local users, take
    local function own()
      if not last(k) then
        return "<Cmd>wincmd " .. k.split .. "<CR>"
      end
      local to = beside(k.split)
      if not to then
        return plug
      end
      call({ "select-pane", "-t", to })
      return "<Ignore>"
    end
    local function back()
      if users then
        again(k.lhs, users)
      else
        vim.api.nvim_del_keymap("n", k.lhs)
      end
      vim.on_key(function()
        vim.on_key(nil, resolved)
        take()
      end, resolved)
      return k.lhs
    end
    take = function()
      users = nil
      for _, m in ipairs(vim.api.nvim_get_keymap("n")) do
        if m.lhs:lower() == k.lhs:lower() then
          users = m
        end
      end
      if users and users.callback and users.expr ~= 1 then
        -- It types no keys, so it runs as plug as in its place, and take
        -- would free the function before Neovim calls it.
        again(plug, users)
      else
        vim.keymap.set("n", plug, back, { expr = true, remap = true })
      end
      local nowait = users and users.nowait == 1
      vim.keymap.set("n", k.lhs, own, { expr = true, remap = true, nowait = nowait, desc = k.desc })
    end
    take()
  end
  vim.api.nvim_create_autocmd("VimEnter", {
    once = true,
    callback = function()
      vim.schedule(function()
        for _, k in ipairs(keys) do
          giveBack(k)
        end
      end)
    end,
  })
end

-- unsavedNames are the names of the buffers with edits that :qa would refuse
-- to throw away, relative to the working folder or the home folder where
-- they are below them.
local function unsavedNames()
  local names = {}
  for _, b in ipairs(vim.api.nvim_list_bufs()) do
    local kind = vim.bo[b].buftype
    if vim.bo[b].modified and (kind == "" or kind == "acwrite") then
      local name = vim.api.nvim_buf_get_name(b)
      table.insert(names, name == "" and "[No Name]" or vim.fn.fnamemodify(name, ":~:."))
    end
  end
  return names
end

-- unsaved returns unsavedNames as a JSON list. The list asks it before
-- quitting (requirement "Quitting asks and closes everything").
function Aphelion.unsaved()
  return vim.fn.json_encode(unsavedNames())
end

-- page is the page of changes while it is open: its buffer, the tab that was
-- in front before d, the window other than the page's that had the focus
-- last, and for each line below its head, the file and the line that it
-- stands for and the lines where a change starts (changes requirements "d
-- shows what changed in a session's folder", "The page's keys" and "enter on
-- the page opens the file at that line"; design.md of change 80, D 4).
local page = { files = {}, rows = {}, starts = {}, top = 0 }

-- The page's words: the line that names its keys, the line before the files
-- with unsaved edits, and what enter says where it opens no file (changes
-- requirements "The page's keys", "The page says that unsaved edits are not
-- on it" and "enter on the page opens the file at that line"; OD 4, OD 10).
local pageKeys = "]c next change · [c previous change · enter open the file at that line · q close this page"
local pageUnsaved = "Edits that are not saved are not on this page: "
local fileGone = "The file is gone: "
local fileOdd = "Not a regular file, so enter does not open it: "

-- pageName is the page's name, which its tab and status line show: like an
-- address, so that it is no file of the folder (changes requirement "The
-- page has a name of its own").
local pageName = "aphelion://changes"

-- colours are the highlight groups of the kinds of lines that the page tells
-- apart, all of them groups that Neovim itself has, so that every colour
-- scheme sets them and none of them needs :syntax (`:help
-- highlight-groups`; changes requirement "The page tells its lines apart by
-- the user's colours"; design.md of change 80, D 8). A place begins where
-- git left unchanged lines out, which a closed fold is too; Directory, the
-- other choice, looks like Title in many schemes. drawn is the namespace of
-- their marks.
local colours = { added = "DiffAdd", removed = "DiffDelete", place = "Folded", file = "Title" }
local drawn = vim.api.nvim_create_namespace("aphelion_changes")

-- shown says whether the page is open.
local function shown()
  return page.buf ~= nil and vim.api.nvim_buf_is_valid(page.buf)
end

-- say shows text and the name of a file as a message, the name's control
-- characters as ^X (`:help strtrans()`).
local function say(text, name)
  vim.api.nvim_echo({ { text .. vim.fn.strtrans(vim.fn.fnamemodify(name, ":~:.")) } }, true, {})
end

-- jump moves the cursor to the start of the next change, or with back of the
-- one before, and leaves it where it is when there is none.
local function jump(back)
  local at = vim.api.nvim_win_get_cursor(0)[1] - page.top
  local to
  for _, s in ipairs(page.starts) do
    if back and s < at then
      to = s
    elseif not back and s > at then
      to = to or s
    end
  end
  if to then
    vim.api.nvim_win_set_cursor(0, { to + page.top, 0 })
  end
end

-- target is the window in which enter opens a file that no window shows:
-- the one other than the page's that had the focus last, else any other,
-- else a new tab's (OD 3).
local function target()
  local function other(w)
    return w and vim.api.nvim_win_is_valid(w) and vim.api.nvim_win_get_buf(w) ~= page.buf
  end
  if other(page.last) then
    return page.last
  end
  for _, w in ipairs(vim.api.nvim_list_wins()) do
    if other(w) then
      return w
    end
  end
  vim.cmd("tab split")
  return vim.api.nvim_get_current_win()
end

-- open opens the file of the cursor's line at its line, in normal mode: in a
-- window that shows it already, in any tab, else in target. bufadd and
-- nvim_win_set_buf read no pattern, | or backtick in a name, as :edit would,
-- and a buffer that is loaded already is not read again, so that its unsaved
-- edits stay (changes requirements "enter on the page opens the file at that
-- line", "enter on the page keeps open files as they are" and "File names
-- and contents are only text to Neovim"; design.md D 4, OD 3).
local function open()
  local i = vim.api.nvim_win_get_cursor(0)[1] - page.top
  local file, row = page.files[i], page.rows[i]
  if not file or file == "" then
    return
  end
  local stat = vim.loop.fs_stat(file)
  if not stat then
    return say(fileGone, file)
  elseif stat.type ~= "file" then -- a pipe would never end reading
    return say(fileOdd, file)
  end
  local buf = vim.fn.bufadd(file)
  local win = vim.fn.win_findbuf(buf)[1]
  if not win then
    win = target()
    vim.bo[buf].buflisted = true
    vim.api.nvim_win_set_buf(win, buf)
  end
  vim.api.nvim_set_current_win(win)
  local last = vim.api.nvim_buf_line_count(buf)
  vim.api.nvim_win_set_cursor(win, { math.max(math.min(row, last), 1), 0 })
end

-- close closes the page and shows the tab that was in front before d.
-- Wiping the buffer out closes every window that shows it, and its tab with
-- them (`:help :bwipeout`).
local function close()
  if not shown() then
    return
  end
  local cur = vim.api.nvim_get_current_tabpage()
  if vim.api.nvim_get_current_buf() == page.buf and page.before and vim.api.nvim_tabpage_is_valid(page.before) and page.before ~= cur then
    vim.api.nvim_set_current_tabpage(page.before)
  end
  vim.api.nvim_buf_delete(page.buf, { force = true })
  page.buf = nil
end

-- newPage makes the page's buffer: no file, no swap file, no modeline, no
-- file type, so that no plugin for one runs on it, pageName, not listed,
-- gone once no window shows it, with the page's keys for it alone, in normal
-- mode (changes requirements "Reading the changes writes nothing",
-- "File names and contents are only text to Neovim" and "The page's keys").
local function newPage()
  local buf = vim.api.nvim_create_buf(false, true)
  local bo = vim.bo[buf]
  bo.buftype, bo.swapfile, bo.modeline, bo.bufhidden = "nofile", false, false, "wipe"
  vim.api.nvim_buf_set_name(buf, pageName)
  for lhs, fn in pairs({
    ["]c"] = function() jump(false) end,
    ["[c"] = function() jump(true) end,
    ["<CR>"] = open,
    q = close,
  }) do
    vim.keymap.set("n", lhs, fn, { buffer = buf, nowait = true, desc = "aphelion's page of changes" })
  end
  local group = vim.api.nvim_create_augroup("aphelion_changes", { clear = true })
  vim.api.nvim_create_autocmd("WinLeave", {
    group = group,
    callback = function()
      if vim.api.nvim_get_current_buf() ~= page.buf then
        page.last = vim.api.nvim_get_current_win()
      end
    end,
  })
  -- Gone before Neovim writes its ShaDa file, which else keeps the marks and
  -- jumps of the page as those of a file, among the files opened last
  -- (`:help v:oldfiles`; tried with 0.7.0 and 0.11.6, 2026-12-28).
  vim.api.nvim_create_autocmd("VimLeavePre", {
    group = group,
    callback = function()
      if shown() then
        vim.api.nvim_buf_delete(page.buf, { force = true })
      end
    end,
  })
  return buf
end

-- show shows the page of changes in a tab of its own with the focus, or
-- replaces the lines of the page that is open: head, its first lines; then,
-- when this Neovim holds unsaved edits, the line that names their files;
-- the line that names the page's keys; an empty line; and lines. files[i]
-- and rows[i] are the file and the line that lines[i] stands for, "" and 0
-- for none, kinds[i] is its kind, a key of colours or "", which colours its
-- whole row, and starts are the indexes into lines where a change starts
-- (design.md of change 80, D 4, D 5 and D 8; OD 4 and OD 10). The tabs,
-- windows and buffers that are open stay as they are.
local function show(head, lines, files, rows, kinds, starts)
  if not shown() then
    page.buf = newPage()
  end
  local text = vim.deepcopy(head)
  local unsaved = unsavedNames()
  if #unsaved > 0 then
    for i, name in ipairs(unsaved) do
      unsaved[i] = vim.fn.strtrans(name)
    end
    table.insert(text, pageUnsaved .. table.concat(unsaved, ", "))
  end
  table.insert(text, pageKeys)
  table.insert(text, "")
  page.top = #text
  vim.list_extend(text, lines)
  page.files, page.rows, page.starts = files, rows, starts
  vim.bo[page.buf].modifiable = true
  vim.api.nvim_buf_set_lines(page.buf, 0, -1, false, text)
  vim.bo[page.buf].modifiable = false
  vim.bo[page.buf].modified = false
  vim.api.nvim_buf_clear_namespace(page.buf, drawn, 0, -1)
  for i, kind in ipairs(kinds) do
    if colours[kind] then
      local row = page.top + i - 1
      vim.api.nvim_buf_set_extmark(page.buf, drawn, row, 0, { end_row = row + 1, end_col = 0, hl_group = colours[kind], hl_eol = true })
    end
  end
  if vim.api.nvim_get_current_buf() ~= page.buf then
    page.before, page.last = vim.api.nvim_get_current_tabpage(), vim.api.nvim_get_current_win()
  end
  local win = vim.fn.win_findbuf(page.buf)[1]
  if win then
    vim.api.nvim_set_current_win(win)
  else
    vim.cmd("tab sbuffer " .. page.buf)
  end
  vim.api.nvim_win_set_cursor(0, { 1, 0 })
end

-- changes shows the page with the arguments of show, which reach Neovim as
-- values of one call (design.md of change 80, D 4). Before VimEnter, as for a
-- Neovim that d starts, the page waits for it, so that the user's
-- configuration has loaded. In any other mode than normal mode it types
-- <C-\><C-n>, which goes to normal mode from every mode (`:help CTRL-\_CTRL-N`),
-- and shows the page once Neovim has read that, so that the mode ends in the
-- window that the user was in, as with esc there, and the page's keys work
-- (changes requirement "The page opens in normal mode").
function Aphelion.changes(...)
  local args = { ... }
  if vim.v.vim_did_enter == 0 then
    vim.api.nvim_create_autocmd("VimEnter", {
      once = true,
      callback = function()
        vim.schedule(function()
          Aphelion.changes(unpack(args))
        end)
      end,
    })
  elseif vim.api.nvim_get_mode().mode ~= "n" then
    Aphelion.later = function()
      show(unpack(args))
    end
    local keys = vim.api.nvim_replace_termcodes("<C-\\><C-n><Cmd>lua Aphelion.later()<CR>", true, false, true)
    vim.api.nvim_feedkeys(keys, "n", false)
  else
    show(...)
  end
end

-- closeChanges closes the page when it is open, as q does (changes
-- requirement "No page shows changes that are gone"; OD 7).
function Aphelion.closeChanges()
  close()
end

-- record runs the tmux command cmd with this process's id added, which
-- stores it in an option of the Neovim's pane, so that quitting can end
-- this process also when it does not answer or does not end by itself
-- (requirement "Nothing of the window runs after quitting"). From Neovim
-- 0.10 on, --cmd runs in the process with the buffers, which Neovim's TUI
-- in the pane starts as a process of its own. The tmux commands after
-- follow, which tell that the process is recorded; by then its socket takes
-- calls, as --listen opens it before --cmd runs (tried with Neovim 0.7.0 and
-- 0.11.6, 2026-12-28).
function Aphelion.record(cmd, after)
  table.insert(cmd, tostring(vim.fn.getpid()))
  vim.fn.system(vim.list_extend(cmd, after))
end

-- drawn runs the tmux command cmd, which draws the window again, once
-- Neovim has drawn its first screen, after every other VimEnter handler.
-- tmux before 3.6 draws no pane's output while it shows a message, so
-- without it a Neovim that starts while the message of alt-n stands would
-- stay blank until the next key (requirement "alt-n on a session started
-- elsewhere says where it is answered"; ADR 0057).
function Aphelion.drawn(cmd)
  vim.api.nvim_create_autocmd("VimEnter", {
    once = true,
    callback = function()
      vim.schedule(function()
        vim.cmd("redraw")
        vim.fn.system(cmd)
      end)
    end,
  })
end
