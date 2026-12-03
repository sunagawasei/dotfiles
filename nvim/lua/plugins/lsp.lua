local ts = require("utils.treesitter")

-- ~/.config/.ignoreの`!**`がmarksmanの除外も打ち消し、md 6000件超を索引化して重くなる。
-- ~/.config配下だけ開いたファイルのディレクトリをrootにして走査範囲を絞る。
-- ~/.config直下とその1段下(claude/・codex/等)はdir自体が数千件を抱えるので起動しない
local dotfiles = vim.fn.expand("~/.config") .. "/"

-- vim.lsp.config() へ渡すサーバー別の設定。ここに無いサーバーは nvim-lspconfig の既定のまま使う
local servers = {
  gopls = {
    init_options = { semanticTokens = true },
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
          nilness = true,
          unusedparams = true,
          unusedwrite = true,
          useany = true,
        },
        usePlaceholders = true,
        completeUnimported = true,
        staticcheck = true,
        ["completion.completionBudget"] = "100ms",
        matcher = "Fuzzy",
        directoryFilters = { "-.git", "-.vscode", "-.idea", "-.vscode-test", "-node_modules" },
        semanticTokens = true,
        symbolMatcher = "fuzzy",
      },
    },
  },

  lua_ls = {
    settings = {
      Lua = {
        workspace = { checkThirdParty = false },
        codeLens = { enable = true },
        completion = { callSnippet = "Replace" },
        doc = { privateName = { "^_" } },
        hint = {
          enable = true,
          setType = false,
          paramType = true,
          paramName = "Disable",
          semicolon = "Disable",
          arrayIndex = "Disable",
        },
      },
    },
  },

  ruff = {
    cmd_env = { RUFF_TRACE = "messages" },
    init_options = { settings = { logLevel = "error" } },
  },

  -- Nix管理のnil。Masonでは入れない
  nil_ls = {
    settings = { ["nil"] = { formatting = { command = { "nixfmt" } } } },
  },

  marksman = {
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
  },

  terraformls = {
    -- Wasabi backendのrepoはbackend.tfにprofile未指定で、AWSのdefault profile
    -- (PERMAN credential_process)を引きSlackに認証通知を飛ばすため塞ぐ。
    cmd_env = { AWS_PROFILE = "wasabi-tfstate" },
  },

  yamlls = {
    capabilities = {
      textDocument = { foldingRange = { dynamicRegistration = false, lineFoldingOnly = true } },
    },
    settings = {
      redhat = { telemetry = { enabled = false } },
      yaml = {
        keyOrdering = false,
        format = { enable = true },
        validate = true,
        schemaStore = { enable = false, url = "" },
      },
    },
    -- SchemaStoreカタログのRKEスキーマがfileMatch(cluster.yml/cluster.yaml)でK8sマニフェスト等に
    -- 誤適用され"Property apiVersion is not allowed"等の誤検知を出すため除外する。
    -- name指定のignoreオプションはカタログ側の改名・削除でassertエラーになり
    -- yamlls起動ごと壊しうるため、urlキー削除(不在ならno-op)のfail-soft方式にする
    before_init = function(_, new_config)
      local schemas = require("schemastore").yaml.schemas()
      schemas["https://raw.githubusercontent.com/dcermak/vscode-rke-cluster-config/main/schemas/cluster.yml.json"] =
        nil
      new_config.settings.yaml.schemas = vim.tbl_deep_extend("force", new_config.settings.yaml.schemas or {}, schemas)
    end,
  },

  -- vue_ls は .vue 内の TypeScript を ts_ls へ中継する。ts_ls に Vue プラグインと vue の ft を足さないと中継先が無い
  ts_ls = {
    filetypes = { "javascript", "javascriptreact", "typescript", "typescriptreact", "vue" },
    init_options = {
      plugins = {
        {
          name = "@vue/typescript-plugin",
          location = vim.fn.stdpath("data") .. "/mason/packages/vue-language-server/node_modules/@vue/language-server",
          languages = { "vue" },
        },
      },
    },
  },

  jsonls = {
    settings = { json = { format = { enable = true }, validate = { enable = true } } },
    before_init = function(_, new_config)
      new_config.settings.json.schemas = new_config.settings.json.schemas or {}
      vim.list_extend(new_config.settings.json.schemas, require("schemastore").json.schemas())
    end,
  },
}

