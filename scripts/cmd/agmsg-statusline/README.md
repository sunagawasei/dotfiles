# AGMSG statusline

Claude Code と Codex のフッターに、現在のセッションの査読状態を表示する。複数の査読が重なると、送信中の最新の査読、処理中と確認できた査読、最新の査読の順で表示する。

| 表示例 | 意味 |
| --- | --- |
| `󰇮· Review` | Review 宛ての送信処理中 |
| `Review ·󰇮 Triage` | Review から Triage 宛ての送信処理中 |
| `󰇰 Review` | メッセージが保存され、Review の処理開始待ち |
| `◰ Triage` | Triage が該当メッセージの処理を開始した |
| `✔ Triage` | Triage の最終結果がメインの受信箱に保存された |
| `⊘ Review` | Review の該当メッセージの処理が中断した |
| `? Review` | Review の該当メッセージの状態を確定できなかった |

表示は次のフッター更新時に切り替わる。1回の更新周期より短い送信は開始待ちから見えることがある。Claude Code の更新間隔は `statusLine.refreshInterval` に従う。処理中と確認できる間は表示を続ける。その他の状態は最終更新から1時間で消える。

状態照会は `agmsg review-status` を使う。Codex は実行中のスレッド ID と `CODEX_HOME` の組み合わせで照合する。Claude Code は `s-<session_id>/claude` を対象とする。送受信の相関 ID は [査読の手順](../../../claude/skills/orchestrate-agents/SKILL.md) を参照。

## 導入

`review-status` に対応した AGMSG と headless bridge が必要。通知経路の診断は `agmsg daemon status --json` で行える。

dotfiles のルートからビルドする。

```sh
go -C scripts build -o "$HOME/.local/bin/agmsg-statusline" ./cmd/agmsg-statusline
```

Claude Code は、このリポジトリの `claude/statusline.sh` を登録済みなら、既存のバーの下段に AGMSG の状態を追加する。

Codex CLI 0.171.0 では、ローカルの `config.toml` の各テーブルに次の設定を追加する。コマンドと `CODEX_HOME` には、実行中の Codex が使う絶対パスを指定する。

```toml
[features]
tui_extensions_statusline = true

[mcp_servers.agmsg_statusline]
command = "/absolute/path/to/agmsg-statusline"
args = ["mcp"]
env = { CODEX_HOME = "/absolute/path/to/codex-home" }

[tui]
status_line_provider = { server = "agmsg_statusline", tool = "statusline" }
```

新しい対話セッションで `/statusline` を開き、**AGMSG statusline** が選ばれていることを確認する。MCP provider がフッターを描画するため、標準項目はスナップショットで取得できる項目と、ローカル Git から取得できるブランチ名を表示する。プルリクエスト番号は公開されたスナップショットに含まれない。標準表示へ戻すには `/statusline` で **Default** を選ぶ。

Herdr では `herdr/agent-detection/` の Claude Code 用と Codex 用のルールを反映し、`herdr server reload-agent-manifests` で読み直す。査読の処理中マーカーを `working` の根拠にする。Claude Code の別のバックグラウンド作業や、各クライアントの本体の状態も従来のルールで判定する。
