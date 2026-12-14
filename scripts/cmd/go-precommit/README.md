# Go の pre-commit 検査

Git 2.54 以降の名前付きフックを使う。[Home Manager の設定](../../../home-manager/tools/go-precommit.nix)が検査コマンドをビルドし、ユーザー共通の Git 設定に登録する。同じ Mac でコミットする Codex、Claude Code、Cursor Agent に適用され、各リポジトリの既存フックも Git が実行する。

対象は、ステージ済みの `go.mod` があるモジュールで追加・変更された Go ファイル。部分ステージに対応するため、Git のインデックスを一時ディレクトリに展開する。依存モジュールは、追跡対象のワークスペースとモジュール設定から解決する。一時ディレクトリには、機密ファイル名に該当するパス、シンボリックリンク、サブモジュールを展開しない。

- `gopls check -severity=hint` が対象ファイルで診断を出すとコミットを止める。
- `golangci-lint` は対象パッケージを検査する。ステージ済みの対象ファイルの指摘と、パッケージの型エラーでコミットを止める。

## 検査ツールの準備

Neovim の Mason で `gopls` と `golangci-lint` をインストールし、共通の `~/.local/bin` にリンクする。

```sh
mason_bin="$HOME/.local/share/nvim/mason/bin"
ln -s "$mason_bin/gopls" "$HOME/.local/bin/gopls"
ln -s "$mason_bin/golangci-lint" "$HOME/.local/bin/golangci-lint"
```

Home Manager の反映後は `git hook list --show-scope pre-commit` で登録を確認できる。特定のリポジトリでこのフックを無効にする場合は、リポジトリ内で `git config --local hook.go-diagnostics.enabled false` を実行する。
