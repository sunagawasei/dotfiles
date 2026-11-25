return {
  "leejh903/codex.nvim",
  commit = "ea699ace144d6db24ad0fbb1973fd8bb398665f5",
  cond = function()
    return (vim.env.HERDR_WORKSPACE_ID or "") ~= "" and (vim.env.HERDR_SOCKET_PATH or "") ~= ""
  end,
  config = function()
    require("utils.codex_context").start()
  end,
}
