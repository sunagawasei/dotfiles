---
name: task-board
description: Track a multi-step task or update a shared task list for Claude Code, Codex, or Cursor Agent with the task-board CLI. Use when recording progress, handing over a tracked task, or showing the task board in Herdr.
---

# タスク進捗

## 一覧を特定する

- 依頼で指定された一覧を使う。指定がなければ、`task-board visible` で作業ペインに接続された一覧を確認し、同じ作業のときに引き継ぐ。
- 新しい作業を追跡するときは、対象のリポジトリまたは worktree に、作業内容が分かる名前で一覧を作る。

```sh
task-board init --list .claude/tasks/feature.json
task-board add --list .claude/tasks/feature.json T1 '入力を検証する'
task-board attach --list .claude/tasks/feature.json
```

Herdr の作業ペインが特定できる場合に `attach` する。呼び出し元のペイン情報がない場合は、Herdr スキルの手順で実際の作業ペインを照合し、`attach --pane <ペインID> --list <一覧>` を使う。作業ペインに別の一覧が接続されている場合は、その一覧の切り替えを依頼されたときに `detach` と `attach` を実行する。

## 状態を更新する

着手時に `implementing`、待ちが発生したら理由付きの `waiting`、成果を確認したら `done` を記録する。commit、PR、査読、デプロイなどの節目では、該当タスクの行が実態と合っているか確認する。

```sh
task-board set --list .claude/tasks/feature.json T1 implementing
task-board set --list .claude/tasks/feature.json T1 'waiting (レビュー待ち)'
task-board set --list .claude/tasks/feature.json T1 'done (動作確認済み)'
task-board move --list .claude/tasks/feature.json T2 up
```

状態と順序は CLI で保存する。従来のセッション付き一覧は Herdr で閲覧できる。共有して更新を続ける場合は、新しい一覧に必要な作業を引き継ぐ。手書きでセッション指定のない一覧は `task-board share --list <一覧>` で共有へ切り替えられる。
