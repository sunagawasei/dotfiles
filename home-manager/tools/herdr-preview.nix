{ pkgs, ... }:
{
  home.packages = [
    (pkgs.buildGoModule {
      pname = "herdr-preview";
      version = "0.1.0";
      src = ../../scripts/cmd/herdr-preview;
      vendorHash = "sha256-9LvAqyHn+yPiX2Tfhq7SsDSaYc6IgDJUa0mgv4IOWkw=";
    })
  ];

  my.skills.herdr-preview = ./herdr-preview;
}
