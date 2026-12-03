return {
  "nvim-mini/mini.misc",
  keys = {
    {
      "<C-w>z",
      function()
        require("mini.misc").zoom()
      end,
      desc = "Toggle Zoom",
    },
  },
}
