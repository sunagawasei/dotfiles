-- カーソル行を含む項目を選ぶ。該当しないときは直前の項目を選ぶ
local function cursor_follower(row)
  local done = false
  return function(picker)
    if done then
      return
    end
    done = true
    -- 打鍵済みなら選択を動かさない
    if picker.closed or picker:_get_prompt() ~= "" then
      return
    end

    local manager = picker.manager
    local items = {}
    for i = 1, manager and manager:num_results() or 0 do
      local entry = manager:get_entry(i)
      local item = entry and entry.value
      if type(item) == "table" and item.lnum then
        local col = item.col or 1
        items[#items + 1] = {
          index = i,
          pos = { item.lnum, col },
          range = {
            start = { line = item.lnum - 1, character = col - 1 },
            ["end"] = { line = (item.end_lnum or item.lnum) - 1, character = (item.end_col or col) - 1 },
          },
        }
      end
    end

    -- select_index の fallback は pos 昇順を前提にするので、表示順に依存しないよう自分で並べる
    table.sort(items, function(a, b)
      if a.pos[1] ~= b.pos[1] then
        return a.pos[1] < b.pos[1]
      end
      return a.pos[2] < b.pos[2]
    end)

    local idx = require("util.lsp_symbol_cursor").select_index(items, row)
    if idx then
      picker:set_selection(picker:get_row(items[idx].index))
    end
  end
end

local function open_outline(buf, row, items)
  if #items == 0 then
    vim.notify("目次に表示できる項目がありません", vim.log.levels.INFO)
    return
  end

  local name = vim.api.nvim_buf_get_name(buf)
  local conf = require("telescope.config").values
  local display = require("telescope.pickers.entry_display").create({
    separator = " ",
    items = { { width = 0.7 }, { remaining = true } },
  })
  local opts = {
    on_complete = { cursor_follower(row) },
  }
  require("telescope.pickers")
    .new(opts, {
      prompt_title = "Document Outline",
      finder = require("telescope.finders").new_table({
        results = items,
        entry_maker = function(item)
          local kind = item.kind:gsub("^MarkdownH", "H")
          return {
            value = item,
            ordinal = item.name .. " " .. kind,
            symbol_type = kind,
            display = function()
              return display({ item.name, { kind:lower(), "TelescopeResultsComment" } })
            end,
            bufnr = buf,
            filename = name ~= "" and name or "[No Name]",
            lnum = item.lnum,
            col = item.col,
            text = item.name,
          }
        end,
      }),
      previewer = conf.qflist_previewer(opts),
      sorter = conf.prefilter_sorter({ tag = "symbol_type", sorter = conf.generic_sorter(opts) }),
      push_cursor_on_edit = true,
      push_tagstack_on_edit = true,
    })
    :find()
end

local function lsp_outline(buf, result, encoding)
  local valid = require("dropbar.configs").opts.sources.lsp.valid_symbols
  local is_go = vim.bo[buf].filetype == "go"
  local items = {}
  for _, item in ipairs(vim.lsp.util.symbols_to_items(result or {}, buf, encoding)) do
    if vim.tbl_contains(valid, item.kind) then
      -- 長いレシーバ名が目次のメソッド名を隠さないようにする
      local text = is_go and require("util.lsp_symbol_name").strip_receiver(item.text) or item.text
      item.name = text:match("^%[[^%]]+%]%s(.*)$")
      items[#items + 1] = item
    end
  end
  table.sort(items, function(a, b)
    return a.lnum < b.lnum or (a.lnum == b.lnum and a.col < b.col)
  end)
  return items
end

local function document_symbols()
  local buf, win = vim.api.nvim_get_current_buf(), vim.api.nvim_get_current_win()
  local row = vim.api.nvim_win_get_cursor(win)[1] - 1
  local outline = require("util.outline_symbols")
  if vim.bo[buf].filetype == "markdown" then
    open_outline(buf, row, outline.markdown(buf))
    return
  end

  local method = "textDocument/documentSymbol"
  local client = vim.lsp.get_clients({ bufnr = buf, method = method })[1]
  if client then
    local params = { textDocument = vim.lsp.util.make_text_document_params(buf) }
    local requested = client:request(method, params, function(err, result)
      if vim.api.nvim_get_current_win() ~= win or vim.api.nvim_get_current_buf() ~= buf then
        return
      end
      local items = err and {} or lsp_outline(buf, result, client.offset_encoding)
      open_outline(buf, row, #items > 0 and items or outline.treesitter(buf))
    end, buf)
    if requested then
      return
    end
  end
  open_outline(buf, row, outline.treesitter(buf))
end

-- 既定の preview_cutoff = 120 だと 120桁未満の幅でプレビューが畳まれる
require("telescope").setup({ defaults = { layout_config = { horizontal = { preview_cutoff = 1 } } } })

vim.keymap.set("n", "<leader>ss", document_symbols, { desc = "Document Outline (Telescope)" })

vim.api.nvim_create_autocmd("FileType", {
  group = vim.api.nvim_create_augroup("telescope_keys", { clear = true }),
  pattern = "markdown",
  callback = function(ev)
    vim.keymap.set("n", "<leader>mo", document_symbols, { buffer = ev.buf, desc = "Markdown outline" })
  end,
})

vim.keymap.set("n", "<leader>gl", function()
  require("telescope.builtin").git_commits({ cwd = vim.fs.root(0, ".git") })
end, { desc = "Git Log" })

vim.keymap.set("n", "<leader>:", function()
  require("telescope.builtin").command_history()
end, { desc = "Command History (Telescope)" })

vim.keymap.set("n", "<leader>sh", function()
  require("telescope.builtin").help_tags()
end, { desc = "Help Pages (Telescope)" })
