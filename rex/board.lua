local M = {}

-- GUI から起動した Rex はログインシェルの PATH を継承しない場合がある。
local function run(...)
  local args = { os.getenv("HOME") .. "/.local/bin/rex-task-board", ... }
  local result, err = rex.exec(args, { timeout = 8 })
  if not result then error(tostring(err)) end
  if not result.ok then error(result.stderr) end
  return result.stdout
end

local function invoke(ctx, ...)
  return assert(rex.json.decode(run("rex", "--pane", ctx.block_id, ...)))
end

local function connect(ctx)
  local process = rex.block.call("com.superlogical.terminal", "process", {})
  local cwd = process and process.foreground and process.foreground.cwd
  local choice = rex.ui.pick {
    title = "このタブのタスク一覧",
    items = {
      { id = "new", title = "一覧を作成", subtitle = cwd },
      { id = "existing", title = "既存の共有一覧を開く" },
    },
  }
  if not choice then return end
  local name = choice == "new" and ("rex-" .. ctx.block_id:sub(-12) .. ".json") or ""
  local path = rex.ui.input {
    title = choice == "new" and "作成先を確認" or "既存の共有一覧の絶対パス",
    value = cwd and (cwd .. "/.claude/tasks/" .. name) or "",
    placeholder = "/path/to/project/.claude/tasks/work.json",
  }
  if not path then return end
  assert(path:match("^/") and path:match("/%.claude/tasks/[^/]+%.json$"), "一覧の絶対パスを指定してください")
  if choice == "new" then run("init", "--list", path) end
  return invoke(ctx, "--list", path)
end

local function choose_action(task)
  local items = {
    { id = "implementing", title = "1  進行中" },
    { id = "done", title = "2  完了" },
    { id = "queued", title = "3  未着手" },
    { id = "waiting", title = "4  待機中" },
  }
  if task.open then
    table.insert(items, { id = "up", title = "5  上へ移動" })
    table.insert(items, { id = "down", title = "6  下へ移動" })
  end
  local action = rex.ui.pick { title = task.title, items = items }
  if action == "waiting" then
    local reason = rex.ui.input { title = "待機理由", placeholder = "例）レビュー待ち" }
    if not reason then return end
    if reason:match("%S") then action = "waiting (" .. reason .. ")" end
  end
  return action
end

function M.open(ctx)
  assert(ctx.block_id, "ターミナルから開いてください")
  local view = invoke(ctx)
  if view.unbound then view = connect(ctx) end
  if not view then return end
  while true do
    local items = {}
    for i, task in ipairs(view.tasks) do
      items[i] = { id = tostring(i), title = task.mark .. " " .. task.title, subtitle = task.id .. "  " .. task.status }
    end
    table.insert(items, { id = "add", title = "[+] タスクを追加" })
    local choice = rex.ui.pick { title = view.summary, placeholder = "タスクを検索", items = items }
    if not choice then return end
    if choice == "add" then
      local title = rex.ui.input { title = "新しいタスク" }
      if title and title:match("%S") then
        view = invoke(ctx, "--", view.revision, "", title)
      end
    else
      local task = view.tasks[tonumber(choice)]
      local action = choose_action(task)
      if action then view = invoke(ctx, "--", view.revision, task.id, action) end
    end
  end
end

return M
