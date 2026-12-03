return {
  "mfussenegger/nvim-lint",
  dependencies = { "mason-org/mason.nvim" },
  config = function()
    local lint = require("lint")
    lint.linters_by_ft = {
      fish = { "fish" },
      go = { "golangcilint" },
      dockerfile = { "hadolint" },
      -- terraform_validate はノイズが多いので配線しない。tflint は LSP(lsp.lua)として動く
      terraform = {},
      tf = {},
    }

    -- go.modなしのディレクトリからNeovimを起動するとgolangci-lintが誤ったディレクトリで
    -- 実行されエラーになるため、バッファからgo.modを探してcwdを補正する
    local function go_cwd()
      local buf = vim.api.nvim_buf_get_name(0)
      if buf == "" then
        return nil
      end
      local gomod = vim.fs.find("go.mod", { upward = true, path = vim.fs.dirname(buf) })[1]
      return gomod and vim.fs.dirname(gomod) or nil
    end

    local timer = assert(vim.uv.new_timer())
    local function run()
      local names = vim.list_extend({}, lint._resolve_linter_by_ft(vim.bo.filetype))
      if #names == 0 then
        vim.list_extend(names, lint.linters_by_ft["_"] or {})
      end
      vim.list_extend(names, lint.linters_by_ft["*"] or {})
      if #names > 0 then
        lint.try_lint(names, { cwd = vim.bo.filetype == "go" and go_cwd() or nil })
      end
    end

    vim.api.nvim_create_autocmd({ "BufWritePost", "BufReadPost", "InsertLeave" }, {
      group = vim.api.nvim_create_augroup("nvim-lint", { clear = true }),
      callback = function()
        timer:start(100, 0, vim.schedule_wrap(run))
      end,
    })
  end,
}
