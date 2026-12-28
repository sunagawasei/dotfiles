-- プラグインの読み込み前に実行する(init.lua)
vim.g.autoformat = true -- 保存時の自動整形(config/autocmds.lua の FormatOnSave が参照する)

-- markdown の ftplugin によるインデント設定を使わない
vim.g.markdown_recommended_style = 0

local opt = vim.opt

opt.autowrite = true
opt.cmdheight = 1
opt.completeopt = "menu,menuone,noselect"
opt.conceallevel = 2
opt.confirm = true
opt.cursorline = true
opt.cursorlineopt = "screenline,number"
opt.expandtab = true
opt.fillchars = {
  foldopen = "\u{f47c}",
  foldclose = "\u{f460}",
  fold = " ",
  foldsep = " ",
  diff = "╱",
  eob = " ",
}
opt.foldlevel = 99
opt.foldmethod = "indent"
opt.foldtext = ""
opt.formatexpr = "v:lua.require'conform'.formatexpr()"
opt.formatoptions = "jcroqlnt"
opt.grepformat = "%f:%l:%c:%m"
opt.grepprg = "rg --vimgrep"
opt.inccommand = "nosplit"
opt.jumpoptions = "view"
opt.linebreak = true
opt.breakat = " " -- 空白でだけ折り返す。既定の / や - でも折ると、日本語混じりの行の右に隙間ができる
opt.mouse = "a"
opt.number = true
opt.pumheight = 10
opt.relativenumber = true
opt.ruler = false
opt.scrolloff = 4
opt.sessionoptions = { "buffers", "curdir", "tabpages", "winsize", "help", "globals", "skiprtp", "folds" }
opt.shiftround = true
opt.shiftwidth = 2
opt.shortmess:append({ W = true, I = true, c = true, C = true })
opt.showmode = true
opt.sidescrolloff = 8
opt.signcolumn = "auto:1-2"
opt.smartindent = true
opt.smoothscroll = true
opt.spelllang = { "en" }
opt.splitbelow = true
opt.splitkeep = "screen"
opt.splitright = true
opt.tabstop = 2
opt.timeoutlen = 300
opt.undofile = true
opt.undolevels = 10000
opt.virtualedit = "block"
opt.wildmode = "longest:full,full"
opt.winminwidth = 5
opt.wrap = true
opt.breakindent = true
-- 折り返し記号は左端の欄に出す。showbreak は本文の外に描かれ、コードブロックの背景が届かない
opt.statuscolumn = "%C%s%{%(&nu || &rnu) ? (v:virtnum > 0 ? '%=%#MarkdownWrapMarker#>%* ' : '%l ') : ''%}"
opt.diffopt:append("followwrap") -- diff 表示は既定で nowrap になるため

-- スペルチェックを無効化
local opt = vim.opt
opt.spell = false

-- IME関連の設定
opt.iminsert = 0  -- 挿入モードでIMEをオフ
opt.imsearch = -1  -- 検索時のIME設定（iminsertの値に従う）

-- ポップアップメニューの透明度を無効化
opt.pumblend = 0  -- ポップアップメニューの透明度を0に（完全に不透明）
opt.winblend = 0  -- ウィンドウの透明度を0に

-- TUI（Terminal UI）でRGBカラーを有効化
opt.termguicolors = true

-- 外部でファイルが変更されたときに自動的に再読み込み
opt.autoread = true

-- CursorHoldイベントのトリガー時間（ミリ秒）
-- デフォルトは4000ms、CPU使用率を抑えるため1000msに設定
opt.updatetime = 1000

-- プロジェクトローカル設定（.nvim.lua）を有効化
-- Neovim 0.9以降は安全：初回読み込み時に確認ダイアログが表示される
vim.o.exrc = true

-- list表示を無効化（タブ文字の>表示を消す）
opt.list = false

-- ステータスラインを画面全体で1つだけ表示（複数ウィンドウでの切り替えを防ぐ）
opt.laststatus = 3

-- フローティングウィンドウのボーダー設定
-- すべてのフローティングウィンドウに角丸ボーダーを追加
vim.o.winborder = "rounded"

-- East Asian Ambiguous Width文字の扱い
-- ターミナル側で曖昧幅を狭い扱いにする設定と一致させる
opt.ambiwidth = "single"
