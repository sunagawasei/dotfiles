if vim.env.HERDR_ENV ~= "1" and vim.env.TERM_PROGRAM ~= "ghostty" then
  return
end

require("image").setup({
  backend = "kitty",
  processor = "magick_cli",
  integrations = {
    markdown = {
      filetypes = { "markdown" },
      download_remote_images = false,
    },
    asciidoc = { enabled = false },
    typst = { enabled = false },
    neorg = { enabled = false },
    syslang = { enabled = false },
  },
  hijack_file_patterns = {},
})
