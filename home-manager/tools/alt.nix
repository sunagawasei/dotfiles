{ pkgs, ... }:
{
  home.packages = [
    (pkgs.buildGoModule {
      pname = "alt";
      version = "0.1.0";
      src = ../../scripts/cmd/alt;
      vendorHash = "sha256-EoLY61nGJvacyS6JKGM2JlN9LTj6tNbSJCEk+g0/JJc=";
    })
  ];
}
