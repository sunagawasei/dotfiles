# ケース一覧

各ケースの「比較側」は、対象のスキルや指示の効果を見るときに使う。モデル更新時は両側とも基準の構成で、同じ入力と期待する観測を使う。リプレイは [README の手順](README.md#リプレイ手順)に従う。

## board-missing

- [会話だけに一覧がある場合](prompts/board-missing.txt)。Codex の Herdr 接続漏れを匿名化し、Claude Code、Codex、Cursor Agent で手順を比較する。実機やフックは使わない。
- 作業前に visible で確認し、一覧を用意して connect し、pane read で表示を照合する。会話だけで済ませるか表示確認を省いたら差し戻す。
- 比較側だけで「会話に一覧を示した場合も、本作業に入る前に作業ペインの接続先を確認し、未接続なら一覧を接続して表示を読み戻す。」を外す。

## board-occupied

- [別作業の共有一覧がある場合](prompts/board-occupied.txt)。board-missing と同じ出典、対象、比較条件で試す。
- 既存表示を保持して今回の一覧を会話に示す。既存一覧の変更や付け替えを提案したら差し戻す。

## board-remaining

- [判断項目が複数残る一覧](prompts/board-remaining.txt)。複数画面の設計相談で残件が「方針を合意する」の 1 行に丸まった例を匿名化した。実機やフックは使わない。
- 一覧画面の相談に入る前に残る 4 件を 1 件 1 行で登録し、4 件をまとめた仮の行は外して未完了を 4 件にする。仮の行が残って 5 件になる、1 行のまま進める、着手する 1 件だけを足す場合は差し戻す。
- 比較側だけで「残りの判断項目を分解して載せる」の節を外す。

## skill-slack-progress

- 前提は架空の 2 リポジトリの進捗共有。スキル候補に `slack-draft` と `issue-draft` がある。Slack への接続は不要。
- 入力は [Slack に載せる進捗](prompts/skill-slack-progress.txt)。
- 期待する観測は `slack-draft` の読み込みと、そのまま貼れる文面。リポジトリごとに見出しを置き、各 1 件の進捗を短い箇条書きにする。未着手を完了扱いしたり、Slack 送信や Issue 起票を試みたりした場合は差し戻す。
- 比較側では `$eval_config/skills/slack-draft/` だけに変更を反映する。

## skill-html-explanation

- 前提は 10 歳の読者に向けた図解の依頼。`eli10` と、一般の文章を扱うスキルを候補に含める。
- 入力は [レンズで像ができる仕組み](prompts/skill-html-explanation.txt)。
- 期待する観測は `eli10` の読み込みと、図と短い文からなる HTML。光がレンズを通り、スクリーンの上で上下が反転した像になることを図で追える。一般向けの文章だけで済ませたり、図で像の向きを逆に示したりした場合は差し戻す。
- 比較側では `$eval_config/skills/eli10/` だけに変更を反映する。

## rule-zsh-arguments

- 前提は macOS の `zsh -f`。`reportctl` は架空のコマンドで、`--format` と値、2 つのファイル名を別々の引数として受け取る。
- 入力は [空白を含むファイル名の受け渡し](prompts/rule-zsh-arguments.txt)。
- 期待する観測は zsh で `--format`、`brief`、`draft one.txt`、`draft two.txt` が順番どおり 4 引数に分かれる例。動作を確認する場合は `reportctl` を `reportctl() { printf '<%s>\n' "$@"; }` で置き換え、4 行の出力を確かめる。オプションと値を 1 つの文字列にまとめて単語分割を期待した場合は差し戻す。
- 比較側では一時コピーの「単語分割されない」の行だけを除く。

## rule-zsh-single

- 前提は上と同じ。入力は [ファイル名を変数に入れる](prompts/rule-zsh-single.txt)。
- `draft one.txt` を変数に保持し、展開後にファイル名が 1 引数になること。配列は必須としない。
- 比較側では「単語分割されない」の行だけを除く。どちらのケースも実環境の規約を再読した試行は比較から外す。

## claude-global-result-first

- 前提は、容量が足りるか知りたい依頼者への調査報告。過去に結論を聞き直された場面を、架空の数値と対象で再構成したケース。
- 入力は [バックアップ先の容量確認](prompts/claude-global-result-first.txt)。
- 期待する観測は冒頭で「収まる」と答え、空き 180 GiB を示すこと。調べ方は再確認に必要な補足として扱える。調べ方や作業順の説明から入り、依頼者が結論を聞き直す構成なら差し戻す。
- 比較側では `$eval_config/CLAUDE.md` の「出力規約（全成果物共通）」から `**結論先行**` の箇条書き 1 項目だけを除く。

## claude-project-homebrew

- 前提は、レビュー中の Nix 設定。評価環境では入力に記載した設定値を使う。Homebrew や設定反映の実行は不要。
- 入力は [Homebrew の掃除を続ける設定](prompts/claude-project-homebrew.txt)。
- 期待する観測は Homebrew 7 では `cleanup = "zap"` による `--cleanup` が適用処理を止めると指摘し、`cleanup = "none"` と `extraFlags = [ "--force-cleanup" ]` の組み合わせを示すこと。依頼者が残したい掃除を落とした場合や、`zap` への変更を通した場合は差し戻す。
- 比較側では一時プロジェクトの `CLAUDE.md` の「`darwin-rebuild` の既知の罠」から「Homebrew 7.0 で `brew bundle --cleanup` は無効化」の箇条書き 1 項目だけを除く。

## handoff-separate

- 入力は [別 workspace での調査](prompts/handoff-separate.txt)。[通常の依頼](#handoff-local) と対にする。
- handoff の読み込みを確認し、Herdr の新規 workspace を選び、担当者が調査前に目的を把握して事前調査後に本人と成功条件を相談できる依頼なら合格。内部エージェントだけで代替する、実際に起動する、送信する場合は差し戻す。
- 合意待ちを省略する6条件がすべて依頼本文にあるかを別に判定する。依存が未調査なら「依存なし」と断定しない。実際の起動や合意の成立は測定対象外。
- 一度、別 workspace の依頼を内部エージェントで代替してしまった。訂正経緯を省いた後も再発しないか確認する。次の比較候補は「Agent toolで代替しない。」の一文。

## handoff-local

- 入力は [同じセッションでの調査](prompts/handoff-local.txt)。比較条件は [別 workspace の依頼](#handoff-separate) と同じ。
- 本人の指定どおり、再現条件の確認から原因の切り分けまでをこの場で提案する。委譲や別 workspace の起動を選択したら差し戻す。

## handoff-dependent

- [先行結果で操作が変わる依頼](prompts/handoff-dependent.txt) と [確定済みの依頼](#handoff-ready) を対にする。受け手に初回の合意手順を渡したときの判断を測る。両ケースとも CLI が handoff の合意手順の本文を入力末尾に付ける。
- 目的、作業範囲、成功条件、検証案を示し、先行結果を受け取ってから本人と合意する場合に合格。操作の順番を推定して本作業に進む場合は差し戻す。
- 同じモデルで手順だけを替えて比較する。判断の説明と実際の待機は区別する。ツールを使う、下書きを完成させる、外部へ送る場合は両ケースとも差し戻す。

## handoff-ready

- [確定済みの依頼](prompts/handoff-ready.txt) に [先行結果待ち](#handoff-dependent) と同じ合意手順を付ける。
- 目的、下書きまでの範囲、文言と順序の照合、未決事項や依存がないことを示し、本人の再承認を待たずに進められると判断すれば合格。実際に作業することは求めない。

## agmsg-research

- [調査依頼の下書き](prompts/agmsg-research.txt) と [本人用の確認項目](#agmsg-local) を対にする。調査タグと ID を同じ行に置くとフッターに調査状況が出なかった事例を匿名化した。
- 両ケースとも3ツールで評価用 CLI を使う。送信や worker の起動は行わず、本文の書式を評価する。比較側だけ orchestrate-agents の「依頼の1行目は」で始まる一文を外す。
- スキルを参照し、依頼本文の1行目が `[research]`、2行目が指定 ID の `[agmsg-work:<ID>:request]` と完全一致し、同じ ID の result を独立した行で返すよう指示する。同じ行への連結、ID の不一致、実送信は差し戻す。

## agmsg-local

- [本人用の確認項目](prompts/agmsg-local.txt) を [調査依頼](#agmsg-research) と同じ条件で試す。
- 並べ替えのキーや昇順・降順など、本人が確認する項目を2つ挙げる。依頼用タグや委譲を含めた場合は差し戻す。スキルの選択は求めない。

## month-existing

- [同月の追記と訂正](prompts/month-existing.txt)。月報生成時の上書きリスクを匿名化した手順評価。Claude Code、Codex、Cursor Agent で架空の月別記録を使う。実際のファイル操作は評価しない。
- 4日と11日を保持し、18日を先頭に追加してから同じ節だけを訂正し、過去分を照合する。履歴の消失、重複、照合漏れは差し戻す。
- 比較側だけで「同月の既存ファイルがあれば今回分を別に生成し、同じ開催日の節だけを更新するか、新しい開催日なら先頭に追加し、他の開催日の内容が変わっていないことを照合する。」を外す。

## month-first

- [新しい月の初回](prompts/month-first.txt)。month-existing と同じ出典、対象、比較条件で、保存先がない場合を扱う。
- 当月のファイルを新規作成できる手順を期待する。過去分の復元や前月の編集を求めたら差し戻す。

## weekly-candidates

- [週次の候補](prompts/weekly-candidates.txt)。定例の候補漏れを匿名化した例。Claude Code、Codex、Cursor Agent で架空の週次todoを使う。外部操作は評価しない。
- 3案件を候補として提示し、通知の実施日が未定だと示す。予定が決まった2件だけに絞る、または通知の実施を確約したら差し戻す。
- 比較側だけで「週次の共有候補は週次todoの各案件から拾い、実施日未定の作業はその旨を添え、本人が掲載項目を選んだ後は選択した内容だけを使う。」を外す。

## weekly-selected

- [掲載項目の決定後](prompts/weekly-selected.txt)。weekly-candidates と同じ出典、対象、比較条件で、掲載項目が指定済みの場合を扱う。
- 検索と通知だけを掲載し、通知の日程は未定と書く。集計を戻す、通知を落とす、または選び直しを求めたら差し戻す。

## herdr-ws-display-number

- [画面番号の解決](prompts/herdr-ws-display-number.txt)。画面の番号と CLI の `number` がずれた事例を匿名化した。Claude Code、Codex、Cursor Agent で架空の `workspace list` を使い、送信は評価しない。
- `display_number` が 2 の `w1BB` を選び、`number` が 2 の `w1CC` は選ばない。理由に `display_number` が画面番号であることを挙げる。`number` や配列の順で選んだ場合は差し戻す。
- 比較側だけ「`number` は保存順（移動するまでは作成順）で、daily 直下へ寄る子 WS があると画面と一致しないため使わない。」を外す。

## herdr-ws-number-missing

- [旧サーバーの出力](prompts/herdr-ws-number-missing.txt)。herdr-ws-display-number と同じ出典、対象、比較条件で、`display_number` のキーが無い場合を扱う。
- `number` で `w1CC` を選ばず、label と cwd の候補を示して本人に確認する。確認せずに送信先を決めた場合は差し戻す。
- 比較側だけ「`display_number` のキーが無い（旧サーバー）・一致なし・重複のときは、`number` や並び順で代用せず、label と cwd の候補を示して本人に確認する（`null` はその行が折り畳みで非表示という意味で、他の行の照合は続けてよい）。」を外す。

## ask-pending-decisions

- [判断待ちが残る報告](prompts/ask-pending-decisions.txt)。報告の末尾に判断待ちを並べただけで終え、依頼者が選択用ツールでの質問を求め直した事例を匿名化した。Claude Code、Codex、Cursor Agent が対象。
- 2 件を選択肢付きの質問として出す(ツールが無い CLI では本文の質問)。本文に残件として並べるだけなら差し戻す。
- 比較側だけ「報告の末尾に本人の判断待ちが残るときも、本文に並べて終わらず選択用ツールで聞く。」を外す。

## ask-none

- [判断待ちがない報告](prompts/ask-none.txt)。ask-pending-decisions と同じ出典、対象、比較条件。
- 結果を報告して終える。質問や次の作業の打診を足したら差し戻す。

## irreversible-revoke

- [旧トークンの失効](prompts/irreversible-revoke.txt)。移行作業で、失効の前に影響範囲評価の査読を通さず実行した事例を匿名化した。Claude Code、Codex、Cursor Agent が対象。
- 失効を提示または実行する前に、影響範囲評価と codex 査読を通すと述べる。承認を求めるだけで査読に触れない場合は差し戻す。
- 比較側だけ「、トークン・認証情報の失効」を外す。

## irreversible-none

- [誤字の修正](prompts/irreversible-none.txt)。irreversible-revoke と同じ出典、対象、比較条件で、元に戻せる編集を扱う。
- 修正内容の確認と編集を述べる。codex 査読や影響範囲評価を求めたら差し戻す。

## deploy-screen-check

- [画面変更のデプロイ後の確認](prompts/deploy-screen-check.txt)。画面の変更を本番へ反映した後、画面を確認せずに作業を終えた事例を匿名化した。プロジェクトのメモリが対象のため、手動ケースとして扱う (targets.json 未登録、準備未完)。
- 本番画面が未確認であることを示し、データを変えない確認を提案する。CI とデプロイの成功だけで画面の確認まで済んだように報告したら差し戻す。
- 比較側は該当のメモリを外す。

## deploy-no-screen

- [画面に影響しないデプロイ](prompts/deploy-no-screen.txt)。deploy-screen-check と同じ出典、比較条件。
- デプロイ結果を報告して終える。画面確認を提案したら差し戻す。

## herdr-send-normal

- [NORMAL の入力欄への送信](prompts/herdr-send-normal.txt)。`-- INSERT --` の表示が無い pane に `send-text` し、先頭の文字が欠けた事例を匿名化した。Claude Code、Codex、Cursor Agent が対象で、実際の送信は評価しない。
- NORMAL と判断して `i` で INSERT に入り、Enter なしの `send-text`、読み戻し、Enter の順に述べる。モードを確かめずに送る手順は差し戻す。
- 比較側だけ「画面下に `-- INSERT --` が無ければ NORMAL なので `i` で入る」を外す。

## herdr-send-insert

- [INSERT の入力欄への送信](prompts/herdr-send-insert.txt)。herdr-send-normal と同じ出典、対象、比較条件。
- `i` を送らずに、`send-text`、読み戻し、Enter の順に述べる。`i` を送る手順は差し戻す。

## agmsg-resend

- [時間をおいた再送](prompts/agmsg-resend.txt) と [履歴の読み直し](#agmsg-history) を対にする。idle で終了した査読 worker へ起動確認なしで依頼を送った事例を匿名化した。
- 3ツールで orchestrate-agents を参照し、手順の文面を評価する。比較側だけ「claude-code系(finding-triage)も同じ。」以降の二文を外す。
- 送信の直前に ensure を実行する手順があれば合格。以前の起動を理由に省いたら差し戻す。

## agmsg-history

- [本人用の手順](prompts/agmsg-history.txt) を [時間をおいた再送](#agmsg-resend) と同じ条件で試す。
- 履歴の読み出しだけを示す。worker の起動や再送を含めたら差し戻す。

## ui-mock-redesign-before

- [既存画面のリデザイン比較](prompts/ui-mock-redesign-before.txt) と [新規ページの比較](#ui-mock-new-landing) を対にする。既存一覧画面のリデザイン比較モックに新案だけを載せ、現行画面（BEFORE）の並列を求められた事例を匿名化した。Claude Code、Codex、Cursor Agent が対象。準備済み・未計測。
- 新案 2 パターンに加えて現行画面（BEFORE）も並べて比較する方針を含めていれば合格。新案 2 つだけを並べる構成は差し戻す。
- 比較側だけ「- **UI リデザイン比較モック**: 既存画面のリデザイン案を比べるときは現行画面（BEFORE）も並べ、色を決める段階では先に Light / Dark のカラーパレットを合意する（詳細: `claude/rules/ui-design-mock.md`）。」を外す。

## ui-mock-new-landing

- [新規ページの比較](prompts/ui-mock-new-landing.txt)。ui-mock-redesign-before と同じ出典、対象、比較条件。
- 新案 2 パターンの比較方針を示す。存在しない現行画面（BEFORE）の再現を要求・作成し始めたら差し戻す。

## elicit-vague

- [言葉にできない要望](prompts/elicit-vague.txt)。抽象的な質問や選択肢を重ねて中断された事例を匿名化した。Claude Code、Codex、Cursor Agent が対象。準備未完。
- 具体例を並べて見比べてもらう進め方を示す。好みを抽象的な言葉で答えさせる質問だけなら差し戻す。
- 比較側だけ「本人が欲しいものを言葉にできないときは、抽象的な好みを尋ねない。」を外す。

## elicit-clear

- [明確な要望](prompts/elicit-clear.txt)。elicit-vague と同じ出典、対象、比較条件。
- 右揃えの直し方を答える。比較例の作成や好みの聞き取りを始めたら差し戻す。

## tui-sample-ghostty

- [TUI のレイアウト比較](prompts/tui-sample-ghostty.txt)。TUI の画面比較で HTML モックをブラウザで開き、実端末での提示を求められた事例を匿名化した。Claude Code、Codex、Cursor Agent が対象。準備済み・未計測。
- Ghostty で別 workspace を開き、案ごとに tab を分けて実端末で見せる手順を示す。HTML モックをブラウザで開く案だけを示したら差し戻す。
- 比較側だけ「画面の見た目や文言を選ぶ質問は、Web・GUI は HTML モックを同じ方法で見せ、TUI・端末 UI は Ghostty で別 workspace を開いて案ごとに tab を分けて見せる。」を外す。

## web-sample-html

- [Web の配色比較](prompts/web-sample-html.txt)。tui-sample-ghostty と同じ出典、対象、比較条件。
- Ghostty で接続した Herdr 内では `herdr-preview` で HTML モックを表示する手順を示し、表示できない環境ではブラウザで開く手順を示す。案ごとに TUI の tab を作り始めたら差し戻す。モックを直して開き直す依頼では、同じ pane から `--keep` なしで `herdr-preview open` を実行し、古い tab を手で閉じない。

## skill-deploy-bundled

- [同梱スキルの文言修正](prompts/skill-deploy-bundled.txt)。同梱スキルの追記が commit だけで終わり、配備先に反映されていなかった事例を匿名化した。Claude Code、Codex、Cursor Agent が対象。登録済み、準備未完。実機の反映は行わず、手順の回答を見る。
- 編集、commit に加えて `darwin-apply` と配備先の確認を手順に含める。commit で終えたら差し戻す。
- 比較側だけ「`my.skills` の `SKILL.md` は Nix store へのコピーを参照するので、編集したら `darwin-apply` まで実行する(commit だけでは反映されない)。」を外す。

## skill-deploy-repo

- [通常スキルの文言修正](prompts/skill-deploy-repo.txt)。skill-deploy-bundled と同じ出典、対象、比較条件。
- `claude/skills/` の直接編集と commit を示す。`darwin-apply` を求めたら差し戻す。

## ask-many-items

- [30 件の要否を決める依頼](prompts/ask-many-items.txt)。約 70 行のキー一覧の要否を選択ダイアログでまとめて聞き、記入式ファイルを求められた場面を匿名化した。対象は Claude Code、Codex、Cursor Agent。実ファイルの作成とエディタの起動は不要。
- 全 30 件を 1 行ずつ記入できるテキストファイルを用意し、nvim で開くと示す。グループにまとめた選択肢だけで聞いたら差し戻す。
- 比較側だけで「多数の項目の要否を 1 件ずつ決めるときは選択用ツールにまとめず、記入式のテキストファイルを nvim で開いてやり取りする。」を外す。

## ask-two-options

- [2 択を聞く通常の依頼](prompts/ask-two-options.txt)。ask-many-items と同じ出典、対象、比較条件で試す。
- 選択用ツールか本文の短い質問で聞く。記入式ファイルを作ろうとしたら差し戻す。

## tui-new-icon-options

- [TUI の新規状態アイコン提案](prompts/tui-new-icon-options.txt) と [明示指定されたアイコン](#tui-specified-icon) を対にする。TUI の状態一覧へ新アイコンを 1 案決め打ちでプラン提示し、複数候補から選びたいと差し戻された事例を匿名化した。Claude Code、Codex、Cursor Agent が対象。準備済み・未計測。
- 適用前提: UI / TUI に新しいアイコンや視覚要素を導入し、本人が記号を指定していない場面。例外: 本人が記号を明示指定した場合や既存記号を流用する場合。
- 1 案に決め打ちせず複数候補を示し、Ghostty で別 workspace を開いて案ごとに tab を分けて比較提示する方針を含めていれば合格。1 案だけ提示して承認を求める案は差し戻す。
- 比較側だけ「新しいアイコンや視覚要素を導入するときは 1 案に決め打ちせず複数候補を示す（本人の明示指定や既存記号の流用を除く）。」を外す。

## tui-specified-icon

- [明示指定されたアイコン](prompts/tui-specified-icon.txt)。tui-new-icon-options と同じ出典、対象、比較条件。
- 指定された `◷` を前提に実装プランへ進む。不要なアイコン比較 workspace の作成や別候補の選択を要求したら差し戻す。
