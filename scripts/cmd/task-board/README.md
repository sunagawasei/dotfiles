# Herdr のタスク進捗

作業ペインの下に概要を出し、全件を同じ Herdr ワークスペースの別タブで開く。Claude Code、Codex、Cursor Agent は、指定した同じタスク一覧を共有できる。

エージェント向けの共通手順は [task-board スキル](../../../claude/skills/task-board/SKILL.md) を参照。

## 一覧を開く

Herdr の作業ペインで、対象のリポジトリや worktree のディレクトリから実行する。

```sh
task-board init --list .claude/tasks/feature.json
task-board add --list .claude/tasks/feature.json T1 '入力を検証する'
task-board attach --list .claude/tasks/feature.json
```

- 概要には直近の完了1件と、進行中を先にした未完了の上位5件を表示する。表示しきれない件数は `… +N pending` に出る。
- 概要ペインの高さは表示内容に合わせて変わる。本文は最低2行を目安とし、Herdr の分割比率の下限も適用する。
- 概要にフォーカスして `Enter` を押すと全件タブへ移る。作業ペインからは `⌘J` で全件へ移り、全件からは `⌘J` または `Esc` で作業ペインに戻る。
- 全件タブでは `j` / `k` で選択し、`1` / `2` / `3` で未着手、進行中、完了に更新する。未着手のタスクは `u` / `d` で順序を変更できる。
- `task-board detach` は、作業ペインに紐づいた概要と全件タブを閉じる。

概要は `attach` したペインに表示され、その後は一覧の変更を自動で読み直す。既に紐づいている一覧は `task-board visible` で確認できる。

## 概要ペインの高さを確認する

Herdr のクライアントを開いた状態で、`herdr pane layout --pane <概要ペインID>` の `result.layout.panes[].rect.height` を見る。枠を含む高さを確認できる。実際の表示行は `herdr pane read --source visible <概要ペインID>` で確認する。

Herdr 0.8.2 で上下合わせて58行のとき、全件完了時は概要が6行、完了1件以上・未完了6件以上では10行になる。全件完了時の高さには、上ペインを最大90%に収める分割比率の制約が効く。10行のときは、集計、直近の完了1件、未完了5件、省略件数の合計8行と上下の枠が表示される。

## 既存の一覧を使う

既存の `.claude/tasks/*.json` も `attach` で読める。書き込みを有効にするには、セッションを指定していない手書き一覧を明示的に共有へ切り替える。

```sh
task-board share --list .claude/tasks/feature.json
```

切り替え時点で有効な Claude Code の overlay は、一覧の状態に取り込む。Claude Code がセッションに紐づけた一覧と `auto.*.json` は閲覧用。共有したい場合は `init` で別の一覧を用意する。

## エージェントから更新する

```sh
task-board set --list .claude/tasks/feature.json T1 implementing
task-board set --list .claude/tasks/feature.json T1 'done (テスト済み)'
task-board move --list .claude/tasks/feature.json T2 up
```

共有一覧の状態変更と並べ替えには、各エージェントとも CLI または全件タブを使う。完了の判断は、作業結果を確認したエージェントか利用者が行う。
