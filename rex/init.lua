-- エージェント自身の状態と通知は Rex に任せる。
rex.bind("ctrl+z", function() return true end)

local scroll = require("scroll")
for _, key in ipairs({ "j", "k", "u", "d" }) do
  rex.bind("alt+" .. key, scroll(key))
end
