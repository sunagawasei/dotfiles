---
paths:
  - "**/colors/**"
  - "**/nvim/lua/plugins/colorscheme.lua"
  - "**/lazygit/config.yml"
  - "**/gh-dash/config.yml"
  - "**/*theme*"
  - "**/*color*"
---

# カラーシステム規約

`colors/ghost-visor.toml`（テーマ: Ghost Visor）を唯一の正本とし、派生設定ファイル（Neovim・home-manager・LazyGit・gh-dash・Vim・statusline・`COLOR-SYSTEM.md`）は直接編集せず生成スクリプトで更新する。詳細は `COLOR-SYSTEM.md` と `.claude/skills/color-validation/SKILL.md` を参照。

## 階層と優先順位

- **背景階層**: `#0C1226`（外枠・タブバー）→ `#1A2340`（作業領域）→ `#1F2745`（ポップアップ・非アクティブ）→ `#332E56`（サイドバー・フロート）→ `#9385C8`（選択強調）
- **文字優先度**: `#F8FCFD`（強調）→ `#96D7F5`（数値・アクティブ）→ `#CDE9F5`（標準本文）→ `#ABA4C4`（補助情報）

## Claude Code テーマ（`claude/themes/ghost-visor.json`）

- Ghostty は透過 0.70 とぼかしのため、実効背景は設計背景 `#1A2340` より明るくなり、背面で変動する。コントラストは設計背景だけでなく、スクショの画素値で実測した実効背景を `go run ./cmd/verify-colors --environment-profile='<名前>=#RRGGBB'` に渡して確認する（旧 WezTerm の実測値 `#55596B` は Ghostty では未実測）。
- インラインコード（`path` 等）は `permission` 色で描かれる（実機確認済み）。`permission` と `permissionShimmer` は `claude`・`planMode`・`ide` と同じシアンになるため、権限ダイアログの枠は通常表示と色で区別しにくい（未確認）。
- テーマ JSON の変更は Claude Code を再起動せず反映される。`verify-cvd-pairs` は Claude テーマの割り当てを検査しないので、Claude 用キーの色を変えたら CVD 差を別途計算する。

## 変更後の必須検証

色定義を変えなくても、色を参照するファイル（`home-manager/tools/hunk.nix`・`home-manager/tools/rift.nix` 等）の行数が変わると `Source: <file>:<line>` がずれて drift する（移動・改名時は `scripts/internal/verifycolors/sourceinventory/` の参照パスも更新する）。編集後は必ず次をすべて通す。

```bash
cd scripts
go run ./cmd/generate-colors
go run ./cmd/generate-colors --check
go run ./cmd/generate-color-inventory
go run ./cmd/generate-color-inventory --check
go run ./cmd/verify-cvd-pairs
go run ./cmd/verify-colors
```

report-only 集合の差分比較と手書き override の出所管理は `.claude/skills/color-validation/SKILL.md` に従う（report-only は非強制集合のため fixture 凍結しない）。
