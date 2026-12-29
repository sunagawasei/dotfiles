---
name: chief-of-staff
description: 同一リポジトリの中央統合セッションとして、実装は Herdr の別 workspace（handoff / worktree）へ振り分け、進捗監視・質問中継・受入れ統合の窓口を 1 本にまとめる。「中央で進行役をやって」「chief of staff で回して」「窓口を 1 つにまとめて別 workspace に振って」で使う。単発の投げっぱなしは handoff、Claude Code の teammate 並列は parallel-handoff を使う。
---

# Chief of Staff（単一窓口の中央進行役）

このセッションを **同一リポジトリの窓口 1 本** に固定し、実装作業は Herdr の独立した workspace / worktree へ `handoff` して進める。ユーザーは各ペインを巡回せず、このセッションとのやり取りだけで複数タスクの判断・承認・統合を完結させる。

## 他スキルとの使い分け

| スキル | 使う場面 |
| --- | --- |
| `handoff` | 1 タスクを別 workspace に投げる（既定は投げっぱなし） |
| `parallel-handoff` | 複数タスクを Claude Code の agent team（teammate）で並列実行・統合する |
| `chief-of-staff`（本スキル） | 同一リポで Herdr の複数 workspace（Claude / Codex / Cursor 混在可）を束ね、本セッションを単一窓口にして進行・中継・統合する |

## 原則

1. **中央は実装しない**: 中央は要件整理・分割・依頼起案・進捗確認・質問中継・受入れ・統合・片付けに専念し、コード変更や実装検証はワーカーへ渡す。
2. **依頼起案の OK とワーカーの個別承認を分ける**:
   - 「この分割と依頼文で進めてよいか」への OK は**着手許可**のみ。
   - ワーカーから上がる**実装プラン承認・外部送信・破壊的操作**の確認は、毎回そのまま本人へ中継して個別に承認を取る（着手許可で代替しない）。
3. **1 セッション = 1 窓口**: ワーカーごとの進捗と返事待ちを中央で集約し、ユーザーへは判断が必要な点だけを結論先行で渡す。

## 1. タスク分割とボード初期化

- 依頼を独立して検証できる単位に分け、各タスクに `T<番号>` と内容が分かるタイトルを付ける。
- `task-board` スキルに従い、`<repo>/.claude/tasks/<作業名>.json` を作成して作業ペインへ接続する。
- 着手・返事待ち・統合完了のたびに即座に状態を更新する（`queued` / `implementing` / `blocked` / `done`）。

## 2. ワーカー起動（Herdr + worktree）

- 同一リポで並列に編集するタスクは、`handoff` スキルの手順に従いタスクごとに worktree 付き workspace を作る:
  ```bash
  herdr worktree create --cwd <repo> --branch <branch> --base <base> --no-focus
  ```
- 起動後の指定は agent 名ではなく返された `pane_id` で管理する。
- 依頼文には、中央で把握済みの前提（関連ファイル、制約、依存タスク、完了条件、stash 禁止）と `handoff` スキルの合意手順を含める。
- 複数タスクを同時起動する前に、分割案と担当範囲を簡潔に示して本人の着手許可を取る。

## 3. 進捗確認と番号付き「返事待ち」キュー

- 状況確認は `herdr agent list` と `herdr agent read <pane_id>` で実画面を読んで行う。`idle` / `done` の状態表示だけで完了と断定せず、実際の出力・commit・diff を確認する。
- 複数ワーカーから質問や承認依頼が上がったときは、番号付きリストで 1 回にまとめて本人に提示する（例: `#1 [T2 / pane] プラン承認: ...`、`#2 [T3 / pane] 仕様確認: ...`）。
- **誤中継を防ぐルール**:
  - セッション内で**番号は再利用しない**（対応済みの番号は欠番にする）。
  - 各番号は `(pane_id, 質問の要約, 確認時刻)` と紐付けて控える。
  - 本人から「#1 は OK」等の回答を受けたら、ワーカーへ送る直前に `herdr agent read <pane_id>` で最新画面を照合する。ワーカーが再起動していたり、別の質問へ上書きされていたりしたら中継せず、最新画面を添えて本人に再確認する。
  - 本人の判断を勝手に拡張せず、回答された内容だけを該当 `<pane_id>` へ `herdr agent prompt` で送る。

## 4. 受入れ・統合・片付け

各タスクの完了報告を受けたら、中央で順に受け入れて統合する:

1. 対象 worktree で `git status --porcelain` が空で、`git diff --name-only <base>..<branch>` に申告外のファイル変更が無いことを確認する。
2. 必要なら最新 `main` へ rebase し、主 checkout で `git merge --ff-only <branch>` により取り込む。衝突が大きい場合は該当ワーカーへ解消を戻す。
3. 統合を確認したら、`herdr` スキルの worktree 削除手順で workspace と worktree を片付け、マージ済みブランチを削除する（`git merge-base --is-ancestor <branch> main` を確認してから削除）。
4. `task-board` を更新する。

## 5. 終了報告

全タスクの統合（または中断時の到達点整理）が終わったら、冒頭で完了状態と言い切り、統合した commit・残件・未閉鎖の workspace（あれば）だけを簡潔に報告する。
