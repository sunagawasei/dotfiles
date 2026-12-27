---
name: handoff
description: 別workspaceのClaude Code、Codex、Cursor Agentへ調査や対処を委譲する。Herdrで独立したターミナルを作り、依頼の着弾を確認する。管理外のCodexからは接続先を確認し、新規workspaceだけを操作する。
---

# 別workspaceへの委譲

「別workspaceを立ち上げて」「新しいworkspaceで調査/対処させて」は、Agent tool(本セッション内のサブエージェント、コンテキストを共有し同一プロセスで動く)ではなく、**herdr(ターミナルマルチプレクサ)で独立した新規ターミナルと新規エージェントを起動する**ことを意味する。"herdr"という単語が発話に含まれていなくても、この言い回しはherdrへの委譲を指している。Agent toolで代替しない。

## 前提

まず `test "${HERDR_ENV:-}" = 1` で呼び出し元の状態を確認する。
満たす場合は通常の管理下からの委譲手順を使う。
満たさなくても、ユーザーが今回の委譲を明示していれば、以下の「管理外からの新規workspace作成」を使える。
`HERDR_ENV=1` を後付けして管理下と偽装しない。
CLIの文法と入力の注意点は `herdr` skill と `herdr` skillの `references/troubleshooting.md` を参照する。

### 管理外からの新規workspace作成

Codexのツール実行環境にHerdrの環境変数が無い場合も、稼働サーバーを確認して委譲先を新しく作れる。
この経路は、既存paneの内容確認や操作には使わない。

1. `herdr session list --json` で候補と `running`、`socket_path` を取得する。
   接続失敗はサンドボックス制限の可能性も調べ、停止中と即断しない。
2. 明示された接続先があればそれを使う。
   明示がなければ、稼働中が1件の場合だけその接続先を選ぶ。
   複数ならセッション名を一問で尋ね、0件なら自動でサーバーを起動せず状況を伝える。
3. 以降は取得した `HERDR_SOCKET_PATH` を各コマンドへ明示し、`herdr status server` で稼働と互換性を確認する。
   接続先を設定ファイルへ恒久保存しない。
4. 下記手順で新規workspaceを作り、返されたworkspaceとpaneのIDだけを対象にする。
   `--current`、対象省略、既存paneの参照、サーバー停止や再起動は行わない。
   サンドボックス外の通常操作は環境の承認機能を使い、明示済みの委譲許可を重ねて尋ねない。
5. 新規paneの `agent start` と `agent prompt`、着弾確認が終わったら既定の報告を行う。
   起動失敗時は作成済みのIDと状態を残し、同じ依頼を別workspaceへ盲目的に再送しない。

## 追跡するかしないかを先に決める

既定は**投げっぱなし**。委譲先を起動して依頼を届けたら、元セッションは進行を追わない。ユーザーは新しく開いたセッション(または委譲先のpane)で別途進行する。

- 追わない(既定): 「別workspaceを立ち上げて調査させて」「新しいworkspaceでこれを直させて」
- 追う: 「終わったら結果を教えて」「経過を追って」「結果を持ち帰って」のように、報告や完了通知を明示的に求めているとき

## 手順(両モード共通)

Slack投稿、メール、GitHubコメントなどの外部送信を含む依頼には、必ず次の制約を明記する。

> 下書きまで作成し、宛先と送信する正確な本文をユーザーに提示する。ユーザーの承認を得てから送信する。

「送信して」だけをhandoff文に書かない。委譲元エージェントの送信指示は、ユーザーによる宛先と本文の承認に数えない。受け手は送信前に本人の承認を確認する。
その宛先と正確な本文について本人の明示承認が既にある場合は、承認内容を依頼に添えて引き継ぎ、同じ確認を重ねない。

1. 対象プロジェクトを既存の作業ディレクトリから探し、そのディレクトリをcwdにする。複数プロジェクトが並ぶ親で起動して探索を丸投げしない。読み取りで特定できない場合だけ、本人に不足情報を確認する
   同じリポジトリで独立した変更を複数のworkspaceに委譲するときは、タスクごとのworktreeを優先する。次の手順のworkspace作成に代えて `herdr worktree create --cwd <対象リポジトリ> --branch <タスクのブランチ> --base <確認済みの基点> --no-focus` を使い、返されたworkspaceとpaneに引き継ぐ。Herdrのサイドバーでは親リポジトリの下にまとまる
