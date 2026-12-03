-- setup が起動時に git remote と gh auth token を同期実行して約220ms かかるため、
-- 初めて :Pipeline を使うときまで setup しない。
vim.api.nvim_create_user_command("Pipeline", function(a)
  require("pipeline").setup({
    split = {
      win_options = {
        foldmethod = "indent",
        foldenable = true,
        foldlevel = 99,
        foldcolumn = "1",
      },
    },
  })
  -- setup が本物の :Pipeline を定義し直すので、同じ引数で呼び直す
  vim.cmd({ cmd = "Pipeline", args = a.fargs })
end, {
  nargs = "?",
  complete = function()
    return { "open", "close", "toggle", "remote" }
  end,
})
