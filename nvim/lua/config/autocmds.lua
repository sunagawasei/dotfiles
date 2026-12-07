local function augroup(name)
  return vim.api.nvim_create_augroup(name, { clear = true })
end

-- 外部でファイルが変わっていないか確認する
vim.api.nvim_create_autocmd({ "TermClose", "TermLeave" }, {
  group = augroup("checktime"),
  callback = function()
    if vim.o.buftype ~= "nofile" then
      vim.cmd("checktime")
    end
  end,
})

-- ヤンクした範囲をハイライトする
vim.api.nvim_create_autocmd("TextYankPost", {
  group = augroup("highlight_yank"),
  callback = function()
    vim.hl.on_yank()
  end,
})

-- ウィンドウサイズが変わったら分割を均等にする
vim.api.nvim_create_autocmd("VimResized", {
  group = augroup("resize_splits"),
  callback = function()
    local current_tab = vim.fn.tabpagenr()
    vim.cmd("tabdo wincmd =")
    vim.cmd("tabnext " .. current_tab)
  end,
})

-- バッファを開いたとき最後のカーソル位置へ戻る
vim.api.nvim_create_autocmd("BufReadPost", {
  group = augroup("last_loc"),
  callback = function(event)
    local buf = event.buf
    if vim.bo[buf].filetype == "gitcommit" or vim.b[buf].last_loc_restored then
      return
    end
    vim.b[buf].last_loc_restored = true
    local mark = vim.api.nvim_buf_get_mark(buf, '"')
    local lcount = vim.api.nvim_buf_line_count(buf)
    if mark[1] > 0 and mark[1] <= lcount then
      pcall(vim.api.nvim_win_set_cursor, 0, mark)
    end
  end,
})

-- 一部の filetype を q で閉じる
vim.api.nvim_create_autocmd("FileType", {
  group = augroup("close_with_q"),
  pattern = {
    "PlenaryTestPopup",
    "checkhealth",
    "dap-float",
    "gitsigns-blame",
    "help",
    "lspinfo",
    "notify",
    "qf",
    "startuptime",
    "tsplayground",
  },
  callback = function(event)
    vim.bo[event.buf].buflisted = false
    vim.schedule(function()
      vim.keymap.set("n", "q", function()
        vim.cmd("close")
        pcall(vim.api.nvim_buf_delete, event.buf, { force = true })
      end, { buffer = event.buf, silent = true, desc = "Quit buffer" })
    end)
  end,
})

-- man を開いたとき、バッファ一覧に残さない
vim.api.nvim_create_autocmd("FileType", {
  group = augroup("man_unlisted"),
  pattern = "man",
  callback = function(event)
    vim.bo[event.buf].buflisted = false
  end,
})

-- 保存先の途中のディレクトリが無ければ作る
vim.api.nvim_create_autocmd("BufWritePre", {
  group = augroup("auto_create_dir"),
  callback = function(event)
    if event.match:match("^%w%w+:[\\/][\\/]") then
      return
    end
    local file = vim.uv.fs_realpath(event.match) or event.match
    vim.fn.mkdir(vim.fn.fnamemodify(file, ":p:h"), "p")
  end,
})

-- テキストファイルとMarkdownで折り返しを有効化（スペルチェックなし）
vim.api.nvim_create_autocmd("FileType", {
  group = vim.api.nvim_create_augroup("custom_text_wrap", { clear = true }),
  pattern = { "text", "plaintex", "markdown", "gitcommit" },
  callback = function()
    vim.opt_local.wrap = true           -- 行折り返しを有効化
    vim.opt_local.linebreak = true      -- 英単語の途中で折り返さない
    vim.opt_local.breakindent = true    -- 折り返し行のインデント保持
    vim.opt_local.showbreak = "> "      -- 折り返し行マーカー（日本語対応）
  end,
})

-- Markdownの折り返し記号は左端の欄に出す。showbreakは本文の外に描かれ、コードブロックの背景が届かない
vim.api.nvim_create_autocmd("FileType", {
  group = vim.api.nvim_create_augroup("markdown_wrap_marker", { clear = true }),
  pattern = "markdown",
  callback = function()
    vim.opt_local.linebreak = false -- 空白の少ない日本語がチェックボックスの直後で折り返されるのを防ぐ
    vim.opt_local.showbreak = "NONE"
    vim.opt_local.breakindent = true
    vim.opt_local.breakindentopt = "list:-1"
    local task_pattern = [[^\s*[-*+]\s\+\[[ xX]\]\s\+\|]]
    if not vim.startswith(vim.bo.formatlistpat, task_pattern) then
      vim.bo.formatlistpat = task_pattern .. vim.bo.formatlistpat
    end
    vim.opt_local.statuscolumn = "%C%s%{%v:virtnum > 0 ? '%=%#MarkdownWrapMarker#>%* ' : '%l '%}"
  end,
})

