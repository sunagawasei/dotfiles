# AGMSG statusline

Claude Code と Codex のフッターに、現在のセッションの AGMSG 協業状況を表示する。複数の依頼が重なると、送信中の最新の依頼、処理中と確認できた依頼、最新の依頼の順で表示する。

| 表示例 | 意味 |
| --- | --- |
| `󰇮· Review` | Review への送信から処理完了まで(処理中も同じ表示) |
| `Review ·󰇮 Triage` | Review から Triage への送信から処理完了まで(処理中も同じ表示) |
| `✔ Triage` | Triage の最終結果がメインの受信箱に保存された |
| `⊘ Review` | Review の該当メッセージの処理が中断した |
| `? Review` | Review の該当メッセージの状態を確定できなかった |
| `󰇮· Research` | `codex-research` への送信から調査の処理完了まで(処理中も同じ表示) |
| `✔ Research` | 調査の最終結果が依頼元の受信箱に保存された |

封筒は Review・Triage・Research の送信中、処理開始待ち、処理中のすべてで同じように動く。固有の表示名がないロールだけ、処理中は `◰ <登録名>` の回転表示になる。処理開始と結果到着は次のフッター更新時に反映される。Claude Code の更新間隔は `statusLine.refreshInterval` に従う。処理中と確認できる間は表示を続ける。その他の状態は最終更新から1時間で消える。

状態照会は `agmsg review-status` を使う。Codex は実行中のスレッド ID と `CODEX_HOME` の組み合わせで照合する。Claude Code は `s-<session_id>/claude` を対象とする。送受信の相関 ID は [査読の手順](../../../claude/skills/orchestrate-agents/SKILL.md) を参照。

調査など一往復の依頼では、最初の2行以内に `[agmsg-work:<UUID>:request]` を付ける。依頼先が依頼元に最終結果を返すときは、同じ UUID の `[agmsg-work:<UUID>:result]` を付ける。ロール名は `codex-research` を `Research` と表示し、固有の表示名がないロールは AGMSG の登録名を表示する。

Claude Code では、タグなしの AGMSG 依頼も、ワーカーの稼働を確認できる間はそのロールを下段に表示する。Claude Code 組み込みのサブエージェントは、実行中に `general-purpose` などのエージェント種別を表示する。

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

新しい対話セッションで `/statusline` を開き、**AGMSG statusline** が選ばれていることを確認する。ヘルパーを更新した時点で開いていた Codex は、セッション起動時の MCP provider を使い続ける。更新後の表示は開き直したセッションで確認する。

MCP provider がフッターを描画するため、標準項目はスナップショットで取得できる項目と、ローカル Git から取得できるブランチ名を表示する。プルリクエスト番号は公開されたスナップショットに含まれない。標準表示へ戻すには `/statusline` で **Default** を選ぶ。

`tui.status_line` に `fast-mode` を含めると、現在の会話の処理モードを表示する。`/fast` で切り替えた状態は次のフッター更新で反映される。

AGMSG の協業状況と Git ブランチはバックグラウンドで取得する。取得結果は次のフッター更新で表示する。

Codex の月次クレジット枠は、残りの割合を `Month 34% left` のように表示する。Codex App Server にバックグラウンドで問い合わせ、フッターの更新中は最大2分に1回取得する。月次枠が取得できない場合は表示を省く。

Herdr では `herdr/agent-detection/` の Claude Code 用と Codex 用のルールを反映し、`herdr server reload-agent-manifests` で読み直す。査読の封筒表示(`󰇮· Review`・`·󰇮 Research` など)と、固有の表示名がないロールの処理中マーカーを `working` の根拠にする。封筒表示は送信中・処理開始待ちも `working` になる。Claude Code の別のバックグラウンド作業や、各クライアントの本体の状態も従来のルールで判定する。
