local M = {}

---@alias util.Word { from: integer[], to: integer[] } 1-based 行・0-based 列。to は半開

---@param a integer[]
---@param b integer[]
local function before(a, b)
  return a[1] < b[1] or (a[1] == b[1] and a[2] < b[2])
end

--- 位置昇順に並べる
---@param words util.Word[]
function M.sort(words)
  table.sort(words, function(x, y)
    return before(x.from, y.from)
  end)
  return words
end

--- (row, col) を含む word の index。無ければ nil
---@param words util.Word[] 位置昇順
---@param row integer 1-based
---@param col integer 0-based
---@return integer?
function M.index_at(words, row, col)
  local pos = { row, col }
  for i, w in ipairs(words) do
    if not before(pos, w.from) and before(pos, w.to) then
      return i
    end
  end
end

--- カーソルから count 個先(負なら前)の word。端を越える・カーソルが word 上に無いときは nil
---@param words util.Word[] 位置昇順
---@param row integer
---@param col integer
---@param count integer
---@return util.Word?
function M.target(words, row, col, count)
  local idx = M.index_at(words, row, col)
  if not idx then
    return nil
  end
  return words[idx + count]
end

--- 要求した時点の window・buffer・cursor・changedtick。応答待ちの間に変わっていたら結果を捨てる
---@return fun(): boolean unchanged
local function snapshot()
  local win = vim.api.nvim_get_current_win()
  local bufnr = vim.api.nvim_win_get_buf(win)
  local cursor = vim.api.nvim_win_get_cursor(win)
  local tick = vim.api.nvim_buf_get_changedtick(bufnr)
  return function()
    return vim.api.nvim_win_is_valid(win)
      and vim.api.nvim_get_current_win() == win
      and vim.api.nvim_buf_is_valid(bufnr)
      and vim.api.nvim_win_get_buf(win) == bufnr
      and vim.api.nvim_buf_get_changedtick(bufnr) == tick
      and vim.deep_equal(vim.api.nvim_win_get_cursor(win), cursor)
  end
end

--- 応答の範囲を word に直す。buffer が無効なら nil
---@param client vim.lsp.Client
---@param bufnr integer
---@param highlights table[]
---@return util.Word[]?
local function to_words(client, bufnr, highlights)
  local function byte_col(line, character)
    local ok, lines = pcall(vim.api.nvim_buf_get_lines, bufnr, line, line + 1, false)
    if not ok then
      return nil
    end
    local text = lines[1] or ""
    local ok2, col = pcall(vim.str_byteindex, text, client.offset_encoding, character, false)
    return ok2 and col or character
  end
  local line_count = vim.api.nvim_buf_line_count(bufnr)
  local words = {}
  for _, h in ipairs(highlights) do
    local r = h.range
    if r.start.line >= line_count then
      return nil
    end
    local c1 = byte_col(r.start.line, r.start.character)
    local c2 = byte_col(r["end"].line, r["end"].character)
    if not (c1 and c2) then
      return nil
    end
    words[#words + 1] = { from = { r.start.line + 1, c1 }, to = { r["end"].line + 1, c2 } }
  end
  return M.sort(words)
end

--- カーソル下の単語の count 個先(負なら前)の出現位置へ飛ぶ。
--- LSP が無い・結果が空・カーソルが単語上に無い・応答待ちの間に window/buffer/cursor/内容が
--- 変わったときは何もしない
---@param count integer
function M.jump(count)
  local bufnr = vim.api.nvim_get_current_buf()
  local clients = vim.lsp.get_clients({ bufnr = bufnr, method = "textDocument/documentHighlight" })
  for _, client in ipairs(clients) do
    local unchanged = snapshot()
    local params = vim.lsp.util.make_position_params(0, client.offset_encoding)
    local res = client:request_sync("textDocument/documentHighlight", params, 500, bufnr)
    if not unchanged() then
      return
    end
    if res and not res.err and type(res.result) == "table" and #res.result > 0 then
      local words = to_words(client, bufnr, res.result)
      if not words then
        return
      end
      local cursor = vim.api.nvim_win_get_cursor(0)
      if not M.index_at(words, cursor[1], cursor[2]) then
        return
      end
      local target = M.target(words, cursor[1], cursor[2], count)
      if not target then
        vim.notify("No more references", vim.log.levels.WARN)
        return
      end
      vim.cmd.normal({ "m`", bang = true })
      vim.api.nvim_win_set_cursor(0, target.from)
      vim.cmd.normal({ "zv", bang = true })
      return
    end
  end
end

--- documentHighlight を持つ client が attach した buffer に ]] / [[ を張る
function M.setup_keymaps()
  local function attach(bufnr)
    vim.keymap.set("n", "]]", function()
      M.jump(vim.v.count1)
    end, { buffer = bufnr, desc = "Next Reference" })
    vim.keymap.set("n", "[[", function()
      M.jump(-vim.v.count1)
    end, { buffer = bufnr, desc = "Prev Reference" })
  end
  vim.api.nvim_create_autocmd("LspAttach", {
    group = vim.api.nvim_create_augroup("util_words_keymaps", { clear = true }),
    callback = function(args)
      local client = vim.lsp.get_client_by_id(args.data.client_id)
      if client and client:supports_method("textDocument/documentHighlight", args.buf) then
        attach(args.buf)
      end
    end,
    desc = "Reference jump keymaps (]] / [[)",
  })
  -- VeryLazy より前に attach 済みの buffer
  for _, client in ipairs(vim.lsp.get_clients()) do
    if client:supports_method("textDocument/documentHighlight") then
      for bufnr in pairs(client.attached_buffers) do
        attach(bufnr)
      end
    end
  end
end

return M
