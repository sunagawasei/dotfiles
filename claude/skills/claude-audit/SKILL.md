---
name: claude-audit
description: Claude Code・Codex・Cursor の定義ファイル（CLAUDE.md / AGENTS.md / rules / skills）とメモリを棚卸しし、重複・矛盾・陳腐化の解消と公式ベストプラクティスへの準拠化を行う定期メンテナンス。
argument-hint: "[memory <絶対dir> ... [--confirm]]"
---

# エージェント資産の棚卸し

委譲するサブエージェントは断りのない限り `model: sonnet`。メインは検証と適用に徹する。

## モード

- **引数なし（フル棚卸し）**: 以下の段 0〜4 をすべて実行する（月 1 回程度の定期メンテナンスや、設定肥大化で出力品質が落ちたと感じたとき）。
- **`memory <絶対dir> ...`（スコープ限定）**: 指定した memory ディレクトリのみを対象に、整合性（重複・索引と実体・`[[link]]` 解決）だけを検査・修正する。段 0 と段 2 は省略する（`/wrapup` から呼ばれる経路）。
  - 段 3 のメイン検証は省略しない。
  - `--confirm` なしは確認せず適用、`--confirm` ありは候補一覧を提示して採否を取ってから適用する。
  - **対象ディレクトリ検証**（1 つでも満たさなければ変更せず `invalid target` を返す）: 絶対パスであること、`cd <dir> && pwd -P` が `~/.config/claude/projects/*/memory` に一致すること、直下に `MEMORY.md` が存在すること。
  - 返却区分: `修正した` / `attic退避した` / `未対応(判断が要る)` / `invalid target`。commit は呼び出し元が行う。

## 棚卸しの対象

1. **グローバル**: `~/.config/claude/{CLAUDE.md,rules/,skills/,agents/,commands/}`、`~/.config/codex/{AGENTS.md,rules/,memories/}`、`~/.agents/skills/`、`~/.cursor/skills/`、グローバルメモリ（`~/.config/claude/projects/-Users-s23159--config/memory/`）。
2. **プロジェクト別メモリ**: `~/.config/claude/projects/` 配下のメモリを列挙し、対応する実ディレクトリを `~/work`・`~/poc`・`~/.config` と突き合わせる（スラッグは `_` や `/` も `-` に変わるため機械判定で即断しない）。消滅済み・一時 worktree 由来のメモリは退避候補として報告し、無断削除しない。
3. **プロジェクト定義**: 各実在プロジェクトの `CLAUDE.md` / `CLAUDE.local.md` / `AGENTS.md` / `.claude/` / `.cursor/rules/`。チーム共有・上流リポジトリの tracked ファイルは方針確認なしに書き換えない。

## 検出観点

- **重複**: メモリ同士、メモリと規約、エージェント間（Claude / Codex / Cursor）の二重管理 → 正本へ統合し、他方は参照化または退避。
- **矛盾・乖離**: 新旧方針の食い違い、存在しないファイル・スキル・コマンドへの参照、機械置換による破損記述。
- **陳腐化**: 「未コミット」「予定」「作業中」などの状態記述を `git log` / `git status` と照合。廃止ツールへの言及。
- **整合性**: `MEMORY.md` の索引と実ファイル、`[[link]]` の解決、frontmatter の `name` / `description` とファイル名の一致。
- **公式準拠・日本語品質**: `CLAUDE.md` / `AGENTS.md` の行数・サイズ超過、非公式 frontmatter、読みにくい長文箇条や不自然な日本語の是正。

## 実行手順

### 0. 公式一次情報の確認

記憶で決め打ちせず、Web 検索や公式ドキュメント取得で Claude Code・Codex・Cursor の最新推奨仕様（`CLAUDE.md` / `AGENTS.md` の上限、`MEMORY.md` の上限、rules / skills / hooks の使い分け、frontmatter 仕様）を確認し、以降の評価基準にする。

### 1. サブエージェントの並列監査

プロジェクトを作業量でグループ化（メモリ 50 件超は単独班）し、並列で重複・矛盾・陳腐化を洗い出す。各班への指示には担当パス、検出観点、適用範囲、安全ルール（`git commit` / `push` 禁止、ソース本体変更禁止、迷ったら残して報告）を含める。

### 2. 定義ファイルの網羅点検と是正

```bash
find ~/work ~/poc ~/.config -maxdepth 4 \( -name 'CLAUDE.md' -o -name 'AGENTS.md' \) \
  -not -path '*/node_modules/*' -not -path '*/.git/*' -not -path '*/attic/*'
```

- 上流管理の symlink（例: herdr の `CLAUDE.md -> AGENTS.md`）やチーム共有 tracked ファイルは対象外（問題があれば報告のみ）。
- **基準超過（目安 200 行超）**: 情報は削除ではなく `.claude/docs/` や既存参照文書へロスレス移設して 1 行参照化する。
- **基準内（200 行以内）**: 30 行超の手順ブロック、明白な重複、実構成との乖離、不自然な日本語だけを点検し、問題なければ触らない。

### 3. メイン検証（省略禁止）

- サブエージェントの編集報告は鵜呑みにせず、実ファイルを grep / 存在確認でスポットチェックする。
- 全メモリディレクトリで `memcheck` を実行する（未配備なら `cd ~/.config/scripts && go build -o ~/.local/bin/memcheck ./cmd/memcheck`）。

```bash
for d in ~/.config/claude/projects/*/memory; do echo "## $d"; memcheck check "$d"; echo "exit=$?"; done
```

- 終了コード 0 は問題なし、1 は要対応、3・4 は検査不能として扱う（問題なしとみなさない）。索引の追加・編集後は再実行し、`NEAR_LIMIT`・`OVER_LIMIT` が消えたことを確認する。

### 4. ユーザー判断と適用

- 判断が分かれる項目（削除可否・公開可否・方針矛盾の解消）は `AskUserQuestion` で確認する。
- Git 非追跡ファイルの整理は削除ではなく `~/.config/claude/attic/<YYYY-MM-DD>/<元の相対パス>` へ退避する（`/wrapup` と同じ場所）。
- `~/.config` の変更はレビュー後にコミットする。他のリポジトリはコミットせず working tree に残して報告する。

## 運用メモ

- 手動実行は `/claude-audit`、`/wrapup` 段 5 からは `memory <絶対dir>` 付きで自動起動される。
- グローバル（`~/.config/claude/skills/`）に置く。同名スキルをプロジェクトの `.claude/skills/` に置くと個人側が優先されて隠れるため注意する。
