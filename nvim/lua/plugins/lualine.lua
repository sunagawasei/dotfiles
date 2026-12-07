-- Color Mapping: See colors/ghost-visor.toml [semantic] section
local p = require("config.palette").colors

local extension_filetypes = {}

local function show_filetype()
  local extension = vim.fn.expand("%:e")
  if extension == "" then
    return true
  end
  if extension_filetypes[extension] == nil then
    extension_filetypes[extension] = vim.filetype.match({ filename = "file." .. extension }) or false
  end
  return extension_filetypes[extension] ~= vim.bo.filetype
end

local config = {
  options = {
    globalstatus = true,
    disabled_filetypes = { statusline = { "dashboard", "alpha", "ministarter" } },
    theme = {
      normal = {
        b = { fg = p.fg, bg = "none" },
        c = { fg = p.light_gray, bg = "none" },
      },
      inactive = {
        b = { fg = p.light_gray, bg = "none" },
        c = { fg = p.light_gray, bg = "none" },
      },
    },
    component_separators = { left = "", right = "" },
    section_separators = { left = "", right = "" },
  },
  sections = {
    lualine_a = {},
    lualine_b = {
      "branch",
      {
        "diff",
        show_ahead_behind = false,
        colored = true,
        diff_color = {
          added = { fg = p.git_added },
          modified = { fg = p.git_changed },
          removed = { fg = p.git_deleted },
        },
      },
    },
    lualine_c = {
      {
        "diagnostics",
        on_click = function(_, button)
          if button == "l" then
            require("telescope.builtin").diagnostics({ bufnr = 0, previewer = false, initial_mode = "normal" })
          end
        end,
      },
      function()
        return require("util.statusline_path").current()
      end,
    },
    lualine_x = { { "filetype", cond = show_filetype } },
    lualine_y = { "location" },
    lualine_z = {},
  },
  inactive_sections = {
    lualine_a = {},
    lualine_b = {},
    lualine_c = {
      function()
        return require("util.statusline_path").current()
      end,
    },
    lualine_x = {},
    lualine_y = {},
    lualine_z = {},
  },
}

if package.loaded["plugins.aerial"] then
  local aerial = require("aerial")
  local escape = require("lualine.utils.utils").stl_escape
  local parent = "%#AerialBreadcrumbParent#"
  local function breadcrumb()
    local symbols = aerial.get_location(true)
    local parts = {}
    for index, symbol in ipairs(symbols) do
      local highlight = index == #symbols and "%#AerialBreadcrumbCurrent#" or parent
      local icon = symbol.icon and symbol.icon ~= "" and (symbol.icon .. " ") or ""
      parts[index] = highlight .. escape(icon .. symbol.name)
    end
    return table.concat(parts, parent .. "  ")
  end

  config.winbar = {
    lualine_c = {
      {
        breadcrumb,
        cond = function()
          return vim.bo.buftype ~= "terminal"
        end,
      },
    },
  }
  config.inactive_winbar = vim.deepcopy(config.winbar)
end

require("lualine").setup(config)
