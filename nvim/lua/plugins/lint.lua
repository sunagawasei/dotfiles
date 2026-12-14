local lint = require("lint")
lint.linters_by_ft = {
  fish = { "fish" },
  go = { "golangcilint" },
  dockerfile = { "hadolint" },
  -- terraform_validate はノイズが多いので配線しない。tflint は LSP(lsp.lua)として動く
  terraform = {},
  tf = {},
}

local function go_lint_target(file, gomod)
  if not gomod then
    return file
  end
  for _, line in ipairs(vim.api.nvim_buf_get_lines(0, 0, -1, false)) do
    if line:match("^%s*package%s") then
      break
    end
    if line:match("^%s*//go:build%s+ignore%s*$") then
      return file
    end
  end
  return vim.fs.dirname(file)
end

local function go_lint_options()
  local file = vim.api.nvim_buf_get_name(0)
  if file == "" then
    return {}
  end

  local gomod = vim.fs.find("go.mod", { upward = true, path = vim.fs.dirname(file) })[1]
  local target = go_lint_target(file, gomod)
  return {
    cwd = gomod and vim.fs.dirname(gomod) or nil,
    wrap_linter = function(linter)
      if linter.name == "golangcilint" and linter.args and #linter.args > 0 then
        -- nvim-lint の既定の検査対象は、Neovim の cwd を基準に決まる。
        linter.args[#linter.args] = target
      end
      return linter
    end,
  }
end

local timer = assert(vim.uv.new_timer())
local function run()
  local names = vim.list_extend({}, lint._resolve_linter_by_ft(vim.bo.filetype))
  if #names == 0 then
    vim.list_extend(names, lint.linters_by_ft["_"] or {})
  end
  vim.list_extend(names, lint.linters_by_ft["*"] or {})
  if #names > 0 then
    lint.try_lint(names, vim.bo.filetype == "go" and go_lint_options() or nil)
  end
end

vim.api.nvim_create_autocmd({ "BufWritePost", "BufReadPost", "InsertLeave" }, {
  group = vim.api.nvim_create_augroup("nvim-lint", { clear = true }),
  callback = function()
    timer:start(100, 0, vim.schedule_wrap(run))
  end,
})
