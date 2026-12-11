# nix-darwin 設定規約

## 適用コマンド

フレークルート（`~/.config`）で引数なしの `darwin-apply` を実行する。

```bash
darwin-apply
```

- `darwin-apply`（`../home-manager/packages.nix`）は `sudo darwin-rebuild switch --flake ~/.config` のラッパー。flake attr を省略し、hostname（`scutil --get LocalHostName`）で解決する。
- `Bash(sudo:*)` の deny を維持したまま Claude からも実行できるよう、`sudo` を含まないコマンド名で `Bash(darwin-apply)` のみ allow し、sudoers 側も引数なしの完全一致のみ `NOPASSWD` を許可している（引数を渡すと exit 2）。
- パッケージ更新込みの適用は Zsh エイリアス `nupdate`（`nix flake update` + `darwin-apply`）。
- home-manager は nix-darwin の darwinModule として統合しているため、単独の `home-manager switch` は使わない。

## パッケージの配置基準

- Nix パッケージ（一般ツール・言語） → `../home-manager/` 配下（詳細は `../home-manager/CLAUDE.md`）
- Homebrew cask（GUI アプリ） → `homebrew.nix` の `casks`
- Homebrew brew（nixpkgs にない CLI） → `homebrew.nix` の `brews`

## 注意点

- **Homebrew GitHub トークン**: `nix-darwin` の activation は `env -i` で環境変数を消去するため、`homebrew.nix` の `activationScript` オーバーライドで `gh auth token` を動的注入している（この回避策は壊さない）。
- **`nix.enable = false`**: Nix デーモン管理は nix-darwin に委ねず別管理。
- **アーキテクチャ**: `aarch64-darwin`（Apple Silicon）固定。
- **`darwinConfigurations` の attr 名**: hostname と一致させる。PC 交換時は `flake.nix` も改名する。

## Karabiner-Elements（尊師スタイル `sonshi`）

MacBook 内蔵キーボード上に roBa（ZMK・BLE）を載せる運用で、内蔵キーを無効化する `sonshi` / `normal` の 2 プロファイルを切り替える。

```bash
sonshi on      # 内蔵キーボードを無効化（profile: sonshi）
sonshi off     # 内蔵キーボードを有効化（profile: normal）
sonshi status  # 選択中の profile を表示（引数なしも同じ）
```

- `sonshi`（`../home-manager/packages.nix`）は `--select-profile` 後に `--show-current-profile-name` で読み戻して検証する（存在しない profile 指定でも `--select-profile` が exit 0 を返すため）。ただし profile 名のみ確認し、中身は検査しない。
- `~/.config/karabiner/` は `.gitignore` 対象。profile 構成・`karabiner.json` の全体・安全な書き換え手順・roBa 不能時の復旧経路は `nix-darwin/karabiner-sonshi.md` を参照する。
