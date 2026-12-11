---
name: nvim-usage-audit
description: usage-tracker.json の実測データから Neovim の未使用キー・プラグインを棚卸しして撤去する手順。
---

# Neovim 使用状況の棚卸し

`nvim/lua/config/usage-tracker.lua` が記録した実測データ（`~/.local/share/nvim/usage-tracker.json`）から、未使用のキーバインドとプラグインを判定して撤去する。

## 鉄則

**使用回数 0 回の原因を「使っていない」と「そもそも到達できない（配線バグ・キー衝突）」に必ず分ける。** 回数だけで撤去すると、到達不能なバグを見逃して消してしまう。

## ワークフロー

### 1. 実マッピング表を採取する

`references/audit.lua` で起動済み Neovim の全モードマッピングとバッファローカルマッピングを抽出し、トラッカーの実測値と並べる。ファイルタイプ別キーを拾うため、必ず各ファイルタイプの実ファイルを 1 つ開いて回す。

```bash
DUMP_OUT=/tmp/audit.json TRACKER=~/.local/share/nvim/usage-tracker.json \
  nvim --headless --cmd 'let g:usage_tracker_disable = 1' \
  <実ファイル> -c 'luafile <path>/references/audit.lua' -c 'qa!'
```

### 2. `lhsraw`（hex）基準で突き合わせる

トラッカーは `mode:display` で記録するため、表記文字列で突合すると `<S-h>` と `H` などを誤判定する。必ず `lhsraw` を hex 化して結合キーにする。端末が `<C-_>` として送る `<C-/>` のような別名ペアは、片方が 0 回でも撤去しない。

### 3. 曖昧なキーは自動判定から外す

同一 `(mode, lhsraw)` に複数定義があるもの、またはバッファローカル定義は帰属を一意に決められないため、別枠で人が判断する。

### 4. 定義元を特定して撤去する

`require` 経由の定義は `nvim_get_keymap` の `sid` が `init.lua` に潰れるため、`rg -n --fixed-strings '<lhs>' nvim/lua` や `desc` で定義元を探す。

- **自前定義**（`lua/plugins/<name>.lua`・`lua/config/keymaps.lua`）: 該当行を削除する。
- **プラグイン自身が張るキー**: 該当プラグインの `setup` の後ろで `vim.keymap.del` するか、設定オプションで無効化する。
- **Neovim 本体・同梱 ftplugin 由来**: 削除要否を本人に確認してから `vim.keymap.del` または ftplugin 無効化を行う。

### 5. 「消えたか」ではなく「期待先へ遷移したか」で検証する

別定義が後ろに残っている場合、削除後にそちらが有効になる。適用前後で手順 1 の表を比較し、期待する `rhs`・`desc` へ遷移したことと削除件数が完全一致することを確認する。

### 6. コミットメッセージに削除台帳を残す

削除したキーは以降のトラッカーに出なくなるため、キー・最終使用日・削除理由・代替手段をコミットメッセージへ必ず記録する。

## 落とし穴

- `--startuptime` は `--headless` より前に置く（後ろだとログが出力されない）。
- 検証用 Neovim には必ず `--cmd 'let g:usage_tracker_disable = 1'` を付けて計測データの汚染を防ぐ。
- `vim.keymap.set` のラップでは呼び出しラッパーしか記録されないため定義元特定に使わない。
- 現行の `build_registry` は全モードを 1 エントリへ併合し `desc` / `scope` を持たない。永続レジストリ化する場合はこの構造から作り直す必要がある。

## 関連

- 経緯と残課題: メモリ `project_nvim_usage_tracker.md`
- `vim.pack` の運用と罠: `nvim/CLAUDE.md`
