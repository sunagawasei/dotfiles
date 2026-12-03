-- 補完は blink-copilot 経由。copilot.lua 自身のインライン提案とパネルは使わない
require("copilot").setup({
  suggestion = { enabled = false },
  panel = { enabled = false },
  filetypes = {
    markdown = true,
    help = true,
  },
})
