local map = vim.keymap.set

-- 表示行単位で上下に動く(カウント指定時は論理行)
map({ "n", "x" }, "j", "v:count == 0 ? 'gj' : 'j'", { desc = "Down", expr = true, silent = true })
map({ "n", "x" }, "<Down>", "v:count == 0 ? 'gj' : 'j'", { desc = "Down", expr = true, silent = true })
map({ "n", "x" }, "k", "v:count == 0 ? 'gk' : 'k'", { desc = "Up", expr = true, silent = true })
map({ "n", "x" }, "<Up>", "v:count == 0 ? 'gk' : 'k'", { desc = "Up", expr = true, silent = true })

-- ウィンドウ移動
map("n", "<C-h>", "<C-w>h", { desc = "Go to Left Window", remap = true })
map("n", "<C-j>", "<C-w>j", { desc = "Go to Lower Window", remap = true })
map("n", "<C-k>", "<C-w>k", { desc = "Go to Upper Window", remap = true })
map("n", "<C-l>", "<C-w>l", { desc = "Go to Right Window", remap = true })

-- 行の移動
map("i", "<A-j>", "<esc><cmd>m .+1<cr>==gi", { desc = "Move Down" })
map("i", "<A-k>", "<esc><cmd>m .-2<cr>==gi", { desc = "Move Up" })
map("x", "<A-j>", ":<C-u>execute \"'<,'>move '>+\" . v:count1<cr>gv=gv", { desc = "Move Down" })
map("x", "<A-k>", ":<C-u>execute \"'<,'>move '<-\" . (v:count1 + 1)<cr>gv=gv", { desc = "Move Up" })

map("n", "<leader>bb", "<cmd>e #<cr>", { desc = "Switch to Other Buffer" })

-- Esc で検索ハイライトとスニペットのジャンプ状態を消す
map({ "i", "n", "s" }, "<esc>", function()
  vim.cmd("noh")
  if vim.snippet.active() then
    vim.snippet.stop()
  end
  return "<esc>"
end, { expr = true, desc = "Escape and Clear hlsearch" })

-- 検索方向に関わらず n は前方、N は後方へ進む
map("n", "n", "'Nn'[v:searchforward].'zv'", { expr = true, desc = "Next Search Result" })
map("x", "n", "'Nn'[v:searchforward]", { expr = true, desc = "Next Search Result" })
map("o", "n", "'Nn'[v:searchforward]", { expr = true, desc = "Next Search Result" })
map("n", "N", "'nN'[v:searchforward].'zv'", { expr = true, desc = "Prev Search Result" })
map("x", "N", "'nN'[v:searchforward]", { expr = true, desc = "Prev Search Result" })
map("o", "N", "'nN'[v:searchforward]", { expr = true, desc = "Prev Search Result" })

-- 挿入モードの undo の区切りを足す
map("i", ",", ",<c-g>u")
map("i", ".", ".<c-g>u")
map("i", ";", ";<c-g>u")

-- インデント後も選択を維持する
map("x", "<", "<gv")
map("x", ">", ">gv")

map("n", "<leader>l", "<cmd>Lazy<cr>", { desc = "Lazy" })

-- ウィンドウ分割
map("n", "<leader>-", "<C-W>s", { desc = "Split Window Below", remap = true })
map("n", "<leader>|", "<C-W>v", { desc = "Split Window Right", remap = true })

-- タブ
map("n", "<leader><tab>l", "<cmd>tablast<cr>", { desc = "Last Tab" })
map("n", "<leader><tab>o", "<cmd>tabonly<cr>", { desc = "Close Other Tabs" })
map("n", "<leader><tab>f", "<cmd>tabfirst<cr>", { desc = "First Tab" })
map("n", "<leader><tab><tab>", "<cmd>tabnew<cr>", { desc = "New Tab" })
map("n", "<leader><tab>]", "<cmd>tabnext<cr>", { desc = "Next Tab" })
map("n", "<leader><tab>d", "<cmd>tabclose<cr>", { desc = "Close Tab" })
map("n", "<leader><tab>[", "<cmd>tabprevious<cr>", { desc = "Previous Tab" })