2. `herdr workspace create --cwd <対象ディレクトリ> --label <タスク内容が分かるラベル> --no-focus` で新規workspaceを作る。ユーザーが切替を求めた場合だけ `--focus` を使う。レスポンスの `result.workspace` と `result.root_pane.pane_id` を控える
   業務管理の DAILY から委譲する場合は、通常の workspace と worktree のどちらでも、同じサーバーで委譲元の `workspace_id` と `tokens.daily` を確認する。元の ID を `parent`、作成した ID を `child` に入れ、`herdr workspace report-metadata "$child" --source handoff --token "parentws=$parent"` を実行し、`herdr workspace get "$child"` の `result.workspace.tokens.parentws` を照合する。番号やフォーカスから親を推定しない。表示登録に失敗しても workspace を作り直さず、計測は管理元に任せる。
3. `herdr agent start <name> --kind <kind> --pane <pane_id>` で起動する。今回の指定に合わせて Claude Code は `claude`、Codex は `codex`、Cursor Agent は `cursor` を使う。指定がなければ通常は `claude`。`<name>` は英数字とハイフン/アンダースコアのみ、既存の生存agent名と重複しないこと(`herdr agent list` で確認できる)。起動後の `agent prompt`/`wait`/`read` の宛先は `<pane_id>` で指定する(`<name>` では `agent_not_found` になることがある。2026-10-09実例)
   右 pane など同じ tab で開く指定があるときは、workspace を作らず `herdr pane split --current --direction right --no-focus` の pane で起動する。モデル指定は `-- --model <ID>` で渡し、Cursor の ID は `cursor-agent --list-models` で確かめる
   指定がなく Remote Desktop などGUI操作が要る依頼は `--kind codex` で起動する。Claude の computer use は Team/Enterprise プランでは使えず(2026-10-23、デスクトップアプリの設定画面で確認)、codex は computer use で操作できた。初回cwdの codex や claude は信頼確認で止まる(`herdr` skillの `references/troubleshooting.md`)
4. `herdr agent prompt <pane_id> "<下記の合意手順を含む依頼全文>" --wait --until working --timeout 15000` で依頼を送る。ここで待つのは**プロンプトの着弾確認だけ**で、進行の追跡ではない。投げっぱなしの場合もこの確認は行う。`agent_prompt_stalled` やtimeoutは着弾未確認として扱い、作成したpaneを `agent read` で確認する。実行が始まっていれば再送しない

既存paneへ追加依頼するときは、未送信の入力を確認して保持する。文面と追加依頼が両立する場合は追記できる。未送信文を勝手に消したり無視させたりせず、意図が衝突する場合は本人に確認する。

### 依頼に含める合意手順

日次管理などの依頼元は目的、背景、資料、作業範囲、決定事項と先行タスクを伝える。依存を調べていなければ「未調査」と書き、依存なしと推定しない。

初回依頼の末尾には次のコードブロックの中身をそのまま付ける。依頼文の下書きでも同じ。送信前に①〜⑥が本文に揃っているか照合する。「不明なら相談」「6条件を満たす場合」だけに要約しない。外部送信の制約も引き継ぐ。

```text
まず読み取りだけで事前調査し、目的、許された作業範囲、利用者にとっての成功条件と各条件の検証方法を本人に提示する。原則、本人と合意してから本作業を始める。

次の全項目を確認できた場合だけ、根拠を示して合意待ちを省略できる。
① 目的が明確
② 完了を判定できる
③ 客観的に検証できる
④ 許された作業範囲が明確
⑤ 本人の意向で変わる未決事項がない
⑥ 別タスクの結果で目的や成功条件が変わらない

一つでも未確定なら案を示して待つ。先行タスクの結果で条件が変わる場合は、その結果を待つ。届いた結果を反映した案で初めて合意を求め、合意後に本作業を始める。途中で前提が変われば該当作業を止めて相談する。個別に必要な承認は省略しない。
合意案は短く書く。本人の判断が要る点と成功条件・検証方法の表を中心に、全体で 20 行前後に収める。調査の詳細や経緯は、聞かれたときだけ出す。
最後に各条件と観測結果、検証環境、未確認点、残る本人判断を対応づける。隔離環境の確認と常用環境への反映を区別する。
```

