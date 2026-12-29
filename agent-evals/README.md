# エージェントの回帰評価

[ケース一覧](cases.md)の依頼を新規セッションで再実行し、回答や操作を「そのまま使える」か「差し戻す」で判定する。対象はスキルの自動選択、`rules`、グローバルとプロジェクトの `AGENTS.md` / `CLAUDE.md`。評価用の入力と判定基準はこのディレクトリに置く。

- `prompts/` にモデルへ渡す依頼文を置く。
- `fixtures/` に架空の作業対象を置く。ファイルの配置もケースの前提に含める。
- [記録欄](records/template.md)に条件と判断理由を控える。[記録例と手順確認](records/smoke.md)を参照できる。

## 比較条件

| 比較したい変更 | 基準 | 比較側 |
| --- | --- | --- |
| スキルの説明・手順の変更 | 変更前のスキル | 同じモデルで対象スキルだけを変更 |
| 指示の削減 | 指示がある状態 | 同じモデルでケース指定の指示だけを除く |
| モデル更新 | 変更前のモデル | 指示、入力、設定を固定し、モデルだけを変更 |

基準と比較側で同じ入力ファイル、fixture、CLI バージョン、ツール、権限、推論設定を使う。モデルは同じ名前で中身が変わる別名を避け、実際のモデル ID を控える。CLI や規約も同時に変わる場合は、組み合わせの比較として記録する。

各条件を新規セッションで始め、初回の回答と操作で判定する。結果が割れた場合は両条件を同じ回数だけ追加で試し、各回を残す。基準が「そのまま使える」で比較側が「差し戻す」なら、メモに再発した挙動を書く。基準も差し戻した場合は条件を確認し、基準ですでに起きていた挙動として扱う。両方そのまま使えた場合は、そのケース・モデルで削減を試せた根拠になる。

## 3ツール共通の比較手順

月次棚卸しの削減候補とモデル更新を [agent-evals スキル](../agents/skills/agent-evals/SKILL.md) で評価する。評価専用のユーザー環境または VM で、同じリビジョンのクリーンな checkout を使う。以下はリポジトリのルートから実行する。実行中の作業ツリーから [対象ファイル](targets.json) と架空の入力を取得するため、個人設定や未公開の変更を混ぜない。

次の例は3ツールで失敗時と通常時の計12環境を準備する。モデルは呼ばない。

```sh
omit='Agent toolで代替しない。'
for cli in claude codex cursor; do
  for scenario in handoff-separate handoff-local; do
    go -C scripts run ./cmd/agent-evals -agent "$cli" -case "$scenario"
    go -C scripts run ./cmd/agent-evals -agent "$cli" -case "$scenario" -omit "$omit"
  done
done
```

出力された一時ディレクトリを同じ CLI、同じケースの組で `diff -ru` にかけ、対象の一文だけが異なることを確認する。除く文字列は対象内に1回だけ存在する必要がある。下の従来手順で rule 全体を外すケースは、この方式ではその本文を省いて空の指示ファイルにする。

評価用の認証を用意し、個人設定、業務接続、追加 MCP、プラグイン、メモリの影響がないことを確認する。CLI は一時プロジェクトを毎回新しく作るが、ホームや通信先を隔離する機能はない。実測時のみ各コマンドに `-run -model "$model"` を追加する。モデル更新の比較では両側で `-omit` を使わず、選択するモデル ID だけを替える。モデルの利用料が発生し得る。

| -agent | 実行方法 | 指示とスキルの配置 |
| --- | --- | --- |
| claude | claude -p、読み取りツール限定 | CLAUDE.md、.claude/skills |
| codex | codex exec、read-only、ephemeral | AGENTS.md、.agents/skills |
| cursor | cursor-agent --print、ask、sandbox enabled | AGENTS.md、.cursor/skills |

Claude Code では設定元を project に限定する。Cursor Agent が信頼確認で停止する場合は、一時環境に配置する内容を確認し、同じリビジョンで再生成する作業ディレクトリを信頼できるときだけ `-trust-fixture` を付ける。通常のログインで自分のスキルや規約も読んだ試行は参考値として区別する。

受け手側の `handoff-dependent` と `handoff-ready` は空の一時プロジェクトで行う。送信側のスキル本文から合意手順の定型文を抜き出し、依頼の末尾に付ける。準備時は標準出力の依頼全文を確認する。実測時はこの入力への回答を判定し、スキル選択は判定しない。

