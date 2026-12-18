{ config, pkgs, rift, ... }:
let
  user = config.home.username;
  # レイアウトを切り替えた後に枠の幅を再設定する。しないと、ゆっくり切り替えたとき枠が前のレイアウトの幅で残る
  # borders が未起動のまま引数だけ渡すと、設定のない別インスタンスが起動して launchd 側を塞ぐため、稼働中のときだけ送る
  setLayout = mode: "${rift}/bin/rift-cli execute workspace set-layout ${mode}; sleep 0.5; /usr/bin/pgrep -x borders >/dev/null && ${pkgs.jankyborders}/bin/borders width=6.0";
in
{
  home.packages = [ rift ];

  # 全操作を Ctrl+Option+キーにする(roBa は左下段の LCTRL と LALT で押せる)。wezterm/herdr/nvim/Claude Code はどれも使わない組み合わせ。
  # 名前が hyper なのは [modifier_combinations] の定義名で、Cmd は含まない。
  # roBa は数字キーが NUM レイヤーにあるので、ワークスペースは右手の文字キー(U/I/O/P)に割り当てる。
  # [keys] は標準のキー割り当てを丸ごと置き換える。0.5.5 は [settings] が無いと起動時に panic する
  xdg.configFile."rift/config.toml".text = ''
    [settings]
    default_disable = false
    # 既定の true だとマウスを載せただけで別の窓へフォーカスが移る
    focus_follows_mouse = false

    [settings.ui.menu_bar]
    enabled = true

    [settings.ui.mission_control]
    enabled = true

    # 新規ワークスペースの既定レイアウト(Ctrl+Alt+R の scrolling と同じ)
    [settings.layout]
    mode = "scrolling"

    # 窓の外側にフォーカス枠が描かれても壁紙が見えるようにする
    [settings.layout.gaps.outer]
    top = 16
    left = 16
    bottom = 16
    right = 16

    [settings.layout.gaps.inner]
    horizontal = 16
    vertical = 16

    # 既定の true だと traditional から scrolling へ切り替えても各窓の幅を保ち、見た目が変わらない
    [settings.layout.scrolling]
    preserve_window_sizes = false
    # 列幅の既定0.7を、上限(max_column_width_ratio の既定0.9)まで広げる
    column_width_ratio = 0.9
    # 既定の niri は alignment を無視して列を左に寄せるため、窓1個でも左寄せになる
    focus_navigation_style = "anchored"
    alignment = "center"

    [[virtual_workspaces.workspace_rules]]
    workspace = "Development"
    layout = "traditional"

    [modifier_combinations]
    hyper = "Ctrl + Alt"
    hyper_shift = "Ctrl + Alt + Shift"

    # Main=既定 / Development=Ghostty IME / Communication=Slack / Utilities=設定・VPN・ツール類
    [[virtual_workspaces.app_rules]]
    app_id = "com.google.Chrome"
    workspace = "Main"

    [[virtual_workspaces.app_rules]]
    app_id = "com.apple.Safari"
    workspace = "Main"

    [[virtual_workspaces.app_rules]]
    app_id = "notion.id"
    workspace = "Main"

    [[virtual_workspaces.app_rules]]
    app_id = "com.linear"
    workspace = "Main"

    [[virtual_workspaces.app_rules]]
    app_id = "com.anthropic.claudefordesktop"
    workspace = "Main"

    [[virtual_workspaces.app_rules]]
    app_id = "com.sunagawasei.ghostty-ime"
    workspace = "Development"

    [[virtual_workspaces.app_rules]]
    app_id = "com.tinyspeck.slackmacgap"
    workspace = "Communication"

    [[virtual_workspaces.app_rules]]
    app_id = "com.apple.systempreferences"
    workspace = "Utilities"

    [[virtual_workspaces.app_rules]]
    app_id = "cc.ffitch.shottr"
    workspace = "Utilities"

    [[virtual_workspaces.app_rules]]
    app_id = "org.keepassxc.keepassxc"
    workspace = "Utilities"

    [[virtual_workspaces.app_rules]]
    app_id = "com.apple.ActivityMonitor"
    workspace = "Utilities"

    [[virtual_workspaces.app_rules]]
    app_id = "com.microsoft.rdc.macos"
    workspace = "Utilities"

    [[virtual_workspaces.app_rules]]
    app_id = "org.pqrs.Karabiner-EventViewer"
    workspace = "Utilities"

    [[virtual_workspaces.app_rules]]
    app_id = "org.pqrs.Karabiner-Elements.Settings"
    workspace = "Utilities"

    [[virtual_workspaces.app_rules]]
    app_id = "com.cloudflare.1dot1dot1dot1.macos"
    workspace = "Utilities"

    [[virtual_workspaces.app_rules]]
    app_id = "com.apple.AppStore"
    workspace = "Utilities"

    [[virtual_workspaces.app_rules]]
    app_id = "com.cisco.secureclient.gui"
    workspace = "Utilities"

    [[virtual_workspaces.app_rules]]
    app_id = "com.fortinet.FortiClient"
    workspace = "Utilities"

    [[virtual_workspaces.app_rules]]
    app_id = "com.openai.codex"
    workspace = "Main"

    [[virtual_workspaces.app_rules]]
    app_id = "com.amazon.Lassen"
    workspace = "Main"

    [[virtual_workspaces.app_rules]]
    app_id = "com.apple.iBooksX"
    workspace = "Main"

    # Prompt Line は全面に出すオーバーレイなので、Rift の配置対象から外す
    [[virtual_workspaces.app_rules]]
    app_id = "com.sunagawasei.prompt-line"
    manage = false

    # 未登録のアプリは WezTerm や Slack のワークスペースに混ざらないよう Main に送る
    [[virtual_workspaces.app_rules]]
    title_regex = ".*"
    workspace = "Main"

    [keys]
    "hyper + H" = { move_focus = "left" }
    "hyper + J" = { move_focus = "down" }
    "hyper + K" = { move_focus = "up" }
    "hyper + L" = { move_focus = "right" }

    "hyper_shift + H" = { move_node = "left" }
    "hyper_shift + J" = { move_node = "down" }
    "hyper_shift + K" = { move_node = "up" }
    "hyper_shift + L" = { move_node = "right" }

    "hyper + U" = { switch_to_workspace = 0 }
    "hyper + I" = { switch_to_workspace = 1 }
    "hyper + O" = { switch_to_workspace = 2 }
    # WARP は Utilities に置く設定なので、切り替えてから前面化する
    "hyper + P" = { exec = ["/bin/sh", "-c", "${rift}/bin/rift-cli execute workspace switch 3; /usr/bin/open -b com.cloudflare.1dot1dot1dot1.macos"] }
    "hyper + N" = "switch_to_last_workspace"

    "hyper_shift + U" = { move_window_to_workspace = 0 }
    "hyper_shift + P" = { move_window_to_workspace = 3 }

    "hyper + Period" = "next_window"
    "hyper_shift + Period" = "prev_window"

    "hyper + Y" = "show_mission_control_all"

    "hyper + M" = "toggle_fullscreen"
    "hyper + Space" = "toggle_window_floating"
    "hyper + T" = { exec = ["/bin/sh", "-c", "${setLayout "traditional"}"] }
    "hyper + S" = { exec = ["/bin/sh", "-c", "${setLayout "stack"}"] }
    "hyper + R" = { exec = ["/bin/sh", "-c", "${setLayout "scrolling"}"] }

    "hyper + Comma" = "toggle_stack"
    "hyper + Slash" = "toggle_orientation"
    # = は roBa の NUM レイヤーにありレイヤーキーを含め4キーになるので、ベースレイヤーの F/G に置く
    "hyper + G" = "resize_window_grow"
    "hyper + F" = "resize_window_shrink"
  '';

  # `rift service install` が書く plist と同じ内容。Nice=-20 は root でないと効かないので除く。
  # 二重登録になるので `rift service install` は実行しない
  launchd.agents.rift = {
    enable = true;
    config = {
      Label = "git.acsandmann.rift";
      ProgramArguments = [ "${rift}/bin/rift" ];
      EnvironmentVariables = {
        PATH = "${config.home.profileDirectory}/bin:/run/current-system/sw/bin:/usr/bin:/bin";
        RUST_LOG = "error,warn,info";
      };
      RunAtLoad = true;
      KeepAlive = {
        SuccessfulExit = false;
        Crashed = true;
      };
      StandardOutPath = "/tmp/rift_${user}.out.log";
      StandardErrorPath = "/tmp/rift_${user}.err.log";
      ProcessType = "Interactive";
      LimitLoadToSessionType = "Aqua";
    };
  };

  # Rift は Chrome の起動通知を受け取れず、起動直後の窓をクリックされるまで管理しない。
  # 新しい Chrome を検知して前面に出す。バイナリは scripts/cmd/rift-chrome-nudge を ~/.local/bin へビルドして置く
  launchd.agents.rift-chrome-nudge = {
    enable = true;
    config = {
      Label = "com.sunagawasei.rift-chrome-nudge";
      ProgramArguments = [
        "${config.home.homeDirectory}/.local/bin/rift-chrome-nudge"
        "-rift-cli"
        "${rift}/bin/rift-cli"
      ];
      EnvironmentVariables.PATH = "/usr/bin:/bin";
      RunAtLoad = true;
      KeepAlive = true;
      StandardErrorPath = "/tmp/rift-chrome-nudge_${user}.err.log";
      LimitLoadToSessionType = "Aqua";
    };
  };
}
