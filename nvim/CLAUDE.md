# Neovim 設定規約

Neovim 0.12 の組み込みプラグイン管理 `vim.pack` で動作する個人設定。

## プラグイン管理（`vim.pack`）

- プラグイン一覧・読み込み順・build hook は `lua/config/pack.lua` に集約する。`lua/plugins/<name>.lua` は設定とキーマップを登録する副作用専用モジュールで、spec は返さない。
- バージョンは `nvim-pack-lock.json`（Git 管理）で固定する。
- プラグインは起動時に全件読み込む（例外は `pipeline.nvim` で、起動を約 220ms 遅らせるため初回 `:Pipeline` まで遅延）。
- **追加**: `pack.lua` の `plugins` に `{ "owner/repo" }`（フル URL 不要）を足し、`modules` に依存順でモジュール名を足す。`NVIM_PACK_LOCK_UPDATE=1 nvim` を 1 回起動して `nvim-pack-lock.json` の差分を commit する。
- **削除**: `plugins` と `modules` から外し、`NVIM_PACK_LOCK_UPDATE=1 nvim` 起動後に `:lua vim.pack.del({ "<name>" })` を実行して lock 差分を commit する。別環境へ反映する際は通常起動前に `stdpath("data")/site/pack/core/opt/` から旧 checkout を退避する（残っていると `vim.pack` が lock を修復と称して再登録し、次回起動で全設定が止まる）。
- **更新**: 通常起動で `:lua vim.pack.update()` を実行して差分確認のうえ適用する（不整合で停止したセッションでは呼ばない）。
- **不整合からの復旧**（修正後に再起動）:
  - 一覧と lock の不一致: 全モジュールと `:PackBuild` が停止。一覧を直すか `git restore nvim/nvim-pack-lock.json` で戻す。
  - checkout と lock rev の不一致: 該当 setup と自動 build が停止。`git -C ~/.local/share/nvim/site/pack/core/opt/<name> checkout <rev>` で戻し、必要な `:PackBuild fff.nvim` / `:PackBuild markdown-preview.nvim` / `:PackBuild nvim-treesitter` を手動実行する。
- `fff` のバイナリ未生成時は `FFF*` コマンドが通知だけの代役として動作する。

## エージェント送信キー

Claude Code、Codex、Cursor Agent への送信には共通キーを使う。Herdr workspace 内に複数の種類のエージェントがいるときは送信先を選ぶ。Claude Code へは IDE 接続（WebSocket）があればそちら、なければ Herdr で貼り付ける。対応キーは `codex/README.md` を参照。

## 踏んだ罠

- `pipeline.nvim` はローカルに `.github/workflows/` がないと GitHub Actions を認識しない。
- Terraform lint（`terraform_validate`）は `lua/plugins/lint.lua` に配線しない（`tflint` は `lua/plugins/lsp.lua` の LSP で動かす）。
- k8s manifest のスキーマ補完は SchemaStore が素の manifest を拾わないため未対応（per-buffer 切替が必要）。
- **Nix `wrapNeovim` の `--cmd` 注入**: 起動時に `--cmd "lua vim.g.loaded_..._provider=0;..."` が `$@` の前に固定注入されるため、`vim.v.argv` の素朴なフラグ判定は誤検知する。`nvim/lua/util/flatten_classify.lua` のように固定 payload と厳密一致する場合のみスキップし、未知の `--cmd` は nest させる。
- **Neovim 0.12 の 2 プロセス構成**: 対話 TUI 起動時は TUI（親）と embed core（子）に分かれ、子 Lua の `vim.v.argv` に `--embed` が入る。headless 起動では単一プロセスになるため、argv 形状の検証は実 TUI で行う。
- **隔離 TUI 検証**: `XDG_CONFIG_HOME` に設定と lockfile をコピーし、`XDG_DATA_HOME/nvim/site/pack/core/opt` には各プラグイン checkout を実ディレクトリでコピーする（macOS は `cp -cR`）。`vim.pack` は `opt` 直下の symlink を不正扱いして削除・lock 書き換えする。
- **flatten.nvim の hook 実行プロセス差**: `should_nest` は guest 側、`pre_open` / `post_open` は host 側で動く別 Lua VM のため、`_G` 共有は host 側 hook 同士のみ有効。
- **Visual モード表示**: `v` / `V` / `Ctrl+V` の表示遅延は `which-key` の待機が原因（`lua/plugins/which-key.lua` の `defer` で対処）。検証は実 TUI と `:messages` で行う。
- **`render-markdown.nvim` の見出し背景**: 既定の背景ハイライトを空にすると起動時に既定リンクが張られる。背景を外すには `heading.backgrounds` に専用の空ハイライトを指定し、新規起動で確かめる。
- **折り返し行末の全角文字が欠ける**: `nvim-scrollbar` の右側フロートが全角文字の2列目を覆うと、端末でその文字全体が消える。隔離 TUI で `:ScrollbarHide` と `:ScrollbarShow` を切り替え、実際の端末画面で切り分ける。Neovim 0.12.2 には `'wrapcolumn'` がなく、`overlap.reserve = true` だけでは右端を予約できない。配置を変えたら、行末の文字、行番号、折り返し記号、診断と Git 差分のマークを確認する。
- **カーソル移動で別ペインがチラつく**: `nvim-scrollbar` が左側に余白を取る設定で、短いペインのバー全体を隠すと、更新のたびに `statuscolumn` の予約と解除が起きる。短い折り返しペインも余白を維持し、つまみだけを隠す。隔離 TUI で長い文書と全行が収まる文書を並べ、長い側を同じ回数だけカーソル移動してプラグインの `nvim__redraw()` 呼び出しを比較する。
- **buffer 切替でコード開始位置が右へずれ続ける**: Oil など `nvim-scrollbar` の除外 buffer を経由して戻ると、Neovim が保存済みの予約付き `numberwidth` を復元し、`nvim-scrollbar` がそれを元の値として記録して往復ごとに 1 ずつ増える（上限 20）。`lua/plugins/scrollbar.lua` の `BufWinEnter` で既定値へ戻して回避している。検証は実 TUI で `:Oil` と `:b#` を繰り返し、`numberwidth` と `getwininfo().textoff` を記録する。

## トラブルシューティング

- **`gopls` が `no package metadata` を返す**: LSP ログと `GOTOOLCHAIN=local go version` を確認する。ルートに `go.work`・サブディレクトリに `go.mod` の構成では Go 1.26.2 が `GO111MODULE=auto` でツールチェーン切替を飛ばす問題があり、Go 1.27 で修正済み（[golang/go#76728](https://github.com/golang/go/issues/76728)）。
- **`utils.codex_herdr` の即時再読込**: `:lua package.loaded["utils.codex_herdr"] = nil; require("utils.codex_herdr").setup_keymaps()`
- **キーマップ競合確認**: `:verbose map <lhs>`。同一モード・スコープでは `pack.lua` の `modules` で後に読んだ定義が勝ち、`config/keymaps.lua` は `pack` の後に読む。バッファローカルはグローバルより優先する。
