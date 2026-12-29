# herdr トラブルシューティング

Herdr の表示と動作を切り分ける手順。CLI の使い方は [Herdr スキル](../SKILL.md) を参照する。

## サーバー再起動時に Codex や Cursor の会話が戻らないとき

Herdr 0.8.2 では、`herdr integration status` が `current` でも、ペインに会話 ID が届いていないことがある。`herdr agent list` の `agent_session.value` が復元に使われる ID。

- Codex CLI 0.178.0 (連携 v8) では、`/hooks` でユーザー設定の `SessionStart` にある `herdr-agent-state.sh` を信頼した後、`codex resume` で開いた直後は ID が空だった。最初のメッセージを送ると登録された。
- Cursor Agent (連携 v1) では、起動後、最初のメッセージを送る前に ID が登録された。

検証時に `HERDR_SOCKET_PATH` と `HERDR_CONFIG_PATH` だけを分けると、検証用サーバーも通常環境の保存済みレイアウトを読み込んだ。`XDG_CONFIG_HOME` も一時ディレクトリに分けると、保存先が `$XDG_CONFIG_HOME/herdr/session.json` に切り替わり、再起動前後で両 CLI の ID と会話履歴が一致した。

## ワークスペースの自動命名が止まったとき

1. `herdr workspace list` の `display_number`（画面の番号。`number` は保存順で一致しない）から ID を引き、`herdr workspace get <id>` で `has_custom_name` と `tab_count` を確認する。未命名かつ1タブなら、プロンプト送信時に命名が走る。1タブにペインが複数あっても対象になる。
2. `~/.cache/herdr-title/daemon.log` の `codex retries exhausted` を探し、`actor=` の値を Base64url で復号して `WorkspaceID` を照合する。`exit_status=unavailable` には表示幅を超えた候補も含まれる。該当時刻の Codex の rollout から `cwd` が `~/.cache/herdr-title/work` の実行を探し、生成結果だけを取り出して、[実装の表示幅上限](../../../../claude/hooks/cmd/herdr-title/main.go) と照らし合わせる。
3. フックの再ビルド後は、次のフックイベントで命名デーモンがビルドの変更を検知して切り替わる。macOS では `lsof -a -p <daemon-pid> -d txt` で実行中の `herdr-title` の inode を調べ、`stat -f '%i' ~/.config/claude/hooks/herdr-title` と照合すると、配備したバイナリが動いていることを確認できる。

## claude を別リポジトリに spawn して委譲する（実践知見 2026-07-21）

```bash
PANE=$(herdr workspace create --cwd /path/to/repo --no-focus | python3 -c 'import sys,json; print(json.load(sys.stdin)["result"]["root_pane"]["pane_id"])')
herdr pane run "$PANE" "claude"
sleep 5   # 起動待ち（wait output --match ">" は使えない。下記参照）
herdr pane run "$PANE" 'タスクプロンプト（1行。シングルクォートで囲み、$・バッククォート・シングルクォートを含めない）'
herdr pane send-keys "$PANE" Enter   # 長文はペースト扱いで pane run の Enter では submit されないため必須
```

