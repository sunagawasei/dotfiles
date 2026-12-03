-- LSPルートでなくgitルートで検索する。LazyVim.root()はnvim配下で~/.config/nvimに絞られる
local function git_root()
  return vim.fs.root(0, ".git") or vim.uv.cwd()
end

return {
  "dmtrKovalenko/fff.nvim",
  version = "^0.10.6",
  lazy = true,
  build = function()
    require("fff.download").download_or_build_binary()
  end,
  keys = {
    {
      "<leader><space>",
      function()
        require("fff").find_files({ cwd = git_root() })
      end,
      desc = "Find Files (Git Root, fff)",
    },
    {
      "<leader>sg",
      function()
        require("fff").live_grep({ cwd = git_root() })
      end,
      desc = "Grep (Git Root, fff)",
    },
    {
      "<leader>sw",
      function()
        require("fff").live_grep_under_cursor({ cwd = git_root() })
      end,
      mode = { "n", "x" },
      desc = "Word/Selection (Git Root, fff)",
    },
  },
}
