-- Neovim 設定の編集時に lua_ls へ型情報を渡す
return {
  "folke/lazydev.nvim",
  ft = "lua",
  cmd = "LazyDev",
  opts = {
    library = {
      { path = "${3rd}/luv/library", words = { "vim%.uv" } },
      { path = "lazy.nvim", words = { "LazySpec" } },
      { path = "nvim-lspconfig", words = { "lspconfig.settings" } },
    },
  },
}
