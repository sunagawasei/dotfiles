-- nvim-treesitter(main) の parser 導入・FileType ごとの起動処理の補助。
local M = {}

local installed ---@type table<string, boolean>?
local queries = {} ---@type table<string, boolean>

---@param update boolean?
function M.get_installed(update)
  if update then
    installed, queries = {}, {}
    for _, lang in ipairs(require("nvim-treesitter").get_installed("parsers")) do
      installed[lang] = true
    end
  end
  return installed or {}
end

---@param lang string
---@param query string
local function have_query(lang, query)
  local key = lang .. ":" .. query
  if queries[key] == nil then
    queries[key] = vim.treesitter.query.get(lang, query) ~= nil
  end
  return queries[key]
end

--- parser が入っている(query 指定ならその query も読める)か
---@param what string|number|nil filetype かバッファ番号。nil なら現在のバッファ
---@param query? string
function M.have(what, query)
  what = what or vim.api.nvim_get_current_buf()
  what = type(what) == "number" and vim.bo[what].filetype or what --[[@as string]]
  local lang = vim.treesitter.language.get_lang(what)
  if lang == nil or M.get_installed()[lang] == nil then
    return false
  end
  return not query or have_query(lang, query)
end

function M.foldexpr()
  return M.have(nil, "folds") and vim.treesitter.foldexpr() or "0"
end

function M.indentexpr()
  return M.have(nil, "indents") and require("nvim-treesitter").indentexpr() or -1
end

local defaults = {} ---@type table<string, boolean>

--- ftplugin など他の設定が決めた値を上書きしないよう、バッファ値が全体値のとき(または
--- ここで設定した値のとき・$VIMRUNTIME のスクリプトが設定した値のとき)だけ設定する
---@param option string
---@param value string|number|boolean
---@return boolean was_set
function M.set_default(option, value)
  local l = vim.api.nvim_get_option_value(option, { scope = "local" })
  local g = vim.api.nvim_get_option_value(option, { scope = "global" })
  defaults[("%s=%s"):format(option, value)] = true

  if l ~= g and not defaults[("%s=%s"):format(option, l)] then
    local info = vim.api.nvim_get_option_info2(option, { scope = "local" })
    local script = vim.tbl_filter(function(e)
      return e.sid == info.last_set_sid
    end, vim.fn.getscriptinfo())
    if not (#script == 1 and vim.startswith(script[1].name, vim.fn.expand("$VIMRUNTIME"))) then
      return false
    end
  end

  vim.api.nvim_set_option_value(option, value, { scope = "local" })
  return true
end

local function check()
  local health = {
    ["tree-sitter (CLI)"] = vim.fn.executable("tree-sitter") == 1,
    ["C compiler"] = vim.env.CC ~= nil or vim.fn.executable("cc") == 1,
    tar = vim.fn.executable("tar") == 1,
    curl = vim.fn.executable("curl") == 1,
  }
  for _, ok in pairs(health) do
    if not ok then
      return false, health
    end
  end
  return true, health
end

-- tree-sitter CLI の供給元は mason の tree-sitter-cli だけ(PATH には無い)。
-- mason の ensure_installed でも導入されるが、parser の導入はこの完了を待ってから走らせる
---@param cb fun(ok: boolean, err?: string)
local function ensure_cli(cb)
  if vim.fn.executable("tree-sitter") == 1 then
    return cb(true)
  end
  local mr = require("mason-registry")
  mr.refresh(function()
    local p = mr.get_package("tree-sitter-cli")
    if p:is_installed() then
      return cb(vim.fn.executable("tree-sitter") == 1, "tree-sitter-cli is installed but not on PATH")
    end
    local err = "Failed to install tree-sitter-cli with mason.nvim"
    -- mason の ensure_installed が同じ package を先に導入中のことがある(二重 install は assert で落ちる)
    if p:is_installing() then
      p:once("install:success", vim.schedule_wrap(function()
        cb(true)
      end))
      p:once("install:failed", vim.schedule_wrap(function()
        cb(false, err)
      end))
      return
    end
    p:install(nil, vim.schedule_wrap(function(success)
      cb(success, success and nil or err)
    end))
  end)
end

--- 前提(tree-sitter CLI・C compiler・tar・curl)が揃ったら cb を呼ぶ。揃わなければ fail(なければ通知)へメッセージを渡す
---@param cb fun()
---@param fail? fun(msg: string) 通知の代わりに呼ぶ。通知を見る人がいない子 nvim の hook 用
function M.build(cb, fail)
  ensure_cli(function(_, err)
    local ok, health = check()
    if ok then
      return cb()
    end
    local lines = { "Unmet requirements for nvim-treesitter main:" }
    local keys = vim.tbl_keys(health)
    table.sort(keys)
    for _, k in ipairs(keys) do
      lines[#lines + 1] = ("- %s %s"):format(health[k] and "OK" or "NG", k)
    end
    if err then
      lines[#lines + 1] = err
    end
    local msg = table.concat(lines, "\n")
    if fail then
      return fail(msg)
    end
    vim.notify(msg, vim.log.levels.ERROR, { title = "nvim-treesitter" })
  end)
end

return M