- **長文プロンプトはペースト扱いになる**: 入力欄に `[Pasted text #1]` と表示されたまま止まり、`pane run` が送る Enter では submit されない。追いで `pane send-keys <pane> Enter` を送る。submit確認は `pane get` の `terminal_title` がタスク内容に変わったこと（既定の「Claude Code」のままなら未送信）
- **Claude Code の入力プロンプトは `>` ではなく `❯`**（fullscreen TUI）。`../SKILL.md`の「spawn a new agent」レシピの `--match ">"` は claude にはマッチせずタイムアウトする。起動・受理の確認は `pane read --source recent` で status line を見るか、`pane get` の `display_agent` / `terminal_title` がタスク内容になったことで行う
- **完了検知は agent_status ポーリングが確実**: `herdr pane get <pane>` の `.result.pane.agent_status` が `working` から `idle` / `blocked` / `done` に変わったら入力待ち。`wait agent-status` は単一 status しか待てないため、複数 status のいずれかを待つ場合は Claude Code の Monitor ツールに 10 秒間隔のポーリングループ（条件成立で exit）を渡して1通知で受ける
- **`idle` は「失敗」ではなく「入力待ち」。status だけで成否を判定しない**（2026-07-29）: `idle` には「作業を終えた」と「agent が自発的に質問して待っている」の両方が含まれる。`blocked` は権限プロンプト表示中を指すので、**確認待ちを `blocked` で拾おうとすると取りこぼす**。監視スクリプトで `idle` を失敗に分類したところ、実際には agent が指示どおり「switch 前に確認をお願いします」と停止していただけだった。`idle`/`done` を受けたら必ず `pane read` で画面を読んでから判断する
- **成否の判定条件は agent の status ではなく客観的な事実に置く**（2026-07-29）: 「パッケージを入れる」なら agent の完了ではなく**バイナリの実在**（`[ -x /etc/profiles/per-user/<user>/bin/<cmd> ]` 等）を条件にする。agent の `done` は自己申告に過ぎず、home-manager の `switch` が未実行なら何も起きていない。加えて `idle`/`done` かつ目的物が無いケースを明示的に拾わないと、その状態が沈黙として見過ごされる
- **claude を spawn する workspace / tab に `--label` を付けない**（2026-07-29ユーザー指示）: label を付けると手動リネーム扱いになり、**root pane 由来の自動命名（= claude のセッションタイトル）が反映されなくなる**。agent が起動すればタイトルは依頼内容（例: `Add buf to home-manager packages.nix`）に変わり、固定文字列より情報量が多い。spawn 前の視点で分かりやすい名前を付けたくなるが、起動後はタイトルに任せる
- herdr socket（`$XDG_CONFIG_HOME/herdr/herdr.sock`）は sandbox の `allowUnixSockets` に登録が必要。`Operation not permitted` が出たら user settings のこの項目を確認

## statusline の codex busy アイコンが出ない（実践知見 2026-07-29）

`~/.config/claude/statusline.sh` は agmsg の run ディレクトリを読んで codex bridge の稼働を検出し、2段目左端に `󰚩` を出す。bridge が実際に動いているのにアイコンが出ない場合、**agmsg 側の形式変更に statusline が追従できていない**可能性が高い。プロデューサ（agmsg スクリプト群）とコンシューマ（statusline.sh）が別リポジトリにあるため、形式変更が伝播しない。

検出は4段のゲートを通る。切り分けは上から順に手で再現する。

1. **meta ファイルの team/type 一致** — `run/codex-bridge.<team>.<name>.meta` を読む
2. **pidfile + `kill -0`** — プロセス生存確認
3. **`ps` で `codex-bridge.js` の実体と識別子の一致**
4. **bridge ログの lifecycle 解析** — `armed` 後に `wakeup` があれば busy

2026-07-29 に壊れていたのは 1 と 3 で、原因は agmsg の形式変更だった。

| ゲート | 旧形式（statusline が期待） | 新形式（agmsg の実際） |
|---|---|---|
| 1. meta | `team=<team>` 行 | **`identities=<team>/<name>`**（`team=` 行は無い） |
| 3. プロセス照合 | `--team <team> --name <name>` 引数 | **`--identity-key <base64(team\tname)>:`** |

`identity-key` は `printf '%s\t%s' "$team" "$name" | base64 | tr -d '\r\n' | tr '+/' '-_'` に終端 `:` を付けた値（`scripts/lib/identity-key.sh` の `agmsg_identity_key`）。修正は両ゲートを**新旧どちらでも通る形**にする（`identities` の `/` 前を team として読む / identity-key と旧引数を OR で照合）。

### ゲート3のargv形式は第3世代になった（2026-08-18 追記）

codex bridge の argv 形式がさらに変わり、ゲート3が現行 bridge を必ず取り落としていた。ゲート1（`identities=`）は変更なしで通る。

