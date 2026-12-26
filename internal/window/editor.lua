-- aphelion's part of each Neovim the window starts. The binary holds this
-- file and gives it to Neovim with --cmd, before the user's configuration
-- loads, so nothing is written into that configuration (design.md D3 of
-- change 79, draft ADR 0023). The question about unsaved buffers is added
-- to the table Aphelion.
Aphelion = {}

-- keys maps each of keys, {lhs, split, desc, edge}, in normal mode: it
-- moves to Neovim's split in the direction split, and from the last split
-- that way runs the tmux command edge, when there is one. The mappings are
-- made once the user's configuration and every other VimEnter handler have
-- run, so they replace the user's own normal-mode mappings of these keys
-- and no other mode's (requirement "ctrl-h and ctrl-l in Neovim go through
-- its splits first").
function Aphelion.keys(keys)
  local function move(k)
    return function()
      if vim.fn.winnr() ~= vim.fn.winnr(k.split) then
        vim.cmd("wincmd " .. k.split)
      elseif k.edge then
        vim.fn.system(k.edge)
      end
    end
  end
  vim.api.nvim_create_autocmd("VimEnter", {
    once = true,
    callback = function()
      vim.schedule(function()
        for _, k in ipairs(keys) do
          vim.keymap.set("n", k.lhs, move(k), { desc = k.desc })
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
