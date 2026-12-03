-- 現在位置(Markdown は見出し、コード対応言語はシンボル)を各ウィンドウの上端 1 行に出す。ファイルのパスは出さない
local default_enable = require("dropbar.configs").opts.bar.enable

-- dropbar 同梱の Markdown ソースは、最初の解析で打ち切った次の行の見出しを飛ばして親しか出さない
local function markdown_headings(buf, win, cursor)
  local configs = require("dropbar.configs")
  local stack, fenced = {}, false
  for lnum, line in ipairs(vim.api.nvim_buf_get_lines(buf, 0, cursor[1], false)) do
    if line:match("^```") or line:match("^~~~") then
      fenced = not fenced
    elseif not fenced then
      local marks, title = line:match("^(#+)%s+(.*)")
      if marks and #marks <= 6 then
        while #stack > 0 and stack[#stack].level >= #marks do
          table.remove(stack)
        end
        stack[#stack + 1] = { level = #marks, name = title, lnum = lnum }
      end
    end
  end
  local symbols = {}
  for _, h in ipairs(stack) do
    local kind = "MarkdownH" .. h.level
    symbols[#symbols + 1] = require("dropbar.bar").dropbar_symbol_t:new({
      buf = buf,
      win = win,
      name = h.name,
      icon = configs.opts.icons.kinds.symbols[kind],
      name_hl = "DropBarKind" .. kind,
      icon_hl = "DropBarIconKind" .. kind,
    })
  end
  return symbols
end

require("dropbar").setup({
  bar = {
    -- 通常の :terminal に付けると、端末アプリが使える行数が 1 行減る
    enable = function(buf, win, info)
      if vim.bo[buf].buftype == "terminal" then
        return false
      end
      return default_enable(buf, win, info)
    end,
    sources = function(buf)
      local sources = require("dropbar.sources")
      if vim.bo[buf].ft == "markdown" then
        return { { get_symbols = markdown_headings } }
      end
      return { require("dropbar.utils").source.fallback({ sources.lsp, sources.treesitter }) }
    end,
  },
})
