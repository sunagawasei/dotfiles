-- バッファのタブ表示。全グループの背景を透過に揃える
return {
  "akinsho/bufferline.nvim",
  event = "VeryLazy",
  dependencies = { "nvim-mini/mini.icons", "nvim-mini/mini.bufremove" },
  keys = {
    { "<S-h>", "<cmd>BufferLineCyclePrev<cr>", desc = "Prev Buffer" },
    { "<S-l>", "<cmd>BufferLineCycleNext<cr>", desc = "Next Buffer" },
  },
  opts = function()
    local opts = {
      options = {
        close_command = function(n)
          require("mini.bufremove").delete(n, false)
        end,
        right_mouse_command = function(n)
          require("mini.bufremove").delete(n, false)
        end,
        diagnostics = "nvim_lsp",
        diagnostics_indicator = function(_, _, diag)
          local icons = require("config.icons").diagnostics
          local ret = (diag.error and icons.Error .. diag.error .. " " or "")
            .. (diag.warning and icons.Warn .. diag.warning or "")
          return vim.trim(ret)
        end,
        get_element_icon = function(o)
          return require("config.icons").ft[o.filetype]
        end,
      },
    }
    local p = require("config.palette").colors

    opts.options = vim.tbl_deep_extend("force", opts.options or {}, {
      always_show_bufferline = true,
      custom_filter = function(buf)
        -- [No Name]バッファを非表示（claudecode.nvim新タブdiff対策）
        return vim.fn.bufname(buf) ~= ""
      end,
      truncate_names = false,
      -- tab_size=0 は最小タブ幅を敷かない指定。enforce_regular_tabs が true になると
      -- ここから負の名前上限が算出されるため、既定値でも明示固定する
      enforce_regular_tabs = false,
      tab_size = 0,
    })

    -- bufferline の前景設定
    opts.highlights = {
      fill = { bg = "none" },
      background = { bg = "none", fg = p.light_gray },
      tab = { bg = "none", fg = p.light_gray },
      tab_selected = { bg = "none", fg = p.highlight_white, bold = true },
      tab_separator = { bg = "none", fg = p.border },
      tab_separator_selected = { bg = "none", fg = p.teal_bright },
      buffer_visible = { bg = "none", fg = p.fg },
      buffer_selected = { bg = "none", fg = p.highlight_white, bold = true, italic = false },
      separator = { bg = "none", fg = p.border },
      separator_visible = { bg = "none", fg = p.border },
      separator_selected = { bg = "none", fg = p.border },
      indicator_selected = { bg = "none", fg = p.teal_bright },
      modified = { bg = "none", fg = p.light_gray },
      modified_visible = { bg = "none", fg = p.lavender },
      modified_selected = { bg = "none", fg = p.teal_bright },
      close_button = { bg = "none", fg = p.light_gray },
      close_button_visible = { bg = "none", fg = p.fg },
      close_button_selected = { bg = "none", fg = p.ui_accent_fg },
      numbers = { bg = "none", fg = p.light_gray },
      numbers_visible = { bg = "none", fg = p.light_gray },
      numbers_selected = { bg = "none", fg = p.highlight_white, bold = true },
      error = { bg = "none", fg = p.diagnostic_error },
      error_visible = { bg = "none", fg = p.diagnostic_error },
      error_selected = { bg = "none", fg = p.diagnostic_error },
      warning = { bg = "none", fg = p.diagnostic_warn },
      warning_visible = { bg = "none", fg = p.diagnostic_warn },
      warning_selected = { bg = "none", fg = p.diagnostic_warn },
      hint = { bg = "none", fg = p.diagnostic_hint },
      hint_visible = { bg = "none", fg = p.diagnostic_hint },
      hint_selected = { bg = "none", fg = p.diagnostic_hint },
      info = { bg = "none", fg = p.diagnostic_info },
      info_visible = { bg = "none", fg = p.diagnostic_info },
      info_selected = { bg = "none", fg = p.diagnostic_info },
      pick = { bg = "none", fg = p.ui_accent_fg, bold = true },
      pick_visible = { bg = "none", fg = p.ui_accent_fg, bold = true },
      pick_selected = { bg = "none", fg = p.ui_accent_fg, bold = true },
      offset_separator = { bg = "none", fg = p.border },
      trunc_marker = { bg = "none", fg = p.light_gray },
    }

    -- 全グループを透過に揃える。デフォルトキーは実行時取得なので、
    -- プラグイン更新でグループが増えても不透明な帯が混ざらない
    local cfgmod = require("bufferline.config")
    cfgmod.setup({})
    cfgmod.apply(true)
    local highlight_names = vim.tbl_keys(cfgmod.highlights)
    if #highlight_names == 0 then
      error("bufferline default highlight discovery returned no groups")
    end

    for _, name in ipairs(highlight_names) do
      local highlight = opts.highlights[name] or {}
      highlight.bg = "none"
      opts.highlights[name] = highlight
    end

    return opts
  end,
}
