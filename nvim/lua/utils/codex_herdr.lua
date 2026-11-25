local M = {}

function M.send(content)
  local workspace = vim.env.HERDR_WORKSPACE_ID
  if not workspace or workspace == "" then
    vim.notify("Codex へ送るには Herdr workspace 内で Neovim を開いてください", vim.log.levels.WARN)
    return
  end
  if vim.fn.executable("herdr") ~= 1 then
    vim.notify("herdr CLI が見つかりません", vim.log.levels.WARN)
    return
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
    vim.notify("Herdr の Codex pane を取得できません", vim.log.levels.WARN)
    return
  end
  local candidates = vim.tbl_filter(function(agent)
    return agent.workspace_id == workspace and agent.agent == "codex"
  end, response.result.agents)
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

return M
