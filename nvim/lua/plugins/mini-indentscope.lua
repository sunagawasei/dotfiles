-- カーソル位置のインデントスコープを描画し、ii/ai/[i/]i のテキストオブジェクトを足す
vim.api.nvim_create_autocmd("FileType", {
  pattern = { "help", "mason", "toggleterm" },
  callback = function()
    vim.b.miniindentscope_disable = true
  end,
})

require("mini.indentscope").setup({
  symbol = "│",
  draw = { animation = require("mini.indentscope").gen_animation.none() },
  options = { try_as_border = true },
})
