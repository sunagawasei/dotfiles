# Codex の設定管理

Codex CLI の既定の設定ディレクトリは `~/.codex` である（`CODEX_HOME` 未設定時）。本リポジトリの対話シェルでは `home-manager/shell.nix` が `CODEX_HOME=$HOME/.config/codex` を設定するため、通常の作業では `~/.config/codex` が使われる。インストーラーと検証 CLI も `CODEX_HOME` が設定されていればそれを優先し、未設定なら CLI と同じ `~/.codex` を使う。
Claude Code と同様に、実設定はローカルに置き、公開用の設定を Git で管理する。

| ファイル | 用途 |
| --- | --- |
| `AGENTS.md` | Codex のグローバル指示 |
| `config.public.toml` | モデル、承認方式、Vim、キーバインドなどの公開用設定 |
| `hooks.public.json` | Herdr spaces の `$dir` 用ユーザー層フック（`$CODEX_HOME/hooks.json` へマージ） |
| `claude-rules.md` | `../agents/AGENTS.md` への symlink |
| `skills` | `../claude/skills` 全体への symlink（各共有スキルは `agents/skills/` への symlink） |
| `config.toml` | 実際に読み込むローカル設定(Git 管理対象外) |
| `hooks.json` | 実際に読み込むユーザー層フック(Git 管理対象外) |

認証情報、セッション、キャッシュ、プロジェクトの信頼設定、通知コマンド、MCP 接続設定は公開しない。
共有スキルは Claude 側で公開対象にしている原本を追跡する。
Codex が配置する `.system` スキルは Git 管理対象外。

## プロジェクト単位の共有

指示の原本は各プロジェクトの `AGENTS.md`、`CLAUDE.md`、`.claude/CLAUDE.md`、`CLAUDE.local.md`、`.claude/rules/` に置く。
グローバルの `AGENTS.md` で、祖先と作業対象の階層にある原本を読むよう指示している。
`project_doc_fallback_filenames` だけでは、同じ階層に `AGENTS.md` がある場合の `CLAUDE.md` や、Git ルートより上の共通指示は補えない。
ルールの `paths` の判定と追加ファイルの読み込みはエージェントが行う。

スキルは `.agents/skills -> ../.claude/skills` の相対リンクで共有する。
新しいプロジェクトも Codex のタスク開始時に設定する。初回の入力前から候補に出したい場合は、先に次を実行する。

```sh
go -C ~/.config/scripts run ./cmd/share-project-skills /path/to/project
```

既存の `.agents/skills` が実ディレクトリなら、Claude 側の各スキルへのリンクだけを追加する。
同名の別設定や別のディレクトリへのリンクは上書きせず、エラーとして報告する。
原本の更新はそのまま反映される。実ディレクトリへ新しいスキルを追加した場合はコマンドを再実行する。
リンクの削除や既存ファイルの変更は行わない。既存の `.agents/skills` が実ディレクトリなら、Codex 専用スキルも保持する。

```sh
# 配下のプロジェクトをまとめて設定する
go -C ~/.config/scripts run ./cmd/share-project-skills --recursive /path/to/projects
# 変更せずに検査する
go -C ~/.config/scripts run ./cmd/share-project-skills --recursive --check /path/to/projects
```

`settings.json` の権限、hooks、MCP 接続設定、エージェント定義はツールごとに管理する。
この共有は、Claude Code 専用の実行機能を Codex に追加するものではない。

## task-board 開始時フック

`UserPromptSubmit` の `task-board-start`（Claude Code と同一バイナリ）が、task-board スキルの実行が記録に現れるまで毎ターン「作業の依頼なら一覧を表示する」という指示を注入する。`hooks.public.json` の `UserPromptSubmit` の末尾（3 件目）に載せる。

- 位置を変えない。Codex の信頼済みハッシュ（`config.toml` の `[hooks.state]`）は `user_prompt_submit:<位置>:0` で持つため、先頭へ挿入すると既存フックの信頼が外れる。
- 追加直後の `codex exec` では注入されなかった（原因は未確認。信頼承認待ちの可能性が高い）。Codex の対話画面でフックを承認したあと、注入が出るかを確かめる。
- `cd claude/hooks && go build -o . ./cmd/task-board-start` で配備する。

## Herdr spaces タイル（`$dir`）

Claude Code と同じ `herdr-task-label` を、Codex の**ユーザー層**だけに載せる。プロジェクトの `.codex/hooks.json`（agmsg の `SessionStart` / `SessionEnd` など）は変更しない。

| 層 | パス | 本リポジトリでの tile 追記 |
| --- | --- | --- |
| ユーザー | `$CODEX_HOME/hooks.json` | **する**（`SessionStart` と `Stop` に各 1 件、`UserPromptSubmit` に 2 件） |
| プロジェクト | `<repo>/.codex/hooks.json` | **しない** |

`herdr-title --workspace-only` は `UserPromptSubmit` で、名前が未設定でタブが1つの workspace に初回のタイトルを付ける。Herdr の `workspace rename-initial` に対応したサーバーが必要。

