---
name: color-validation
description: colors/ghost-visor.toml を単一ソースとしたカラー生成、生成 drift 確認、use-site pair・未知 HEX・CVD の統合検証手順。カラー定義や色参照ファイルを変更したときに使う。
---

# カラー整合性バリデーション

`colors/ghost-visor.toml` を単一ソースとして派生ファイルを一括生成し、コントラスト・未知 HEX・CVD（色覚特性）を検証する手順。派生ファイルを手編集して同期しない。

## 標準ワークフロー

1. `colors/ghost-visor.toml` を編集する。
2. 生成と検証を実行する（コミット前にすべて終了コード 0 を確認）。

```bash
cd scripts
go run ./cmd/generate-colors
go run ./cmd/generate-color-inventory
go run ./cmd/generate-colors --check
go run ./cmd/generate-color-inventory --check
go run ./cmd/verify-cvd-pairs
go run ./cmd/verify-colors
```

### テンプレートへ色を足すとき

- `generate-colors` のテンプレート(例: `markdownPreviewMarkdownTemplate`)へ `{{token}}` を足すと、`scripts/internal/verifycolors/sourceinventory/markdown_preview.go:120` が数える固定の個数と食い違い、`generate-color-inventory` が `placeholder count = N, want M` で止まる(2026-12-21)。装飾の色だけを足すなら新しい `{{token}}` を作らず、同じテンプレートの `:root` にある `var(--color-text-*)` を使う。新しい色が要るときは期待値とインベントリを更新する。

### 生成対象ファイル

- 丸ごと生成: `nvim/lua/config/palette.lua`、`ghostty/themes/ghost-visor`、`home-manager/colors.nix`
- マーカーブロック置換: `lazygit/config.yml`、`gh-dash/config.yml`、`vim/vimrc`（cterm256 近似）、`claude/statusline.sh`（10 進 RGB）、`COLOR-SYSTEM.md`
- 別経路（Nix symlink）: `zsh/.zshrc` は `darwin-apply`（`darwin-rebuild switch --flake ~/.config`）で反映する。switch 前は `verify-colors` の `UNKNOWN HEX LITERALS` が `zsh/.zshrc` に対して失敗する場合があるが、switch 未実施による既知の現象なので不整合と誤認しない。

## `verify-colors` の判定基準

- 不透明な実使用背景を持つ enforced pair は WCAG 4.5:1 以上を終了コードゲートとする（exit 0 は enforced subset の合格のみを保証する）。
- 環境依存 pair・cterm fallback・ANSI 16 色全ペアの CVD ΔE は report-only として数値を出力する。
- `UNKNOWN HEX LITERALS` はパレット外の未知 HEX が生成対象ファイルに混入した場合に exit 1 で弾く。

## `statusline.sh` 固有の制約

- `# BEGIN/END GENERATED COLORS: ANSI` と `: SEGMENTS` の 2 ブロックは直接編集せず、`scripts/cmd/generate-colors/main.go` 側を直す。
- `scripts/internal/verifycolors/sourceinventory/statusline.go` は正規表現で変数名を拾うため、色変数名は `C_[A-Z]+`（アンダースコア不可）、バー未使用部などの意図的低コントラスト色は `C_[A-Z]+TRACK`（report-only surface pair 扱い）に従う。
- バー描画などの汎用ヘルパー関数（`build_meter` / `format_remaining` 等）は生成ブロックの外に置く。

## report-only 集合の差分確認（段 8）

report-only は非強制集合のため fixture で凍結しない。比較基準（before）は `git show HEAD` ではなく、編集開始前の作業ツリーから採る（未 commit の先行変更と混ぜないため）。

```bash
before_root=$(mktemp -d)
before_report="$before_root/verify.txt"
rsync -a --exclude .git ./ "$before_root/"
(cd "$before_root/scripts" && go run ./cmd/verify-colors > "$before_report")

# 編集後
after_report=$(mktemp)
(cd scripts && go run ./cmd/verify-colors > "$after_report")

sed -n 's/^\[REPORT-ONLY BELOW-AA\] \([^ ]*\) profile=\([^ ]*\) role=\([^ ]*\).*$/\1 \2 \3/p' "$before_report" | sort -u > before.sorted
sed -n 's/^\[REPORT-ONLY BELOW-AA\] \([^ ]*\) profile=\([^ ]*\) role=\([^ ]*\).*$/\1 \2 \3/p' "$after_report" | sort -u > after.sorted
comm -13 before.sorted after.sorted  # 新規
comm -23 before.sorted after.sorted  # 解消
```

## 手書き override の出所管理

inventory へ手書き override を追加するときは、`Source` 欄に消費側の `file:line`・ツール版と rev（例: `herdr v0.8.0 rev ...`）・静的前提条件（例: `panel_bg` が `reset` 等）を必ず記録する。`flake.lock` で消費側ツールを更新したら、該当 override の Source・実装・pair を再検証する。
