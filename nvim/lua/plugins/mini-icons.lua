return {
  "nvim-mini/mini.icons",
  lazy = true,
  -- nvim-web-devicons を使うプラグインへ mini.icons のアイコンを渡す
  init = function()
    package.preload["nvim-web-devicons"] = function()
      require("mini.icons").mock_nvim_web_devicons()
      return package.loaded["nvim-web-devicons"]
    end
  end,
  opts = {
    file = {
      [".keep"] = { glyph = "\u{f02a2}", hl = "MiniIconsGrey" },
      ["devcontainer.json"] = { glyph = "\u{f4b7}", hl = "MiniIconsAzure" },
      [".go-version"] = { glyph = "\u{e627}", hl = "MiniIconsBlue" },
    },
    -- すべてのアイコンから色を削除
    style = "glyph",
    
    -- デフォルトハイライトを無効化
    default = {
      file = { hl = "Normal" },
      extension = { hl = "Normal" },
      directory = { hl = "Normal" },
      lsp = { hl = "Normal" },
      os = { hl = "Normal" },
    },
    
    -- アイコンのハイライトを統一
    filetype = {
      dotenv = { glyph = "\u{eb52}", hl = "MiniIconsYellow" },
      gotmpl = { glyph = "\u{f07d3}", hl = "MiniIconsGrey" },
      lua = { hl = "Normal" },
      vim = { hl = "Normal" },
      javascript = { hl = "Normal" },
      typescript = { hl = "Normal" },
      python = { hl = "Normal" },
      json = { hl = "Normal" },
      markdown = { hl = "Normal" },
      yaml = { hl = "Normal" },
      toml = { hl = "Normal" },
      txt = { hl = "Normal" },
    },
  },
}
