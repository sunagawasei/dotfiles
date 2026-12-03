-- ピッカーを開いた時点のカーソル行に最も近いシンボルへ選択を移す on_complete callback。
-- telescope の symbol item は LSP の selectionRange(名前の範囲)なので、宣言行の上に
-- いないときは「カーソル行以前で最後の宣言」に落ちる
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

-- シンボルピッカーに出す kind。false の filetype は絞り込まない(nil)
local kind_default = {
  "Class",
  "Constructor",
  "Enum",
  "Field",
  "Function",
  "Interface",
  "Method",
  "Module",
  "Namespace",
  "Package",
  "Property",
  "Struct",
  "Trait",
}
local kind_filter = {
  markdown = false,
  help = false,
  json = false,
  jsonc = false,
  yaml = false,
  -- lua_ls は Package を制御構文に使うので外す
  lua = vim.tbl_filter(function(kind)
    return kind ~= "Package"
  end, kind_default),
}

local function get_kind_filter()
  local filter = kind_filter[vim.bo.filetype]
  if filter == false then
    return nil
  end
  return filter or kind_default
end

-- <leader>ss と markdown の <leader>mo が共有する
local function document_symbols()
  local opts = {
    symbols = get_kind_filter(),
    -- 1未満は results ウィンドウ幅に対する比率
    symbol_width = 0.7,
    -- gen_from_lsp_symbols は生成時に一度だけ hidden を判定する。telescope が
    -- picker 生成の直前に立てる path_display より前に作るので、自分で明示する
    path_display = { "hidden" },
    on_complete = { cursor_follower(vim.api.nvim_win_get_cursor(0)[1] - 1) },
  }
  -- `(recv).name` 形の symbol 名を返すのは gopls だけとは限らないので、Go に限る
  if vim.bo.filetype == "go" then
    local inner = require("telescope.make_entry").gen_from_lsp_symbols(opts)
    opts.entry_maker = function(item)
      item.text = require("util.lsp_symbol_name").strip_receiver(item.text)
      return inner(item)
    end
  end
  require("telescope.builtin").lsp_document_symbols(opts)
end

return {
  "nvim-telescope/telescope.nvim",
  dependencies = { "nvim-lua/plenary.nvim" },
  cmd = "Telescope",
  keys = {
    {
      "<leader>ss",
      document_symbols,
      desc = "LSP Symbols (Telescope)",
    },
    {
      "<leader>mo",
      document_symbols,
      ft = "markdown",
      desc = "Markdown outline",
    },
    {
      "<leader>gl",
      function()
        require("telescope.builtin").git_commits({ cwd = vim.fs.root(0, ".git") })
      end,
      desc = "Git Log",
    },
    {
      "<leader>:",
      function()
        require("telescope.builtin").command_history()
      end,
      desc = "Command History (Telescope)",
    },
    {
      "<leader>sh",
      function()
        require("telescope.builtin").help_tags()
      end,
      desc = "Help Pages (Telescope)",
    },
  },
  -- 既定の preview_cutoff = 120 だと 120桁未満の幅でプレビューが畳まれる
  opts = { defaults = { layout_config = { horizontal = { preview_cutoff = 1 } } } },
}
