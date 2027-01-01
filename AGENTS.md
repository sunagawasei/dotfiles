# dotfiles リポジトリ規約

macOS の開発ツール設定を管理する個人用 dotfiles。stow 等は使わず手動と Nix（nix-darwin / home-manager）で管理する。

応答はすべて日本語。Neovim は `nvim/AGENTS.md` も参照。

- Nix / home-manager の反映は `darwin-apply`（`sudo darwin-rebuild switch --flake ~/.config` のラッパー）。Claude も直接実行可（詳細は `nix-darwin/AGENTS.md`）。
- シェルの既定利用者は AI。ツール追加は `home-manager/tools/<name>.nix` 1 ファイルにパッケージと設定を同居させる。`my.human`（人間向けエイリアス・プラグイン）/ `my.ai`（AI 向け）/ `my.env`（両方）/ `my.skills`（同梱 `SKILL.md` を Claude Code と Codex へリンク）。迷うエイリアスは `my.human`。

## アーキテクチャと単一ソース

- **色**: 正本は `colors/ghost-visor.toml`。派生ファイル（Neovim・home-manager・LazyGit・gh-dash・Vim・statusline・`COLOR-SYSTEM.md`）は直接編集せず `cd scripts && go run ./cmd/generate-colors` で更新（詳細は `COLOR-SYSTEM.md`）。色関連・色参照ファイルの行数が変わる編集後は `.claude/skills/color-validation/SKILL.md` の検証を必ず通す。
- **共通エージェント設定・スキル**: 正本は `agents/`（一覧は `agents/manifest.json`）。追加・変更時は `sync-agents`（全プロジェクト横断は `sync-agents -all-projects`）で Claude Code・Codex・Cursor Agent へ配布し、`sync-agents -all-projects -check` で差分なしを確認。
- **herdr ローカルパッチ**: `home-manager/patches/` や `home-manager/herdr.nix` の変更時は `claude/skills/herdr-deploy/SKILL.md` の配備手順を通す（commit だけでは稼働バイナリは変わらない）。
- **同梱スキル**: `my.skills` の `SKILL.md` は Nix store のコピー参照のため、編集後は `darwin-apply` まで実行。
- **公開用設定**: 以下の元ファイルは `.gitignore` 対象。変更時は `cd scripts` で再生成して公開版を commit。
  - `claude/settings.json` → `go run ./cmd/publish-claude-settings` → `claude/settings.public.json`（個人パス・社内識別子を除去。個人値が残ると出力せず失敗）
  - `codex/config.toml` → `go run ./cmd/publish-codex-settings` → `codex/config.public.toml`

## ビルド・配備

- `scripts/cmd/<name>` の CLI を変更したら `cd scripts && go build -o ~/.local/bin/<name> ./cmd/<name>`（テストがあれば先に `go test`）。`home-manager/tools/*.nix` が `buildGoModule` する CLI（`alt` など）は `darwin-apply` で配備し、`~/.local/bin` へは置かない。
- Claude Code hooks の Go ソース変更後はテストとビルドの両方: `cd claude/hooks && go test ./... && go build -o . ./...`
- `rift-chrome-nudge`（常駐）は再配置後に `launchctl kickstart -k gui/$(id -u)/com.sunagawasei.rift-chrome-nudge`。

## `darwin-rebuild` の既知の罠

- **新規ファイルは `git add` してから rebuild**: flake は Git 追跡ファイルしか見ない。
- **`brew bundle --cleanup` は Homebrew 7.0 で無効化済み**: `homebrew.onActivation.cleanup = "none"` とし、掃除は `extraFlags = [ "--force-cleanup" ]`（`--cleanup` を渡すと switch 全体が中断し home-manager 未適用）。
- **untrusted tap のエラーは無害ではない**: `Error: Refusing to load formula ...` で switch 全体が止まり home-manager 未適用になる。`/run/current-system` のリンク先更新で確認し、`brew trust <tap>`（または `--formula`）後に再実行。
- **pkg 型 cask は先に手動インストール**: `brew info --cask --json=v2 <name>` の artifacts に `pkg` がある cask（`karabiner-elements` / `azookey` / `microsoft-remote-desktop`）は未導入だと非対話 `brew bundle` が sudo プロンプトで止まるため、先に `brew install --cask` を対話実行。
- **事前検証（sudo 不要）**: `darwin-rebuild build --flake ~/.config`
- **反映確認**: commit 前後や dirty tree では system ハッシュが変わるのでハッシュ一致で判断しない。`command -v <cmd>` + `realpath`、または `nix-store -qR /run/current-system | grep <pkg>` → `nix-store -q --deriver <path>` で確認。

## Git 運用とコミット規約

- 変更は自分で diff をレビューし、自分が変更したファイルだけを pathspec 指定で commit・push まで行う（承認待ち不要。無関係な既存の未 commit 変更は含めない）。
- Conventional Commits `<type>(<scope>): <subject>`。文体と粒度は既存履歴に合わせる。
  - `type`: `feat` / `fix` / `docs` / `refactor` / `perf` / `chore`
  - `scope`: `nvim` / `theme` / `zsh` / `fish` / `git` / `scripts` / `docs` / `claude` / `codex` / `herdr`

## Issue のラベル

- 起票時に種類ラベル（`bug` / `enhancement` / `documentation` / `question` など）と `priority:` ラベルを各 1 つ付け、起票後に GitHub で付与結果を確認。
- 優先度は放置時の影響・発生頻度・対応コストで決める: `urgent`（即時対応）/ `high`（次の着手候補）/ `medium`（通常）/ `low`（後回し可）。
- 合う既存の `category:` ラベルも付ける（Herdr の設定・連携は `category: herdr`、エージェントの作業手順・スキルは `category: agent-workflow`）。
- 外部依存の解消待ちは `blocked` を併記し、着手可能になったら外す。
