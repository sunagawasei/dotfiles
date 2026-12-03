-- Leader key設定を最優先で実行（lazy.nvim読み込み前に必須）
vim.g.mapleader = " "
vim.g.maplocalleader = "\\"

-- <Space>のデフォルト動作（右移動）を無効化
vim.keymap.set({ "n", "v" }, "<Space>", "<Nop>", { silent = true })

-- Nix per-user profile binaries をPATHに追加（macOSでGUI起動時にPATHが不足するため）
local nix_per_user = "/etc/profiles/per-user/" .. (vim.env.USER or "") .. "/bin"
if vim.fn.isdirectory(nix_per_user) == 1 and not vim.env.PATH:find(nix_per_user, 1, true) then
  vim.env.PATH = nix_per_user .. ":" .. vim.env.PATH
end

require("config.options")

-- bootstrap lazy.nvim and the plugins
require("config.lazy")

require("config.keymaps")
require("config.autocmds")

vim.opt.ignorecase = true
vim.opt.smartcase = true
vim.opt.clipboard = "unnamedplus"

--[[ エンコーディング設定 ]]--
vim.scriptencoding = "utf-8"
vim.opt.encoding = "utf-8" -- Neovimのデフォルト文字コード
-- vim.opt.fileencoding = "utf-8" -- ファイルの保存時（バッファ単位の設定のためここでは設定しない）
vim.opt.fileencodings = "utf-8,utf-16,sjis," -- ファイル読み込み時推定

-- IME設定（エラーハンドリング付き）
if vim.fn.has("mac") == 1 then
  vim.opt.ttimeoutlen = 0  -- ESCキーの応答を即座に（デフォルト: 50ms）
  vim.opt.timeoutlen = 500  -- which-keyのtrigger復旧猶予を確保（元: 300ms）
end