| 世代 | argv | 出どころ |
|---|---|---|
| 旧1 | `--team <team> --name <name>` | — |
| 旧2 | `--identity-key <base64(team\tname)>:` | — |
| **現行 codex** | **`--pair <team><TAB><name>`** | `codex-bridge-launcher.sh:352` が組み 480 行で渡す |
| 現行 claude-code | `--team`+`--name`（旧1のまま） | `claude-code/_spawn.sh:1039` |

`--identity-key` は launcher から渡らなくなり、`codex-bridge.js:162` のコメントも「opaque dup-detection marker (spawn-side only)」に変わっている。3世代すべてを OR で照合する形に直した。

- **macOS の `ps` は argv 中の TAB を literal `\011`（4文字）に変換して出す**。`--pair` は team と name を TAB で連結するため、生の TAB だけで照合すると形式に追従しても一致しない。両表記を見る。`od -c` で実測して確認する
- **検証は偽argvプロセスで自己完結できる**: `bash -c 'exec -a "$1" sleep 120' _ "node /x/codex-bridge.js --pair <team><TAB><name>"` でダミーを立て、ダミーteamの meta/pid/log を run/ に置いて `statusline.sh` に JSON を流し込む。busy / idle / 旧形式 / 別teamの4ケースを回せる。稼働中のteamには触らずに済む
- **廃止の痕跡は変更した側のコメントに残る**: `ensure-codex.sh` に「rather than the retired `--team/--name` signature」と明記されていた。消費側が壊れたら、生産側スクリプトの最近のコメントを grep するのが早い
- **sandbox 内では `kill -0` と `ps` が `operation not permitted` で失敗するため、ゲート2・3を自分で検証できない**。statusline 本体は sandbox 外で走るので、ゲート1の修正を確認したら実際の表示で見てもらう
- 反映は `statusLine.refreshInterval`（設定されていれば数秒）で自動的に起こる

### ゲート4のログ行にpidプレフィックスが付くことがある（2026-09-24 追記）

ゲート4（bridge ログの lifecycle 解析、armed/wakeup 行の完全一致・行頭一致）が、一部の bridge のログだけで一致しなくなっていた。原因は agmsg 側（`codex-bridge.js`）の恒久的な仕様変更で、フォーマットの世代交代ではなく**新旧プロセスの混在**が本質。

- agmsg upstream の 2026-08-14 commit（`cbff6f34` 以降）で、`console.error` を全て `[<pid>] ` 付きの1本の関数（`logLine`）に束ねた。streamed なエージェント出力と診断行が同一物理行に混在して破損する不具合（#784）を防ぐための変更で、以後 `armed`/`wakeup` を含む**診断行は必ず** `[<pid>] ` から始まる
- ローカルの実効インストール先（`~/.agents/skills/agmsg/scripts/drivers/types/codex/codex-bridge.js`）は `install.sh --update` を実行するまでこの変更を反映しない（`project_agmsg_delegation_policy` 系の既知パターン）。bridge は長寿命の Node プロセスで、spawn 時に読み込んだコードをファイル更新後も再読み込みしないため、**同じ日でも「いつ install.sh --update が走った後に bridge が spawn されたか」でログ形式が変わる**
- 実測（2026-09-24）: ファイル mtime は 9/24 16:32。同時刻に生存していた2つの bridge のうち、9/23 16:31 spawn（更新前）は 953 行中 prefix 0 件、9/24 17:41 spawn（更新後）は診断行 6 件全てに `[<pid>] ` が付いていた
- 修正: `statusline.sh` のゲート4 awk パーサーに、各行の先頭から `^\[[0-9]+\] ` を剥がしてから armed/wakeup と比較する正規化ステップを追加。プレフィックスの有無どちらでも一致する
- 検証は自己完結パターン（偽argvプロセス + run/ 配下への仮 meta/pid/log 設置）で、prefix なし/ありの2ケースを回して busy アイコンが両方で出ることを確認した。**session_id に使う偽UUIDは `^[0-9a-fA-F-]+$` に厳密に合わせる**（`fake0000-...` は `k` が非16進で gate1 の正規表現に落ちて何も検出されなくなる、実際にこれで1回空振りした）

### statusline を疑う前に bridge の生死を確認する（2026-08-18）

