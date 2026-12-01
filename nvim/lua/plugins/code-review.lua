local function format_comments()
  local ok_state, state = pcall(require, "code-review.state")
  local ok_fmt, formatter = pcall(require, "code-review.formatter")
  if not ok_state or not ok_fmt then
    vim.notify("code-review.nvim is not loaded", vim.log.levels.ERROR)
    return
  end
  local comments = state.get_comments()
  if not comments or #comments == 0 then
    vim.notify("No review comments", vim.log.levels.WARN)
    return
  end
  return formatter.format(comments), #comments
end

local function send_to_claude(content, count)
  local ok_cc = pcall(require, "claudecode")
  if not ok_cc then
    vim.notify("claudecode.nvim is not loaded", vim.log.levels.ERROR)
    return
  end

  local tmpfile, tmp_err = require("utils.claudecode_tmpfile").create(
    vim.split(content, "\n", { plain = true }),
    { subdir = "claudecode-review", ext = "md" }
  )
  if not tmpfile then
    vim.notify(tmp_err or "unknown error", vim.log.levels.ERROR)
    return
  end

  local herdr = require("utils.codex_herdr")
  herdr.via_claude(function()
    local success, err = require("utils.claudecode_send").send(tmpfile, {
      context = "code-review",
      label = string.format("レビューコメント %d件", count),
    })
    if not success then
      vim.notify("Failed: " .. (err or "unknown"), vim.log.levels.ERROR)
    end
  end, function()
    herdr.send_to("claude", "@" .. tmpfile .. " ")
  end)
end

return {
  "choplin/code-review.nvim",
  event = "VeryLazy", -- デフォルトキーマップ(<leader>rc等)を早期に有効化
  config = function()
    require("code-review").setup({
      output = {
        format = "minimal", -- AI向け簡潔形式
      },
    })
  end,
  keys = {
    {
      "<leader>ra",
      function()
        local content, count = format_comments()
        if not content then
          return
        end

        local codex = require("utils.codex_herdr")
        codex.route(function()
          send_to_claude(content, count)
        end, function()
          codex.send(content)
        end)
      end,
      desc = "Send review to agent",
    },
  },
}
