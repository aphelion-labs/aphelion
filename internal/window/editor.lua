-- aphelion's part of each Neovim the window starts. The binary holds this
-- file and gives it to Neovim with --cmd, before the user's configuration
-- loads, so nothing is written into that configuration (design.md D3 of
-- change 79, ADR 0023). The question about unsaved buffers and the
-- record of the process's id are added to the table Aphelion.
Aphelion = {}

-- keys maps each of keys, {lhs, split, desc, edge}, in normal mode: it
-- moves to Neovim's split in the direction split, and from the last split
-- that way runs the tmux command edge, when there is one, and otherwise
-- gives the key back (giveBack). The mappings are made once the user's
-- configuration and every other VimEnter handler have run, so they replace
-- the user's own normal-mode mappings of these keys and no other mode's
-- (requirements "ctrl-h and ctrl-l in Neovim go through its splits first"
-- and "ctrl-l in Neovim's rightmost split works as without aphelion"; draft
-- ADR 0058).
function Aphelion.keys(keys)
  local function last(k)
    return vim.fn.winnr() == vim.fn.winnr(k.split)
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
      -- Unknown to 0.7.0; 0.13.0 reports 0 for every mapping, and 0 is true
      -- in Lua, so only 1 is handed on (issue 147).
      replace_keycodes = m.replace_keycodes == 1 or nil,
      script = m.script == 1,
      silent = m.silent == 1,
    })
  end
  -- giveBack maps k.lhs so that in the last split Neovim itself runs users,
  -- the global mapping that aphelion's replaces, or its own key without
  -- one. For that aphelion's mapping types plug, which puts users back in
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
      return last(k) and plug or "<Cmd>wincmd " .. k.split .. "<CR>"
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
          if k.edge then
            vim.keymap.set("n", k.lhs, function()
              if last(k) then
                vim.fn.system(k.edge)
              else
                vim.cmd("wincmd " .. k.split)
              end
            end, { desc = k.desc })
          else
            giveBack(k)
          end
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
