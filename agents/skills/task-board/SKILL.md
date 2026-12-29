---
name: task-board
description: Show a task list by default from the start of work in every project, including single-step tasks. Track progress and share tasks in Herdr for Claude Code, Codex, or Cursor Agent.
---

# タスク進捗

単発の作業でも着手時に一覧を表示し、節目と完了時に更新する。Herdr に表示できない場合は会話内に一覧を示す。

## 一覧を特定する

会話に一覧を示した場合も、本作業に入る前に作業ペインの接続先を確認し、未接続なら一覧を接続して表示を読み戻す。
Codex の入力フックが示すペイン ID は照合用の候補として使う。
別作業に接続済みの場合は表示を保つ。

業務管理の一日単位のセッションでは、`work-management/.claude/tasks/` にその日の一覧を用意し、管理元の作業ペインに接続する。既に接続した当日の一覧を優先し、handoff 先の別作業の一覧と混ぜない。日次 WS の残件数は接続した一覧から更新されるため、作業中は接続を外さない。Herdr は一覧とは独立して `worklog status --json` から計測状況を表示する。計測の変更は管理元の worklog 手順に従う。

1. 依頼で指定された一覧を優先する。Herdr の作業ペインとサーバーを特定し、`herdr pane get "$owner"` とレイアウトで作業内容を照合する。環境に `HERDR_ACTIVE_PANE_ID` と `HERDR_PANE_ID` がなく `run this from a Herdr pane` が出た場合も、Herdr スキルで実際の作業ペインを特定する。フォーカスだけで推測しない。特定できなければ一覧の記録だけ進め、未接続と報告する。
2. `task-board visible --pane "$owner"` で接続先を確認する。同じ作業なら引き継ぎ、別作業なら切り替えの明示依頼がない限り保持する。非表示に切り替えても接続と全件タブは残る。通信エラーを未接続と扱わない。
3. 一覧はセッション全体のテーマ名にし、分かっている後続の作業も着手前に先に積む。作業ごとに一意な一覧を選ぶ。以下の各操作は**別々に実行**する。既存の一覧は今回のものと確認してから読み、一覧がなければ init、ID がなければ add、着手前なら set だけを行う。既存 ID のタイトルが異なる場合は停止する。already exists でも保存内容を再確認し、完了や待機を上書きしない。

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

## 残りの判断項目を分解して載せる

本人の判断や検討が必要な項目が 2 つ以上残るときは、「方針を合意する」のような 1 行に丸めず、未着手の分も含めて 1 項目 1 行で先に全部登録し、残件を一覧で数えられる状態を保つ。複数画面の設計、レビュー指摘への対応可否、画面確認などが該当する。同じ形式の画面のように一度の判断で決まる単位は 1 行にする。判断の途中で項目が増減したら、次の項目へ進む前に一覧を直す。分解前の親の行は、その行だけに残る作業がなければ一覧から外す。

## 作業内容の変更を反映する

現在のゴールと一覧を照合し、新たに必要な作業を追加する。取りやめた作業は完了扱いにせず一覧から外す。方針が変わったら残りの項目を書き換え、実行順に並べ直す。会話内の一覧や Codex の `update_plan` にも同じ変更を反映する。

同じセッションで後から頼まれた作業や途中の割り込みも、同じ一覧に `add` で足す。全件が `done` になった後に次の作業へ入るときは、始める前に積み増す。

追加は `add`、改名は `edit`、削除は `remove`、未着手または待機の項目の並べ替えは `move` を使う。まとめて書き換えるときは `list --json` の `revision` を `sync` に渡す。`sync` は入力にない項目を削除するので、残す項目をすべて含める。revision が変わって失敗した場合は `list` からやり直す。

```sh
task-board edit --list .claude/tasks/feature.json T1 '新しい題名'
task-board remove --list .claude/tasks/feature.json T2
task-board list --list .claude/tasks/feature.json --json
task-board sync --list .claude/tasks/feature.json --if-revision "$rev" --from tasks.json
task-board status --pane "$owner" --json
```

接続状態と件数の確認には `status` を使う。`{"attached":false}` は未接続を表し、エラー終了は未接続とは扱わない。書き込めない一覧と別作業の一覧は保持する。

## 状態を更新する

着手時に `implementing`、待ちが発生したら理由付きの `waiting`（本人に判断を求める場合は質問する前に記録する）、成果を確認したら `done` を記録する。commit、PR、査読、デプロイなどの節目では、該当タスクの行が実態と合っているか確認する。

```sh
task-board set --list .claude/tasks/feature.json T1 implementing
task-board set --list .claude/tasks/feature.json T1 'waiting (レビュー待ち)'
task-board set --list .claude/tasks/feature.json T1 'done (動作確認済み)'
task-board move --list .claude/tasks/feature.json T2 up
```

Cursor Agent は、ツールを呼ばずに続くターンには hook の案内が届かない。そのターンでも作業が増減したり待ちに入ったりしたら、この手順で一覧を更新する。

状態と順序は CLI で保存する。従来のセッション付き一覧は Herdr で閲覧できる。共有して更新を続ける場合は、新しい一覧に必要な作業を引き継ぐ。手書きでセッション指定のない一覧は `task-board share --list <一覧>` で共有へ切り替えられる。
