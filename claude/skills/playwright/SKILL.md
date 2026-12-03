---
name: playwright
description: Playwright MCP/CLIでブラウザを操作するとき(スクリーンショット、秘密値が出るページの操作、再ログインの回避)の規約。
---

# Playwright

- スクリーンショットは`filename`を指定せずに撮る。`--output-dir ~/.cache/playwright-mcp`が効くのは自動命名のファイルだけで、名前を付けると作業ディレクトリ直下に出てrepoに未追跡ファイルが残る。`browser_evaluate`/`browser_snapshot`の`filename`も書けるのは作業ディレクトリか`~/.cache/playwright-mcp`だけ(scratchpadは拒否)なので、`~/.cache/playwright-mcp/<名前>`を絶対パスで指定する
- 秘密値(Webhook URL・トークン等)が表示されるページは`browser_run_code_unsafe`だけで操作し、必要な文言だけを返させる。`browser_navigate`/`browser_click`は遷移後のページ全体のsnapshotを`~/.cache/playwright-mcp/page-*.yml`へ自動保存するが、`browser_run_code_unsafe`は保存しない(2026-11-09実測)
- ブラウザでの再ログインを繰り返す前に、本人のChromeの既存セッションへ接続できるか確認する。Playwrightでは[公式のattach手順](https://playwright.dev/agent-cli/commands/attach)を調べ、許可された接続を利用する。一時プロファイルを毎回起動する運用を既定にしない。まず `npx @playwright/cli attach --extension=chrome` で接続する(許可画面で本人がタブを選ぶ)。拡張が無いと `Playwright Extension not found` で失敗する(2026-11-13は未導入)ので、そのときはClaude in Chromeを使う。このCLIは操作ごとのsnapshotをcwdの `.playwright-cli/` へ書くため、scratchpadから `--raw run-code` で必要な値だけ返させ、終了後に `detach` して残骸を消す。リモートデバッグの有効化は影響を説明して承認を受け、作業後は元の設定へ戻して接続終了を確認する。
