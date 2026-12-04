-- Octoの一覧pickerが張る<C-r>(gh pr merge)と<C-y>(URLコピー)を外す。
-- <C-r>は確認なしで即マージされ、repoも渡さないため。<C-y>は廃止した操作。
-- OctoのmappingはConfigでは無効にできない(lhsが空だとtelescopeが拒否する)ので、
-- Octoが張った後に呼ばれるattach_mappingsでbuffer-localのキーを消す
local function drop_octo_keys(prompt_bufnr)
  for _, mode in ipairs({ "i", "n" }) do
    for _, lhs in ipairs({ "<C-r>", "<C-y>" }) do
      pcall(vim.keymap.del, mode, lhs, { buffer = prompt_bufnr })
    end
  end
end

local function issue_mappings(prompt_bufnr)
  drop_octo_keys(prompt_bufnr)
  return true
end

-- PR一覧でhunkにdiffを開く。<C-g>はTelescopeの既定とOctoの一覧のキー
-- (<C-b>/<C-o>/<C-e>)のどれとも重ならない。Enterの既定(PRバッファを開く)は変わらない
local function pr_mappings(prompt_bufnr, map)
  drop_octo_keys(prompt_bufnr)
  local function open_diff(bufnr)
    local entry = require("telescope.actions.state").get_selected_entry()
    if not entry then
      return
    end
    require("telescope.actions").close(bufnr)
    require("utils.gh_hunk").open_pr_diff(entry.obj.repository.nameWithOwner, entry.obj.number)
  end
  map("i", "<C-g>", open_diff)
  map("n", "<C-g>", open_diff)
  return true
end

require("octo").setup({
  picker = "telescope",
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

vim.keymap.set("n", "<leader>gp", function()
  require("octo.picker").prs({ attach_mappings = pr_mappings })
end, { desc = "GitHub Pull Requests (open)" })

vim.keymap.set("n", "<leader>gP", function()
  require("octo.picker").prs({
    states = { "OPEN", "MERGED", "CLOSED" },
    attach_mappings = pr_mappings,
  })
end, { desc = "GitHub Pull Requests (all)" })

local function list_issues(states)
  local opts = { states = states }
  require("octo.picker").issues(opts)
  -- Octo は opts を GraphQL の検索条件に展開した後、応答時に Telescope へ渡す。
  opts.attach_mappings = issue_mappings
end

vim.keymap.set("n", "<leader>gi", function()
  list_issues({ "OPEN" })
end, { desc = "GitHub Issues (open)" })

vim.keymap.set("n", "<leader>gI", function()
  list_issues({ "OPEN", "CLOSED" })
end, { desc = "GitHub Issues (all)" })
