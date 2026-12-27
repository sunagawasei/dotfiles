local M = {}

local function workspace_agents()
  local workspace = vim.env.HERDR_WORKSPACE_ID
  if not workspace or workspace == "" then
    return nil, "Herdr workspace 内で Neovim を開いてください"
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

local labels = { codex = "Codex", claude = "Claude Code", cursor = "Cursor Agent" }

function M.send_to(agent_kind, content)
  local label = labels[agent_kind]
  local agents, err = workspace_agents()
  if not agents then
    vim.notify(err, vim.log.levels.WARN)
    return
  end
  local candidates = vim.tbl_filter(function(agent)
    return agent.agent == agent_kind
  end, agents)
  if #candidates ~= 1 then
    vim.notify("この workspace の " .. label .. " pane を一つに特定できません", vim.log.levels.WARN)
    return
  end
  local target = candidates[1]
  local status = target.agent_status
  if status ~= "idle" and status ~= "done" and status ~= "working" then
    vim.notify(label .. " の通常の入力欄が使える状態になってから送ってください", vim.log.levels.WARN)
    return
  end
  content = content:gsub("\r\n", "\n"):gsub("\r", "\n"):gsub("[%z\1-\8\11-\31\127]", "")
  -- エージェントが終了して zsh に戻った直後でも改行を Enter として扱わせない。
  local paste = "\27[200~" .. content .. "\27[201~"
  local sent = vim.system({ "herdr", "pane", "send-text", target.pane_id, paste }, { timeout = 2000 }):wait()
  if sent.code ~= 0 then
    vim.notify(label .. " pane への貼り付けに失敗しました", vim.log.levels.WARN)
  else
    vim.api.nvim_echo({ { label .. " の入力欄に追加しました" } }, false, {})
  end
end

function M.send(content)
  M.send_to("codex", content)
end

-- IDE 接続(WebSocket)があればそれで送る。無く、同じ workspace に Claude Code が
-- いれば Herdr の pane へ貼り付ける。どちらも無いときは WebSocket 側の保留動作に任せる。
function M.via_claude(send_ws, send_pane)
  local ok, claudecode = pcall(require, "claudecode")
  if ok and claudecode.is_claude_connected() then
    send_ws()
    return
  end
  local agents = workspace_agents()
  local has_claude = agents
    and vim.iter(agents):any(function(agent)
      return agent.agent == "claude"
    end)
  if has_claude then
    send_pane()
  else
    send_ws()
  end
end

local function send_file(agent_kind)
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
  M.send_to(agent_kind or "codex", "@" .. path .. " ")
end

function M.send_range(first, last, agent_kind)
  local path = vim.api.nvim_buf_get_name(0)
  if path == "" or vim.bo.buftype ~= "" then
    vim.notify("ファイルの行を選んでください", vim.log.levels.WARN)
    return
  end
  local reference
  if agent_kind == "claude" or agent_kind == "cursor" then
    reference = "@" .. path .. "#L" .. first
    if first ~= last then
      reference = reference .. "-" .. last
    end
    reference = reference .. " "
  else
    reference = string.format("%s:%d", path, first)
    if first ~= last then
      reference = reference .. "-" .. last
    end
  end
  M.send_to(agent_kind or "codex", reference)
end

-- after を渡すと、端末のように内容が常に変わる buffer から呼べる。選択画面を閉じた後に呼ぶ。
function M.route(send_to_claude, send_to_pane, after)
  if (vim.env.HERDR_WORKSPACE_ID or "") == "" then
    send_to_claude()
    return
  end

  local agents, err = workspace_agents()
  if not agents then
    vim.notify(err, vim.log.levels.WARN)
    return
  end
  local present = {}
  for _, agent in ipairs(agents) do
    if labels[agent.agent] then
      present[agent.agent] = true
    end
  end
  if not present.codex and not present.cursor then
    send_to_claude()
    return
  end

  present.claude = present.claude or require("claudecode").is_claude_connected()
  local choices = vim.tbl_filter(function(kind)
    return present[kind]
  end, { "claude", "codex", "cursor" })
  if #choices == 1 then
    send_to_pane(choices[1])
    return
  end

  local buffer = vim.api.nvim_get_current_buf()
  local changedtick = vim.api.nvim_buf_get_changedtick(buffer)
  vim.ui.select(choices, {
    prompt = "送信先",
    format_item = function(kind)
      return labels[kind]
    end,
  }, function(choice)
    if after then
      vim.schedule(after)
    end
    if not choice then
      return
    end
    if not after and (vim.api.nvim_get_current_buf() ~= buffer or vim.api.nvim_buf_get_changedtick(buffer) ~= changedtick) then
      vim.notify("元のバッファが変わりました。もう一度選択してください", vim.log.levels.WARN)
      return
    end
    if choice == "claude" then
      send_to_claude(true)
    else
      send_to_pane(choice)
    end
  end)
end

-- ファイルかディレクトリを、この workspace の claude / codex / cursor-agent へ送る。
function M.send_path(path)
  local reference = "@" .. path .. " "
  M.route(function()
    M.via_claude(function()
      vim.cmd("ClaudeCodeAdd " .. vim.fn.fnameescape(path))
    end, function()
      M.send_to("claude", reference)
    end)
  end, function(kind)
    M.send_to(kind, reference)
  end, function()
    if vim.bo.buftype == "terminal" then
      vim.cmd("startinsert")
    end
  end)
end

local function send_selection(visual)
  local cursor = vim.fn.line(".")
  local anchor = visual and vim.fn.line("v") or cursor
  local first, last = math.min(cursor, anchor), math.max(cursor, anchor)
  M.route(function(from_picker)
    M.via_claude(function()
      if from_picker then
        vim.cmd.ClaudeCodeSend({ range = { first, last } })
      else
        vim.cmd(visual and "ClaudeCodeSend" or ".ClaudeCodeSend")
      end
    end, function()
      M.send_range(first, last, "claude")
    end)
  end, function(kind)
    M.send_range(first, last, kind)
  end)
end

local function map_oil(buf)
  vim.keymap.set("n", "<leader>at", function()
    M.route(function()
      M.via_claude(function()
        vim.cmd.ClaudeCodeTreeAdd()
      end, function()
        send_file("claude")
      end)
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
      M.via_claude(function()
        vim.cmd("ClaudeCodeAdd %")
      end, function()
        send_file("claude")
      end)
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
