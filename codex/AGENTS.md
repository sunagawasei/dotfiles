# Codex CLI 固有規約

- 共通規約: 各タスク開始時に `~/.config/agents/AGENTS.md` を読む。`~/.config/claude/rules/` は対象 `paths` 一致・`paths` なしの規約を読む。競合時はこの `AGENTS.md` とプロジェクトの明示指示を優先する。
- Claude Code 固有のツール名・委譲フローは適用しない（`codex に裏取り・査読させる` を自己再帰呼び出しにしない）。
- プロジェクト指示: ルートの `AGENTS.md` / `CLAUDE.md` は Codex が自動読込する（`project_doc_fallback_filenames = ["CLAUDE.md"]`）。`.claude/CLAUDE.md` や `CLAUDE.local.md` がある場合は重複なく 1 度読む。
- `codex/config.toml` を変更したら `~/.config/scripts` で `go run ./cmd/publish-codex-settings` を実行して `codex/config.public.toml` を更新する。
- CUA の browser 一覧で `The browser access host is unavailable` が出ても Chrome 全体が操作不能と断定せず、`cua.getApp("com.google.Chrome")` の native app 経路も確認して分けて報告する。

## 実行承認とセキュリティ（Codex 自律ガード）

Codex には Claude Code の `permissions.deny` に相当する機械強制がないため自律的に遵守する。

- 依頼範囲内の編集・調査・テスト・ビルド・許可済みコミットは追加確認なしで進める。サンドボックス外アクセスが必要な通常作業はチャットで先に聞かず `require_escalated` で自動レビューへ回し、拒否時だけユーザーへ確認する。
- 実行前確認が必須: `sudo`、`rm -rf` / `rm -r`、`git push --force` / `-f` / `git reset --hard`、`chmod 777`、`curl | sh` / `wget | bash`、DB の `DROP` / `TRUNCATE`。
- 読み取り・表示禁止: `.env`（`.env.example` は除く）、`*secret*` / `*token*` / `*credential*` / `*private*`、SSH 秘密鍵（`id_rsa` / `id_ed25519` 等）、`~/.aws/credentials`（詳細は `~/.config/claude/rules/shell-security.md`）。
