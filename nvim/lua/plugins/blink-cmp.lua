-- vim.snippet は入れ子のセッションを扱えないので、展開前の最上位のセッションを復元する。
-- 展開に失敗した snippet は、入れ子の placeholder を平らにして再試行する
local function snippet_replace(snippet, fn)
  return snippet:gsub("%$%b{}", function(m)
    local n, name = m:match("^%${(%d+):(.+)}$")
    return n and fn({ n = n, text = name }) or m
  end) or snippet
end

local function snippet_preview(snippet)
  local ok, parsed = pcall(function()
    return vim.lsp._snippet_grammar.parse(snippet)
  end)
  return ok and tostring(parsed)
    or snippet_replace(snippet, function(placeholder)
      return snippet_preview(placeholder.text)
    end):gsub("%$0", "")
end

local function snippet_fix(snippet)
  local texts = {}
  return snippet_replace(snippet, function(placeholder)
    texts[placeholder.n] = texts[placeholder.n] or snippet_preview(placeholder.text)
    return "${" .. placeholder.n .. ":" .. texts[placeholder.n] .. "}"
  end)
end

local function expand(snippet)
  local session = vim.snippet.active() and vim.snippet._session or nil
  local ok, err = pcall(vim.snippet.expand, snippet)
  if not ok then
    ok = pcall(vim.snippet.expand, snippet_fix(snippet))
    local msg = ok and "Failed to parse snippet,\nbut was able to fix it automatically."
      or ("Failed to parse snippet.\n" .. err)
    vim.notify(msg, ok and vim.log.levels.WARN or vim.log.levels.ERROR, { title = "vim.snippet" })
  end
  if session then
    vim.snippet._session = session
  end
end

return {
  "saghen/blink.cmp",
  -- ビルド済みの fuzzy バイナリを使うためリリースタグに固定する
  version = "*",
  dependencies = {
    "rafamadriz/friendly-snippets",
    "fang2hou/blink-copilot",
  },
  opts = {
    snippets = {
      preset = "default",
      expand = expand,
    },
    appearance = {
      use_nvim_cmp_as_default = false,
      nerd_font_variant = "mono",
      kind_icons = require("config.icons").kinds,
    },
    completion = {
      accept = { auto_brackets = { enabled = true } },
      menu = { draw = { treesitter = { "lsp" } } },
      documentation = { auto_show = true, auto_show_delay_ms = 200 },
      ghost_text = { enabled = true },
    },
    sources = {
      default = { "lsp", "path", "snippets", "buffer", "copilot" },
      per_filetype = {
        lua = { inherit_defaults = true, "lazydev" },
      },
      providers = {
        lazydev = {
          name = "LazyDev",
          module = "lazydev.integrations.blink",
          score_offset = 100, -- lsp より上に出す
        },
        copilot = {
          name = "copilot",
          module = "blink-copilot",
          score_offset = 100,
          async = true,
        },
      },
    },
    -- コマンドライン補完
    cmdline = {
      enabled = true,
      keymap = {
        preset = "cmdline",
        ["<Right>"] = false,
        ["<Left>"] = false,
      },
      completion = {
        list = { selection = { preselect = false } },
        menu = {
          -- : コマンドモードでのみ自動表示。/ や ? 検索モードでは Tab で手動表示
          auto_show = function()
            return vim.fn.getcmdtype() == ":"
          end,
        },
        ghost_text = { enabled = true },
      },
    },
    keymap = {
      preset = "enter",
      ["<C-y>"] = { "select_and_accept" },
      -- snippet の次の placeholder へ進める。無ければ通常の Tab
      ["<Tab>"] = {
        function()
          if vim.snippet.active({ direction = 1 }) then
            vim.schedule(function()
              vim.snippet.jump(1)
            end)
            return true
          end
        end,
        "fallback",
      },
    },
  },
}
