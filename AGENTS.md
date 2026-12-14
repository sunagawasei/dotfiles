# AGENTS.md

macOS 上の開発ツール設定を管理する個人用 dotfiles。stow 等の自動化ツールは使わず手動と Nix で管理する。

## 言語

応答はすべて日本語で行う。

## 標準と異なる慣習

- 配色は `colors/ghost-visor.toml` を唯一の正本とし、派生ファイルは `cd scripts && go run ./cmd/generate-colors` で生成する（派生側を直接編集しない）。
- Nix / home-manager の反映は `darwin-apply`（`sudo darwin-rebuild switch --flake ~/.config` のラッパー）を使う。
- シェルの既定利用者は AI。ツールを追加するときは `home-manager/tools/<name>.nix` を 1 ファイル置き、パッケージと設定を同居させる。書き分けは `my.human`（人間向けエイリアス・プラグイン）/ `my.ai`（AI 向け）/ `my.env`（両方）/ `my.skills`（同梱 `SKILL.md` を Claude Code と Codex へリンク）。迷うエイリアスは `my.human` に置く。
- 新規ファイルは `git add` してから rebuild する（flake は Git 追跡ファイルしか見ない）。
- Issue の起票と優先度の見直しには [Issue のラベル](CLAUDE.md#issue-のラベル) の規約を適用する。

## コミット規約

- Conventional Commits（`<type>(<scope>): <subject>`）形式に従い、文体と粒度は `git log` の既存履歴に合わせる。

## 関連ドキュメント

- `CLAUDE.md` — 開発コマンド・`darwin-rebuild` の罠・Git 運用の詳細
- `COLOR-SYSTEM.md` — カラーシステムのガイドライン
- `nvim/CLAUDE.md` — Neovim 設定の詳細
