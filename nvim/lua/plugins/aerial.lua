local local_names_cache = {}

-- 相対パスか @/ から import した名前と、同じファイルで定義した名前を自作とみなす
local function local_names(buf)
  local tick = vim.api.nvim_buf_get_changedtick(buf)
  local cached = local_names_cache[buf]
  if cached and cached.tick == tick then
    return cached.names
  end

  local names = {}
  local function collect(node)
    if node:type() == "identifier" then
      names[vim.treesitter.get_node_text(node, buf)] = true
    end
    for child in node:iter_children() do
      collect(child)
    end
  end

  local root = vim.treesitter.get_parser(buf):parse()[1]:root()
  for node in root:iter_children() do
    if node:type() == "export_statement" then
      node = node:field("declaration")[1] or node
    end
    if node:type() == "import_statement" then
      local source = node:field("source")[1]
      local path = source and vim.treesitter.get_node_text(source, buf):sub(2, -2) or ""
      if path:match("^%.") or path:match("^@/") then
        for child in node:iter_children() do
          if child:type() == "import_clause" then
            collect(child)
          end
        end
      end
    elseif node:type() == "function_declaration" or node:type() == "class_declaration" then
      local name = node:field("name")[1]
      if name then
        names[vim.treesitter.get_node_text(name, buf)] = true
      end
    elseif node:type() == "lexical_declaration" then
      for child in node:iter_children() do
        local name = child:field("name")[1]
        if name then
          collect(name)
        end
      end
    end
  end

  local_names_cache[buf] = { tick = tick, names = names }
  return names
end

require("aerial").setup({
  lazy_load = false,
  backends = {
    _ = { "lsp", "treesitter", "asciidoc", "man" },
    markdown = { "treesitter", "markdown" },
    -- ts_ls はプロパティや分割代入まで返し、定義が埋もれる
    typescriptreact = { "treesitter" },
  },
  filter_kind = {
    _ = false,
    typescriptreact = { "Class", "Function", "Interface", "Method", "Struct", "Variable" },
  },
  post_parse_symbol = function(buf, symbol, ctx)
    -- 長いレシーバ名がメソッド名の表示を押し出さないようにする
    if ctx.backend_name == "lsp" and vim.bo[buf].filetype == "go" and symbol.kind == "Method" then
      symbol.name = symbol.name:match("^%(.-%)%.(.+)$") or symbol.name
    end
    -- 変数はトップレベルの定数だけ残す
    if vim.bo[buf].filetype == "typescriptreact" and symbol.kind == "Variable" then
      return symbol.parent == nil
    end
    -- JSX は自作コンポーネントだけ残す
    if vim.bo[buf].filetype == "typescriptreact" and symbol.kind == "Struct" then
      if not local_names(buf)[symbol.name] then
        return false
      end
      symbol.name = "<" .. symbol.name .. ">"
    end
  end,
})

local function document_outline()
  require("telescope").extensions.aerial.aerial({ show_columns = "symbols" })
end

vim.keymap.set("n", "<leader>ss", document_outline, { desc = "Document Outline (Aerial)" })

vim.api.nvim_create_autocmd("FileType", {
  group = vim.api.nvim_create_augroup("aerial_keys", { clear = true }),
  pattern = "markdown",
  callback = function(ev)
    vim.keymap.set("n", "<leader>mo", document_outline, { buffer = ev.buf, desc = "Markdown outline" })
  end,
})
