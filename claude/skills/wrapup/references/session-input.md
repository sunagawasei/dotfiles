# 現在のセッションの発言取得

Cursor Agent では他ツールのセッション ID を使用しない。現在の会話で参照できる本人発言に限定し、全件取得を確認できない場合はその範囲を明記する。

## Claude Code と Codex

- **入力はこのセッションでユーザーが発した発言の全件**。記憶や直前の会話だけで振り返らない — `/clear`や自動圧縮の後は前半の発言が文脈から落ちている。次で全文を取る(現在セッションは切り詰めない):

  ```bash
  wrapup-recall current
  ```

  - 取得元は実行中のエージェントで決まる。Claude Codeは`$CLAUDE_CODE_SESSION_ID`でrecallアーカイブから、Codexは`$CODEX_THREAD_ID`(無ければ`$CODEX_SESSION_ID`)で`$CODEX_HOME/sessions`と`archived_sessions`のrolloutファイルから取る。Codexではrecallを使わないので、終了コード3は出ない。Codexのrolloutは1スレッドが複数ファイルに分かれることがあり、全ファイルを時刻順に統合する。forkが親から再生した発言は含めない
  - Claude Codeでは、作業中に送られた発言(transcriptの`queued_command`)が出力に含まれない。文脈と圧縮前の要約も合わせて確認する
  - 終了コードで分ける。**どの場合も、取得できなかったことを「候補なし」として扱わない**。0以外では文脈に残る発言だけで進め、報告の冒頭に下の文言を書く:

  | 終了コード | 意味 | 報告の冒頭に書く文言 |
  |---|---|---|
  | 0 | 取得できた | （なし。出力を読む） |
  | 3 | `recall`が未導入 | 「recall未導入: 文脈に残る発言のみ」 |
  | 4 | 取得に失敗（recallのimport/export失敗・出力不正、Codexのrollout未発見・読取失敗・JSONL破損、現在セッションの発言が0件） | 「取得失敗: stderrの1行」 |
  | 5 | セッションIDが決まらない（`$CLAUDE_CODE_SESSION_ID`も`$CODEX_THREAD_ID`/`$CODEX_SESSION_ID`も空、または両系統が同時に設定されていて現在のセッションを判別できない） | 「セッションID不明: 文脈に残る発言のみ」 |
  | 2 | `wrapup-recall`の引数の誤り（このskillの書き間違い） | 「wrapup-recallの呼び出し誤り: stderrの1行」 |

  - `command -v wrapup-recall`が通らないときは未配備として「wrapup-recall未配備: 文脈に残る発言のみ」と書く。配備は`cd ~/.config/scripts && go build -o ~/.local/bin/wrapup-recall ./cmd/wrapup-recall`
