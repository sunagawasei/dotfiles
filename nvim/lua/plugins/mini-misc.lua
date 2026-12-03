vim.keymap.set("n", "<C-w>z", function()
  require("mini.misc").zoom()
end, { desc = "Toggle Zoom" })
