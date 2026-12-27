-- .github 配下は GitHub Actions の慣習（dash をキー配下に字下げ）、それ以外は
-- Kubernetes の正規形（dash を親キーと同じ column = indentless sequence）に揃える。
local indented_yaml_patterns = {
  "/%.github/",
}

local function yamlfmt_args(_, ctx)
  local indentless = true
  for _, pattern in ipairs(indented_yaml_patterns) do
    if ctx.filename:match(pattern) then
      indentless = false
      break
    end
  end
  return {
    "-formatter",
    "indentless_arrays=" .. tostring(indentless),
    -- 未指定だと空行が畳まれ、保存ごとに差分が出る
    "-formatter",
    "retain_line_breaks=true",
    "-in",
  }
end

-- prettier の設定があるプロジェクトを oxfmt の既定値で書き換えない
local prettier_configs = {
  ".prettierrc",
  ".prettierrc.json",
  ".prettierrc.yaml",
  ".prettierrc.yml",
  ".prettierrc.js",
  ".prettierrc.cjs",
  ".prettierrc.mjs",
  "prettier.config.js",
  "prettier.config.cjs",
  "prettier.config.mjs",
}

local function web_formatters(bufnr)
  if vim.fs.root(bufnr, prettier_configs) then
    -- prettier が未インストールでも LSP の整形へ落とさない
    return { "prettier", lsp_format = "never" }
  end
  return { "oxfmt" }
end

require("conform").setup({
  -- 保存時の整形は config/autocmds.lua の FormatOnSave が呼ぶ。ここでは format_on_save を使わない
  default_format_opts = {
    timeout_ms = 3000,
    async = false,
    quiet = false,
    lsp_format = "fallback",
  },
  formatters = {
    injected = { options = { ignore_errors = true } },
    yamlfmt = {
      args = yamlfmt_args,
      -- 同梱定義は stdin を立てないため、yamlfmt に入力が渡らず無言で何もしない
      stdin = true,
      -- ここで指定していないキーを repo-local 設定に委ねる。yamlfmt 自身が認識する
      -- 5つの名前すべてを挙げ、monorepo のサブディレクトリ設定も拾えるようにする。
      cwd = function(self, ctx)
        return require("conform.util").root_file({
          ".yamlfmt",
          ".yamlfmt.yml",
          ".yamlfmt.yaml",
          "yamlfmt.yml",
          "yamlfmt.yaml",
          ".git",
        })(self, ctx)
      end,
    },
  },
  formatters_by_ft = {
    lua = { "stylua" },
    python = { "black", "isort" },
    javascript = web_formatters,
    typescript = web_formatters,
    javascriptreact = web_formatters,
    typescriptreact = web_formatters,
    json = web_formatters,
    jsonc = web_formatters,
    yaml = { "yamlfmt" },
    markdown = web_formatters,
    html = web_formatters,
    css = web_formatters,
    scss = web_formatters,
    vue = web_formatters,
    rust = { "rustfmt" },
    go = { "goimports" },
    sh = { "shfmt" },
    fish = { "fish_indent" },
    nix = { "nixfmt" },
    hcl = { "packer_fmt" },
    terraform = { "terraform_fmt" },
    tf = { "terraform_fmt" },
    ["terraform-vars"] = { "terraform_fmt" },
    ["_"] = { "trim_whitespace" },
  },
})