vim.keymap.set("n", "<leader>gA", "<cmd>Pipeline<cr>", { desc = "GitHub Actions" })

vim.api.nvim_create_user_command("CodexHerdrSend", function(opts)
  require("utils.codex_herdr").send_range(opts.line1, opts.line2)
end, { range = true, desc = "Send lines to Codex in this Herdr workspace" })
require("utils.codex_herdr").setup_keymaps()

-- 診断表示用のキーマップ
vim.keymap.set("n", "gl", vim.diagnostic.open_float, { desc = "Line diagnostics" })

-- 診断間の移動
vim.keymap.set("n", "[d", function()
  vim.diagnostic.jump({ count = -vim.v.count1, float = true })
end, { desc = "Previous diagnostic" })
vim.keymap.set("n", "]d", function()
  vim.diagnostic.jump({ count = vim.v.count1, float = true })
end, { desc = "Next diagnostic" })

-- 診断メッセージコピー関数
local function copy_diagnostics()
  local diagnostics = vim.diagnostic.get(0, { lnum = vim.fn.line('.') - 1 })
  if #diagnostics == 0 then
    vim.notify("No diagnostics on current line", vim.log.levels.INFO)
    return
  end

  local messages = {}
  for _, diag in ipairs(diagnostics) do
    table.insert(messages, diag.message)
  end

  local text = table.concat(messages, "\n")
  vim.fn.setreg('+', text)
  vim.notify("Diagnostic copied to clipboard", vim.log.levels.INFO)
end

-- 診断コピー
vim.keymap.set("n", "<leader>dy", copy_diagnostics, { desc = "Yank diagnostics" })

-- ファイル保存（Normal、Insert、Visual モード）
vim.keymap.set({ "n", "i", "v" }, "<C-s>", "<cmd>w<cr><esc>", { desc = "Save file" })

-- ファイル全体をコピー（Normal モード）
vim.keymap.set("n", "<C-c>", "<cmd>%y+<cr>", { desc = "Copy entire file" })

-- ファイルパスを取得
local function get_file_path()
  local bufname = vim.fn.expand('%:p')

  -- oil.nvimのバッファの場合はカーソル位置のエントリのパスを取得
  if bufname:match('^oil://') then
    local ok, oil = pcall(require, "oil")
    if ok then
      local entry = oil.get_cursor_entry()
      local dir = oil.get_current_dir()
      if entry and dir then
        return dir .. entry.name
      end
    end
    -- フォールバック: oil://プレフィックスを削除
    return bufname:gsub('^oil://', '')
  end

  return bufname
end

local function systemlist_ok(cmd)
  local output = vim.fn.systemlist(cmd)
  if vim.v.shell_error ~= 0 or not output or output[1] == "" then
    return nil
  end
  return output[1]
end

local function get_git_root(path)
  if not path or path == "" then
    return nil
  end

  local dir = path
  if vim.fn.isdirectory(path) == 0 then
    dir = vim.fn.fnamemodify(path, ":h")
  end

  return systemlist_ok({ "git", "-C", dir, "rev-parse", "--show-toplevel" })
end

local function get_git_branch(root)
  return systemlist_ok({ "git", "-C", root, "rev-parse", "--abbrev-ref", "HEAD" })
end

local function get_git_remote(root)
  return systemlist_ok({ "git", "-C", root, "remote", "get-url", "origin" })
end

local function normalize_github_remote(remote)
  if not remote or remote == "" then
    return nil
  end

  local https = remote
  https = https:gsub("^git@github.com:", "https://github.com/")
  https = https:gsub("^ssh://git@github.com/", "https://github.com/")
  https = https:gsub("%.git$", "")

  if not https:match("^https://github.com/") then
    return nil
  end

  return https
end

