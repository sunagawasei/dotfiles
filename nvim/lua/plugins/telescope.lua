-- 既定の preview_cutoff = 120 だと 120桁未満の幅でプレビューが畳まれる
require("telescope").setup({ defaults = { layout_config = { horizontal = { preview_cutoff = 1 } } } })

vim.keymap.set("n", "<leader>gl", function()
  require("telescope.builtin").git_commits({ cwd = vim.fs.root(0, ".git") })
end, { desc = "Git Log" })

vim.keymap.set("n", "<leader>:", function()
  require("telescope.builtin").command_history()
end, { desc = "Command History (Telescope)" })

vim.keymap.set("n", "<leader>sh", function()
  require("telescope.builtin").help_tags()
end, { desc = "Help Pages (Telescope)" })
