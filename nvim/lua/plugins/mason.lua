-- サーバー・ツールの導入主体。nvim-lspconfig(有効化)・conform・nvim-lint・treesitter・dap は
-- 導入せず、必要なものをここへ列挙する。
local ensure_installed = {
  -- LSP サーバー
  "gopls",
  "lua-language-server",
  "marksman", -- <leader>mo のアウトラインピッカーに必要
  "typescript-language-server",
  "vue-language-server",
  "pyright",
  "ruff",
  "dockerfile-language-server",
  "helm-ls",
  "json-lsp",
  "terraform-ls",
  "tflint", -- `tflint --langserver` の LSP として動く
  "yaml-language-server",
  -- フォーマッタ・リンタ
  "black",
  "isort",
  "shfmt",
  "stylua",
  "goimports",
  "golangci-lint",
  "hadolint",
  -- デバッガ
  "delve",
  -- nvim-treesitter(main)が parser を入れるのに使う CLI
  "tree-sitter-cli",
}

return {
  "mason-org/mason.nvim",
  cmd = "Mason",
  build = ":MasonUpdate",
  config = function()
    require("mason").setup()
    local mr = require("mason-registry")

    -- 入れた LSP サーバーを、その ft の読込済みバッファ全部で起動させるため FileType を再発火する
    mr:on("package:install:success", function(pkg)
      local server = pkg.spec.neovim and pkg.spec.neovim.lspconfig
      if not server then
        return
      end
      vim.defer_fn(function()
        if not vim.lsp.is_enabled(server) then
          return
        end
        local filetypes = vim.lsp.config[server].filetypes or {}
        for _, buf in ipairs(vim.api.nvim_list_bufs()) do
          if vim.api.nvim_buf_is_loaded(buf) and vim.tbl_contains(filetypes, vim.bo[buf].filetype) then
            vim.api.nvim_exec_autocmds("FileType", { buffer = buf, modeline = false })
          end
        end
      end, 100)
    end)

    mr.refresh(function()
      for _, tool in ipairs(ensure_installed) do
        local ok, p = pcall(mr.get_package, tool)
        if ok and not p:is_installed() and not p:is_installing() then
          p:install()
        end
      end
    end)
  end,
}