`herdr-task-label` は `Stop` で `$dir` を再報告する。`SessionEnd` には載せない（agmsg 用イベントと分離する）。

### 前提

- `features.hooks` が有効であること（`config.toml` の `[features] hooks = true`、または起動時の `--enable hooks`）。
- Herdr が管理するペイン内で Codex を動かすこと。フック子プロセスへ `HERDR_WORKSPACE_ID` が渡るのは親シェルに Herdr が注入した場合のみ。
- `~/.config/claude/hooks/herdr-task-label` が存在し実行可能であること（Claude 用 hook と同一バイナリ）。

```sh
cd claude/hooks && go test ./... && go build -o . ./...
```

### 配備（ユーザー層）

clone 後や `hooks.public.json` を更新したら、ローカルの `$CODEX_HOME/hooks.json` にマージする（既存の user 層エントリと未知フィールドは残す。`herdr-task-label` は既登録時もテンプレートの内容へ更新する）。対話シェルでは `home-manager/shell.nix` の `CODEX_HOME` が有効。未設定のシェルではインストーラーは Codex CLI と同じ `~/.codex` を使う。

```sh
cd ~/.config/scripts
mkdir -p ../codex/bin
go build -o ../codex/bin/nvim-context ./cmd/codex-nvim-context
go run ./cmd/install-codex-hooks
go run ./cmd/verify-codex-hooks
```

初回またはフック定義を変更したあとは、起動時のレビュー画面か対話 TUI の `/hooks` で、ユーザー層の `herdr-task-label`、`herdr-title --workspace-only`、`nvim-context` を確認して信頼する。

`nvim-context` はプロンプト送信時に Herdr のペイン一覧と Codex のセッション ID を照合する。
初回で ID が未登録のときは、環境変数のペイン ID と workspace ID を照合する。
候補が一つなら、作業ペイン ID と task-board の接続確認手順を Codex に渡す。
一覧の選択と接続は Codex が task-board スキルに従って行う。
同じ workspace で Neovim が開いていれば、現在のファイルのパスも文脈に加える。

Neovim から明示的に送る共通キーは、カーソル行や選択行が `<leader>as`、現在のファイルが `<leader>ab`、Oil のファイルが `<leader>at`、レビューコメントが `<leader>ra`。Claude Code、Codex、Cursor Agent のうち複数の種類が使えるときは送信先を選ぶ。Cursor Agent には Herdr 経由で入力欄に貼り付け、Enter は送らない。

### 対話 zsh での起動

`~/.zshrc.local` に次の行を加える。対話 zsh で `codex` を起動すると、フックに Herdr pane の環境が届くように `--no-daemon` が付く。`codex resume` やオプション付きの起動でも同じ。明示的な `--remote`、`remote-control`、`app-server` は指定のまま実行する。

```zsh
[[ -r "$HOME/.config/codex/herdr.zsh" ]] && source "$HOME/.config/codex/herdr.zsh"
```

### 受入（実機・TUI 確認後に本番適用）

1. リポジトリのルートで `go -C scripts test ./cmd/install-codex-hooks ./cmd/verify-codex-hooks -count=1` を実行する。
2. 検証用の `CODEX_HOME` にフックをインストールし、`verify-codex-hooks` が `ok` を返すことを確認する。
3. 新しい Herdr ペインで `codex` を実行してフックを信頼する。初回ターンで spaces タイルの 2 行目に作業ディレクトリ名が出ることを確認する。Herdr の `[ui.sidebar.spaces]` の `rows` には `"$dir"` が必要となる。
4. 対象 workspace の `dir` メタデータをクリアし、同じ Codex セッションの次のターンが終わると表示が戻ることを確認する。

## 初回セットアップ

既存の `config.toml` が無い環境では、公開用設定をコピーする。
既存のローカル設定には上書きしない。

```sh
cd ~/.config/codex
cp -n config.public.toml config.toml
```

必要なプロジェクトの信頼設定やアプリの接続設定は、その環境で追加する。
`config.public.toml` は Codex が直接読み込むファイルではない。

## 自動承認と開発用キャッシュ

既定は `approval_policy = "on-request"`、`approvals_reviewer = "auto_review"`、`sandbox_mode = "workspace-write"`。
設定を保存しても実行中のセッションの権限は自動では変わらないため、`/permissions` で Approve for me を選ぶか、Codex を起動し直す。

Go の通常作業で毎回キャッシュへの書き込みがレビュー対象にならないよう、実設定の `[sandbox_workspace_write].writable_roots` に、そのマシンの `~/Library/Caches/go-build`、`~/Library/Caches/golangci-lint`、`~/go` を絶対パスで登録する。
これらの個人パスは公開用設定へ出力しない。
`.git` などの保護対象や Computer Use のアプリ承認は別の制約に従う。

## 設定変更時

`config.toml` を編集したら、公開用設定を再生成する。

```sh
cd ~/.config/scripts
go run ./cmd/publish-codex-settings
```

出力対象はコードで指定したキーだけで、新しい MCP や環境変数の設定は自動的には公開されない。
生成結果に個人パスなどが残る場合は、出力を更新せずエラーになる。
