local M = require("util.words")

local function w(r1, c1, r2, c2)
  return { from = { r1, c1 }, to = { r2, c2 } }
end

-- 位置昇順: 行3 の 4-7、行5 の 0-3、行9 の 2-5
local words = { w(3, 4, 3, 7), w(5, 0, 5, 3), w(9, 2, 9, 5) }

local index_cases = {
  { name = "word の先頭", row = 3, col = 4, expected = 1 },
  { name = "word の末尾の1文字", row = 3, col = 6, expected = 1 },
  { name = "to は半開で word に含まれない", row = 3, col = 7, expected = nil },
  { name = "word の手前", row = 3, col = 3, expected = nil },
  { name = "2つ目の word", row = 5, col = 1, expected = 2 },
  { name = "どの word にも無い行", row = 4, col = 0, expected = nil },
}
for _, c in ipairs(index_cases) do
  local actual = M.index_at(words, c.row, c.col)
  assert(actual == c.expected, string.format("index_at(%s): expected %s, got %s", c.name, c.expected, actual))
end

local target_cases = {
  { name = "次へ1", row = 3, col = 5, count = 1, expected = words[2] },
  { name = "次へ2(カウント)", row = 3, col = 5, count = 2, expected = words[3] },
  { name = "前へ1", row = 9, col = 2, count = -1, expected = words[2] },
  { name = "末尾から次は止まる", row = 9, col = 3, count = 1, expected = nil },
  { name = "先頭から前は止まる", row = 3, col = 4, count = -1, expected = nil },
  { name = "カウントが範囲を超えると止まる", row = 3, col = 4, count = 3, expected = nil },
  { name = "word 上に無いと何もしない", row = 4, col = 0, count = 1, expected = nil },
}
for _, c in ipairs(target_cases) do
  local actual = M.target(words, c.row, c.col, c.count)
  assert(actual == c.expected, string.format("target(%s): unexpected result", c.name))
end

-- sort: 入力順に依存しない
local shuffled = M.sort({ words[3], words[1], words[2] })
assert(shuffled[1] == words[1] and shuffled[2] == words[2] and shuffled[3] == words[3], "sort: 位置昇順にならない")

-- jump: 模擬クライアントで応答待ちの間の状態変化を再現する
local function highlight(line, c1, c2)
  return { range = { start = { line = line, character = c1 }, ["end"] = { line = line, character = c2 } } }
end

---@param highlights table[]
---@param hook fun()? request_sync の待機中に走らせる処理
local function run_jump(count, lines, cursor, highlights, hook)
  local bufa = vim.api.nvim_create_buf(true, false)
  vim.api.nvim_buf_set_lines(bufa, 0, -1, false, lines)
  vim.api.nvim_set_current_buf(bufa)
  vim.api.nvim_win_set_cursor(0, cursor)
  local client = {
    offset_encoding = "utf-16",
    request_sync = function()
      if hook then
        hook(bufa)
      end
      return { result = highlights }
    end,
  }
  local orig_get_clients, orig_notify = vim.lsp.get_clients, vim.notify
  vim.lsp.get_clients = function()
    return { client }
  end
  vim.notify = function() end
  local ok, err = pcall(M.jump, count)
  vim.lsp.get_clients, vim.notify = orig_get_clients, orig_notify
  assert(ok, "jump が error: " .. tostring(err))
  return bufa
end

-- 通常: UTF-16 応答(絵文字は UTF-16 で2、UTF-8 で4)を byte 列に直して飛ぶ
do
  local line = "😀 x x x"
  -- x は UTF-16 の 3-4、5-6、7-8。byte 列では 5、7、9
  local hs = { highlight(0, 3, 4), highlight(0, 5, 6), highlight(0, 7, 8) }
  run_jump(1, { line }, { 1, 5 }, hs)
  local c = vim.api.nvim_win_get_cursor(0)
  assert(c[1] == 1 and c[2] == 7, "UTF-16 応答で次の参照へ飛ばない: " .. vim.inspect(c))
  run_jump(2, { line }, { 1, 5 }, hs)
  c = vim.api.nvim_win_get_cursor(0)
  assert(c[2] == 9, "カウント付きで2つ先へ飛ばない: " .. vim.inspect(c))
  run_jump(-1, { line }, { 1, 9 }, hs)
  c = vim.api.nvim_win_get_cursor(0)
  assert(c[2] == 7, "前の参照へ飛ばない: " .. vim.inspect(c))
end

-- 応答待ちの間に別 buffer へ切り替わると、切替先のカーソルを動かさない
do
  local other = vim.api.nvim_create_buf(true, false)
  vim.api.nvim_buf_set_lines(other, 0, -1, false, { "aaaa", "bbbb" })
  run_jump(1, { "x", "x" }, { 1, 0 }, { highlight(0, 0, 1), highlight(1, 0, 1) }, function()
    vim.api.nvim_set_current_buf(other)
    vim.api.nvim_win_set_cursor(0, { 1, 0 }) -- 応答の最初の範囲と同じ位置
  end)
  assert(vim.api.nvim_get_current_buf() == other, "切替先 buffer のまま")
  local c = vim.api.nvim_win_get_cursor(0)
  assert(c[1] == 1 and c[2] == 0, "切替先のカーソルが動いた: " .. vim.inspect(c))
end

-- 応答待ちの間に内容が編集されると(changedtick)動かさない
do
  run_jump(1, { "x", "x" }, { 1, 0 }, { highlight(0, 0, 1), highlight(1, 0, 1) }, function(buf)
    vim.api.nvim_buf_set_lines(buf, 0, 1, false, { "yy" })
  end)
  local c = vim.api.nvim_win_get_cursor(0)
  assert(c[1] == 1 and c[2] == 0, "編集後に動いた: " .. vim.inspect(c))
end

-- 応答待ちの間にカーソルが動くと動かさない
do
  run_jump(1, { "x", "x" }, { 1, 0 }, { highlight(0, 0, 1), highlight(1, 0, 1) }, function()
    vim.api.nvim_win_set_cursor(0, { 2, 0 })
  end)
  local c = vim.api.nvim_win_get_cursor(0)
  assert(c[1] == 2 and c[2] == 0, "カーソル移動後に動いた: " .. vim.inspect(c))
end

-- 応答待ちの間に buffer が破棄されても error にならず、残った buffer を動かさない
do
  local keep = vim.api.nvim_create_buf(true, false)
  vim.api.nvim_buf_set_lines(keep, 0, -1, false, { "kkkk", "kkkk" })
  vim.api.nvim_set_current_buf(keep)
  vim.api.nvim_win_set_cursor(0, { 2, 3 })
  run_jump(1, { "x", "x" }, { 1, 0 }, { highlight(0, 0, 1), highlight(1, 0, 1) }, function(buf)
    vim.api.nvim_buf_delete(buf, { force = true })
  end)
  assert(vim.api.nvim_get_current_buf() == keep, "破棄後に別 buffer へ移った")
  local c = vim.api.nvim_win_get_cursor(0)
  assert(c[1] == 2 and c[2] == 3, "破棄後に動いた: " .. vim.inspect(c))
end

-- 範囲が buffer の行数を超える応答(古い応答)は何もしない
do
  run_jump(1, { "x" }, { 1, 0 }, { highlight(0, 0, 1), highlight(99, 0, 1) })
  local c = vim.api.nvim_win_get_cursor(0)
  assert(c[1] == 1 and c[2] == 0, "範囲外の応答で動いた: " .. vim.inspect(c))
end