-- json と markdown では conceal を使わない
vim.api.nvim_create_autocmd("FileType", {
  pattern = { "json", "jsonc", "json5", "markdown" },
  callback = function()
    vim.wo.conceallevel = 0
  end,
})


-- 自動フォーマット設定（Conform.nvimを直接使用）
vim.api.nvim_create_autocmd("BufWritePre", {
  group = vim.api.nvim_create_augroup("FormatOnSave", { clear = true }),
  callback = function(args)
    -- plugins.conform が未読込(lock 不一致で省いたセッション)のときは保存を止めない
    -- グローバル設定とバッファローカル設定の両方をチェック
    if package.loaded.conform and vim.g.autoformat then
      -- vim.b.autoformat が明示的に false でない場合のみフォーマット
      if vim.b.autoformat ~= false then
        require("conform").format({
          bufnr = args.buf,
          lsp_fallback = true,
        })
      end
    end
  end,
})

-- 外部でファイルが変更されたときに自動的にバッファを更新
vim.api.nvim_create_augroup("auto_read", { clear = true })

-- フォーカスを得たときのみファイルの変更をチェック（パフォーマンス最適化）
vim.api.nvim_create_autocmd({ "FocusGained" }, {
  group = "auto_read",
  callback = function()
    if vim.o.buftype ~= "nofile" then
      vim.cmd("checktime")
    end
  end,
})

-- ファイルが外部で変更されたときの通知（オプション）
vim.api.nvim_create_autocmd("FileChangedShellPost", {
  group = "auto_read",
  callback = function()
    vim.notify("File changed on disk. Buffer reloaded.", vim.log.levels.INFO)
  end,
})

-- Formatコマンドを作成
vim.api.nvim_create_user_command("Format", function(args)
  local range = nil
  if args.count ~= -1 then
    local end_line = vim.api.nvim_buf_get_lines(0, args.line2 - 1, args.line2, true)[1]
    range = {
      start = { args.line1, 0 },
      ["end"] = { args.line2, end_line:len() },
    }
  end
  require("conform").format({ async = true, lsp_fallback = true, range = range })
end, { range = true })

-- FormatToggleコマンドを作成（自動フォーマットの切り替え）
vim.api.nvim_create_user_command("FormatToggle", function(args)
  if args.bang then
    -- FormatToggle! でグローバル設定を切り替え
    vim.g.autoformat = not vim.g.autoformat
    vim.notify("Autoformat " .. (vim.g.autoformat and "enabled" or "disabled") .. " globally")
  else
    -- FormatToggle でバッファローカル設定を切り替え
    vim.b.autoformat = not vim.b.autoformat
    vim.notify("Autoformat " .. (vim.b.autoformat and "enabled" or "disabled") .. " for this buffer")
  end
end, { bang = true })

-- ターミナルバッファでTreesitter foldexprを無効化（パフォーマンス最適化）
-- Gemini調査で判明した最大のボトルネック：
-- Treesitterがターミナル出力（構造化されていないテキスト）を
-- 構文解析しようとして、開閉/スクロール時に大きなラグが発生
vim.api.nvim_create_autocmd("TermOpen", {
  pattern = "term://*",
  callback = function()
    vim.opt_local.foldmethod = "manual"
    vim.opt_local.foldexpr = "0"
  end,
  desc = "Disable Treesitter foldexpr in terminal buffers for performance",
})

-- ターミナルモード（tモード）でもleader keyマッピングを使えるようにする
-- 背景: terminal_mappings=trueはtogglterm固有のマッピングのみ有効にするため、
-- グローバルの leader key マッピングは t モードでは動作しない。
-- ここでstopinsertしてから呼び出すことで、ターミナルモードのままでも動作する。
vim.api.nvim_create_autocmd("TermOpen", {
  pattern = "term://*toggleterm#*",
  callback = function()
    local opts = { buffer = 0, silent = true }
    vim.keymap.set("t", "<leader><space>", function()
      vim.cmd("stopinsert")
      -- plugins.fff が binary の有無を確かめる。pack.lua が設定を省いたときは読まない
      local fff = package.loaded["plugins.fff"]
      local f = fff and fff.get()
      if f then
        f.find_files({ cwd = vim.fs.root(0, ".git") })
      end
    end, vim.tbl_extend("force", opts, { desc = "Find Files (from terminal)" }))
    vim.keymap.set("t", "<leader>e", function()
      vim.cmd("stopinsert")
      require("oil").open_float()
    end, vim.tbl_extend("force", opts, { desc = "Oil float (from terminal)" }))

    vim.keymap.set("t", "<leader>tc", function()
      local sb = vim.bo.scrollback
      vim.bo.scrollback = 1
      vim.bo.scrollback = sb
      vim.api.nvim_chan_send(vim.b.terminal_job_id, "clear\n")
    end, vim.tbl_extend("force", opts, { desc = "Clear terminal screen and scrollback" }))
  end,
  desc = "Enable leader key mappings in toggleterm terminal mode",
})

