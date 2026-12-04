-- メッセージ・コマンドライン・LSP ドキュメントの UI
require("noice").setup({
  messages = {
    view_error = "error_notification",
  },
  views = {
    error_notification = {
      view = "mini",
      timeout = 10000,
      zindex = 61, -- 通常の通知が重なってもエラーを手前に出す。
    },
  },
  lsp = {
    override = {
      ["vim.lsp.util.convert_input_to_markdown_lines"] = true,
      ["vim.lsp.util.stylize_markdown"] = true,
      ["cmp.entry.get_documentation"] = true,
    },
  },
  routes = {
    {
      filter = {
        event = "msg_show",
        any = {
          { find = "%d+L, %d+B" },
          { find = "; after #%d+" },
          { find = "; before #%d+" },
        },
      },
      view = "mini",
    },
  },
  presets = {
    bottom_search = true,
    command_palette = true,
    long_message_to_split = true,
    lsp_doc_border = true,
  },
})

-- <c-b> は LSP のドキュメント窓が開いているときだけスクロールに使い、無ければ通常の <c-b>
vim.keymap.set("n", "<c-b>", function()
  if not require("noice.lsp").scroll(-4) then
    return "<c-b>"
  end
end, { silent = true, expr = true, desc = "Scroll Backward" })