「チームのworkerが動いているのにアイコンが出ない」は、**bridge が実際に死んでいる**ケースがある。formatドリフトを追う前にこれを潰す。

```bash
RUN=~/.agents/skills/agmsg/run
ls "$RUN"/*.meta 2>/dev/null | wc -l          # 0なら生きているbridgeは1本も無い
pgrep -f codex-bridge                          # 空なら同上
sqlite3 -readonly ~/.agents/skills/agmsg/db/messages.db "SELECT * FROM locks;"  # 空ならdispatcherも居ない
tail -5 "$RUN"/team-config-audit.log           # reset.sh/join.sh の実行履歴（誰が何を落としたか）
```

`team-config-audit.log` が犯人特定の一次資料。実例では新セッションの join の3秒前に、**別teamの全roleへ `reset.sh` が連続実行**されていた。`session-start.sh` の orphan headless GC（`session-start.sh:294-350`）が `run/spawn.s-*__*` を全走査し、`agmsg_instance_alive <uuid>` が false の team を `despawn.sh --force` するため。

- **`agmsg_instance_alive` の判定材料は `run/cc-instance.<pid>` のみ**。owner の claude プロセスが生きていてもこのファイルが無ければ「死んだ」と判定され、稼働中のteamが丸ごと畳まれる
- role登録が消えると `codex-bridge-launcher.sh` の poll ループが「2 tick連続で identities が空」を検出して bridge pid を kill し `exit 0` する。**pid/meta ごと消えるので、事後には「最初から起動していなかった」のと区別できない**。判別材料は bridge ログの末尾が `armed` や `started turn` のまま途切れていること
- `proj.<pid>.project` はあるのに `cc-instance.<pid>` が無い、という非対称は `session-start.sh:284-288` の lifecycle lock 取得失敗パス（`exit 0` して publication に到達しない）と符合する。ただし実例ではこの経路と SessionEnd の `cleanup_session_artifacts`（生存確認なしで内容一致だけで削除）のどちらが削ったかは未確定

## claude を一時 spawn して設定・権限挙動を実測検証する（実践知見 2026-07-22）

設定変更（permissions 等）の効果を、使い捨ての claude セッションで前後比較するパターン。

```bash
PANE=$(herdr pane split <自pane> --direction right --no-focus | python3 -c 'import sys,json; print(json.load(sys.stdin)["result"]["pane"]["pane_id"])')
herdr pane run "$PANE" "claude --permission-mode plan"   # plan mode で直接起動できる
i=0; until herdr pane read "$PANE" --source recent --lines 15 | grep -q 'plan mode'; do i=$((i+1)); [ $i -gt 15 ] && break; sleep 1; done
herdr pane run "$PANE" 'テスト指示（1行）' && sleep 2 && herdr pane send-keys "$PANE" Enter
```

- **起動待ちは statusline の文字列 grep**: plan mode 起動なら `plan mode`。`❯` 単体は Try 例文行にもマッチするので注意
- **許可プロンプトは `agent_status=blocked` として検出できる**: permission dialog 表示中の pane は blocked になる。「プロンプトが出るか」の検証はこれで機械判定できる（出ない場合は working→idle/done に直行）
- blocked になった時点で「プロンプトが出る」という検証結果は確定している。**許可プロンプトへの応答（Yes 選択）をエージェントが send-keys で代行しない** — 権限ゲートの迂回にあたるため、続行が必要ならユーザーに判断を仰ぐ。検証だけならそのまま `pane close` してよい
- **status 待ちは2フェーズ**: まず working への遷移（submit確認）、次に working からの離脱（結果）。両方を1つの until/while ループスクリプトにして background Bash で実行すると1通知で受けられる
- 判定は `pane read` で実物を必ず確認する（「Ran 1 shell command」等の実行痕跡）。検証後は `pane close` で片付ける（セッションごと終了）

## codex や claude を初めてのcwdで agent start すると信頼確認で止まる（実践知見 2026-10-23 / 2026-12-27）

