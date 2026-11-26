local M = {}

local function workspace_agents()
  local workspace = vim.env.HERDR_WORKSPACE_ID
  if not workspace or workspace == "" then
    return nil, "Codex へ送るには Herdr workspace 内で Neovim を開いてください"
  end
  if vim.fn.executable("herdr") ~= 1 then
    return nil, "herdr CLI が見つかりません"
  end
  local result = vim.system({ "herdr", "agent", "list" }, { text = true, timeout = 2000 }):wait()
  local ok, response = pcall(vim.json.decode, result.stdout or "")
  if
    result.code ~= 0
    or not ok
    or type(response) ~= "table"
    or type(response.result) ~= "table"
    or type(response.result.agents) ~= "table"
  then
    return nil, "Herdr のエージェント一覧を取得できません"
  end
  return vim.tbl_filter(function(agent)
    return agent.workspace_id == workspace
  end, response.result.agents)
end

function M.send(content)
  local agents, err = workspace_agents()
  if not agents then
    vim.notify(err, vim.log.levels.WARN)
    return
  end
  local candidates = vim.tbl_filter(function(agent)
    return agent.agent == "codex"
  end, agents)
  if #candidates ~= 1 then
    vim.notify("この workspace の Codex pane を一つに特定できません", vim.log.levels.WARN)
    return
  end
  local target = candidates[1]
  local status = target.agent_status
  if status ~= "idle" and status ~= "done" and status ~= "working" then
    vim.notify("Codex の通常の入力欄が使える状態になってから送ってください", vim.log.levels.WARN)
    return
  end
  content = content:gsub("\r\n", "\n"):gsub("\r", "\n"):gsub("[%z\1-\8\11-\31\127]", "")
  -- Codex が終了して zsh に戻った直後でも改行を Enter として扱わせない。
  local paste = "\27[200~" .. content .. "\27[201~"
  local sent = vim.system({ "herdr", "pane", "send-text", target.pane_id, paste }, { timeout = 2000 }):wait()
  if sent.code ~= 0 then
    vim.notify("Codex pane への貼り付けに失敗しました", vim.log.levels.WARN)
  else
    vim.api.nvim_echo({ { "Codex の入力欄に追加しました" } }, false, {})
  end
end

local function send_file()
  local path = vim.api.nvim_buf_get_name(0)
  if vim.bo.filetype == "oil" then
    local oil = require("oil")
    local entry, dir = oil.get_cursor_entry(), oil.get_current_dir()
    path = entry and dir and vim.fs.joinpath(dir, entry.name) or ""
  end
  if path == "" or path:find("://", 1, true) then
    vim.notify("送信できるファイルがありません", vim.log.levels.WARN)
    return
  end
  M.send("@" .. path .. " ")
end

function M.send_range(first, last)
  local path = vim.api.nvim_buf_get_name(0)
  if path == "" or vim.bo.buftype ~= "" then
    vim.notify("ファイルの行を選んでください", vim.log.levels.WARN)
    return
  end
  local reference = string.format("%s:%d", path, first)
  if first ~= last then
    reference = reference .. "-" .. last
  end
  M.send(reference)
end

function M.route(send_to_claude, send_to_codex)
  if (vim.env.HERDR_WORKSPACE_ID or "") == "" then
    send_to_claude()
    return
  end

  local agents, err = workspace_agents()
  if not agents then
    vim.notify(err, vim.log.levels.WARN)
    return
  end
  local has_codex = vim.iter(agents):any(function(agent)
    return agent.agent == "codex"
  end)
  if not has_codex then
    send_to_claude()
    return
  end

  local has_claude = require("claudecode").is_claude_connected() or vim.iter(agents):any(function(agent)
    return agent.agent == "claude"
  end)
  if not has_claude then
    send_to_codex()
    return
  end

  local buffer = vim.api.nvim_get_current_buf()
  local changedtick = vim.api.nvim_buf_get_changedtick(buffer)
  vim.ui.select({ "Claude Code", "Codex" }, { prompt = "送信先" }, function(choice)
    if not choice then
      return
    end
    if vim.api.nvim_get_current_buf() ~= buffer or vim.api.nvim_buf_get_changedtick(buffer) ~= changedtick then
      vim.notify("元のバッファが変わりました。もう一度選択してください", vim.log.levels.WARN)
      return
    end
    if choice == "Codex" then
      send_to_codex()
    else
      send_to_claude(true)
    end
  end)
end

local function send_selection(visual)
  local cursor = vim.fn.line(".")
  local anchor = visual and vim.fn.line("v") or cursor
  local first, last = math.min(cursor, anchor), math.max(cursor, anchor)
  M.route(function(from_picker)
    if from_picker then
      vim.cmd.ClaudeCodeSend({ range = { first, last } })
    else
      vim.cmd(visual and "ClaudeCodeSend" or ".ClaudeCodeSend")
    end
  end, function()
    M.send_range(first, last)
  end)
end

local function map_oil(buf)
  vim.keymap.set("n", "<leader>at", function()
    M.route(function()
      vim.cmd.ClaudeCodeTreeAdd()
    end, send_file)
  end, { buffer = buf, desc = "Send Oil entry to agent" })
end

function M.setup_keymaps()
  vim.keymap.set("n", "<leader>as", function()
    send_selection(false)
  end, { desc = "Send current line to agent" })
  vim.keymap.set("x", "<leader>as", function()
    send_selection(true)
  end, { desc = "Send selected lines to agent" })
  vim.keymap.set("n", "<leader>ab", function()
    M.route(function()
      vim.cmd("ClaudeCodeAdd %")
    end, send_file)
  end, { desc = "Send current file to agent" })

  local group = vim.api.nvim_create_augroup("AgentSendOil", { clear = true })
  vim.api.nvim_create_autocmd("FileType", {
    group = group,
    pattern = "oil",
    callback = function(event)
      map_oil(event.buf)
    end,
  })
  for _, buf in ipairs(vim.api.nvim_list_bufs()) do
    if vim.bo[buf].filetype == "oil" then
      map_oil(buf)
    end
  end
end

return M
