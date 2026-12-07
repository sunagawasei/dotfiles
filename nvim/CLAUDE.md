# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## リポジトリ概要

Neovim 0.12の組み込みプラグイン管理`vim.pack`で動く自前の設定。個人用で、日本語コメントを含む。

## プラグインの管理

- プラグインの一覧・読み込み順・build hookは`lua/config/pack.lua`にだけある。`lua/plugins/<name>.lua`は設定とキーを書く副作用だけのモジュールで、specを返さない
- 版は`nvim-pack-lock.json`で固定する(git管理)。初回起動で lock の commit から全プラグインを入れる
- プラグインは起動時にすべて読み込む。例外はpipeline.nvimで、setupが起動を約220ms遅らせるため最初の`:Pipeline`まで読まない
- 追加: `pack.lua`の`plugins`に`{ "owner/repo" }`を足し(`https://github.com/`は自動で付く。フルURLは入れない)、`modules`に`lua/plugins/<name>.lua`の名前を足す(順序が依存関係になる)。`NVIM_PACK_LOCK_UPDATE=1 nvim`で1度起動すると lock に入る。`nvim-pack-lock.json`の差分をcommitする
- 削除: `plugins`と`modules`から外し、`NVIM_PACK_LOCK_UPDATE=1 nvim`で1度起動してから`:lua vim.pack.del({ "<name>" })`を実行する。lockの削除差分をcommitする
  - 削除済みの lock を適用する環境では、通常起動の前に旧 checkout を `stdpath("data")/site/pack/core/opt/` の外へ退避する。checkout が残ると `vim.pack` が `Repaired corrupted lock data` と通知して lock に再登録し、その次の通常起動で全モジュールの設定が止まる。通常起動後は lock に旧項目が戻っていないことを確認する
- 更新: 通常起動で`:lua vim.pack.update()`を実行し、差分を確認して適用する。自動更新はしない。止まったセッション(下記)では呼ばない(lock 側の取得元から同期が始まる)
- 止まったときの復旧は2種類ある。どちらも直したあと再起動する
  - `plugins`の一覧と lock が食い違う: 全モジュールと`:PackBuild`が止まる。一覧を直すか、`git restore nvim/nvim-pack-lock.json`で lock を戻す
  - checkout の commit と lock の rev が食い違う: 該当プラグインのモジュールの setup と、そのセッション中の自動 build がすべて止まる。checkout を lock の rev に戻す(`git -C ~/.local/share/nvim/site/pack/core/opt/<name> checkout <rev>`)。再起動しても飛ばされた build は再実行されないので、`:PackBuild fff.nvim`・`:PackBuild markdown-preview.nvim`・`:PackBuild nvim-treesitter`を必要なものだけ手で実行する(引数はこの登録名どおり)
- fffのbinaryが無い間は`FFF*`コマンドが通知だけの代役になり、binaryができると本物に替わる

