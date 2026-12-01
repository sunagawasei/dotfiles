# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## リポジトリ概要

LazyVimベースのNeovim設定。個人用にカスタマイズされており、日本語コメントを含む。

## 標準と違う慣習

LazyVim extraは`lua/config/lazy.lua`の`{ import = "lazyvim.plugins.extras.*" }`で有効化する。`:LazyExtras`/lazyvim.json UIは未使用のため、UIから足しても反映されない。

Claude Code と Codex に同じ種類の情報を送る操作は、既存のキーを共通で使う。宛先は Herdr workspace を基準に決め、両方いる場合は選択する。Claude Code へは IDE 接続(WebSocket)があればそれで、無ければ同じ workspace の Claude pane へ Herdr で貼り付ける(Codex と同じ経路)。対応キーは [Codex の設定ガイド](../codex/README.md#配備ユーザー層) を参照する。

## 踏んだ罠

- pipeline.nvimはローカルの`.github/workflows/`が無いとGitHub Actionsを認識しない。GitHub上に実行履歴があっても一覧は表示されない。
- Terraform lint(terraform_validate)は`lua/plugins/terraform.lua`で無効化してある
- k8s manifestのスキーマ補完は未対応。SchemaStoreはfileMatchベースで素のmanifestを拾わないため、per-bufferでのスキーマ切替が要る
- **spec の `keys` に `{ lhs, "" }` (rhs空文字) を書くとプラグインがロードできなくなる**。lazy.nvimはこれを`M.is_nop`と判定してloader callbackを張らないため、そのキーはただのnopマッピングになる。グループラベル目的で書くのは構わないが、それが唯一のトリガーだと`:Lazy load`以外に起動経路が無くなる
- **`{ lhs, false }` による無効化はファイル名順に負ける**。lazy.nvimは`plugins/`をモジュール名順に読み、`false`は以降の再追加を禁止しない。無効化を集約するファイルは`zz-`始まりにして最後に評価させる（`lua/plugins/zz-disabled-keys.lua`）
- **`{ lhs, false }` のmode省略はnモードだけを消す**。lazy側が`mode = {"n","x"}`等で宣言しているキーは、同じmodeを明示しないと片方が残る
- LazyVimの`config/keymaps.lua`が直接張るキー（`[b`/`]b`等）はspecの`false`では消せない。`vim.keymap.del`が要る
- **Nixの`wrapNeovim`は起動時に`--cmd "lua vim.g.loaded_..._provider=0;..."`を`$@`の前に固定注入する**。`vim.v.argv`をargv[2]から素朴に走査してフラグ判定するロジックは、この`--cmd`を常にユーザーのフラグと誤検知する。`--cmd`はNixラッパーの固定payload文字列と厳密一致する場合だけpayloadとともにスキップし、不一致なら出現順に依存せずその場でnestする。未知の`--cmd`をhostへfail-openさせない設計である（`nvim/lua/util/flatten_classify.lua`参照）
- **Neovim 0.12は対話的TUI起動時にTUI（親）とembed core（子）の2プロセス構成になる**。子プロセスのLuaから見える`vim.v.argv`には常に`--embed`が入る。headlessは単一プロセス構成でこの形にならないため、argv形状に依存する検証はTUI起動でしか意味を持たない
- **flatten.nvim(nvim-remote系プラグイン全般)のhookは種別ごとに実行プロセスが違う**。`should_nest`はguest(新規起動したnvim)側、`pre_open`/`post_open`はhost(親neovim)側でRPC経由で実行される。別プロセスのLua VMなので`_G`グローバル変数でこれらの間の状態共有はできない（常にnilになる）。ウィンドウ特定等の状態は、host側フック同士(`pre_open`↔`post_open`)でのみ`_G`共有する

## トラブルシューティング

`utils.codex_herdr` の変更を起動中の Neovim に反映するには、モジュールを読み直してキーマップを再登録する。既存のキーマップは読み込み時の関数を保持している。

```vim
:lua package.loaded["utils.codex_herdr"] = nil; require("utils.codex_herdr").setup_keymaps()
```

キーマップ競合確認は`:map`/`:nmap`/`:verbose map`。

同じキーを複数のプラグインspecが`keys`で宣言すると、lazy.nvimは最初に登録されたspecのrhsだけを取り込んだloaderを1個作り、残りは`active[id]`に束ねる。どちらが先かは`pairs()`順に依存して起動ごとに変わるため、**衝突を放置すると起動ごとに動作が変わる**。実マッピングのdescがspec側のdescと違っていたらこれを疑う。
