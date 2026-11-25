local M = {}

local function socket()
  local workspace, server = vim.env.HERDR_WORKSPACE_ID, vim.env.HERDR_SOCKET_PATH
  if not workspace or workspace == "" or not server or server == "" then
    return
  end
  local uv = vim.uv
  local dir = "/tmp/codex-nvim-" .. uv.getuid()
  if not uv.fs_lstat(dir) then
    uv.fs_mkdir(dir, 448)
  end
  local stat = uv.fs_lstat(dir)
  if not stat or stat.type ~= "directory" or stat.uid ~= uv.getuid() or bit.band(stat.mode, 511) ~= 448 then
    return
  end
  return dir .. "/" .. vim.fn.sha256(server .. "\n" .. workspace):sub(1, 24) .. ".sock"
end

function M.start()
  local path = socket()
  if path then
    require("codex.current_file").setup()
    -- Neovim owns the socket and checks whether a previous listener is still live.
    pcall(vim.fn.serverstart, path)
  end
end

function M.active_file()
  local editor = require("codex.current_file")
  local buffer = vim.api.nvim_get_current_buf()
  if vim.bo[buffer].buftype ~= "" or vim.api.nvim_buf_get_name(buffer) == "" then
    buffer = editor.get_bufnr()
  end
  if not buffer or not vim.api.nvim_buf_is_valid(buffer) then
    return ""
  end
  local path = vim.api.nvim_buf_get_name(buffer)
  if path == "" or vim.bo[buffer].buftype ~= "" then
    return ""
  end
  return vim.json.encode({ path = path, pane = vim.env.HERDR_PANE_ID })
end

return M
