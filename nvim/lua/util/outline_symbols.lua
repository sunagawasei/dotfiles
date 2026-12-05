local M = {}

function M.markdown(buf, end_lnum)
  local headings, fenced = {}, false
  for lnum, line in ipairs(vim.api.nvim_buf_get_lines(buf, 0, end_lnum or -1, false)) do
    if line:match("^```") or line:match("^~~~") then
      fenced = not fenced
    elseif not fenced then
      local marks, title = line:match("^(#+)%s+(.*)")
      if marks and #marks <= 6 then
        headings[#headings + 1] = {
          level = #marks,
          name = title,
          lnum = lnum,
          col = 1,
          kind = "MarkdownH" .. #marks,
        }
      end
    end
  end
  return headings
end

function M.treesitter(buf)
  local parser = vim.treesitter.get_parser(buf)
  if not parser then
    return {}
  end

  local opts = require("dropbar.configs").opts.sources.treesitter
  local symbols = {}
  local function visit(node)
    local node_type = node:type()
    -- dropbar と同じ順で最初に一致する接頭辞を採用する
    for _, kind in ipairs(opts.valid_types) do
      if vim.startswith(node_type, kind) then
        local text = vim.treesitter.get_node_text(node, buf):gsub("\n", " ")
        local name = vim.trim(vim.fn.matchstr(text, opts.name_regex)):gsub("%s+", " ")
        if name ~= "" then
          local row, col, end_row, end_col = node:range()
          symbols[#symbols + 1] = {
            name = name,
            kind = kind:gsub("^%l", string.upper):gsub("_(%l)", string.upper):gsub("_", ""),
            lnum = row + 1,
            col = col + 1,
            end_lnum = end_row + 1,
            end_col = end_col + 1,
          }
        end
        break
      end
    end

    for i = 0, node:named_child_count() - 1 do
      visit(node:named_child(i))
    end
  end

  for _, tree in ipairs(parser:parse() or {}) do
    visit(tree:root())
  end
  return symbols
end

return M
