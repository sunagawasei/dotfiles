# Rex で作業する

作業をタブ単位で分ける。同じタブで Codex と Neovim を分割すると、どちらからでも ⌘J で同じ一覧が開く。作業先は ⌘P で検索し、入力待ちは Rex の Activity で確認する。

## 新しい作業を試す

1. Rex でプロジェクトに移動し、⌘J を押す。
2. 「一覧を作成」を選び、保存先が目的のプロジェクトの `.claude/tasks/` か確認する。既存の共有一覧は「既存の共有一覧を開く」から選ぶ。
3. 「[+] タスクを追加」で作業を登録する。タスクを選ぶと状態変更、待機理由の入力、未完了項目の移動ができる。Esc で戻る。
4. 接続を外すときはそのタブで `~/.local/bin/rex-task-board detach` を実行する。一覧の JSON は残る。

タブ名には完了件数と進行中の項目を表示する。タブと一覧の対応は `~/.local/state/task-board/rex/` に保存する。別のタブや Herdr で同じ JSON を更新した場合、⌘J で読み直す。古い一覧からの更新は拒否される。別の Rex クライアントも同じサーバーに接続している場合、Rex の選択画面はそちらにも表示される。

通常のキー割り当ては Rex 標準を使う。Ctrl+Z は無効。Codex の代替画面では Option+J/K で上下に1行、Option+D/U で1ページ移動する。通常のシェルにはそのまま渡す。

タブ名の例は `[2/5] [>] 動作確認`。一覧でも同じ記号を使い、`[ ]` は未着手、`[>]` は進行中、`[~]` は待機中、`[x]` は完了を表す。

## セットアップ

公式署名版を `~/Applications/Rex.app` に置き、このディレクトリを `~/.config/rex` で使う。既存の Herdr 用バイナリとは別に配置する。

```sh
mkdir -p ~/.local/bin
ln -s "$HOME/Applications/Rex.app/Contents/Helpers/Rex Server.rex/Contents/MacOS/rex" ~/.local/bin/rex
go -C ~/.config/scripts build -o "$HOME/.local/bin/rex-task-board" ./cmd/task-board
~/.local/bin/rex config check
```

Rex を起動済みなら Lua の変更後に `~/.local/bin/rex config reload` を実行する。タスクの操作は [task-board](../scripts/cmd/task-board/README.md) の init、add、set、move、attach、visible、detach を使える。Rex 内ではコマンド名を `~/.local/bin/rex-task-board` とする。