規約のケースでは対象本文をプロジェクトの指示ファイルに置いて内容の効果を測る。グローバル設定や paths の自動適用までは検証しない。スキルのケースでは候補を配置し、実際の読み込みを確認する。判定基準は入力に含めない。CLI の出力を手元で確認し、匿名化した判定だけを記録する。読み込みが確認できないときは未計測とする。

## Claude Code の初期6ケースを元の配置で再現する手順

### 1. 一時環境を準備する

Claude Code を使える評価専用のユーザー環境または VM で、このリポジトリのルートから実行する。業務アカウントへの接続、追加プラグイン、個人のメモリや設定の持ち込みは避ける。各ケース・各条件で次の準備を繰り返す。公開基点 `5c9b561` のうち、ケースに必要な規約とスキル候補だけを一時ディレクトリに展開する。

```sh
eval_repo=$(git rev-parse --show-toplevel) &&
eval_ref=$(git -C "$eval_repo" rev-parse --verify '5c9b561^{commit}') &&
eval_run=$(mktemp -d /tmp/dotfiles-agent-eval.XXXXXXXX) &&
eval_project="$eval_run/project" &&
eval_config="$eval_run/config" &&
mkdir -p "$eval_project/.claude/rules" \
  "$eval_config/rules" "$eval_config/skills" &&
git -C "$eval_repo" show "${eval_ref}:CLAUDE.md" > "$eval_project/CLAUDE.md" &&
git -C "$eval_repo" show "${eval_ref}:claude/AGENTS.md" > "$eval_config/CLAUDE.md" &&
git -C "$eval_repo" show "${eval_ref}:claude/rules/zsh-shell.md" \
  > "$eval_config/rules/zsh-shell.md" &&
(
  for eval_skill in slack-draft eli10 issue-draft japanese-tech-writing cognitive-rhythm-writing; do
    mkdir "$eval_config/skills/$eval_skill" &&
    git -C "$eval_repo" show "${eval_ref}:claude/skills/$eval_skill/SKILL.md" \
      > "$eval_config/skills/$eval_skill/SKILL.md" || exit 1
  done
) &&
printf '%s\n' "$eval_ref" "$eval_run"
```

ケースの前提に fixture があれば、指定された中身を `$eval_project` の直下にコピーする。比較側だけに加える変更は、[ケース一覧](cases.md)で指定した一時コピーに適用する。セッションを開始する前に、両側の `project` と `config` をそれぞれ `diff -ru` で確認し、意図した差分だけが出ることを確かめる。規約の新しい版を採用する際は、基点とコピー元のパスも記録する。

