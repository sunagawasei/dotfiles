{ pkgs, ... }:
let
  borders = pkgs.jankyborders;
in
{
  home.packages = [ borders ];

  # レイアウト切り替え時に rift.nix の setLayout で同じ太さを再設定する。
  # active_color は colors/ghost-visor.toml の [semantic] keyword (#C69BF6)。非フォーカスは透明
  # order=above だと枠のウィンドウが窓の上に重なり、Shottr のウィンドウ撮影が窓でなく枠を選んで枠線しか撮れない
  launchd.agents.jankyborders = {
    enable = true;
    config = {
      Label = "git.felixkratz.jankyborders";
      ProgramArguments = [
        "${borders}/bin/borders"
        "style=round"
        "order=below"
        "width=6.0"
        "hidpi=on"
        "active_color=0xffC69BF6"
        "inactive_color=0x00000000"
      ];
      RunAtLoad = true;
      KeepAlive = true;
      ProcessType = "Interactive";
      LimitLoadToSessionType = "Aqua";
    };
  };
}
