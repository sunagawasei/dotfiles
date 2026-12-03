-- fff の Lua は Rust の binary が無いと読込に失敗し、その失敗が同じセッションに残る。
-- binary が揃うまでキーとコマンドは fff を require せず、通知だけにする。
local M = {}

local commands = {
  "FFFResume",
  "FFFFind",
  "FFFScan",
  "FFFRefreshGit",
  "FFFClearCache",
  "FFFHealth",
  "FFFDebug",
  "FFFOpenLog",
}
local stubbed = false

local binary_exists = require("utils.fff").binary_exists

local function fff_lua_loaded()
  for name in pairs(package.loaded) do
    if name == "fff" or vim.startswith(name, "fff.") then
      return true
    end
  end
  return false
end

local function notify_missing()
  vim.notify(
    "fff: binary を取得中。完了後に使える(失敗したときは :PackBuild fff.nvim)",
    vim.log.levels.WARN
  )
end

--- binary が揃った後に呼ぶ。止めていたコマンドを fff 本来のものへ戻す
---@return "ok"|"restart"|"missing"
function M.activate()
  if not binary_exists() then
    return "missing"
  end
  if fff_lua_loaded() then
    return "restart"
  end
  if stubbed then
    stubbed = false
    for _, name in ipairs(commands) do
      pcall(vim.api.nvim_del_user_command, name)
    end
    vim.g.fff_loaded = nil
    vim.cmd("runtime plugin/fff.lua")
  end
  return "ok"
end

-- fff の plugin script は起動後に fff.core を require するので、binary が無い間は source させない
if not binary_exists() then
  stubbed = true
  vim.g.fff_loaded = true
  for _, name in ipairs(commands) do
    vim.api.nvim_create_user_command(name, function(a)
      if M.activate() == "ok" then
        return vim.cmd({ cmd = name, args = a.fargs })
      end
      notify_missing()
    end, { nargs = "*", desc = "fff (binary 取得中は通知のみ)" })
  end
end

--- binary が無い間は通知して nil。terminal 側のキー(config/autocmds.lua)も同じ経路を通す
---@return table? fff
function M.get()
  if M.activate() == "missing" then
    return notify_missing()
  end
  return require("fff")
end
local fff = M.get

local function git_root()
  return vim.fs.root(0, ".git") or vim.uv.cwd()
end

vim.keymap.set("n", "<leader><space>", function()
  local f = fff()
  if f then
    f.find_files({ cwd = git_root() })
  end
end, { desc = "Find Files (Git Root, fff)" })

vim.keymap.set("n", "<leader>sg", function()
  local f = fff()
  if f then
    f.live_grep({ cwd = git_root() })
  end
end, { desc = "Grep (Git Root, fff)" })

vim.keymap.set({ "n", "x" }, "<leader>sw", function()
  local f = fff()
  if f then
    f.live_grep_under_cursor({ cwd = git_root() })
  end
end, { desc = "Word/Selection (Git Root, fff)" })

return M