- `herdr agent start <name> --kind codex` は、codex が未信頼のフォルダだと「Trust this folder?」の選択画面で止まり、`agent_not_ready`(blocked during startup)を返す。保存される設定なので、選ぶ前にユーザーの了承を取る
- `herdr agent start <name> --kind claude` でも初回フォルダでは `Trust this folder?` で止まる。claude 側は既定カーソルが `No, exit` に合っているため、画面を `agent read` で確認せずに `enter` を送らない。保存される設定のため本人に確認を取る
- 了承後は `herdr pane send-keys <pane> enter` だけを送り、`agent read` で画面が入力欄に変わったことを確かめてから依頼を送る。画面が古いまま見えても**選択肢の番号キーを追送しない**。番号は信頼確認を抜けた後の入力欄に届き、そのまま依頼として送信された(実例: 「1」+Enter が codex への依頼になった)
- codex の入力欄は Vim モードのことがあり、`esc` は実行中の処理を止めず Insert→Normal に切り替わるだけだった。誤送信を止めたいときは esc に頼らず、訂正文を添えた依頼を送り直す

## 別 workspace / tab の端末プレビューで `read -rsn1` が即終了する（実践知見 2026-12-27）

- Herdr の別 workspace / tab で端末モックやプレビュースクリプトを「任意のキーで終了」の `read -rsn1` で待機させると、workspace 切替時のフォーカス制御シーケンス（FocusIn 等）を 1 文字として拾い、見せる前に終了してしまう
- 待機ループは `while IFS= read -rsn1 key; do [ "$key" = "q" ] && break; done` のように終了キーを限定する。Neovim の `:terminal` で開くときは `-c 'startinsert'` を付けないでおくとさらに安全

## working 中の agent へ prompt した直後は `recent-unwrapped` に出ない（実践知見 2026-12-03）

- 相手が `working` のとき、`herdr agent prompt` は `agent_prompted` を返すが、`agent read --source recent-unwrapped` には送った文面がしばらく現れない（`grep` が0件になる）。送信失敗と判断しない
- 着弾の確認は `--source visible`（または `detection`）で読む。入力欄に送った文面が出ていれば届いている

## 操作元と閉じるワークスペースが同じとき

- 自分のペインを閉じると返信と事後確認が途中で止まる。報告と作業の保存を済ませ、対象外のセッションから照合済みの `workspace_id` を指定して閉じる。
- 返信後に閉じる場合は、対象ペインから独立した一回限りの処理に、閉鎖と `herdr workspace list`、`herdr agent list` での確認を任せる。結果は閉鎖対象の外に残し、予約時点の報告には予約済みと記す。
- macOS で `launchctl submit` を使うと、処理の終了後にジョブが再起動することがある。固有のラベルを付け、成功・失敗のどちらでも終了時に `launchctl remove <label>` で解除する。事後に `launchctl list <label>` で登録が消えたことを確認する。

## 隔離したサーバーで API の出力を検証する

稼働中のサーバーを変えずに、新しいバイナリの `workspace list` などを確かめる手順。

1. 別ソケット・別設定にする: `HERDR_SOCKET_PATH`、`HERDR_CONFIG_PATH`、`XDG_CONFIG_HOME` を一時ディレクトリへ向け、`HERDR_ENV`、`HERDR_PANE_ID`、`HERDR_TAB_ID`、`HERDR_WORKSPACE_ID`、`HERDR_BIN_PATH` を unset する。
2. 設定ファイルに `[ui]` の `dot_spaces = true` を書く。daily の並べ替えは `dot_spaces` が有効なときだけ働く。
3. 新バイナリの `herdr server` を起動し、`herdr workspace create --cwd <dir> --label <名> --no-focus` で作る。メタデータは `herdr workspace report-metadata <workspace_id> --source <名> --token daily=12/21` のように、workspace_id を先に書く（後ろに置くと `unknown option` になる）。
4. 検証後は同じ環境変数のまま `herdr server stop` で止める。稼働中のサーバーの確認は、環境変数を設定していない別のシェルで行う（同じシェルだと隔離側のソケットを見て「not running」と出る）。
