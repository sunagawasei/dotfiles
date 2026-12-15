---
name: config-change
description: dotfiles 設定変更の標準ワークフロー（編集・検証・コミット・プッシュ）。~/.config 配下の設定を変更したときに使う。
---

# dotfiles 設定変更ワークフロー

`~/.config` の設定を編集し、対象ツールごとの検証を通してコミット・プッシュするまでの手順。

## 1. 編集と対象別の検証

設定変更に [協業査読](../../../claude/skills/orchestrate-agents/SKILL.md) が指定された場合は、その変更で生じた回帰の修正差分も査読する。候補は隔離環境で検証し、査読と指摘への対応を終えてから稼働中のツールへ反映する。

- **Home Manager 管理の設定**は、実効設定の読込元を確認してから Nix 側の定義を編集する。Git 設定は `git config --show-origin --get-regexp '<対象キー>'` で読込元を確認する。
- **Rift の余白**を試すときは、`rift-cli execute config get` で元の値を控え、同じサブコマンドの `get` を `set-inner-gaps <横> <縦>` と `set-outer-gaps <上> <左> <下> <右>` に替えて一時変更する。枠は `borders width=<太さ>` で試せる。
  - 変更直後は配置の途中で窓が重なって見えることがある。`rift-cli query windows` の `frame` が安定してから、隣接する窓の端の座標差で余白を測る。
  - 採用した枠の太さは `home-manager/tools/jankyborders.nix` の起動時と `home-manager/tools/rift.nix` のレイアウト切り替え時の両方に反映する。
- **Neovim**: `:checkhealth`、`:ConformInfo`、`:messages` でエラーがないか確認。プラグインの build hook が止まった場合は `:PackBuild` を実行（詳細は `nvim/CLAUDE.md`）。
- **WezTerm**: 再起動して設定反映とキーバインド競合を確認。
- **カラーシステム（色参照ファイルの行数変更を含む）**: `.claude/skills/color-validation/SKILL.md` の生成・検証コマンドを通す。
- **Zsh / Nix（`home-manager/`・`nix-darwin/`）**: 新規ファイルは先に `git add` し、`darwin-rebuild build --flake ~/.config` で事前検証する。反映前に `nix store diff-closures /run/current-system ./result` で、現在のシステムと比べて一緒に適用されるパッケージ更新を確認する。反映には `darwin-apply` を使う。
- **Raycast 拡張**: `cd raycast/extensions/<name> && npm run lint && npm run build`。
- **Claude Code（`claude/` 配下）**: 変更時は次を実行し、**出力を完了報告へ貼る**。

```bash
cd scripts && go run ./cmd/verify-claude-hooks
```

`claude/settings.json` は `.gitignore` 対象のため、クローン直後や再生成時にフック登録（特に `bounded-background`）が黙って欠落し得る。この検査が唯一の検出手段である。

## 2. コミットとプッシュ

`CLAUDE.md` の Git 運用に従い、自分で diff をレビューしたうえで自分が変更したファイルだけを pathspec 指定でコミットし、そのまま push まで行う（無関係な既存の未 commit 変更は含めず、`git add .` は使わない）。

- コミットはメインセッションが直接実行する（専用サブエージェントは使わない）。
- 形式: Conventional Commits `<type>(<scope>): <subject>`
  - `type`: `feat` / `fix` / `docs` / `refactor` / `perf` / `chore`
  - `scope`: `nvim` / `wezterm` / `theme` / `zsh` / `fish` / `git` / `scripts` / `docs` / `claude` / `codex` / `herdr`
- `claude/settings.json` を変えた場合は `cd scripts && go run ./cmd/publish-claude-settings`、`codex/config.toml` を変えた場合は `cd scripts && go run ./cmd/publish-codex-settings` で公開用設定を再生成して一緒にコミットする。
