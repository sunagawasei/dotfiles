local ts = require("utils.treesitter")

local ensure_installed = {
  "bash",
  "c",
  "diff",
  "dockerfile",
  "go",
  "gomod",
  "gosum",
  "gowork",
  "hcl",
  "helm",
  "html",
  "javascript",
  "jsdoc",
  "json",
  "json5",
  "lua",
  "luadoc",
  "luap",
  "markdown",
  "markdown_inline",
  "ninja",
  "printf",
  "python",
  "query",
  "regex",
  "rst",
  "terraform",
  "toml",
  "tsx",
  "typescript",
  "vim",
  "vimdoc",
  "xml",
  "yaml",
}

return {
  {
    "nvim-treesitter/nvim-treesitter",
    branch = "main",
    -- main ブランチは最新 commit に追従する(リリースは古く Windows 以外でも壊れる)
    version = false,
    build = function()
      local TS = require("nvim-treesitter")
      if not TS.get_installed then
        vim.notify("Restart Neovim and run :TSUpdate to use the nvim-treesitter main branch.", vim.log.levels.ERROR)
        return
      end
      ts.build(function()
        TS.update(nil, { summary = true })
      end)
    end,
    cmd = { "TSUpdate", "TSInstall", "TSLog", "TSUninstall" },
    dependencies = { "mason-org/mason.nvim" },
    config = function()
      local TS = require("nvim-treesitter")
      TS.setup({})
      ts.get_installed(true)

      -- 未導入の parser は、tree-sitter CLI の導入完了を待ってから入れる
      local missing = vim.tbl_filter(function(lang)
        return not ts.have(lang)
      end, ensure_installed)
      if #missing > 0 then
        ts.build(function()
          TS.install(missing, { summary = true }):await(function()
            ts.get_installed(true)
          end)
        end)
      end

      vim.api.nvim_create_autocmd("FileType", {
        group = vim.api.nvim_create_augroup("treesitter_start", { clear = true }),
        callback = function(ev)
          if not ts.have(ev.match) then
            return
          end
          if ts.have(ev.match, "highlights") then
            pcall(vim.treesitter.start, ev.buf)
          end
          if ts.have(ev.match, "indents") then
            ts.set_default("indentexpr", "v:lua.require'utils.treesitter'.indentexpr()")
          end
          if ts.have(ev.match, "folds") and ts.set_default("foldmethod", "expr") then
            ts.set_default("foldexpr", "v:lua.require'utils.treesitter'.foldexpr()")
          end
        end,
      })
    end,
  },

  {
    "nvim-treesitter/nvim-treesitter-textobjects",
    branch = "main",
    dependencies = { "nvim-treesitter/nvim-treesitter" },
    config = function()
      require("nvim-treesitter-textobjects").setup({ move = { set_jumps = true } })

      local moves = {
        goto_next_start = { ["]f"] = "@function.outer", ["]c"] = "@class.outer", ["]a"] = "@parameter.inner" },
        goto_next_end = { ["]F"] = "@function.outer", ["]C"] = "@class.outer", ["]A"] = "@parameter.inner" },
        goto_previous_start = { ["[f"] = "@function.outer", ["[c"] = "@class.outer", ["[a"] = "@parameter.inner" },
        goto_previous_end = { ["[F"] = "@function.outer", ["[C"] = "@class.outer", ["[A"] = "@parameter.inner" },
      }

      local function attach(buf)
        if not ts.have(vim.bo[buf].filetype, "textobjects") then
          return
        end
        for method, keymaps in pairs(moves) do
          for key, query in pairs(keymaps) do
            local name = query:gsub("@", ""):gsub("%..*", "")
            local desc = (key:sub(1, 1) == "[" and "Prev " or "Next ")
              .. name:sub(1, 1):upper()
              .. name:sub(2)
              .. (key:sub(2, 2) == key:sub(2, 2):upper() and " End" or " Start")
            vim.keymap.set({ "n", "x", "o" }, key, function()
              -- diff モードの [c / ]c は変更箇所への移動に使う
              if vim.wo.diff and key:find("[cC]") then
                return vim.cmd("normal! " .. key)
              end
              require("nvim-treesitter-textobjects.move")[method](query, "textobjects")
            end, { buffer = buf, desc = desc, silent = true })
          end
        end
      end

      vim.api.nvim_create_autocmd("FileType", {
        group = vim.api.nvim_create_augroup("treesitter_textobjects_move", { clear = true }),
        callback = function(ev)
          attach(ev.buf)
        end,
      })
      vim.tbl_map(attach, vim.api.nvim_list_bufs())
    end,
  },
}
