# nix-darwin 設定規約

## 適用コマンド

- 適用は `darwin-apply` を**引数なし**で実行する（引数を渡すと exit 2）。実体は `../home-manager/packages.nix` の `sudo darwin-rebuild switch --flake ~/.config` ラッパー。
- 権限設計: `Bash(sudo:*)` の deny を維持しつつ、`Bash(darwin-apply)` のみ allow。sudoers も引数なしの完全一致のみ `NOPASSWD`。
- パッケージ更新込みの適用は Zsh エイリアス `nupdate`。
- home-manager は darwinModule として統合しているため、単独の `home-manager switch` は使わない。

## パッケージの配置基準

- Nix パッケージ（一般ツール・言語） → `../home-manager/`（詳細は `../home-manager/AGENTS.md`）
- GUI アプリ → `homebrew.nix` の `casks`
- nixpkgs にない CLI → `homebrew.nix` の `brews`

## 注意点

- `nix-darwin` の activation は `env -i` で環境変数を消すため、`homebrew.nix` の `activationScript` オーバーライドで `gh auth token` を動的注入している。この回避策は壊さない。
- `nix.enable = false`: Nix デーモンは nix-darwin と別管理。
- `aarch64-darwin` 固定。
- `darwinConfigurations` の attr 名は hostname（`scutil --get LocalHostName`）で解決されるため一致させる。PC 交換時は `flake.nix` も改名する。

## Karabiner-Elements（尊師スタイル `sonshi`）

- MacBook 内蔵キーボード上に roBa（ZMK・BLE）を載せる運用。`sonshi on`（内蔵無効）/ `off`（有効、profile: `normal`）/ `status` で切り替える。
- 存在しない profile でも `--select-profile` は exit 0 を返すため、`sonshi`（`../home-manager/packages.nix`）は読み戻して検証する。ただし確認するのは profile 名のみで、中身は検査しない。
- `~/.config/karabiner/` は `.gitignore` 対象。profile 構成・`karabiner.json` 全体・安全な書き換え手順・roBa 不能時の復旧経路は `nix-darwin/karabiner-sonshi.md` を参照。
