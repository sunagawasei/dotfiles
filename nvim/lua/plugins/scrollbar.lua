local p = require("config.palette").colors
local colors = {
  thumb = p.mid_gray,       -- blues_slates.slate_mid
  search = p.operator,      -- semantic.operator
  error = p.diagnostic_error, -- semantic.error
  warn = p.diagnostic_warn,   -- semantic.warning
  info = p.diagnostic_info,   -- semantic.info
  hint = p.diagnostic_hint,   -- semantic.hint
  misc = p.light_gray,      -- foregrounds.dim (ハンドル上でも視認可能)
  GitAdd = p.git_added,       -- git.added
  GitChange = p.git_changed, -- git.changed
  GitDelete = p.git_deleted, -- git.deleted
}

-- 除外 buffer(Oil 等)経由で戻ると、Neovim が保存済みの予約付き numberwidth を復元し、
-- nvim-scrollbar がそれを元の値として記録して往復ごとに左余白が増える。復元直後に既定値へ戻す。
vim.api.nvim_create_autocmd("BufWinEnter", {
  group = vim.api.nvim_create_augroup("scrollbar_numberwidth_reset", { clear = true }),
  callback = function()
    local wrapper = 'require("scrollbar.renderer")._statuscolumn'
    if vim.wo.statuscolumn:find(wrapper, 1, true) and vim.wo.numberwidth ~= vim.go.numberwidth then
      vim.wo.numberwidth = vim.go.numberwidth
    end
  end,
})

require("scrollbar").setup({
  exclude = {
    buftypes = { "terminal", "nofile", "quickfix", "prompt" },
    filetypes = { "mason" },
  },
  providers = {
    cursor = false,
    diagnostic = true,
    gitsigns = true,
    marks = false,
    search = false,
  },
  scrollbar = {
    visibility = "all",
    hide_if_all_visible = true,
    unit = "screenline",
    throttle_ms = 100,
    mouse = false,
    hide_on_cursor = false,
    layout = { columns = { { "thumb", "marks" } } },
    -- 右側に置くときは本文の幅を保ち、空のスクロールバーの下を透かす。
    overlap = { reserve = false, show_through = 1 },
    thumb = { text = " ", blend = 0, highlight = { bg = colors.thumb } },
    profiles = {
      {
        match = {
          when = function(context)
            return vim.wo[context.winid].wrap
          end,
        },
        -- 折り返すウィンドウでは本文に重ならないよう行番号の左に置く。
        placement = { anchor = "NW", gutter = "outer" },
        -- 全行が収まるときも余白を維持し、つまみだけを隠す。
        hide_if_all_visible = false,
      },
    },
  },
  marks = {
    Error = { highlight = { fg = colors.error }, text = { "-", "=" } },
    Warn = { highlight = { fg = colors.warn }, text = { "-", "=" } },
    Info = { highlight = { fg = colors.info }, text = { "-", "=" } },
    Hint = { highlight = { fg = colors.hint }, text = { "-", "=" } },
    Misc = { highlight = { fg = colors.misc }, text = { "-", "=" } },
    Search = { highlight = { fg = colors.search }, text = { "-", "=" } },
    GitAdd = { highlight = { fg = colors.GitAdd }, text = "┆" },
    GitChange = { highlight = { fg = colors.GitChange }, text = "┆" },
    GitDelete = { highlight = { fg = colors.GitDelete }, text = "▁" },
  },
})
