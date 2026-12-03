-- Goのデバッグ(dlv経由)。キーは書籍「Goならわかるシステムプログラミング」1.4のVS Code操作に合わせる
vim.keymap.set("n", "<F5>", function() require("dap").continue() end, { desc = "Debug: Continue" })
vim.keymap.set("n", "<F10>", function() require("dap").step_over() end, { desc = "Debug: Step Over" })
vim.keymap.set("n", "<F11>", function() require("dap").step_into() end, { desc = "Debug: Step Into" })
vim.keymap.set("n", "<S-F11>", function() require("dap").step_out() end, { desc = "Debug: Step Out" })
vim.keymap.set("n", "<S-F5>", function() require("dap").terminate() end, { desc = "Debug: Stop" })
vim.keymap.set("n", "<leader>db", function() require("dap").toggle_breakpoint() end, { desc = "Debug: Toggle Breakpoint" })
vim.keymap.set("n", "<leader>do", function() require("dap").step_out() end, { desc = "Debug: Step Out" })
vim.keymap.set("n", "<leader>du", function() require("dapui").toggle() end, { desc = "Debug: Toggle UI" })

local dap, dapui = require("dap"), require("dapui")
require("dap-go").setup()
dapui.setup()
dap.listeners.after.event_initialized["dapui"] = function() dapui.open() end
dap.listeners.before.event_terminated["dapui"] = function() dapui.close() end
dap.listeners.before.event_exited["dapui"] = function() dapui.close() end
