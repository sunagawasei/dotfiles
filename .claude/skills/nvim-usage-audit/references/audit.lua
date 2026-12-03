-- 実マッピング(全mode+開いているバッファのローカル)を書き出し、トラッカーのカウントと並べる。
-- sourceは.vim/ftplugin/プラグイン同梱のマッピングでだけ定義元を指す。require経由のLua定義はinit.luaに潰れる
local hex = function(s) return (s:gsub(".", function(c) return string.format("%02x", c:byte()) end)) end
local norm = function(m) return (m == "x" or m == "s" or m == "v") and "v" or m end

local function source(sid)
  if not sid or sid <= 0 then return "" end
  local info = vim.fn.getscriptinfo({ sid = sid })[1]
  return info and info.name or ""
end

-- 1) 実マッピングのowner表(定義元つき)
local owners = {}
local seen = {}
local function add(mode, mp, buffer)
  local lhs = mp.lhs or ""
  if lhs == "" or lhs:sub(1, 6) == "<Plug>" or lhs:find("<SNR>", 1, true) then return end
  local key = norm(mode) .. ":" .. hex(mp.lhsraw or vim.api.nvim_replace_termcodes(lhs, true, true, true))
  local src = source(mp.sid)
  local dedupe = key .. "|" .. src .. "|" .. (mp.desc or "") .. "|" .. tostring(buffer)
  if seen[dedupe] then return end
  seen[dedupe] = true
  owners[key] = owners[key] or { lhs = lhs, entries = {} }
  table.insert(owners[key].entries, {
    mode = mode, desc = mp.desc or "", source = src, buffer = buffer,
  })
end
for _, mode in ipairs({ "n", "x", "s", "o", "i", "t", "c" }) do
  for _, mp in ipairs(vim.api.nvim_get_keymap(mode)) do add(mode, mp, false) end
  for _, mp in ipairs(vim.api.nvim_buf_get_keymap(0, mode)) do add(mode, mp, true) end
end

-- 2) トラッカーのカウントをlhsrawへ変換
local tracker = vim.json.decode(io.open(vim.env.TRACKER, "r"):read("*a"))
local usage = {}
for k, v in pairs(tracker.keys) do
  local mode, disp = k:match("^(.-):(.*)$")
  local ok, raw = pcall(vim.api.nvim_replace_termcodes, disp, true, true, true)
  if ok then
    local key = norm(mode) .. ":" .. hex(raw)
    usage[key] = (usage[key] or 0) + v.count
  end
end

local f = io.open(vim.env.DUMP_OUT, "w")
f:write(vim.json.encode({ owners = owners, usage = usage }))
f:close()
