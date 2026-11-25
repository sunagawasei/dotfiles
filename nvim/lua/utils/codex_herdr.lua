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
  if target.agent_status ~= "idle" and target.agent_status ~= "done" then
    vim.notify("Codex が入力待ちになってから送ってください", vim.log.levels.WARN)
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

function M.send_file()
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
  local lines = vim.api.nvim_buf_get_lines(0, first - 1, last, true)
  M.send(string.format("%s:%d-%d\n%s\n", path, first, last, table.concat(lines, "\n")))
end

local function send_to_agent(visual)
  local function send_to_claude()
    vim.cmd(visual and "ClaudeCodeSend" or ".ClaudeCodeSend")
  end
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

  local cursor = vim.fn.line(".")
  local anchor = visual and vim.fn.line("v") or cursor
  local first, last = math.min(cursor, anchor), math.max(cursor, anchor)
  local has_claude = require("claudecode").is_claude_connected() or vim.iter(agents):any(function(agent)
    return agent.agent == "claude"
  end)
  if not has_claude then
    M.send_range(first, last)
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
      M.send_range(first, last)
    else
      vim.cmd.ClaudeCodeSend({ range = { first, last } })
    end
  end)
end

function M.setup_selection_keymaps()
  vim.keymap.set("n", "<leader>as", function()
    send_to_agent(false)
  end, { desc = "Send current line to agent" })
  vim.keymap.set("x", "<leader>as", function()
    send_to_agent(true)
  end, { desc = "Send selected lines to agent" })
end

return M