-- 有効にするサーバー。mason-lspconfig の自動有効化の代わりに明示する
local enabled = {
  "dockerls",
  "gopls",
  "helm_ls",
  "jsonls",
  "lua_ls",
  "marksman",
  "nil_ls",
  "pyright",
  "ruff",
  "terraformls",
  "tflint",
  "ts_ls",
  "vue_ls",
  "yamlls",
}

local function telescope(picker)
  return function()
    require("telescope.builtin")[picker]()
  end
end

-- has: サーバーがその method を持つときだけ張る(textDocument/ は省略可)
local keys = {
  { "gd", telescope("lsp_definitions"), desc = "Goto Definition (Telescope)", has = "definition" },
  -- 0.12 既定の gra/grn/grr 等より先に決まるよう nowait にする
  { "gr", telescope("lsp_references"), desc = "References (Telescope)", nowait = true },
  { "gI", telescope("lsp_implementations"), desc = "Goto Implementation (Telescope)" },
  { "gy", telescope("lsp_type_definitions"), desc = "Goto T[y]pe Definition (Telescope)", has = "typeDefinition" },
  { "<leader>sS", telescope("lsp_dynamic_workspace_symbols"), desc = "LSP Workspace Symbols (Telescope)", has = "workspace/symbol" },
  { "gD", vim.lsp.buf.declaration, desc = "Goto Declaration" },
  { "K", function() vim.lsp.buf.hover() end, desc = "Hover" },
  -- gr が nowait で gra/grn を覆うため、コードアクションとリネームはこちらから呼ぶ
  { "<leader>ca", vim.lsp.buf.code_action, desc = "Code Action", mode = { "n", "x" }, has = "codeAction" },
  { "<leader>cr", vim.lsp.buf.rename, desc = "Rename", has = "rename" },
}

---@param client vim.lsp.Client
---@param buf integer
local function set_keys(client, buf)
  for _, key in ipairs(keys) do
    local method = key.has and (key.has:find("/") and key.has or ("textDocument/" .. key.has))
    if not method or client:supports_method(method, buf) then
      vim.keymap.set(key.mode or "n", key[1], key[2], { buffer = buf, desc = key.desc, nowait = key.nowait, silent = true })
    end
  end
end

vim.diagnostic.config({
  underline = false, -- 赤い波線を完全に無効化
  virtual_text = false, -- インライン診断テキストも無効化
  signs = true, -- 左側のサインカラムは表示
  float = {
    border = "rounded",
    source = "always",
  },
  severity_sort = true,
  update_in_insert = false,
})

vim.lsp.config("*", {
  capabilities = {
    workspace = { fileOperations = { didRename = true, willRename = true } },
  },
})
for name, config in pairs(servers) do
  vim.lsp.config(name, config)
end
vim.lsp.enable(enabled)

vim.api.nvim_create_autocmd("LspAttach", {
  group = vim.api.nvim_create_augroup("lsp_attach_setup", { clear = true }),
  callback = function(args)
    local client = vim.lsp.get_client_by_id(args.data.client_id)
    if not client then
      return
    end
    local buf = args.buf
    set_keys(client, buf)

    -- LSP の折りたたみを使えるサーバーは treesitter の折りたたみより優先する
    if client:supports_method("textDocument/foldingRange", buf) and ts.set_default("foldmethod", "expr") then
      ts.set_default("foldexpr", "v:lua.vim.lsp.foldexpr()")
    end

    if client.name == "ruff" then
      -- hover は pyright に任せる
      client.server_capabilities.hoverProvider = false
    elseif client.name == "terraformls" then
      -- heredoc内のテンプレート補間で負のdeltaStartを返し、nvimのsemantic tokens行跨ぎループが
      -- 約43億回空回りしてUIが固まる
      client.server_capabilities.semanticTokensProvider = nil
    elseif client.name == "gopls" then
      -- gopls は semanticTokensProvider を返さないので、クライアント側の legend で補う
      -- https://github.com/golang/go/issues/54531#issuecomment-1464982242
      local semantic = client.config.capabilities.textDocument.semanticTokens
      if
        client.config.init_options
        and client.config.init_options.semanticTokens
        and not client.server_capabilities.semanticTokensProvider
      then
        client.server_capabilities.semanticTokensProvider = {
          full = true,
          legend = { tokenTypes = semantic.tokenTypes, tokenModifiers = semantic.tokenModifiers },
          range = true,
        }
      end
    end
  end,
})