-- diffview:// / octo:// などの「非ファイルバッファ」に LSP がアタッチすると、
-- gopls が "DocumentURI scheme is not 'file'" (-32700 JSON RPC parse error) を返す。
-- diff を開くたびに semantic tokens / diagnostics / document highlight 等の
-- リクエストが飛んでエラーが大量に出るため、file:// 以外のスキームを持つ
-- バッファからは LSP クライアントをデタッチして抑止する。
-- 注: LspAttach は didOpen の後に発火するため、diff オープン直後の
-- 初回リクエスト分（1〜2 件）は残ることがある。継続的なスパムは止まる。
vim.api.nvim_create_autocmd("LspAttach", {
  group = vim.api.nvim_create_augroup("detach_lsp_from_non_file_buffers", { clear = true }),
  callback = function(args)
    local bufname = vim.api.nvim_buf_get_name(args.buf)
    -- バッファ名からスキームを抽出 (例: "diffview", "octo", "fugitive")。
    -- 通常のファイルパス (例: /Users/...) は nil になりデタッチ対象外。
    local scheme = bufname:match("^(%a[%w+.-]*)://")
    if scheme and scheme ~= "file" then
      vim.schedule(function()
        if vim.api.nvim_buf_is_valid(args.buf) then
          pcall(vim.lsp.buf_detach_client, args.buf, args.data.client_id)
        end
      end)
    end
  end,
  desc = "Detach LSP from non-file:// buffers (diffview/octo/etc.) to silence gopls scheme errors",
})

-- which-key トリガー復旧ワークアラウンド
-- which-keyのBufEnterハンドラはBuf.get()のみ呼ぶがclear()を呼ばないため、
-- staleなtriggerが残留する場合がある。clear({ buf = ev.buf })を補完する。
-- See: https://github.com/folke/which-key.nvim/issues/968
vim.api.nvim_create_autocmd({ "BufEnter" }, {
  group = vim.api.nvim_create_augroup("which_key_reattach", { clear = true }),
  callback = function(ev)
    local ok, buf_mod = pcall(require, "which-key.buf")
    if ok and vim.api.nvim_buf_is_valid(ev.buf) then
      buf_mod.clear({ buf = ev.buf })
    end
  end,
  desc = "Clear which-key buffer cache on enter to fix stale triggers",
})

-- CursorLineをファイルエクスプローラーで無効化（パフォーマンス最適化）
-- Codex調査で判明したNeovim既知バグ（neovim/neovim#8159）への対策：
-- CursorLineハイライトが下方向カーソル移動を劇的に遅延させる
-- 上方向は高速、下方向のみ遅い非対称的な問題
vim.api.nvim_create_autocmd("FileType", {
  pattern = { "oil" },
  callback = function()
    vim.opt_local.cursorline = false
  end,
  desc = "Disable cursorline in file explorers for performance",
})

-- lazygit(editPreset: nvim-remote)やHunkエディタが `nvim --remote-tab` でファイルを
-- 開くと、:tab drop が既存のfiletype空バッファをそのまま表示し filetype が付かない
-- ことがある。ft空の実ファイルバッファに限り filetype detect で補正する（BufWinEnterで拾う）。
local fix_ft_group = vim.api.nvim_create_augroup("fix_remote_open_filetype", { clear = true })
vim.api.nvim_create_autocmd("BufWinEnter", {
  group = fix_ft_group,
  callback = function(args)
    local buf = args.buf
    if not vim.api.nvim_buf_is_valid(buf) then return end
    if vim.bo[buf].filetype ~= "" then return end
    if vim.bo[buf].buftype ~= "" then return end
    if not vim.bo[buf].buflisted then return end
    local name = vim.api.nvim_buf_get_name(buf)
    if name == "" or vim.fn.filereadable(name) ~= 1 then return end
    vim.api.nvim_buf_call(buf, function()
      vim.cmd("filetype detect")
    end)
  end,
})

-- キーバインド・プラグイン使用状況トラッカー（1ヶ月分の実使用データを収集し未使用棚卸しに使う）
require("config.usage-tracker").setup()
