---
paths:
  - "**/wezterm/keybinds.lua"
---

# WezTerm キーバインド規約

- **追加前に衝突を確認する**: WezTerm のキーは配下の TUI（herdr など）の操作キーを奪う。特に `CTRL|SHIFT` 系は herdr の copy mode やタブ操作と重なりやすいため、追加前に `herdr/config.toml` の `keys.*` と `wezterm/keybinds.lua` の両方を grep して競合がないことを確認する。
- **予約キーの明示**: 奪ってはいけないキーは理由を 1 行添えて空けておく（例: `Ctrl+Shift+Y` は herdr の `keys.copy_mode` 用のため未割り当て）。
- **Herdr へ渡すキーの検証**: `ui.prompt_new_tab_name` が有効だと標準タブ作成で名前入力画面が開く。即時作成が要件のときは隔離セッションでキー入力後にタブが 1 つ増え、新タブへフォーカスが移ることを `herdr tab list` で確認する。
