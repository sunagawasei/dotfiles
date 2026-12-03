return {
  "lewis6991/gitsigns.nvim",
  event = { "BufReadPre", "BufNewFile" },
  opts = {
    signs = {
      add = { text = "▎" },
      change = { text = "▎" },
      delete = { text = "\u{f0da}" },
      topdelete = { text = "\u{f0da}" },
      changedelete = { text = "▎" },
      untracked = { text = "▎" },
    },
    signs_staged = {
      add = { text = "▎" },
      change = { text = "▎" },
      delete = { text = "\u{f0da}" },
      topdelete = { text = "\u{f0da}" },
      changedelete = { text = "▎" },
    },
    on_attach = function(buffer)
      local gs = package.loaded.gitsigns

      local function map(mode, l, r, desc)
        vim.keymap.set(mode, l, r, { buffer = buffer, desc = desc, silent = true })
      end

      map("n", "]h", function()
        if vim.wo.diff then
          vim.cmd.normal({ "]c", bang = true })
        else
          gs.nav_hunk("next")
        end
      end, "Next Hunk")
      map("n", "[h", function()
        if vim.wo.diff then
          vim.cmd.normal({ "[c", bang = true })
        else
          gs.nav_hunk("prev")
        end
      end, "Prev Hunk")
      map("n", "]H", function() gs.nav_hunk("last") end, "Last Hunk")
      map("n", "[H", function() gs.nav_hunk("first") end, "First Hunk")
      map({ "n", "x" }, "<leader>ghs", ":Gitsigns stage_hunk<CR>", "Stage Hunk")
      map({ "n", "x" }, "<leader>ghr", ":Gitsigns reset_hunk<CR>", "Reset Hunk")
      map("n", "<leader>ghS", gs.stage_buffer, "Stage Buffer")
      map("n", "<leader>ghu", gs.undo_stage_hunk, "Undo Stage Hunk")
      map("n", "<leader>ghR", gs.reset_buffer, "Reset Buffer")
      map("n", "<leader>ghp", gs.preview_hunk_inline, "Preview Hunk Inline")
      map("n", "<leader>ghb", function() gs.blame_line({ full = true }) end, "Blame Line")
      map("n", "<leader>ghB", function() gs.blame() end, "Blame Buffer")
      map("n", "<leader>ghd", gs.diffthis, "Diff This")
      map("n", "<leader>ghD", function() gs.diffthis("~") end, "Diff This ~")
      map({ "o", "x" }, "ih", ":<C-U>Gitsigns select_hunk<CR>", "GitSigns Select Hunk")
    end,

    -- Git差分とBlame表示をデフォルトで有効化
    signcolumn = true,   -- Git差分記号を表示
    numhl = false,       -- 行番号ハイライトはOFF
    linehl = false,      -- 行ハイライトはOFF
    word_diff = true,    -- 単語差分をON（行内の変更箇所をハイライト）
    current_line_blame = true, -- Blame表示をON

    -- Blame表示のオプション設定
    current_line_blame_opts = {
      virt_text = true,              -- 仮想テキストで表示
      virt_text_pos = 'eol',         -- 行末に表示
      delay = 500,                   -- カーソル移動後500msで表示(ちらつき防止)
      ignore_whitespace = true,      -- 空白のみの変更は無視
      virt_text_priority = 100,      -- 表示優先度
      use_focus = true,              -- アクティブウィンドウでのみ表示
    },

    -- Blame表示のフォーマット
    current_line_blame_formatter = '<author>, <author_time:%Y-%m-%d> - <summary>',

    -- その他の基本設定
    attach_to_untracked = true,
    watch_gitdir = { interval = 1000, follow_files = true },
    sign_priority = 6,
    update_debounce = 100,
    status_formatter = nil,
    max_file_length = 40000,
  },
  keys = {
    -- HunkプレビューとBlame詳細表示
    { "<leader>hp", ":Gitsigns preview_hunk<CR>", desc = "Preview Git hunk" },
    { "<leader>hb", ":Gitsigns blame_line<CR>", desc = "Git blame line" },
  },
}