local function get_repo_relative(path, root)
  if not path or path == "" or not root or root == "" then
    return nil
  end

  if path == root then
    return ""
  end

  local prefix = root .. "/"
  if path:sub(1, #prefix) ~= prefix then
    return nil
  end

  return path:sub(#prefix + 1)
end

local function get_github_url(path)
  local root = get_git_root(path)
  if not root then
    return nil, "Not a git repo"
  end

  local remote = get_git_remote(root)
  local base = normalize_github_remote(remote)
  if not base then
    return nil, "Not a GitHub remote"
  end

  local branch = get_git_branch(root)
  if not branch then
    return nil, "No branch"
  end

  local rel = get_repo_relative(path, root)
  if rel == nil then
    return nil, "Path not in repo"
  end

  local kind = vim.fn.isdirectory(path) == 1 and "tree" or "blob"
  local url = string.format("%s/%s/%s", base, kind, branch)
  if rel ~= "" then
    url = url .. "/" .. rel
  end

  return url
end

local function get_line_range()
  local mode = vim.fn.mode()
  if mode == "v" or mode == "V" or mode == "\22" then
    local start_line = vim.fn.line("v")
    local end_line = vim.fn.line(".")
    if start_line > end_line then
      start_line, end_line = end_line, start_line
    end
    return start_line, end_line
  end

  local line = vim.fn.line(".")
  return line, line
end

-- ファイルパスをクリップボードにコピー
vim.keymap.set("n", "<leader>yp", function()
  local path = get_file_path()
  if path and path ~= "" then
    vim.fn.setreg('+', path)
    vim.notify("Copied absolute path: " .. path, vim.log.levels.INFO)
  else
    vim.notify("No file path available", vim.log.levels.WARN)
  end
end, { desc = "Yank absolute path" })

vim.keymap.set("n", "<leader>yr", function()
  local path = get_file_path()
  if path and path ~= "" then
    local relative = vim.fn.fnamemodify(path, ':.')
    vim.fn.setreg('+', relative)
    vim.notify("Copied relative path: " .. relative, vim.log.levels.INFO)
  else
    vim.notify("No file path available", vim.log.levels.WARN)
  end
end, { desc = "Yank relative path" })

-- GitHub URLをクリップボードにコピー
vim.keymap.set("n", "<leader>yg", function()
  local path = get_file_path()
  if not path or path == "" then
    vim.notify("No file path available", vim.log.levels.WARN)
    return
  end

  local url, err = get_github_url(path)
  if not url then
    vim.notify(err or "GitHub URL not available", vim.log.levels.WARN)
    return
  end

  vim.fn.setreg('+', url)
  vim.notify("Copied GitHub URL: " .. url, vim.log.levels.INFO)
end, { desc = "Yank GitHub URL" })

-- GitHub行リンクをクリップボードにコピー
vim.keymap.set({ "n", "v" }, "<leader>yl", function()
  if vim.fn.expand('%:p'):match('^oil://') then
    vim.notify("Line link is not available in oil buffers", vim.log.levels.WARN)
    return
  end

  local path = get_file_path()
  if not path or path == "" then
    vim.notify("No file path available", vim.log.levels.WARN)
    return
  end

  if vim.fn.isdirectory(path) == 1 then
    vim.notify("Line link is only for files", vim.log.levels.WARN)
    return
  end

  local url, err = get_github_url(path)
  if not url then
    vim.notify(err or "GitHub URL not available", vim.log.levels.WARN)
    return
  end

  local start_line, end_line = get_line_range()
  local anchor = start_line == end_line
      and ("#L" .. start_line)
      or ("#L" .. start_line .. "-L" .. end_line)
  local link = url .. anchor

  vim.fn.setreg('+', link)
  vim.notify("Copied GitHub line URL: " .. link, vim.log.levels.INFO)
end, { desc = "Yank GitHub line URL" })

-- カーソル行のgit blame
vim.keymap.set("n", "<leader>gb", function()
  require("gitsigns").blame_line({ full = true })
end, { desc = "Git Blame Line" })

-- カーソル下の単語の次/前の出現位置へ飛ぶ(LSP documentHighlight)
require("util.words").setup_keymaps()
