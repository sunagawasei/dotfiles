return {
  {
    "neovim/nvim-lspconfig",
    opts = function(_, opts)
      -- LSPフローティングウィンドウのボーダー設定
      local border = "rounded"
      
      -- ホバーウィンドウにボーダーを追加
      vim.lsp.handlers["textDocument/hover"] = vim.lsp.with(
        vim.lsp.handlers.hover,
        { border = border }
      )
      
      -- シグネチャヘルプにボーダーを追加
      vim.lsp.handlers["textDocument/signatureHelp"] = vim.lsp.with(
        vim.lsp.handlers.signature_help,
        { border = border }
      )
      
      -- LazyVimの診断設定
      opts.diagnostics = {
        underline = false, -- 赤い波線を完全に無効化
        virtual_text = false, -- インライン診断テキストも無効化
        signs = true, -- 左側のサインカラムは表示
        float = {
          border = "rounded",
          source = "always",
        },
        severity_sort = true,
        update_in_insert = false,
      }
      
      -- LSPサーバーの設定 (既存の設定を拡張)
      opts.servers = opts.servers or {}
      opts.servers.gopls = vim.tbl_deep_extend("force", opts.servers.gopls or {}, {
        settings = {
          gopls = {
            gofumpt = true,
            codelenses = {
              gc_details = false,
              generate = true,
              regenerate_cgo = true,
              run_govulncheck = true,
              test = true,
              tidy = true,
              upgrade_dependency = true,
              vendor = true,
            },
            hints = {
              assignVariableTypes = true,
              compositeLiteralFields = true,
              compositeLiteralTypes = true,
              constantValues = true,
              functionTypeParameters = true,
              parameterNames = true,
              rangeVariableTypes = true,
            },
            analyses = {
              fieldalignment = true,
              nilness = true,
              unusedparams = true,
              unusedwrite = true,
              useany = true,
            },
            usePlaceholders = true,
            completeUnimported = true,
            staticcheck = true,
            -- 自動インポート機能を強化
            ["formatting.gofumpt"] = true,
            ["completion.usePlaceholders"] = true,
            ["completion.completionBudget"] = "100ms",
            -- 未使用のインポートを自動削除
            ["completion.matcher"] = "Fuzzy",
            directoryFilters = { "-.git", "-.vscode", "-.idea", "-.vscode-test", "-node_modules" },
            semanticTokens = true,
            -- 定義ジャンプの精度向上
            symbolMatcher = "fuzzy",
            matcher = "fuzzy",
          },
        },
      })
      
      -- nil LSP (Nix言語サポート、Nix管理のためMasonをスキップ)
      opts.servers.nil_ls = {
        mason = false,
        settings = {
          ["nil"] = {
            formatting = {
              command = { "nixfmt" },
            },
          },
        },
      }

      -- ~/.config/.ignoreの`!**`がmarksmanの除外も打ち消し、md 6000件超を索引化して重くなる。
      -- ~/.config配下だけ開いたファイルのディレクトリをrootにして走査範囲を絞る。
      -- ~/.config直下とその1段下(claude/・codex/等)はdir自体が数千件を抱えるので起動しない
      local dotfiles = vim.fn.expand("~/.config") .. "/"
      opts.servers.marksman = vim.tbl_deep_extend("force", opts.servers.marksman or {}, {
        root_dir = function(bufnr, on_dir)
          local name = vim.api.nvim_buf_get_name(bufnr)
          if vim.startswith(name, dotfiles) then
            local _, depth = name:sub(#dotfiles + 1):gsub("/", "")
            if depth >= 2 then
              on_dir(vim.fs.dirname(name))
            end
          else
            on_dir(vim.fs.root(bufnr, { ".marksman.toml", ".git" }))
          end
        end,
      })

      -- LazyVimのインラインヒント設定を明示的に無効化
      opts.inlay_hints = {
        enabled = false,
      }

      -- snacks_picker extraがLspAttach時にbuffer-localで張るキーは、zz-disabled-keys.luaの
      -- snacksブロックへfalseを書いても外れない。servers["*"].keysの後勝ちで外す/差し替える
      opts.servers["*"] = opts.servers["*"] or {}
      opts.servers["*"].keys = opts.servers["*"].keys or {}
      vim.list_extend(opts.servers["*"].keys, {
        { "<leader>ss", false },
        { "<leader>cl", false },
        { "<leader>cR", false },
        { "gai", false },
        { "gao", false },
        { "]]", false },
        { "[[", false },
        {
          "gd",
          function()
            require("telescope.builtin").lsp_definitions()
          end,
          desc = "Goto Definition (Telescope)",
          has = "definition",
        },
        {
          "gr",
          function()
            require("telescope.builtin").lsp_references()
          end,
          nowait = true,
          desc = "References (Telescope)",
        },
        {
          "gI",
          function()
            require("telescope.builtin").lsp_implementations()
          end,
          desc = "Goto Implementation (Telescope)",
        },
        {
          "gy",
          function()
            require("telescope.builtin").lsp_type_definitions()
          end,
          desc = "Goto T[y]pe Definition (Telescope)",
          has = "typeDefinition",
        },
        {
          "<leader>sS",
          function()
            require("telescope.builtin").lsp_dynamic_workspace_symbols()
          end,
          desc = "LSP Workspace Symbols (Telescope)",
          has = "workspace/symbol",
        },
      })

      return opts
    end,
  },
}
