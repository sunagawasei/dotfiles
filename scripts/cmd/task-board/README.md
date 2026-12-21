# Herdr のタスク進捗

作業ペインの下に概要を出し、全件を同じ Herdr ワークスペースの別タブで開く。Claude Code、Codex、Cursor Agent は、指定した同じタスク一覧を共有できる。

エージェント向けの共通手順は [task-board スキル](../../../claude/skills/task-board/SKILL.md) を参照。

## DAILY と worklog

Herdr はタスク一覧の有無にかかわらず、約15秒ごとに `worklog status --json` を読み取る。計測中はサイドバー下部に WORKLOG と計測先・経過時間・本日合計を表示し、折りたたみ時は ▶ を表示する。停止中は本日の記録があるときだけ合計を表示する。取得失敗時は欄を隠す。

`work-management/.claude/tasks/` の一覧を開くと、概要ペインが DAILY の日付・総数・残件数を通知する。概要を閉じると約45秒以内に DAILY が消える。WORKLOG の表示と計測は続く。

DAILY の画面で prefix に続けて Shift+L を押す。今日の作業または引き継ぎ先を番号で選び、必要ならタグ ID を入力する。新しい作業は `n`、停止は `s`。確認画面で `yes` を入力すると計測が変わる。空欄で取り消せる。通常の WS 移動は計測に影響しない。

引き継ぎ先の表示には同じサーバーで `herdr workspace report-metadata "$child" --source handoff --token "parentws=$parent"` を使う。両方とも workspace ID を指定する。計測先の ▶ は作業名が一つの WS 名と完全一致したときに付く。WS が増えても左下の計測欄は残る。高さ17行未満または一覧幅16列未満では作業領域を優先して計測欄を省く。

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
- `task-board normalize` は、概要を作業ペインの真下だけに置き直す。概要ペイン自身が3秒ごとに配置を確認し、後から作業ペインを分割して横断配置になっても自動で戻す。`herdr/open-in-nvim.sh` も nvim 起動後に呼ぶ。配備後は、起動済みの概要ペインを `detach` と `attach` で開き直すまで古い動作のままになる。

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
