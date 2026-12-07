require("which-key").setup({
  preset = "helix",
  defer = function(context)
    local defer = context.mode == "V" or context.mode == "<C-V>"
    -- which-key が次の入力を待つ間にも標準のモード表示を描画する。
    if defer and vim.o.showmode then
      vim.schedule(function()
        local mode = vim.api.nvim_get_mode().mode
        if vim.o.showmode and (mode == "V" or mode == "\22") then
          vim.cmd.redraw({ bang = true })
        end
      end)
    end
    return defer
  end,
  spec = {
    {
      mode = { "n", "x" },
      { "<leader><tab>", group = "tabs" },
      { "<leader>c", group = "code" },
      { "<leader>d", group = "debug" },
      { "<leader>f", group = "file/find" },
      { "<leader>g", group = "git" },
      { "<leader>gh", group = "hunks" },
      { "<leader>s", group = "search" },
      { "[", group = "prev" },
      { "]", group = "next" },
      { "g", group = "goto" },
      { "z", group = "fold" },
      {
        "<leader>b",
        group = "buffer",
        expand = function()
          return require("which-key.extras").expand.buf()
        end,
      },
      {
        "<leader>w",
        group = "windows",
        proxy = "<c-w>",
        expand = function()
          return require("which-key.extras").expand.win()
        end,
      },
      { "gx", desc = "Open with system app" },
    },
  },
  -- 遅延を少し設定（0だとtriggerが存在しない瞬間にヒットしやすい）
  delay = 50,
  -- プラグインの設定
  plugins = {
    marks = true, -- shows a list of your marks on ' and `
    registers = true, -- shows your registers on " in NORMAL or <C-r> in INSERT mode
    spelling = {
      enabled = false, -- スペルチェックを無効化
    },
    -- the presets plugin, adds help for a bunch of default keybindings in Neovim
    -- No actual key bindings are created
    presets = {
      operators = false, -- adds help for operators like d, y, ...
      motions = false, -- adds help for motions
      text_objects = false, -- help for text objects triggered after entering an operator
      windows = false, -- default bindings on <c-w>
      nav = false, -- misc bindings to work with windows
      z = false, -- bindings for folds, spelling and others prefixed with z
      g = false, -- bindings for prefixed with g
    },
  },
  -- window設定
  win = {
    -- border = "none", -- none, single, double, shadow
    padding = { 1, 2 }, -- extra window padding [top/bottom, right/left]
    title = false, -- 上枠のタイトルのアイコン(󱁐)が、フォントによって上が欠けて描画される
    wo = {
      winblend = 0, -- 透明度を0に
    },
  },
  -- レイアウト設定
  layout = {
    spacing = 3, -- spacing between columns
    align = "left", -- align columns left, center or right
  },
})
