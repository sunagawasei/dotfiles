local cfgmod = require("bufferline.config")
local shorten = require("util.statusline_path").shorten
local p = require("config.palette").colors
local name_width = math.huge

local function named_buffer(bufnr)
  -- claudecode.nvim の新しいタブに一時的にできる無名バッファを除く。
  return vim.api.nvim_buf_get_name(bufnr) ~= ""
end

local function fit_tabs(buffers)
  local columns = vim.o.columns
  local prefix_width = math.min(22, math.max(10, math.floor(columns / 5)))
  local widths, paths, counts = {}, {}, {}
  for _, bufnr in ipairs(buffers) do
    if named_buffer(bufnr) then
      local path = vim.api.nvim_buf_get_name(bufnr)
      local name = vim.fs.basename(path)
      paths[#paths + 1] = path
      widths[#widths + 1] = vim.fn.strdisplaywidth(name)
      counts[name] = (counts[name] or 0) + 1
    end
  end

  local show_icons = columns / math.max(1, #paths) >= 20
  local decoration_width = show_icons and 7 or 5
  local remaining = columns - decoration_width * #paths - 4
  for _, path in ipairs(paths) do
    if counts[vim.fs.basename(path)] > 1 then
      local parent = vim.fs.basename(vim.fs.dirname(path))
      remaining = remaining - math.min(prefix_width + 1, vim.fn.strdisplaywidth(parent) + 1)
    end
  end

  -- 短い名前を先に確保し、残りの幅を長い名前で分ける。
  table.sort(widths)
  local minimum = math.min(12, math.max(6, columns - 12))
  for index, width in ipairs(widths) do
    local share = math.floor(remaining / (#widths - index + 1))
    if width > share then
      return math.max(minimum, share), prefix_width, show_icons
    end
    remaining = remaining - width
  end
  return math.huge, prefix_width, show_icons
end

local opts = {
  options = {
    close_command = function(n)
      require("mini.bufremove").delete(n, false)
    end,
    right_mouse_command = function(n)
      require("mini.bufremove").delete(n, false)
    end,
    diagnostics = false,
    show_buffer_close_icons = false,
    buffer_close_icon = "",
    indicator = { style = "none" },
    separator_style = { "", "" },
    get_element_icon = function(o)
      return require("config.icons").ft[o.filetype]
    end,
    always_show_bufferline = true,
    custom_filter = function(bufnr, buffers)
      -- Bufferline は名前と表示要素を組み立てる前に全バッファを順に絞り込む。
      if bufnr == buffers[1] then
        local options = cfgmod.options
        name_width, options.max_prefix_length, options.show_buffer_icons = fit_tabs(buffers)
      end
      return named_buffer(bufnr)
    end,
    name_formatter = function(buf)
      return shorten(buf.name, name_width)
    end,
    truncate_names = false,
    -- tab_size=0 は最小タブ幅を敷かない指定。enforce_regular_tabs が true になると
    -- ここから負の名前上限が算出されるため、既定値でも明示固定する。
    enforce_regular_tabs = false,
    tab_size = 0,
  },
}

-- bufferline の前景設定
opts.highlights = {
  fill = { bg = "none" },
  background = { bg = "none", fg = p.light_gray },
  tab = { bg = "none", fg = p.light_gray },
  tab_selected = { bg = p.panel_bg, fg = p.highlight_white, bold = true },
  tab_separator = { bg = "none", fg = p.border },
  tab_separator_selected = { bg = "none", fg = p.teal_bright },
  buffer_visible = { bg = "none", fg = p.fg },
  buffer_selected = { bg = p.panel_bg, fg = p.highlight_white, bold = true, italic = false },
  duplicate_selected = { bg = p.panel_bg, fg = p.fg },
  separator = { bg = "none", fg = p.border },
  separator_visible = { bg = "none", fg = p.border },
  separator_selected = { bg = "none", fg = p.border },
  indicator_selected = { bg = "none", fg = p.teal_bright },
  modified = { bg = "none", fg = p.light_gray },
  modified_visible = { bg = "none", fg = p.lavender },
  modified_selected = { bg = p.panel_bg, fg = p.teal_bright },
  close_button = { bg = "none", fg = p.light_gray },
  close_button_visible = { bg = "none", fg = p.fg },
  close_button_selected = { bg = "none", fg = p.ui_accent_fg },
  numbers = { bg = "none", fg = p.light_gray },
  numbers_visible = { bg = "none", fg = p.light_gray },
  numbers_selected = { bg = p.panel_bg, fg = p.highlight_white, bold = true },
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
  pick_selected = { bg = p.panel_bg, fg = p.ui_accent_fg, bold = true },
  offset_separator = { bg = "none", fg = p.border },
  trunc_marker = { bg = "none", fg = p.light_gray },
}

-- 背景の指定がないグループも透過に揃える。デフォルトキーは実行時取得なので、
-- プラグイン更新でグループが増えても不透明な帯が混ざらない
cfgmod.setup({})
cfgmod.apply(true)
local highlight_names = vim.tbl_keys(cfgmod.highlights)
if #highlight_names == 0 then
  error("bufferline default highlight discovery returned no groups")
end

for _, name in ipairs(highlight_names) do
  local highlight = opts.highlights[name] or {}
  if highlight.bg == nil then
    highlight.bg = "none"
  end
  opts.highlights[name] = highlight
end

require("bufferline").setup(opts)

vim.keymap.set("n", "<S-h>", "<cmd>BufferLineCyclePrev<cr>", { desc = "Prev Buffer" })
vim.keymap.set("n", "<S-l>", "<cmd>BufferLineCycleNext<cr>", { desc = "Next Buffer" })
