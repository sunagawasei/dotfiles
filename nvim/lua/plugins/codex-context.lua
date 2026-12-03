if (vim.env.HERDR_WORKSPACE_ID or "") == "" or (vim.env.HERDR_SOCKET_PATH or "") == "" then
  return
end

require("utils.codex_context").start()
