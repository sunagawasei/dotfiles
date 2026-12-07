-- コマンドライン・LSP ドキュメントの UI
require("noice").setup({
  messages = {
    enabled = false, -- Neovim 標準のモード表示とメッセージを使う
  },
  lsp = {
    override = {
      ["vim.lsp.util.convert_input_to_markdown_lines"] = true,
      ["vim.lsp.util.stylize_markdown"] = true,
      ["cmp.entry.get_documentation"] = true,
    },
  },
  presets = {
    bottom_search = true,
    command_palette = true,
    lsp_doc_border = true,
  },
})

-- <c-b> は LSP のドキュメント窓が開いているときだけスクロールに使い、無ければ通常の <c-b>
vim.keymap.set("n", "<c-b>", function()
  if not require("noice.lsp").scroll(-4) then
    return "<c-b>"
  end
end, { silent = true, expr = true, desc = "Scroll Backward" })
