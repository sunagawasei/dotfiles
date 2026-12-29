# dotfiles リポジトリ規約

macOS 上の開発ツール設定を管理する個人用 dotfiles リポジトリ。stow などの自動化ツールは使わず手動と Nix（nix-darwin / home-manager）で管理する。

応答はすべて日本語で行う。Neovim は `nvim/CLAUDE.md` も参照する。

- Nix / home-manager の反映は `darwin-apply`（`sudo darwin-rebuild switch --flake ~/.config` のラッパー）を使う。
- シェルの既定利用者は AI。ツールを追加するときは `home-manager/tools/<name>.nix` を 1 ファイル置き、パッケージと設定を同居させる。書き分けは `my.human`（人間向けエイリアス・プラグイン）/ `my.ai`（AI 向け）/ `my.env`（両方）/ `my.skills`（同梱 `SKILL.md` を Claude Code と Codex へリンク）。迷うエイリアスは `my.human` に置く。

## アーキテクチャと単一ソース

- **カラーシステム**: `colors/ghost-visor.toml` を唯一の正本とし、派生ファイル（Neovim・home-manager・LazyGit・gh-dash・Vim・statusline・`COLOR-SYSTEM.md`）は`cd scripts && go run ./cmd/generate-colors` で更新し、直接編集しない（詳細は `COLOR-SYSTEM.md`）。色関連ファイル、または色を参照するファイルの行数が変わる編集をしたら `.claude/skills/color-validation/SKILL.md` の検証を必ず通す。
- **共通エージェント設定・スキル**: 3 ツール共通の `AGENTS.md` と共有スキルの正本は `agents/`（一覧は `agents/manifest.json`）。追加・変更時は `cd scripts && go run ./cmd/sync-agents` で Claude Code・Codex・Cursor Agent へ配布し、`sync-agents -check` で差分がないことを確認する。
- **herdr ローカルパッチ**: `home-manager/patches/` や `home-manager/herdr.nix` を変更するときは `claude/skills/herdr-deploy/SKILL.md` の配備手順を通す（commit しただけでは稼働バイナリは変わらない）。
- **同梱スキル**: `my.skills` の `SKILL.md` は Nix store へのコピーを参照するので、編集したら `darwin-apply` まで実行する(commit だけでは反映されない)。
- **公開用設定の再生成**:
  - `claude/settings.json` は `.gitignore` 対象。変更時は `cd scripts && go run ./cmd/publish-claude-settings` で個人パスや社内識別子を除いた `claude/settings.public.json` を再生成して commit する（個人値が残ると出力せず失敗する）。
  - `codex/config.toml` も `.gitignore` 対象。変更時は `cd scripts && go run ./cmd/publish-codex-settings` で `codex/config.public.toml` を再生成して commit する。

## 開発・配備コマンド

```bash
# 共通エージェント設定・スキルの同期・差分検知（~/.local/bin/sync-agents）
cd scripts && go test ./cmd/sync-agents && go build -o ~/.local/bin/sync-agents ./cmd/sync-agents

# エージェント回帰評価・定期監査・週次自動スリム化 CLI（~/.local/bin/agent-evals）
cd scripts && go test ./cmd/agent-evals && go build -o ~/.local/bin/agent-evals ./cmd/agent-evals

# Claude Code hooks（Go ソース変更後はテストとビルドの両方）
cd claude/hooks && go test ./... && go build -o . ./...

# herdr 用スクロール制御 CLI（~/.local/bin/herdr-codex-scroll）
cd scripts && go test ./cmd/herdr-codex-scroll && go build -o ~/.local/bin/herdr-codex-scroll ./cmd/herdr-codex-scroll

# Herdr のペイン入れ替え CLI（~/.local/bin/herdr-pane-pick、prefix+alt+s）
cd scripts && go build -o ~/.local/bin/herdr-pane-pick ./cmd/herdr-pane-pick

# wrapup 用セッション発言取得 CLI（~/.local/bin/wrapup-recall）
cd scripts && go build -o ~/.local/bin/wrapup-recall ./cmd/wrapup-recall

# メモリ索引・リンク整合性検査 CLI（~/.local/bin/memcheck）
cd scripts && go build -o ~/.local/bin/memcheck ./cmd/memcheck

# Chrome 起動を Rift 管理下へ入れる常駐プログラム（再配置後は launchctl kickstart -k gui/$(id -u)/com.sunagawasei.rift-chrome-nudge）
cd scripts && go build -o ~/.local/bin/rift-chrome-nudge ./cmd/rift-chrome-nudge

# nix-darwin / home-manager の反映（Claude も直接実行可。詳細は nix-darwin/CLAUDE.md）
darwin-apply
```

## `darwin-rebuild` の既知の罠

- **新規ファイルは `git add` してから rebuild する**: flake は Git 追跡ファイルしか見ないため、未追跡だと Nix 評価が失敗する。
- **`brew bundle --cleanup` は Homebrew 7.0 で無効化済み**: `homebrew.onActivation.cleanup` は `"none"` にし、掃除は `extraFlags = [ "--force-cleanup" ]` で行う（`--cleanup` を渡すと switch 全体が中断し home-manager が適用されない）。
- **untrusted tap のエラーは無害ではない**: `Error: Refusing to load formula ...` で switch 全体が止まり home-manager が未適用になる。`/run/current-system` のリンク先更新で確認し、`brew trust <tap>`（または `--formula`）で解消してから再実行する。
- **pkg 型 cask は先に手動インストールする**: `brew info --cask --json=v2 <name>` の artifacts に `pkg` がある cask（`karabiner-elements` / `azookey` / `microsoft-remote-desktop`）は未導入だと非対話 `brew bundle` が sudo プロンプトで止まるため、先に `brew install --cask` を対話実行する。
- **事前ビルド検証（sudo 不要）**: 適用前に `darwin-rebuild build --flake ~/.config` で評価・ビルドエラーを潰せる。
- **反映確認の方法**: commit 前後や dirty tree では system ハッシュが変わるため、ハッシュ一致ではなく `command -v <cmd>` + `realpath`、または `nix-store -qR /run/current-system | grep <pkg>` → `nix-store -q --deriver <path>` でパッケージ単位の反映を確認する。

## Git 運用とコミット規約

- このリポジトリの変更は、自分で diff をレビューしたうえで自分が変更したファイルだけを pathspec 指定で commit・push まで行う（承認待ち不要。無関係な既存の未 commit 変更は含めない）。
- コミットメッセージは Conventional Commits 形式 `<type>(<scope>): <subject>` を使う。文体と粒度は既存の履歴に合わせる。
  - `type`: `feat` / `fix` / `docs` / `refactor` / `perf` / `chore`
  - `scope`: `nvim` / `theme` / `zsh` / `fish` / `git` / `scripts` / `docs` / `claude` / `codex` / `herdr`

## Issue のラベル

- 起票時に種類を示すラベル（`bug`、`enhancement`、`documentation`、`question` など）と `priority:` ラベルを各 1 つ付ける。起票後に GitHub で付与結果を確認する。
- 優先度は放置したときの影響、発生頻度、対応コストで決める。`priority: urgent` は即時対応、`priority: high` は次の着手候補、`priority: medium` は通常の着手候補、`priority: low` は後回しにできる項目に付ける。
- 対象領域に合う既存の `category:` ラベルも付ける。Herdr の設定や連携には `category: herdr`、エージェントの作業手順やスキルには `category: agent-workflow` を使う。
- 外部依存の解消を待つ Issue には `blocked` を併記し、着手できる状態になったら外す。
