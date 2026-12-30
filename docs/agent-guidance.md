# 共通指示と個別設定の保存先

wrapup で登録するときと agent-audit で見直すときは、まず対象プロジェクトを決め、次に下表で適用先を決める。全プロジェクトで使う Codex 設定も、あるプロジェクトで3ツールが使う指示もあり得る。

| 適用先 | 判断例 | 正本と扱い |
| --- | --- | --- |
| 共通指示 | 成功条件を先に合意する。外部送信は承認を取る | 既存の共有規約、または共通スキルに一度だけ書く。固有のコマンドは分離する |
| CLI 固有 | 起動引数、権限、hooks、MCP、セッション取得 | Claude Code の settings、Codex の config、Cursor Agent の設定をそれぞれ使う。共通スキルからは該当する実行手順だけを参照する |
| モデル固有 | 同じ CLI でモデルを替えたときだけ再発する | 評価記録にモデル ID、ケース、最小の補足、再確認時期を残す。該当モデルを識別できる起動経路だけで補足する。識別できなければ提案に留める |
| メモリ | 一時的な進捗、個別の判断理由、ツールの状態 | 本人が許可した範囲で該当プロジェクトとツールの記憶領域に留める。履歴や索引を他ツールへ同期しない |
| 未判定 | 一つの CLI とモデルの組でだけ観測した失敗 | その組と再現条件を評価ケースに記録し、原因を特定するまで共通指示を増やさない |

本人が全ツールで望むと明示した振る舞いは共通指示にできる。メモリから移す場合は再利用する判断基準だけを抽出し、固有名、会話原文、個人値、進行中の状態を除く。元のメモリの整理は別に判断する。

## 共通指示の配布

3ツール共通の正本は `~/.config/agents/AGENTS.md`。Claude Code は `claude/CLAUDE.md` の `@~/.config/agents/AGENTS.md`、Codex は `$CODEX_HOME/AGENTS.md`、Cursor Agent は `.cursor/rules/personal-agent.mdc` から直接読む（中間 symlink は置かない）。

プロジェクト指示は Claude Code（`pluginConfigs["cc-plugin-agents-md@builtin"].options.instructionFiles = "claude-md-and-agents-md"`）・Codex（`project_doc_fallback_filenames = ["CLAUDE.md"]`）・Cursor Agent の 3 CLI すべてが `AGENTS.md` / `CLAUDE.md` をネイティブ読込する。個人プロジェクト（dotfiles 含む）は `AGENTS.md` 1 本へ統一し、チーム共有リポは既存の tracked 構成をそのまま使う（`AGENTS.md <-> CLAUDE.md` の相互 symlink は作らない）。個人用 Cursor ルールのリンク先は `~/.config/.cursor/rules/personal-agent.mdc`。個人用リンクを追加する前に、Git で追跡されておらず既存ファイルと衝突しないことを確認し、各パスを先頭に `/` を付けて `.git/info/exclude` に登録する。追加後は `git check-ignore` と `git status` で確認する。解除時は自分で追加したリンクと除外行だけを外す。

新規プロジェクトで3ツールの共通規約を置くときはルートの `AGENTS.md` のみを置く。相互参照は作らない。全プロジェクト共通の入口は CLI ごとに確認する。

このリポジトリでは共通スキルの正本を `agents/skills/<name>/`（管理対象一覧は `agents/manifest.json`）に置く。`~/.local/bin/sync-agents`（全プロジェクト横断は `-all-projects`）で Claude Code・Codex・Cursor Agent へ同じ実体をリンクし、`-check` で差分と Codex フック整合を検知する。個人プロジェクトのスキルは `<project>/agents/skills/` へ集約し、チーム共有リポは tracked 構成を崩さず `.git/info/exclude` 経由で 3 CLI へ共有する。既存の別実体や外部スキルは上書きしない。

規約は各 CLI の入口から既存の正本を参照する。CLAUDE.md 内の Claude Code 専用の委譲や、Codex の AGENTS.md 内の固有設定まで他ツールに適用しない。リンクの存在、スキル候補への表示、実際の読み込みは別々に確認する。

### Cursor Agent の Nix 版と自動更新

この Mac では `~/.local/bin/agent` と `~/.local/bin/cursor-agent` のリンク先を `/etc/profiles/per-user/$(id -un)/bin/cursor-agent` に揃える。両コマンドの `realpath` が同じ Nix ストアの実行ファイルを指すことを確認する。リンクは Git 管理外。

CLI の自動更新で公式版が再インストールされるのを防ぐため、`cursor-agent set-channel static` で更新を Nix に一本化する。設定は `CURSOR_CONFIG_DIR`、`$XDG_CONFIG_HOME/cursor`、`~/.cursor` の優先順で選ばれたディレクトリの `cli-config.json` に保存される。シェルと GUI で設定先が異なる場合は、それぞれで `channel` が `static` になっていることを確認する。

