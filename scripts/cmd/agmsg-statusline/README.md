# AGMSG statusline

Claude Code と Codex の statusline に、AGMSG デーモンの稼働状態と、現在のセッションに対応する通知経路の最終観測を表示する。

| 表示 | 意味 |
| --- | --- |
| `AGMSG daemon:up last:direct` | デーモンが応答し、対象の通知先を到達可能と観測した |
| `AGMSG daemon:up last:bridge` | デーモンが対象席の bridge を確認した |
| `AGMSG daemon:up last:blocked (thread rollout not found)` | デーモンが通知先の Codex スレッドを見つけられなかった |
| `AGMSG daemon:up last:monitor` | 対象の席で Monitor が選ばれている。実行中の Monitor は別途確認する |
| `AGMSG daemon:up last:stale` | 席の最終観測から60秒を超えたか、観測時刻を確定できなかった |
| `AGMSG daemon:up route:unobserved` | 現在のセッションに一致する通知先の観測記録がない |
| `AGMSG daemon:up route:?` | セッション、Codex の設定ディレクトリ、または観測一覧を確認できなかった |
| `AGMSG daemon:down` | デーモンの停止または接続失敗を確認した |
| `AGMSG daemon:?` | 状態照会が失敗したか、550ミリ秒以内に終わらなかった |

Claude Code は `s-<session_id>/claude`、Codex は表示中のスレッド ID と MCP サーバーに設定した `CODEX_HOME` で照合する。Codex で複数の席が一致すると状態別の席数を表示する。照会には `~/.local/bin/agmsg daemon status --json` を使う。未読数や本文は取得しない。

## 導入

dotfiles のルートからビルドする。

```sh
go -C scripts build -o "$HOME/.local/bin/agmsg-statusline" ./cmd/agmsg-statusline
```

Claude Code は、このリポジトリの `claude/statusline.sh` を登録済みなら、既存のバーの下段に AGMSG の状態を追加する。既存の busy マーカーは下段の先頭に出る。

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

Codex の provider は照会結果をプロセス内で5秒間保持し、フッターを読むたびに表示中のスレッドを照合する。Claude Code の更新間隔は `statusLine.refreshInterval` に従う。
