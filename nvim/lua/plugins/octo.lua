require("octo").setup({
  picker = "fzf-lua",
})

vim.ui.select = require("utils.octo_select")(vim.ui.select)

-- Guard against async callbacks firing after the user already closed the buffer.
-- octo/init.lua:111 calls nvim_buf_call(bufnr, ...) inside a vim.schedule callback;
-- if bufnr is destroyed before the gh API responds, Neovim raises "Invalid buffer id".
-- Remove this patch once the fix is merged upstream (pwntester/octo.nvim).
local octo = require("octo")
local utils = require("octo.utils")
local uri = require("octo.uri")
octo.load_buffer = function(lopts)
  lopts = lopts or {}
  local bufnr = lopts.bufnr or vim.api.nvim_get_current_buf()
  local cursor_pos = vim.api.nvim_win_get_cursor(0)
  local bufname = vim.fn.bufname(bufnr)
  local buffer_info = uri.parse(bufname)
  if buffer_info == nil then
    utils.print_err("Cannot parse buffer name: " .. bufname)
    return
  end
  local repo, kind, id, hostname =
    buffer_info.repo, buffer_info.kind, buffer_info.id, buffer_info.hostname

  octo.load(repo, kind, id, hostname, function(obj)
    if not vim.api.nvim_buf_is_valid(bufnr) then
      return
    end
    vim.api.nvim_buf_call(bufnr, function()
      octo.create_buffer(kind, obj, repo, false, hostname)
      local lines = vim.api.nvim_buf_line_count(bufnr)
      local new_cursor_pos = {
        math.min(cursor_pos[1], lines),
        math.max(0, cursor_pos[2] - 1),
      }
      vim.api.nvim_win_set_cursor(0, new_cursor_pos)
      if lopts.verbose then
        utils.info(string.format("Loaded %s/%s/%d", repo, kind, id))
      end
    end)
  end)
end

-- API の mergedBy が null (vim.NIL) のマージ済み PR で writers.lua が落ちるため、代わりの値を渡す。
local writers = require("octo.ui.writers")
local write_details = writers.write_details
writers.write_details = function(bufnr, obj, ...)
  if obj.mergedBy == vim.NIL then
    obj = vim.tbl_extend("force", obj, { mergedBy = { login = "unknown" } })
  end
  return write_details(bufnr, obj, ...)
end

local picker = require("octo.picker")
picker.users = require("utils.octo_users")

-- Octo は一覧の起動時にアクションを組み立てる。Issue・PR 一覧だけで URL コピーを外す。
local function with_list_actions(list, configure)
  return function(opts)
    local fzf_actions = require("octo.pickers.fzf-lua.pickers.fzf_actions")
    local common_open_actions = fzf_actions.common_open_actions
    fzf_actions.common_open_actions = function(entries)
      local actions = common_open_actions(entries)
      actions["ctrl-y"] = nil
      if configure then
        configure(entries, actions)
      end
      return actions
    end

    local ok, err = pcall(list, opts)
    fzf_actions.common_open_actions = common_open_actions
    if not ok then
      error(err, 0)
    end
  end
end

picker.issues = with_list_actions(picker.issues)
picker.prs = with_list_actions(picker.prs, function(entries, actions)
  -- 固定版の Octo ではスタック表示の接尾辞が検索キーに含まれない (pwntester/octo.nvim#1586)。
  setmetatable(entries, {
    __index = function(items, line)
      local key = type(line) == "string" and line:match("^(.*)  ⧉ %d+/%d+$")
      return key and rawget(items, key)
    end,
  })
  actions["ctrl-g"] = function(selected)
    local entry = entries[selected[1]]
    if entry then
      require("utils.gh_hunk").open_pr_diff(entry.repo, entry.value)
    end
  end
end)

vim.keymap.set("n", "<leader>gp", function()
  picker.prs()
end, { desc = "GitHub Pull Requests (open)" })

vim.keymap.set("n", "<leader>gP", function()
  picker.prs({ states = { "OPEN", "MERGED", "CLOSED" } })
end, { desc = "GitHub Pull Requests (all)" })

vim.keymap.set("n", "<leader>gi", function()
  picker.issues()
end, { desc = "GitHub Issues (open)" })

vim.keymap.set("n", "<leader>gI", function()
  picker.issues({ states = { "OPEN", "CLOSED" } })
end, { desc = "GitHub Issues (all)" })
