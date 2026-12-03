return {
  "nvim-mini/mini.bufremove",
  keys = {
    {
      "<leader>bd",
      function()
        require("mini.bufremove").delete(0, false)
      end,
      desc = "Delete Buffer",
    },
    {
      "<leader>bo",
      function()
        local bufremove = require("mini.bufremove")
        local current = vim.api.nvim_get_current_buf()
        for _, buf in ipairs(vim.api.nvim_list_bufs()) do
          if buf ~= current and vim.bo[buf].buflisted then
            bufremove.delete(buf, false)
          end
        end
      end,
      desc = "Delete Other Buffers",
    },
  },
}
