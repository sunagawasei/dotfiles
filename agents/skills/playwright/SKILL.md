---
name: playwright
description: Playwright MCP / CLI でブラウザを操作するとき（スクリーンショット、秘密値が出るページの操作、既存 Chrome セッションへの接続）の規約。
---

# Playwright 操作規約

## スクリーンショットと出力先

- スクリーンショットは `filename` を指定せずに撮る。`--output-dir ~/.cache/playwright-mcp` が効くのは自動命名ファイルだけで、`filename` を指定すると作業ディレクトリ直下に出力されて未追跡ファイルが残る。
- `browser_evaluate` / `browser_snapshot` の `filename` に指定できるのは作業ディレクトリまたは `~/.cache/playwright-mcp` のみ（scratchpad は拒否される）。保存が必要なときは `~/.cache/playwright-mcp/<名前>` を絶対パスで指定する。

## 秘密値が表示されるページの操作

- Webhook URL やトークンなどの秘密値が出るページは `browser_run_code_unsafe` だけで操作し、必要な文言だけを返させる。
- `browser_navigate` / `browser_click` は遷移後のページ全体の snapshot を `~/.cache/playwright-mcp/page-*.yml` へ自動保存するため、秘密値の出る画面には使わない。
- 入力 API の例外に秘密値が含まれる場合の対策は `claude/rules/shell-security.md` を参照する。

## 既存 Chrome セッションへの接続（再ログイン回避）

- 一時プロファイルを毎回起動して再ログインを繰り返す前に、本人の既存 Chrome セッションへ接続できるか確認する（[公式 attach 手順](https://playwright.dev/agent-cli/commands/attach)）。
- まず `npx @playwright/cli attach --extension=chrome` を試し、許可画面で本人にタブを選んでもらう。拡張機能未導入で `Playwright Extension not found` になる場合は Claude in Chrome を使う。
- `@playwright/cli` は操作ごとの snapshot をカレントディレクトリの `.playwright-cli/` へ書き出すため、scratchpad から `--raw run-code` で必要な値だけを取得し、終了後に `detach` して残骸を消す。
- リモートデバッグの有効化が必要な場合は、影響を説明して承認を得てから行い、作業後は元の設定へ戻して接続終了を確認する。
