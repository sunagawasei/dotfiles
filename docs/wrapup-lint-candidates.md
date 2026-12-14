# 規約の lint 化候補

dotfiles の `5c9b561` で追跡されている `CLAUDE.md` 6 件、`claude/rules/` と `.claude/rules/` の 7 件、両方の `skills/` にある `SKILL.md` 28 件が棚卸しの範囲。
各欄の既存検証と追加案は、リポジトリ内の実装と設定を照合して記載した。

優先度は、見逃したときの影響、発生する機会、導入コストで決めた。
`high` は次の着手候補、`medium` は通常の着手候補、`low` は後回しにできる候補を示す。

| 優先度 | 規約の出典 | 機械判定できる条件 | 既存の検証と追加案 |
| --- | --- | --- | --- |
| high | パレットの派生ファイルを生成して整合させる。[プロジェクト規約](../CLAUDE.md)、[色の規約](../.claude/rules/color-system.md)、[色の検証手順](../.claude/skills/color-validation/SKILL.md) | `colors/ghost-visor.toml` から再生成した内容が生成対象と一致し、色の参照元も生成済みの一覧と一致する。色の判定では強制対象のコントラストや未知の HEX を検出する。 | [生成確認](../scripts/cmd/generate-colors/main.go)と[参照一覧の生成確認](../scripts/cmd/generate-color-inventory/main.go)の `--check`、[色の検証](../scripts/cmd/verify-colors/main.go)、[CVD の検証](../scripts/cmd/verify-cvd-pairs/main.go)を変更時に呼ぶ入口を整える。`verify-colors` の report-only 項目の評価は手順に残す。 |
| high | Neovim のプラグイン一覧、lockfile、モジュールをそろえる。[Neovim 規約](../nvim/CLAUDE.md)、[追加時の作法](../.claude/rules/neovim.md) | 宣言したプラグイン名と URL が [lockfile](../nvim/nvim-pack-lock.json) の名前と `src` に対応し、読み込み一覧のモジュールが実在する。 | [pack.lua](../nvim/lua/config/pack.lua) は起動時に一覧と lockfile を照合する。その判定を、プラグインの導入や更新を伴わない検証からも呼べるようにし、モジュールの存在確認を追加する。 |
| high | グローバルスキルを Git で追跡できるようにする。[エージェント定義の構造規約](../claude/rules/claude-structure.md) | `claude/skills/<name>/SKILL.md` が実在し、[.gitignore](../.gitignore) で追跡を許可される。allowlist に残ったスキル名も実在する。 | `git check-ignore --no-index` と Git の追跡一覧を使い、存在するスキルと allowlist を照合する検査を追加する。[share-project-skills](../scripts/cmd/share-project-skills/main.go) の `--check` は `.claude/skills/` の共有リンクを対象とする。 |
| medium | 公開用の Claude Code と Codex の設定を再生成する。[プロジェクト規約](../CLAUDE.md)、[Codex の規約](../codex/AGENTS.md) | ローカルの入力がある環境で、公開化した結果が追跡済みの公開設定と一致する。 | [Claude Code 用](../scripts/cmd/publish-claude-settings/main.go)と[Codex 用](../scripts/cmd/publish-codex-settings/main.go)の CLI は入力と出力を指定できる。一時ファイルへの生成結果と公開設定の一致を、内容を表示せず判定する検査を足す。 |
| medium | 必須の Claude Code フックを登録し、ビルドする。[エージェント定義の構造規約](../claude/rules/claude-structure.md)、[設定変更手順](../.claude/skills/config-change/SKILL.md) | `bounded-background`、`add_newline`、`herdr-notify` のイベント、matcher、コマンドを照合する。この 3 件と `bg-deadline` のバイナリが実行可能でソースより新しいことを確認する。 | [verify-claude-hooks](../scripts/cmd/verify-claude-hooks/main.go) が判定済み。ローカルの設定とビルド済みバイナリがそろう検証手順から呼ぶ。更新時刻の比較で確認できる範囲までを移す。 |
| medium | WezTerm が Herdr の予約キーを奪わないようにする。[WezTerm の規約](../.claude/rules/wezterm-keybinds.md) | [WezTerm のキー定義](../wezterm/keybinds.lua) と [Herdr の `keys.*`](../herdr/config.toml) のリテラルからキーと修飾キーを正規化し、`Ctrl+Shift+Y` などの予約キーを WezTerm が消費する割り当てを検出する。 | Lua と TOML を照合する検査を追加する。ペインにキーを渡すコールバックや prefix 付きの割り当ては個別に扱い、実際のタブ作成やフォーカスは隔離セッションで確かめる。 |
| medium | Homebrew 7 用の cleanup 設定を保つ。[プロジェクト規約](../CLAUDE.md) | [homebrew.nix](../nix-darwin/homebrew.nix) の評価結果で `homebrew.onActivation.cleanup` が `none` になり、`extraFlags` に `--force-cleanup` があり `--cleanup` が含まれない。 | `darwin-rebuild build` で構成を事前評価できる。値を検査する Nix の assertion を足す。activation 時の挙動は配備手順で確かめる。 |
| medium | メモリ索引と参照の整合性を保つ。[wrapup の適用手順](../claude/skills/wrapup/SKILL.md)、[claude-audit の検証手順](../claude/skills/claude-audit/SKILL.md) | 索引漏れや参照先のない索引行、索引重複を検出する。退避前後で未解決リンクの `(参照元, 参照名)` の組が増えていないことを確認する。 | [memcheck](../scripts/cmd/memcheck/main.go) の `check` は索引を、`pairs` は未解決の組を列挙する。退避前後の比較と検査不能時の分岐を共通の検証手順にまとめられる。 |
| medium | Herdr のビルドと稼働プロセスまで反映を確認する。[プロジェクト規約](../CLAUDE.md)、[Herdr の配備手順](../claude/skills/herdr-deploy/SKILL.md) | 開発ツリー、パッチ列、ビルド済みシステム、稼働プロセスを順に照合する。 | [verify-herdr-deploy](../scripts/cmd/verify-herdr-deploy/main.go) が段階ごとに判定済み。開発ツリーと実機のそろった配備手順で呼び、再起動の判断は人が行う。 |
| low | スキルの frontmatter に `name` と `description` を置く。[エージェント定義の構造規約](../claude/rules/claude-structure.md) | `SKILL.md` 冒頭の YAML を解析でき、必須の 2 項目が空でない文字列になっている。 | 専用検査を追加する。[Markdown lint の導入設定](../home-manager/packages.nix)にある `markdownlint-cli` は Markdown の書式検査に使える。 |
| low | Go のテスト関数名とファイル名をそろえる。[Go 規約](../claude/rules/golang.md) | `Test` で始まり `*testing.T` を受ける、または `Benchmark` で始まり `*testing.B` を受けるトップレベル関数を対象に、`*_test.go` の外に置かれた定義を検出する。 | `go test` は発見したテストの形式を検査する。通常の `.go` ファイルに置かれた候補を拾うには、dotfiles のモジュールを対象にした Go analyzer を追加する。[Neovim の Go lint 設定](../nvim/lua/plugins/lint.lua) |

グローバル規約を移す場合は、検証を利用できるリポジトリの範囲を確認する。
採否の判断、運用上の理由、稼働環境でしか観測できない挙動は、引き続き規約や手順に記す。
候補の実装と重複文言の整理は、候補ごとの後続作業とする。