Claude Code と Codex に同じ種類の情報を送る操作は、既存のキーを共通で使う。宛先は Herdr workspace を基準に決め、両方いる場合は選択する。Claude Code へは IDE 接続(WebSocket)があればそれで、無ければ同じ workspace の Claude pane へ Herdr で貼り付ける(Codex と同じ経路)。対応キーは [Codex の設定ガイド](../codex/README.md#配備ユーザー層) を参照する。

## 踏んだ罠

- pipeline.nvimはローカルの`.github/workflows/`が無いとGitHub Actionsを認識しない。GitHub上に実行履歴があっても一覧は表示されない。
- Terraform lint(terraform_validate)は`lua/plugins/lint.lua`で配線しない(tflintは`lua/plugins/lsp.lua`のLSPとして動く)
- k8s manifestのスキーマ補完は未対応。SchemaStoreはfileMatchベースで素のmanifestを拾わないため、per-bufferでのスキーマ切替が要る
- **Nixの`wrapNeovim`は起動時に`--cmd "lua vim.g.loaded_..._provider=0;..."`を`$@`の前に固定注入する**。`vim.v.argv`をargv[2]から素朴に走査してフラグ判定するロジックは、この`--cmd`を常にユーザーのフラグと誤検知する。`--cmd`はNixラッパーの固定payload文字列と厳密一致する場合だけpayloadとともにスキップし、不一致なら出現順に依存せずその場でnestする。未知の`--cmd`をhostへfail-openさせない設計である（`nvim/lua/util/flatten_classify.lua`参照）
- **Neovim 0.12は対話的TUI起動時にTUI（親）とembed core（子）の2プロセス構成になる**。子プロセスのLuaから見える`vim.v.argv`には常に`--embed`が入る。headlessは単一プロセス構成でこの形にならないため、argv形状に依存する検証はTUI起動でしか意味を持たない
- **隔離したTUI検証では、`XDG_CONFIG_HOME`に設定とlockfileをコピーし、`XDG_DATA_HOME`の`nvim/site/pack/core/opt`に各プラグインのcheckoutを実ディレクトリとして置く**。macOSでは`cp -cR`でコピーできる。Neovim 0.12の`vim.pack`は`opt`直下のsymlinkを不正なエントリとして取り除き、lockfileを書き換える
- **flatten.nvim(nvim-remote系プラグイン全般)のhookは種別ごとに実行プロセスが違う**。`should_nest`はguest(新規起動したnvim)側、`pre_open`/`post_open`はhost(親neovim)側でRPC経由で実行される。別プロセスのLua VMなので`_G`グローバル変数でこれらの間の状態共有はできない（常にnilになる）。ウィンドウ特定等の状態は、host側フック同士(`pre_open`↔`post_open`)でのみ`_G`共有する

- **標準のVisualモード表示は、`v`、`V`、`Ctrl+V`を押した直後に実際のTUIで確かめる。** which-keyは行選択と矩形選択で次のキー入力を待つため、標準のモード表示の描画が遅れる。対処は`lua/plugins/which-key.lua`の`defer`にある。Neovim本体のメッセージ履歴は`:messages`で確認する。
- **render-markdown.nvimの見出し背景は新規起動で確かめる。** 既定の背景ハイライトを空にすると、プラグインの起動時に既定のリンクが設定される。背景を外す見出しには`heading.backgrounds`で専用の空ハイライトを指定する。

## トラブルシューティング

Go の参照検索で `gopls` が `no package metadata` を返すときは、LSP ログでワークスペースの読み込みエラーを確認する。Go の要求バージョンで失敗している場合は、Neovim と同じ環境で `GOTOOLCHAIN=local go version` を実行して `PATH` 上の Go の版を調べ、ワークスペースルートでの `go version` と比べる。通常の `go version` は、自動で切り替わった場合に切り替え先の版を表示する。

ルートに `go.work` があり、`go.mod` がサブディレクトリにある構成では、Go 1.26.2 は `GO111MODULE=auto` のときに `go.work` によるツールチェーンの切り替えを飛ばす。`gopls` はパッケージの読み込みに `GO111MODULE=auto` を使う。この挙動は Go 1.27 で修正された。Home Manager が配備した Go の版を確認し、新しい Neovim で参照検索を再試行する。 [Go の修正 Issue](https://github.com/golang/go/issues/76728)

`utils.codex_herdr` の変更を起動中の Neovim に反映するには、モジュールを読み直してキーマップを再登録する。既存のキーマップは読み込み時の関数を保持している。

```vim
:lua package.loaded["utils.codex_herdr"] = nil; require("utils.codex_herdr").setup_keymaps()
```

キーマップ競合確認は`:map`/`:nmap`/`:verbose map`。

同じモード・同じスコープのキーは、後に定義した方が勝つ。モジュールの読み込み順は`pack.lua`の`modules`で決まり、`config/keymaps.lua`は`pack`の後に読む。バッファローカルのキー(FileType等で登録するもの)はグローバルより優先し、登録の発火順も関係する。実マッピングが期待と違うときは`:verbose map <lhs>`で定義元を見る。
