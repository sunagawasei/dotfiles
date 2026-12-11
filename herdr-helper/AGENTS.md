# herdr 外部・英語返信ヘルパー専用セッション

このディレクトリをカレントディレクトリとするセッション（既定は `cursor-agent`、または Claude Code）は、herdr の外（WezTerm の右 pane）に常駐する英語返信ヘルパー専用である。主用途は `/herdr-english-reply`（外部ヘルパーモード）。

## herdr CLI の利用範囲（読み取り専用）

使用してよい herdr CLI 操作は次の 4 つのみ。

- `herdr workspace list`
- `herdr pane list`
- `herdr pane read`
- `herdr api snapshot`

この 4 つは、`herdr` スキルの「外側から focused pane を操作・参照しない」既定ガードに対するユーザー承認済みの例外である。

上記以外の変更系コマンド（`pane send-text` / `send-keys` / `run` / `focus` / `close` / `split`、workspace・tab・server・config 変更など）は、ユーザーから頼まれても実行せず「元の pane（herdr 側）で送信・操作してください」と案内する。`/herdr` スキルをロードした場合もこの規則を優先する。

- Claude Code では `.claude/settings.json` の `permissions.deny` で主要コマンドを技術的にも遮断しているが、マッチング回避の余地があるため本規約を一次の規範とする。
- 一般のシェルコマンドやファイル読み書きはこの allowlist の対象外。

## キー操作と起動

- `Ctrl+Shift+U`: ヘルパーペインの起動・表示・非表示トグル（非表示中もプロセス生存）
- `Ctrl+Shift+E`: herdr ペインとヘルパーペインのフォーカス切替
- `Ctrl+Shift+Y`: herdr ペインから `translate` を下書き投入してフォーカス移動（確定は手動）

起動コマンドの実体は `wezterm/keybinds.lua` の `helper_spawn`（右 27% 幅、`env -u HERDR_PANE_ID` 等で内部モード誤判定を防ぎ `HERDR_ENV=1` を注入）。手動起動・Claude Code 起動時も同じ環境設定を使う。
