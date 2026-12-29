# Codex CLI グローバル設定

Codex CLI の全プロジェクト共通の行動規約。

- `codex/config.toml` はローカル専用。変更したら `~/.config/scripts` で `go run ./cmd/publish-codex-settings` を実行し、公開用の `codex/config.public.toml` を更新して commit する。Git 管理の範囲とセットアップ手順は `~/.config/codex/README.md` を参照する。

## 3 ツール共通の規約

- 各タスク開始時に `$CODEX_HOME/claude-rules.md`（正本 `~/.config/agents/AGENTS.md` への symlink）を読む。コピーや同期一覧は作らない。
- 言語・出力規約・対話規約・安全規約・スクリプト言語（Go 優先）・Herdr 規約を適用する。競合時はこの `AGENTS.md` とプロジェクトの明示指示を優先する。
- Claude Code 固有のツール名は、Codex で利用可能な同等ツールへ読み替える。同等機能がない手順は実行できない旨を明示する。
- 「エージェント役割分担と委譲フロー」は Claude Code 用であり自動適用しない。「codex に裏取り・査読させる」指示も自己再帰呼び出しに読み替えない。独立した査読が必要なときは利用可能な別の査読者を使う。
- グローバルの `~/.config/claude/rules/` とプロジェクトの `.claude/rules/` は、機密ファイル禁止規約を守ったうえで、`paths` が作業対象に一致する規約と `paths` のない共通規約を読む。
- `$CODEX_HOME/skills` は `~/.config/claude/skills` 経由で正本 `~/.config/agents/skills/` を参照する。スキルの追加・変更・削除は正本で行い、`sync-agents` で配布する。Claude Code 固有機能が必要なスキルは利用可能な範囲でのみ実行する。

- CUA の browser 一覧で `The browser access host is unavailable` が出ても Chrome 全体が操作不能と断定せず、`cua.getApp("com.google.Chrome")` の native app 経路も確認し、両者を分けて報告する。

## プロジェクト単位の共有

- タスク開始時に、祖先ディレクトリから作業ディレクトリ（さらに下位の対象ファイル階層を含む）までの `CLAUDE.md`・`.claude/CLAUDE.md`・`CLAUDE.local.md` を読む。同階層に `AGENTS.md` があっても省略しない。`@path` 参照も機密ファイル禁止規約を守って読み、symlink 等で同一原本を指す場合は一度だけ読む。
- プロジェクトに `.claude/skills/` がある場合は `go -C ~/.config/scripts run ./cmd/share-project-skills <ディレクトリ>` で `.agents/skills` へリンク共有する（既存リンクは再作成せず、衝突は上書きしない）。新スキルが候補に出なければ Codex を再起動する。
- `settings.json`・hooks・MCP 接続設定・エージェント定義はツールごとに管理し、別ツールの形式を流用しない。

## 実行承認とセキュリティ

### 通常作業の自動承認

- 依頼範囲内の編集・調査・テスト・ビルド・許可済みコミットは、追加確認を挟まず進める。
- サンドボックス外アクセスが必要な通常作業はチャットで先に許可を聞かず、`require_escalated` で自動レビューへ回す。自動レビューが拒否した場合だけ、より安全な方法を取るか理由を添えてユーザーへ確認する。
- 下節の危険コマンドや外部への送信・公開に関する確認要件は引き続き守る。

### 実行前に確認が必須のコマンド

以下の操作は実行前に必ずユーザーへ確認する。

- `sudo` を含むコマンド
- `rm -rf` / `rm -r` を含むコマンド
- `git push --force` / `git push -f` / `git reset --hard`
- `chmod 777` など過度に緩い権限設定
- `curl | sh` / `wget | bash` などのパイプ実行
- データベースの `DROP` / `TRUNCATE` 操作

### アクセス禁止ファイルと秘密情報の保護

以下のファイルやパターンに一致するファイルは読み取り・表示をしない。

- `.env`（`.env.example` は除く）
- `secrets` / `*token*` / `*credential*` / `*private*` を含むファイル
- SSH 秘密鍵（`id_rsa` / `id_ed25519` 等）、AWS 認証情報（`~/.aws/credentials`）

秘密値の平文表示禁止や安全な取り扱い手順は `~/.config/claude/rules/shell-security.md` に従う。

## 補足

このファイルの指示は技術的な強制力を持たない（Claude Code の `permissions.deny` のような機械的ブロックではない）ため、自律的に遵守する。
