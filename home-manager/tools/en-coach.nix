{ pkgs, ... }:
{
  home.packages = [
    (pkgs.buildGoModule {
      pname = "en-coach";
      version = "0.1.0";
      src = ../../scripts/cmd/en-coach;
      vendorHash = "sha256-EoLY61nGJvacyS6JKGM2JlN9LTj6tNbSJCEk+g0/JJc=";
    })
  ];
}
