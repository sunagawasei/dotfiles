---
paths:
  - "**/nvim/**"
---

# Neovim 設定規約

Neovim 0.12 の `vim.pack` によるモジュラー構成。プラグイン一覧と読み込み順は `nvim/lua/config/pack.lua` に集約し、1 プラグイン = 1 ファイル（`nvim/lua/plugins/<name>.lua`、spec を返さない副作用モジュール）で管理する。詳細な運用手順と落とし穴は `nvim/CLAUDE.md` を参照。

## 追加時の作法

- **プラグイン**: `pack.lua` の `plugins`（`{ "owner/repo" }` 形式）と `modules`（依存順）へ追記し、`NVIM_PACK_LOCK_UPDATE=1 nvim` で `nvim-pack-lock.json` を更新して commit する。
- **フォーマッター**: `nvim/lua/plugins/conform.lua` の `formatters_by_ft` に追加する。
- **キーマップ**: 汎用は `nvim/lua/config/keymaps.lua`、プラグイン固有は `nvim/lua/plugins/<name>.lua` に記述する。追加前に既存定義を grep し、必要なら `:verbose map <lhs>` で衝突を確認する。
- **更新時の注意**: `pack.lua` が lock 不一致を通知して停止したセッションでは `:lua vim.pack.update()` を呼ばず、先に不整合を解消して再起動する。
