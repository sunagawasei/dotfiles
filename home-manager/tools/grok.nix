{ pkgs, ... }:
let
  # 既存の agent を維持し、公式 npm 配布物から grok だけを導入する。
  grok = pkgs.stdenvNoCC.mkDerivation rec {
    pname = "grok-build";
    version = "1.0.112";

    src = pkgs.fetchurl {
      url = "https://registry.npmjs.org/@xai-official/grok-darwin-arm64/-/grok-darwin-arm64-${version}.tgz";
      hash = "sha512-puiw+zmtQmxPM22Rs/plpa+XsjnXaI3jOx78nn0YIl4TtrREpr83IyvsuKJ3YC6wnB3QkqTT42Z6X+W3LMTZTQ==";
    };

    nativeBuildInputs = [ pkgs.brotli ];
    dontBuild = true;
    dontStrip = true;
    installPhase = ''
      runHook preInstall
      brotli -d bin/grok.br -o grok
      install -Dm755 grok "$out/bin/grok"
      install -Dm644 THIRD_PARTY_NOTICES.md "$out/share/doc/grok/THIRD_PARTY_NOTICES.md"
      runHook postInstall
    '';

    meta = {
      mainProgram = "grok";
      platforms = [ "aarch64-darwin" ];
    };
  };
in
{
  home.packages = [ grok ];
}
