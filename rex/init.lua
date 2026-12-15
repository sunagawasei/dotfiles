-- タブに進捗を表示し、エージェント自身の状態と通知は Rex に任せる。
local board = require("board")
rex.action { name = "task_board", title = "タスク一覧", run = board.open }
rex.bind("cmd+j", "task_board")
rex.bind("ctrl+z", function() return true end)

local scroll = require("scroll")
for _, key in ipairs({ "j", "k", "u", "d" }) do
  rex.bind("alt+" .. key, scroll(key))
end
