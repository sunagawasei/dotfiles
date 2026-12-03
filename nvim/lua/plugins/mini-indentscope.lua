-- カーソル位置のインデントスコープを描画し、ii/ai/[i/]i のテキストオブジェクトを足す
return {
  "nvim-mini/mini.indentscope",
  version = false,
  event = { "BufReadPost", "BufNewFile", "BufWritePre" },
  opts = {
    symbol = "│",
    options = { try_as_border = true },
  },
  init = function()
    vim.api.nvim_create_autocmd("FileType", {
      pattern = { "help", "lazy", "mason", "toggleterm" },
      callback = function()
        vim.b.miniindentscope_disable = true
      end,
    })
  end,
}
