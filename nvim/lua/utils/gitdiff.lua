-- gitdiff の `o` から --remote-expr で呼ぶ。行を特定できないときは移動せず理由を返す。
local M = {}

local function unhex(s)
  return (s:gsub("%x%x", function(h) return string.char(tonumber(h, 16)) end))
end

-- 行の比較では区別できない、最終改行の有無と空ファイルを確かめる。
local function ending_matches(buf, path)
  local f = io.open(path, "rb")
  if not f then return false end
  local data = f:read("*a")
  f:close()
  if #data > 0 and (data:sub(-1) == "\n") ~= vim.bo[buf].endofline then return false end
  local lines = vim.api.nvim_buf_get_lines(buf, 0, -1, false)
  if #lines == 1 and lines[1] == "" then
    local bytes = vim.api.nvim_buf_call(buf, function() return vim.fn.wordcount().bytes end)
    return (bytes == 0) == (#data == 0)
  end
  return true
end

local function disk_matches(buf, path)
  if not ending_matches(buf, path) then return false end
  local disk = vim.fn.readfile(path)
  if disk[1] then disk[1] = disk[1]:gsub("^\239\187\191", "") end
  if vim.bo[buf].fileformat == "dos" then
    for i, l in ipairs(disk) do disk[i] = l:gsub("\r$", "") end
  end
  if #disk == 0 then disk = { "" } end
  return vim.deep_equal(disk, vim.api.nvim_buf_get_lines(buf, 0, -1, false))
end

local function normal_window()
  local wins = vim.api.nvim_tabpage_list_wins(0)
  table.insert(wins, 1, vim.api.nvim_get_current_win())
  for _, win in ipairs(wins) do
    if vim.api.nvim_win_get_config(win).relative == "" and vim.bo[vim.api.nvim_win_get_buf(win)].buftype == "" then
      return win
    end
  end
  vim.cmd("topleft new")
  return vim.api.nvim_get_current_win()
end

function M.jump(path_hex, line, text_hex)
  local ok, result = pcall(function()
    local path, text = unhex(path_hex), unhex(text_hex)
    local buf = vim.fn.bufadd(path)
    vim.fn.bufload(buf)
    if vim.bo[buf].modified then return "modified" end
    local current = vim.api.nvim_buf_get_lines(buf, line - 1, line, false)[1]
    if not current or current:gsub("\r$", "") ~= text or not disk_matches(buf, path) then
      return "mismatch"
    end
    if _G.gitdiff_hide then _G.gitdiff_hide() end
    if _G.gitlog_hide then _G.gitlog_hide() end
    local win = normal_window()
    vim.api.nvim_set_current_win(win)
    vim.bo[buf].buflisted = true
    vim.api.nvim_win_set_buf(win, buf)
    vim.api.nvim_win_set_cursor(win, { line, 0 })
    vim.cmd("stopinsert")
    return "ok"
  end)
  return ok and result or tostring(result)
end

-- ファイルかディレクトリを AI の入力欄へ送る。gitdiff は開いたままにする。
function M.send(path_hex)
  local path = unhex(path_hex)
  vim.schedule(function()
    require("utils.codex_herdr").send_path(path)
  end)
  return "ok"
end

return M
