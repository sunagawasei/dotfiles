{ config, ... }:

{
  home.file."Library/Application Support/com.sunagawasei.ghostty-ime/config.ghostty".text = ''
    macos-use-ime = false
    auto-update = off
    initial-command = direct:${config.home.profileDirectory}/bin/herdr
  '';
}
