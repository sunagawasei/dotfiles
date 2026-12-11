# home-manager 設定規約

## モジュールの非自明な事情

- `git.nix`: `programs.delta` は lazygit の pager 専用（`enableGitIntegration = false`）。git 本体の差分は `diff.tool` / `difftool.hunk` に回す。
- `tools/hunk.nix`: パッケージ本体は flake input `hunk` の `homeManagerModules.default` を `nix-darwin/home_manager.nix` で import して提供する（`home.packages` へ直接足さない）。`enableGitIntegration = true` で `core.pager` が hunk になり、`enableClaudeIntegration = true` で `~/.claude/skills/hunk-review` が自動リンクされる。
- `tools/claude-recall.nix`: パッケージは flake input `babarot`（`babarot/nur-packages`）から `extraSpecialArgs` 経由で受け取り、`~/.claude/skills/claude-recall` へリンクして `claude-recall@skills-dir` として読み込む。更新は `nix flake update babarot`。
- `zsh.nix`: 最大モジュール。初期化順序を `lib.mkMerge` / `lib.mkOrder` で制御している。

## パッケージの配置基準

- 設定（エイリアス・環境変数・スキル）を伴うツール、または AI が頻用する CLI → `tools/<name>.nix`（置くだけで `home.nix` が自動読込。`my.human` / `my.ai` / `my.env` / `my.skills` は `my.nix` で定義）
- 設定を伴わない一般ツール → `packages.nix`
- 開発言語・ランタイム → `dev.nix`
- クラウド・インフラ → `cloud.nix`

## 注意点

- **fzf の Zsh 統合**: `fzf.nix` で `enableZshIntegration = false` とし、`zsh.nix` の Zinit（`fzf-tab`）側で管理する。
- **AI シェルの分離**: `.zshenv` の `is_human`（TTY かつ AI 環境変数なし）が偽なら、`.zshrc` 冒頭の `is_human || return 0` で抜ける。AI 向け設定（`EDITOR=true` 等）は `.zshenv` の `! is_human` 分岐に書く。
- **カラーテーマ**: `colors/ghost-visor.toml` を正本とし、`ls` は eza の `theme.yml`、Zsh 補完リストは export しないローカル変数で配色する。`LS_COLORS` は eza で `theme.yml` より優先されるため、Zsh 初期化時に明示的に `unset` する。
