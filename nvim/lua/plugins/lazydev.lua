-- Neovim 設定の編集時に lua_ls へ型情報を渡す
require("lazydev").setup({
  library = {
    { path = "${3rd}/luv/library", words = { "vim%.uv" } },
    { path = "nvim-lspconfig", words = { "lspconfig.settings" } },
  },
})
