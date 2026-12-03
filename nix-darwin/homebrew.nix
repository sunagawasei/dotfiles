{
  nix-homebrew,
  lib,
  pkgs,
  config,
  ...
}:
let
  cfg = config.homebrew;
in
{
  nix-homebrew = {
    enable = true;
    user = "s23159";
    enableRosetta = false;
    autoMigrate = true;
  };

  homebrew = {
    enable = true;

    onActivation = {
      autoUpdate = true;
      # 自動 upgrade は無効。upstream cask のバージョン巻き戻り (例: font-geist 1.8.0→1.7.2)
      # で `brew bundle` の upgrade が失敗し activation 全体が中断するのを防ぐ。
      # パッケージ更新が必要なときは手動で `brew upgrade` する。
      upgrade = false;
      # Homebrew 7.0 で `brew bundle --cleanup` は無効化され、渡すと activation 全体が
      # 中断する。nix-darwin の cleanup はそのフラグを渡すので "none" にし、
      # 同等の掃除は --force-cleanup 側に任せる。
      cleanup = "none";
      extraFlags = [ "--force-cleanup" ];
    };

    # private tap は extraConfig 側で `trusted: true` 付きで宣言する。
    # --force-cleanup が trust store を Brewfile の宣言だけで全置換するため、
    # ここに書くと untrusted 扱いになり brew bundle が formula 読込を拒否する。
    taps = [ ];

    brews = [
      # カスタム tap
      "cycloud-cli" # cycloud-io/tap
      "perman-aws-vault" # perman/tap
      # nixpkgs で問題があるもの
      "aws-cdk" # nodePackages 版が不安定
      # nixpkgs から削除済み。cask copilot-cli (GitHub) が bin/copilot を使うため link しない
      {
        name = "copilot";
        link = false;
      }
      "mysql-client" # nixpkgs にスタンドアロン版なし
      "datadog-labs/pack/pup" # Datadog CLI
      "oauth2l" # macOS 認証統合
      "oxfmt" # brew 版が大幅に新しい (0.41 vs 0.27)
      "zsh" # /etc/shells 統合が必要なシステムシェル
    ];

    casks = [
      # ユーティリティ
      "azookey"
      "homerow"
      # Pkg 型 cask。未インストールだと activation の非対話 brew bundle が sudo で止まるため、
      # 先に brew install --cask karabiner-elements を対話実行する。
      # 設定本体は gitignore 対象なので、手動設定の内容は CLAUDE.md に記録する。
      "karabiner-elements"
      # アプリケーション
      "chatgpt"
      "claude"
      "claude-code@latest"
      "codex"
      "copilot-cli"
      "linear"
      "microsoft-remote-desktop"
      "notion"
      "raycast"
      # ターミナル
      "wezterm@nightly"
      # フォント
      "font-geist"
      "font-geist-mono"
      "font-geist-mono-nerd-font"
      "font-hackgen-nerd"
      "font-ibm-plex"
      "font-plemol-jp-nf"
      "font-udev-gothic"
    ];

    # nix-darwin の taps オプションに trusted 属性が無いため Brewfile へ直接書く。
    # Brewfile が trust の唯一のソース: 手動 brew trust は次回 switch で消える。
    extraConfig = ''
      tap "cycloud-io/tap", trusted: true
      tap "datadog-labs/pack", trusted: true
      tap "perman/tap", trusted: true
    '';
  };

  # nix-darwin の activation は #!/usr/bin/env -i bash で全環境変数をワイプするため
  # HOMEBREW_GITHUB_API_TOKEN を外部から渡せない。
  # gh auth token で動的に取得して env コマンドに注入する。
  # 同様に XDG_CONFIG_HOME も env -i で消えるため、Homebrew 6.x の tap-trust 検証が
  # ~/.config/homebrew/trust.json (`brew trust` の書込先) を見失い untrusted tap を拒否する。
  # env に明示注入して activation の brew に読ませる。
  # 上書き元: nix-darwin modules/homebrew.nix lines 941-955
  # 注意: nix-darwin バージョンアップ時はアップストリームの変更を確認してこのスクリプトを更新すること
  system.activationScripts.homebrew.text = lib.mkForce ''
    echo >&2 "Homebrew bundle..."
    if [ -f "${cfg.prefix}/bin/brew" ]; then
      _BREW_TOKEN=""
      _GH_BIN=""
      for _p in "${cfg.prefix}/bin/gh" "/Users/${cfg.user}/.nix-profile/bin/gh" "/run/current-system/sw/bin/gh" "/etc/profiles/per-user/${cfg.user}/bin/gh"; do
        [ -x "$_p" ] && { _GH_BIN="$_p"; break; }
      done
      if [ -n "$_GH_BIN" ]; then
        _UID=$(id -u ${lib.escapeShellArg cfg.user} 2>/dev/null)
        if [ -n "$_UID" ]; then
          # launchctl asuser でユーザーセッション（キーチェーン含む）のコンテキストで gh を実行
          _BREW_TOKEN=$(launchctl asuser "$_UID" /usr/bin/sudo -u ${lib.escapeShellArg cfg.user} -H "$_GH_BIN" auth token 2>/dev/null)
        fi
      fi
      _TOKEN_ENV=()
      if [ -n "$_BREW_TOKEN" ]; then
        _TOKEN_ENV=("HOMEBREW_GITHUB_API_TOKEN=$_BREW_TOKEN")
      fi
      PATH="${cfg.prefix}/bin:${lib.makeBinPath [ pkgs.mas ]}:$PATH" \
      sudo \
        --preserve-env=PATH \
        --user=${lib.escapeShellArg cfg.user} \
        --set-home \
        env \
        XDG_CONFIG_HOME="/Users/${cfg.user}/.config" \
        "''${_TOKEN_ENV[@]}" \
        ${cfg.onActivation.brewBundleCmd}
    else
      echo -e "\e[1;31merror: Homebrew is not installed, skipping...\e[0m" >&2
    fi
  '';
}
