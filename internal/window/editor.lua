-- aphelion's part of each Neovim the window starts. The binary holds this
-- file and gives it to Neovim with --cmd, before the user's configuration
-- loads, so nothing is written into that configuration (design.md D3 of
-- change 79, ADR 0023). The question about unsaved buffers and the
-- record of the process's id are added to the table Aphelion.
Aphelion = {}

-- keys maps each of keys, {lhs, split, desc, edge}, in normal mode: it
-- moves to Neovim's split in the direction split, and from the last split
-- that way runs the tmux command edge, when there is one, and otherwise
-- does what the key did before aphelion's mapping (was). The mappings are
-- made once the user's configuration and every other VimEnter handler have
-- run, so they replace the user's own normal-mode mappings of these keys
-- and no other mode's (requirements "ctrl-h and ctrl-l in Neovim go through
-- its splits first" and "ctrl-l in Neovim's rightmost split works as without
-- aphelion"; draft ADR 0058).
function Aphelion.keys(keys)
  local function codes(s)
    return vim.api.nvim_replace_termcodes(s, true, true, true)
  end
  -- before is the global normal-mode mapping of lhs that aphelion's
  -- replaces, the user's own or Neovim's default, nil without one.
  -- nvim_get_keymap lists no buffer-local mapping, which wins over
  -- aphelion's in its buffer anyway, and gives a Lua callback as a function,
  -- which maparg() of Neovim 0.7.0 gives only as a number.
  local function before(lhs)
    for _, m in ipairs(vim.api.nvim_get_keymap("n")) do
      if codes(m.lhs) == codes(lhs) then
        return m
      end
    end
  end
  -- was does what the mapping m did: it calls its Lua callback, or types its
  -- right-hand side, the result of either for an <expr> mapping, remapped
  -- unless m is noremap, before the keys typed after lhs. Without m it runs
  -- Neovim's own lhs.
  local function was(m, lhs)
    if not m then
      vim.cmd("normal! " .. codes(lhs))
      return
    end
    local typed
    if m.callback then
      typed = m.callback()
      if m.expr ~= 1 then
        return
      end
      if m.replace_keycodes == 1 then
        typed = codes(typed)
      end
    elseif m.expr == 1 then
      typed = vim.fn.eval(m.rhs)
    else
      typed = codes(m.rhs)
    end
    vim.api.nvim_feedkeys(typed, m.noremap == 1 and "ni" or "mi", false)
  end
  local function move(k, m)
    return function()
      if vim.fn.winnr() ~= vim.fn.winnr(k.split) then
        vim.cmd("wincmd " .. k.split)
      elseif k.edge then
        vim.fn.system(k.edge)
      else
        was(m, k.lhs)
      end
    end
  end
  vim.api.nvim_create_autocmd("VimEnter", {
    once = true,
    callback = function()
      vim.schedule(function()
        for _, k in ipairs(keys) do
          vim.keymap.set("n", k.lhs, move(k, before(k.lhs)), { desc = k.desc })
        end
      end)
    end,
  })
end

-- unsaved returns, as a JSON list, the name of each buffer with edits that
-- :qa would refuse to throw away, relative to the working folder or the
-- home folder where it is below them. The list asks it before quitting
-- (requirement "Quitting asks and closes everything").
function Aphelion.unsaved()
  local names = {}
  for _, b in ipairs(vim.api.nvim_list_bufs()) do
    local kind = vim.bo[b].buftype
    if vim.bo[b].modified and (kind == "" or kind == "acwrite") then
      local name = vim.api.nvim_buf_get_name(b)
      table.insert(names, name == "" and "[No Name]" or vim.fn.fnamemodify(name, ":~:."))
    end
  end
  return vim.fn.json_encode(names)
end

-- record runs the tmux command cmd with this process's id added, which
-- stores it in an option of the Neovim's pane, so that quitting can end
-- this process also when it does not answer or does not end by itself
-- (requirement "Nothing of the window runs after quitting"). From Neovim
-- 0.10 on, --cmd runs in the process with the buffers, which Neovim's TUI
-- in the pane starts as a process of its own.
function Aphelion.record(cmd)
  table.insert(cmd, tostring(vim.fn.getpid()))
  vim.fn.system(cmd)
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
