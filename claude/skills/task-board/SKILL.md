---
name: task-board
description: Show a task list by default from the start of work in every project, including single-step tasks. Track progress and share tasks in Herdr or Rex for Claude Code, Codex, or Cursor Agent.
---

# タスク進捗

単発の作業でも着手時に一覧を表示し、節目と完了時に更新する。Herdr と Rex のどちらにも表示できない場合は会話内に一覧を示す。

## Rex 内で作業するとき

`REX_BLOCK` があり Herdr 内でない場合は、以下の手順で進める。Herdr のペイン検索と接続は省く。

1. `~/.local/bin/rex-task-board visible` で今のタブの一覧を確認する。別作業の一覧は保持する。未接続と通信エラーを区別する。
2. このタブ専用か、明示的に共有する一覧を選ぶ。作成と更新は下記の `task-board` を `~/.local/bin/rex-task-board` に読み替える。
3. 未接続なら `~/.local/bin/rex-task-board attach --list "$list"` を実行する。`~/.local/bin/rex-task-board rex` の件数と進行中の内容を確認する。⌘J で一覧を開ける。
4. 終了時に今回専用の接続を外す場合は `~/.local/bin/rex-task-board wrapup --list "$list"` を使う。共有中の接続は残す。

## 一覧を特定する

会話に一覧を示した場合も、本作業に入る前に作業ペインの接続先を確認し、未接続なら一覧を接続して表示を読み戻す。
Codex の入力フックが示すペイン ID は照合用の候補として使う。
別作業に接続済みの場合は表示を保つ。

業務管理の一日単位のセッションでは、`work-management/.claude/tasks/` にその日の一覧を用意し、管理元の作業ペインに接続する。既に接続した当日の一覧を優先し、handoff 先の別作業の一覧と混ぜない。日次 WS の残件数は接続した一覧から更新されるため、作業中は接続を外さない。Herdr は一覧とは独立して `worklog status --json` から計測状況を表示する。計測の変更は管理元の worklog 手順に従う。

1. 依頼で指定された一覧を優先する。Herdr の作業ペインとサーバーを特定し、`herdr pane get "$owner"` とレイアウトで作業内容を照合する。環境に `HERDR_ACTIVE_PANE_ID` と `HERDR_PANE_ID` がなく `run this from a Herdr pane` が出た場合も、Herdr スキルで実際の作業ペインを特定する。フォーカスだけで推測しない。特定できなければ一覧の記録だけ進め、未接続と報告する。
2. `task-board visible --pane "$owner"` で接続先を確認する。同じ作業なら引き継ぎ、別作業なら切り替えの明示依頼がない限り保持する。非表示に切り替えても接続と全件タブは残る。通信エラーを未接続と扱わない。
3. 作業ごとに一意な一覧を選ぶ。以下の各操作は**別々に実行**する。既存の一覧は今回のものと確認してから読み、一覧がなければ init、ID がなければ add、着手前なら set だけを行う。既存 ID のタイトルが異なる場合は停止する。already exists でも保存内容を再確認し、完了や待機を上書きしない。

```sh
task-board init --list .claude/tasks/feature.json
task-board add --list .claude/tasks/feature.json T1 '入力を検証する'
task-board set --list .claude/tasks/feature.json T1 implementing
```

## 表示を確認する

作業ペイン ID を owner、一覧の絶対パスを list として、接続だけを独立して実行する。Herdr の接続先は照合したサーバーに固定する。

```sh
go -C ~/.config/scripts run ./cmd/task-board connect --pane "$owner" --list "$list"
```

- 接続用の状態ディレクトリ (既定は `~/.local/state/task-board`) の lock で operation not permitted が出たら、同じサーバー・ペイン・一覧で上のコマンドだけを昇格して再実行する。init、add、set は繰り返さない。ロックを削除しない。
- connect は配備済み CLI の attach と visible を実行し、`bound (display not verified)` を出す。一覧は Herdr が作業ペイン内の下部に描き、`herdr pane read` には含まれないため、CLI では表示を確認できない。接続できたことと件数だけを報告する。作業ペイン ID、一覧の絶対パス、サーバー、今回専用か共有中かを終了時まで保持する。
- タイムアウト時も接続済みの場合がある。同じ connect で再確認し、確認できなければ未確認と報告する。別の一覧への付け替えや強制終了はしない。

## 作業内容の変更を反映する

現在のゴールと一覧を照合し、新たに必要な作業を追加する。取りやめた作業は完了扱いにせず一覧から外す。方針が変わったら残りの項目を書き換え、実行順に並べ直す。会話内の一覧や Codex の `update_plan` にも同じ変更を反映する。

`task-board` では追加に `add`、未着手の項目の並べ替えに `move` を使う。削除や改名が必要なら、同じ作業用に新しい一覧を作り、引き継ぐ項目の進捗と待機理由を保つ。Herdr では `visible` で今回専用の一覧だと確認できた場合だけ、`task-board detach --pane "$owner"` で旧一覧の表示を外し、上の手順で新しい一覧を接続して確認する。共有中の表示は保ち、最新の一覧を会話内に示す。

## 状態を更新する

着手時に `implementing`、待ちが発生したら理由付きの `waiting`、成果を確認したら `done` を記録する。commit、PR、査読、デプロイなどの節目では、該当タスクの行が実態と合っているか確認する。

```sh
task-board set --list .claude/tasks/feature.json T1 implementing
task-board set --list .claude/tasks/feature.json T1 'waiting (レビュー待ち)'
task-board set --list .claude/tasks/feature.json T1 'done (動作確認済み)'
task-board move --list .claude/tasks/feature.json T2 up
```

状態と順序は CLI で保存する。従来のセッション付き一覧は Herdr で閲覧できる。共有して更新を続ける場合は、新しい一覧に必要な作業を引き継ぐ。手書きでセッション指定のない一覧は `task-board share --list <一覧>` で共有へ切り替えられる。
