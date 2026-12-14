# Herdr のタスク進捗

作業ペインの下に概要を出し、全件を同じ Herdr ワークスペースの別タブで開く。Claude Code、Codex、Cursor Agent は、指定した同じタスク一覧を共有できる。

## 一覧を開く

Herdr の作業ペインで、対象のリポジトリや worktree のディレクトリから実行する。

```sh
task-board init --list .claude/tasks/feature.json
task-board add --list .claude/tasks/feature.json T1 '入力を検証する'
task-board attach --list .claude/tasks/feature.json
```

- 概要には直近の完了1件と、進行中を先にした未完了の上位5件を表示する。表示しきれない件数は `… +N pending` に出る。
- 概要にフォーカスして `Enter` を押すと全件タブへ移る。作業ペインからは `⌘J` で全件へ移り、全件からは `⌘J` または `Esc` で作業ペインに戻る。
- 全件タブでは `j` / `k` で選択し、`1` / `2` / `3` で未着手、進行中、完了に更新する。未着手のタスクは `u` / `d` で順序を変更できる。
- `task-board detach` は、作業ペインに紐づいた概要と全件タブを閉じる。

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

共有一覧では、並べ替えや状態更新に CLI または全件タブを使う。Claude Code の `task_set` で一覧名を指定したときや、Herdr に一覧を紐づけた作業ペインで commit・merge のタスク印を付けたときも、同じ保存処理を使う。共有一覧の状態は会話から推定しない。Herdr が一覧を表示しているペインでは、Claude Code の mod は同じ概要を省き、`/board` の全件表示からは確認できる。