### Cursor Agent の agmsg

共有の `~/.agents/skills/agmsg/SKILL.md` は Codex 用のため、Cursor 用の手順は agmsg のインストール時と更新時に次の Bash コマンドで生成する。
初回は出力先に既存のファイルやリンクがないことを確認する。

```bash
(
  set -e
  SCRIPT_DIR="$HOME/.agents/skills/agmsg"
  source "$SCRIPT_DIR/scripts/lib/type-registry.sh"
  source "$SCRIPT_DIR/scripts/lib/skill-render.sh"
  mkdir -p "$HOME/.cursor/skills/agmsg" "$HOME/.cursor/commands"
  agmsg_render_skill cursor agmsg "$HOME/.cursor/skills/agmsg/SKILL.md"
  cat > "$HOME/.cursor/commands/agmsg.md" <<'EOF'
Cursor Agent で agmsg を使う。

最初に ~/.cursor/skills/agmsg/SKILL.md を読み、引数をその手順で処理する。whoami.sh と join.sh のエージェント種別は cursor を使う。
EOF
)
```

新しい `cursor-agent` で `/agmsg` を入力し、スキルとユーザーコマンドの候補を確認する。
ユーザーコマンドは Claude Code の同名コマンドとの混同を防ぐために置く。
チームに未参加の場合は、初回にチーム名とエージェント名を選ぶ。

### Cursor Agent と Codex の agmsgd 受信

このリポジトリでは両方とも `agmsgd` で通知を受ける。
設定はプロジェクトごとに保存される。再設定時は Herdr のペインでリポジトリのルートを開き、個人パスを含むフックを Git のローカル除外に入れる。

```sh
git check-ignore -q .cursor/hooks.json || printf '\n/.cursor/hooks.json\n' >> .git/info/exclude
git check-ignore -q .codex/hooks.json || printf '\n/.codex/hooks.json\n' >> .git/info/exclude
agmsg delivery agmsgd --type cursor --project "$PWD"
agmsg delivery agmsgd --type codex --project "$PWD"
```

新しいセッションを開き、受信設定と通知先を確認する。

```sh
agmsg delivery status --type cursor --project "$PWD"
agmsg delivery status --type codex --project "$PWD"
agmsg daemon status --all
```

Codex は共用フックの表示が `mode: monitor` でも、`this project: agmsgd` ならデーモンが通知を担当する。
対象セッションの `addressable` は通知先に到達できる状態を示す。実際の着信は受信側で確認する。

Cursor の通知先が `blocked` で理由が `herdr_list_failed:spawn_failed:ENOENT` の場合、`command -v herdr codex node` で実行ファイルを確認する。
3つとも利用できるシェルで `agmsg daemon enable` を実行すると、常駐サービスが使うパスを再登録できる。
数秒後に `agmsg daemon status --all` で対象の通知先を再確認する。

Cursor Agent の Shell ツールから `agmsg` の headless `codex` ワーカー（`ensure-headless.sh`）を呼ぶときは、`ensure-headless.sh` だけを単独の Shell 呼び出しで終了させない（Shell 終了時に子プロセス `codex-bridge` が回収され、別 Shell から送った `send.sh` を受信できなくなる）。同一の Shell 呼び出し内で `ensure-headless.sh` → `[agmsg-work:<uuid>:request]` 付きの `send.sh` → `inbox.sh` 待機まで一気通貫で実行するか、Herdr の独立ペインで常駐起動した Codex を相手にする。

## プロジェクトごとのメモリ

1. 対象リポジトリを実パスと Git の作業ツリー情報で確認する。保存先の名前だけで同一プロジェクトと決めない。Claude はプロジェクト別の索引、Codex は作業場所と適用範囲、Cursor Agent は確認できた記憶領域を使う。会話履歴をメモリとして数えない。
2. 例えば「進捗共有に未確定の担当者を載せない」は、そのチームの報告手順と照合する。複数のツールで使う場合も、まずそのプロジェクトの共有規約を候補とする。月次集計の入力済み範囲や作業再開地点は個別の記録に残す。
3. 各候補について、適用先、元の判断理由、既存の正本、移す内容、移さない情報、確認方法を記録する。チーム共有の変更や個人情報の公開は個別に判断する。移行後の読み込みを確認するまで元の記録を退避しない。

## 失敗の切り分け

例えば「完了時に検証範囲を報告する」は共通指示。「どのセッションから発言を取り出すか」は CLI の実装。「特定モデルで未確認を完了と書く」は再現を調べる候補になる。CLI とモデルを同時に替えた比較から原因を断定しない。同一 CLI でモデルだけを替え、可能なら同一モデルで CLI だけを替える。入力、権限、ツール、規約の読み込みに差があれば記録する。モデル更新時には補足を外して同じ組を再評価する。
