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
    typescriptreact = { "Class", "Function", "Interface", "Method", "Variable" },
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
