require("render-markdown").setup({
  preset = "lazy",
  -- 旧構成の対象 filetype を保つ(preset "lazy" の既定は norg・rmd・org・codecompanion を含む)
  file_types = { "markdown", "gitcommit" },
  enabled = true, -- 編集時インラインレンダリングをデフォルト有効
  -- カーソル行だけ生のソースに戻すと、行頭と折り返しの位置が行を移るたびに動く
  anti_conceal = { enabled = false },
  heading = {
    width = "block", -- 背景を見出し文字幅に制限（デフォルト "full" = 画面右端まで）
  },
})

vim.api.nvim_create_autocmd("FileType", {
  group = vim.api.nvim_create_augroup("render_markdown_keys", { clear = true }),
  pattern = "markdown",
  callback = function(ev)
    vim.keymap.set("n", "<leader>mr", "<cmd>RenderMarkdown toggle<cr>", {
      buffer = ev.buf,
      desc = "Toggle Inline Markdown Render",
    })
    vim.keymap.set("n", "<leader>mR", "<cmd>RenderMarkdown reload<cr>", {
      buffer = ev.buf,
      desc = "Reload Inline Markdown Render",
    })
  end,
})
