require("render-markdown").setup({
  preset = "lazy",
  -- 旧構成の対象 filetype を保つ(preset "lazy" の既定は norg・rmd・org・codecompanion を含む)
  file_types = { "markdown", "gitcommit" },
  enabled = true, -- 編集時インラインレンダリングをデフォルト有効
  heading = {
    width = "block", -- 背景を見出し文字幅に制限（デフォルト "full" = 画面右端まで）
  },
  overrides = {
    filetype = {
      markdown = {
        render_modes = true,
        anti_conceal = {
          -- mode(1) の完全一致で判定されるため、派生モードも指定する
          disabled_modes = {
            "n", "no", "nov", "noV", "no\22", "niI", "niR", "niV", "nt", "ntT",
            "v", "vs", "V", "Vs", "\22", "\22s", "s", "S", "\19",
            "R", "Rc", "Rx", "Rv", "Rvc", "Rvx",
            "c", "cr", "cv", "cvr", "r", "rm", "r?", "!", "t",
          },
        },
        win_options = { concealcursor = { rendered = "nvic" } },
      },
    },
  },
  on = {
    render = function(ctx)
      -- concealcursor の i は上書きモードにも効くので、挿入モードでだけ外す
      if vim.bo[ctx.buf].filetype == "markdown" and vim.fn.mode() == "i" then
        vim.wo[ctx.win].concealcursor = "nvc"
      end
    end,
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