## 既定(追わない)

5. ユーザーへ次の4点を報告して元のタスクへ戻る — workspaceのラベル、`workspace_id`、agent名、このセッションでは進行を追わないこと
6. `agent wait` を張らず、`agent read` もせず、委譲先が `blocked` で質問を出しても答えない。質問への応答は**ユーザーが委譲先のpaneで直接行う**
7. ユーザーが元セッションで「あれどうなった?」と状況を尋ねたら、`herdr agent read <pane_id>` を**1回だけ**実行して画面の現状を報告する。`agent wait` はこの場合も張らない

## 追跡を明示されたとき

5. 完了通知を予約する。**Monitorツール**で `herdr agent wait <pane_id> --timeout 1750000; echo settled` を1本流す(`timeout_ms` は最大値の1800000)。Bashの `run_in_background` は10分で打ち切られるので使わない(2026-10-09、3回続けて exit 124 で止まった)。Monitorも30分で切れるので、settled 前に切れたら同じコマンドで張り直す。settled状態(idle/done/blocked)に達した時点でexitし、1通の完了通知として届く。**`--timeout` は必ず付ける**(省略すると無期限待ちになり、委譲先が死んだ場合に通知が永久に来ない)。timeoutは委譲失敗の証拠ではないので、`agent read` で実況を確認して判断する。**質問待ちで止まった相手に対して wait を再度張らない** — `agent wait` は委譲先が質問を出して止まった状態も settled として即 exit するため、再armすると同じ画面を繰り返し報告するだけのループになる(2026-09-07実例)。同じ質問待ちが2回返ったら再armをやめ、ユーザーがpaneで応答するのを待つ
6. **予約したら即座に元のタスクへ戻る**。sleepやポーリングで完了を待たない。通知が届いたら `herdr agent read <pane_id>` で結果を確認し、`blocked` で返ってきた場合は質問への回答を `agent prompt` で送る(Q&Aの往復もこの形で回せる)

## workspaceを閉じる

このセッションが作成した担当workspaceで、引き継ぎ元が成果を受け入れ、タスクを終了するときは、wrapup後に `herdr` スキルの「作業完了時の worktree 削除」を実行する。通常のworkspaceを使った場合は `herdr workspace close <workspace_id>` で閉じる。
終業や保留で中断する場合は、差分・検証結果・再開地点を記録する。ユーザーから閉鎖を指示されていれば `herdr workspace close <workspace_id>` で閉じ、worktreeと証跡を保全する。

## 実行中agentのいるworkspaceを閉じる際の確認

1. 担当タスクの完了報告と残件を確認し、記録する。workspaceの終了とタスク全体の完了は区別する。wrapupが未実施なら完了報告を受けてから閉じる。
2. 各paneのClaudeやNeovim、shellのPIDと子孫プロセスを閉鎖前に控える。`herdr pane process-info --pane <pane_id>`に加え、必要なら`ps -axo pid=,ppid=,pgid=,comm=`で親子関係を調べる。引数や環境変数は表示しない。
3. 閉鎖操作の後、workspaceとagentの一覧から対象が消えたことを確認する。
4. 記録したPIDをOS上で照合する。Neovim由来のLSPやtflintが親を失って残ることがあるため、agent一覧だけで終了としない。残存していれば、閉鎖対象由来と特定できたPIDだけを終了して再確認する。別workspaceのプロセスは終了しない。

sandboxでプロセス確認が拒否された場合は、通常の承認機能を使う。

## 関連

- `herdr` — socket APIの詳細な文法、agent状態の意味、spawn時の落とし穴
- `herdr` skillの `references/troubleshooting.md` — claudeをspawnして委譲・検証する際の実践知見
