# Rex で作業する

作業をタブ単位で分ける。作業先は ⌘P で検索し、入力待ちは Rex の Activity で確認する。

通常のキー割り当ては Rex 標準を使う。Ctrl+Z は無効。Codex の代替画面では Option+J/K で上下に1行、Option+D/U で1ページ移動する。通常のシェルにはそのまま渡す。

## セットアップ

公式署名版を `~/Applications/Rex.app` に置き、このディレクトリを `~/.config/rex` で使う。既存の Herdr 用バイナリとは別に配置する。

```sh
mkdir -p ~/.local/bin
ln -s "$HOME/Applications/Rex.app/Contents/Helpers/Rex Server.rex/Contents/MacOS/rex" ~/.local/bin/rex
~/.local/bin/rex config check
```

Rex を起動済みなら Lua の変更後に `~/.local/bin/rex config reload` を実行する。
