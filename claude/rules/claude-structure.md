---
paths:
  - "**/.claude/**"
  - "**/CLAUDE.md"
  - "**/AGENTS.md"
  - "**/claude/rules/**"
  - "**/claude/skills/**"
  - "**/claude/docs/**"
  - "**/claude/agents/**"
---

# エージェント定義ファイルの構造規約

Claude Code・Codex・Cursor で共有する定義ファイル（`CLAUDE.md` / `AGENTS.md` / `rules` / `skills` / `agents` / `docs`）を編集するときに適用する。

- グローバル設定（`~/.config/claude/`、`~/.claude` から symlink）は全プロジェクト共通、プロジェクト設定（`<project>/.claude/`）は個別プロジェクト用。
- 共通規約の正本は `~/.config/agents/AGENTS.md`、共通スキルの正本は `~/.config/agents/skills/`（`agents/manifest.json`）に置く。Claude Code（`claude/CLAUDE.md`）・Codex（`codex/AGENTS.md`）・Cursor（`.cursor/rules/personal-agent.mdc`）が各固有規約と正本参照を持ち、`sync-agents` で配布・差分検知する。機械置換による複製を作らない。

## 使い分け基準

| 仕組み | 用途 | サイズ・制約 |
|---|---|---|
| `CLAUDE.md` / `AGENTS.md` | 毎セッション必要な前提・検証コマンド・非標準慣習・踏んだ罠 | **200 行未満**（Codex 連結上限 32 KiB）。長いほど遵守率が下がる |
| `CLAUDE.local.md` | プロジェクト固有の個人ローカル値（プロファイル名・個人パス等） | リポジトリルートに置き、手動で `.gitignore` へ登録 |
| `rules/*.md` | 特定ファイル種別・作業種別に自動適用する規約 | `paths:` frontmatter 推奨。kebab-case 命名 |
| `skills/<name>/SKILL.md` | `/skill-name` で呼ぶ多段ワークフロー、30 行超の手順・参照 | 呼び出し時まで本文は読まれない。`name` / `description` frontmatter 必須 |
| `docs/*.md` | 包括的な詳細リファレンス | frontmatter なし・長文可。kebab-case 命名 |
| `memory/` | セッション横断の学び・進行状況・外部情報ポインタ | `MEMORY.md` は先頭 **200 行または 25 KB** で切り捨て |
| hooks / deny ルール | 絶対に守らせたい決定的ガード | 非決定的な `CLAUDE.md` への強調重ねより確実 |

## `CLAUDE.md` に残すもの・削るもの

- **削る（コードベースから導出できる）**: ディレクトリツリー、依存一覧、標準的な build/test/lint コマンド、ソースから写した型や API シグネチャ、一般的なベストプラクティス、CI/linter が機械的に強制している規約。
- **残す（コードから導出できない）**: 踏んだ罠（「X すると黙って Y になる」）、設計判断とその理由、言語・ツールの既定と異なる非標準の慣習、安全上の禁止事項、ブランチ・PR・コミット作法、ドメイン用語、推測できない検証コマンド、詳細ドキュメントへのポインタ。
- `.claude/CLAUDE.md` はルートの `CLAUDE.md` と同じ共有スコープであり、個人ローカル値の置き場にしない（個人値は `CLAUDE.local.md`）。

## グローバルスキルの追跡と同期

- グローバルスキルの正本は `agents/skills/<name>/` に置き、`agents/manifest.json` に登録する。
- 新規追加・改名・削除するときは、ルート `.gitignore` の両方の allowlist（`!agents/skills/<name>/` と `!claude/skills/<name>`）を更新し、`~/.local/bin/sync-agents` で Claude Code・Codex・Cursor Agent の 3 CLI へリンク配布して `sync-agents -check` で差分 0 を確認する。

## フックの登録検査（`~/.config` 限定）

フック本体は `claude/hooks/cmd/<name>/` で追跡されるが、登録先の `claude/settings.json` は `.gitignore` 対象のため、クローン直後や設定再生成時は未登録になり得る。`claude/` 配下を編集したときは次でビルドと登録を検査する。

```bash
cd claude/hooks && go build -o . ./...
cd scripts && go run ./cmd/verify-claude-hooks
```

検査対象は `PreToolUse:Bash -> bounded-background`、`PostToolUse:Write|Edit|MultiEdit|NotebookEdit -> add_newline`、`StopFailure -> herdr-notify` の 3 件と `bg-deadline` の実在。`mtime` 比較による簡易検査であり、ソース一致の厳密保証ではない。`claude/` 配下変更時の完了報告には出力を貼る（`config-change` スキル規定）。

## 記述の原則

1. **単一責任**: 1 ファイルに 1 つの規約またはワークフローを収める。
2. **簡潔さと段階的開示**: 最小限の要点だけを本体に置き、詳細やテンプレートは `references/` や `docs/` へ逃がす。
3. **適切な日本語**: 主語と述語を明確にし、1 箇条に複数論点を詰め込まない。例示は骨格が伝わる 1 例に留める。
4. **DRY**: 同じ規約を複数ファイルに複製せず、正本へのポインタで参照する。