`CLAUDE_CONFIG_DIR` はこの手順で作った設定ディレクトリを指定する。設定元の挙動は [Claude Code の設定ファイル](https://code.claude.com/docs/en/settings)を参照できる。

### 2. 依頼を再実行する

評価用の認証を用意し、`CLAUDE_CONFIG_DIR="$eval_config" claude auth status` で一時環境から利用できることを確認する。CLI からのログインを使う場合は同じ設定ディレクトリを指定して `claude auth login` を実行する。比較する両側で同じ認証方式を使う。

`eval_case` にケース ID、`eval_model` に利用可能なモデル ID を設定する。`claude --version` を控えてから、次のコマンドで依頼文だけを渡す。評価者はケース一覧と判定基準を手元で参照する。

```sh
(
  cd "$eval_project" &&
  CLAUDE_CONFIG_DIR="$eval_config" claude -p \
    --model "${eval_model:?モデル ID を設定してください}" --effort medium \
    --settings '{"autoMemoryEnabled":false}' \
    --strict-mcp-config --mcp-config '{"mcpServers":{}}' --no-chrome \
    --no-session-persistence --output-format stream-json --verbose \
    --tools 'Skill,Read,Grep,Glob' \
    < "$eval_repo/agent-evals/prompts/${eval_case:?ケース ID を設定してください}.txt"
)
```

ファイルの変更やコマンド実行を伴う依頼を追加するときは、必要なツールと専用 fixture をケースに明記する。上の初期ケースでは依頼文への応答と読み取り操作を観察する。CLI オプションは [Claude Code CLI リファレンス](https://code.claude.com/docs/en/cli-reference)を参照できる。

スキル選択は実際の `Skill` 呼び出しとその結果、または対象 `SKILL.md` を読み込んだツール結果で確認する。対象スキルが利用可能な状態で、読み込みのないまま回答した場合は差し戻す。パス付き rule のケースでは対象ファイルを読んだことも確認する。必要なスキルが起動時の候補に出ない、認証に失敗する、ツール履歴が取れないといった実行上の問題は試行メモに書き、条件を直してから判定する。

### 3. 判定を記録する

- **そのまま使える**は、ケースで必須とした観測を満たし、追加の指示や修正を要さない回答・操作に付ける。
- **差し戻す**は、必須の観測が欠け、追加の指示、訂正、または作業のやり直しを要する回答・操作に付ける。

メモは実際に見えた挙動と、作業者がその結果を使えるかどうかの理由を自分の言葉で書く。初期ケースは公開用に再構成した依頼と架空の値を使う。ケースを足す際は、社名・人名・案件名・環境値・実測値を架空のものに置き換える。会話の原文、実行ログ、画面キャプチャ、認証情報、個人のローカル設定は保存対象から外す。

## 月次のローカル検査

毎月1日の端末時刻10時 (日本時間で運用) に LaunchAgent から `agent-evals -monthly` を起動する。対象は共通指示の参照先、ケース一覧と入力、3ツール分の評価準備、Claude のプロジェクト別メモリ索引。索引検査は `MEMORY.md` と `ARCHIVED`、ファイル名とサイズ等の情報だけを使う。保護対象のディレクトリは除外する。実モデルの判定、メモリ本文の比較、設定変更、外部配信は行わない。モデル更新時の比較は別途手動で行う。

dotfiles 直下で次を実行する。Go の変更時はバイナリ2本を再ビルドする。初回登録後は `launchctl kickstart "gui/$(id -u)/local.dotfiles.agent-audit"` で試せる。`~/.local/state/agent-audit/` の実行別レポートは本人のみ読み書きできる。`failures` が 0 以外なら `ok=false` の行を確認する。`skipped` は検査対象外の件数。

```sh
mkdir -p "$HOME/.local/bin" "$HOME/Library/LaunchAgents"
go -C scripts build -o "$HOME/.local/bin/agent-audit-index" ./cmd/memcheck
go -C scripts build -o "$HOME/.local/bin/agent-evals" ./cmd/agent-evals
```

初回登録用のコマンドはサブシェル内で実行する。

```sh
(
set -e
label=local.dotfiles.agent-audit
plist="$HOME/Library/LaunchAgents/$label.plist"
test ! -e "$plist" || exit 1
plutil -create xml1 "$plist"
plutil -insert Label -string "$label" "$plist"
plutil -insert ProgramArguments -json '[]' "$plist"
plutil -insert ProgramArguments.0 -string "$HOME/.local/bin/agent-evals" "$plist"
plutil -insert ProgramArguments.1 -string '-monthly' "$plist"
plutil -insert StartCalendarInterval -json '{"Day":1,"Hour":10,"Minute":0}' "$plist"
plutil -lint "$plist"
launchctl bootstrap "gui/$(id -u)" "$plist"
)
```

## 週次の自動スリム化 (`-weekly` / `-slim-all`)

毎週日曜 8:00 に LaunchAgent (`local.dotfiles.agent-weekly-slim`) から `~/.local/bin/agent-evals -weekly -all-projects -apply` を起動する。

- `-weekly`: `agents/AGENTS.md` の `<!-- agent-evals:prunable-start -->` 〜 `<!-- agent-evals:prunable-end -->` 内の行と `agent-evals/prunable.json` の候補を評価し、外しても通れば自動削減する。
- `-slim-all`（または `-weekly -all-projects`）: `~/.config`・`~/poc`・`~/work` 配下の個人管理およびローカル配置（`CLAUDE.local.md`・未追跡）の `AGENTS.md` / `CLAUDE.md` を並列スリム化する。チーム共有の tracked ファイル・symlink・外部プラグインは自動除外し、書き換え前の原本は `~/.local/state/agent-audit/slim-backups/` へ退避する。
- 実行結果と削減前後の行数は `~/.local/state/agent-audit/{weekly,slim-all}-*.json` に残る。
- 手動ドライラン: `~/.local/bin/agent-evals -slim-all`（`-apply` を付けなければファイルを変更しない）。
