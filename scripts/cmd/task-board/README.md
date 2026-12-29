# Herdr のタスク進捗

Herdr がエージェントのペイン内の下部に概要を描き、全件を同じ Herdr ワークスペースの別タブで開く。Claude Code、Codex、Cursor Agent は、指定した同じタスク一覧を共有できる。

エージェント向けの共通手順は [task-board スキル](../../../claude/skills/task-board/SKILL.md) を参照。

## DAILY と worklog

Herdr はタスク一覧の有無にかかわらず、約15秒ごとに `worklog status --json` を読み取る。計測中はサイドバー下部に WORKLOG と計測先・経過時間・本日合計を表示し、折りたたみ時は ▶ を表示する。停止中は本日の記録があるときだけ合計を表示する。取得失敗時は欄を隠す。

`work-management/.claude/tasks/` の一覧を接続すると、Herdr が約1秒ごとに呼ぶ `task-board footer` が DAILY の日付・総数・残件数を通知する。接続を外すと約45秒以内に DAILY が消える。WORKLOG の表示と計測は続く。

DAILY の画面で prefix に続けて Shift+L を押す。今日の作業または引き継ぎ先を番号で選び、必要ならタグ ID を入力する。新しい作業は `n`、停止は `s`。確認画面で `yes` を入力すると計測が変わる。空欄で取り消せる。通常の WS 移動は計測に影響しない。

引き継ぎ先の表示には同じサーバーで `herdr workspace report-metadata "$child" --source handoff --token "parentws=$parent"` を使う。両方とも workspace ID を指定する。計測先の ▶ は作業名が一つの WS 名と完全一致したときに付く。WS が増えても左下の計測欄は残る。高さ17行未満または一覧幅16列未満では作業領域を優先して計測欄を省く。

## 一覧を開く

Herdr の作業ペインで、対象のリポジトリや worktree のディレクトリから実行する。

```sh
task-board init --list .claude/tasks/feature.json
task-board add --list .claude/tasks/feature.json T1 '入力を検証する'
task-board attach --list .claude/tasks/feature.json
```

- 概要には直近の完了1件と、未完了の上位5件を進行中 `◼`、待機 `◷`、未着手 `◻` の順に表示する。未着手があれば最低1行を残す。表示しきれない件数は `… +N pending` に出る。高さが足りないペインでは集計行だけになる。
- 概要は Codex、Claude Code、Cursor Agent が動くペインにだけ出る。`[ui] pane_tasks` が `footer` なら PTY の行を空けて下部に、`overlay` なら右下に重ねて描く。
- `prefix+t` でフォーカス中のペインを 下部 → 重ね表示 → 非表示 の順に切り替える。切り替えは Herdr サーバーの再起動で戻る。
- 概要をクリックするか `⌘J` を押すと全件タブへ移り、全件からは `⌘J` または `Esc` で作業ペインに戻る。
- 全件タブでは `j` / `k` で選択し、`1` / `2` / `3` で未着手、進行中、完了に更新する。待機は CLI で設定し、黄色の `◷` と理由で表示する。未着手と待機のタスクは、それぞれの中で `u` / `d` により順序を変更できる。
- `task-board detach` は接続を外し、全件タブを閉じる。
- remote / direct attach とモバイル表示には対応しない。

接続済みの一覧は `task-board visible` で確認できる。表示そのものは画面で確認する (`herdr pane read` には概要が含まれない)。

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

共有一覧の改名、削除、一括置換には次を使う。`sync` は `list` が返した revision と一致するときだけ書き込む。空の配列は `--allow-empty` がなければ拒否する。

```sh
task-board edit --list .claude/tasks/feature.json T1 '新しい題名'
task-board remove --list .claude/tasks/feature.json T2
task-board list --list .claude/tasks/feature.json --json
task-board sync --list .claude/tasks/feature.json --if-revision "$rev" --from tasks.json
task-board status --pane "$HERDR_PANE_ID" --json
```

`status --json` は未接続なら `{"attached":false}` を返す。Herdr との通信、接続情報、一覧のいずれかが壊れている場合は失敗する。
