-- 現在位置(Markdown は見出し、コード対応言語はシンボル)を各ウィンドウの上端 1 行に出す。ファイルのパスは出さない
local default_enable = require("dropbar.configs").opts.bar.enable

-- dropbar 同梱の Markdown ソースは、最初の解析で打ち切った次の行の見出しを飛ばして親しか出さない
local function markdown_headings(buf, win, cursor)
  local configs = require("dropbar.configs")
  local stack = {}
  for _, heading in ipairs(require("util.outline_symbols").markdown(buf, cursor[1])) do
    while #stack > 0 and stack[#stack].level >= heading.level do
      table.remove(stack)
    end
    stack[#stack + 1] = heading
  end
  local symbols = {}
  local symbol = require("dropbar.bar").dropbar_symbol_t
  for _, heading in ipairs(stack) do
    local kind = heading.kind
    symbols[#symbols + 1] = symbol:new({
      buf = buf,
      win = win,
      name = heading.name,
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
