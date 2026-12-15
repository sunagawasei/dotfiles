{ pkgs, ... }:
let
  python = pkgs.python3.withPackages (ps: [ ps.fonttools ]);
  dot = pkgs.runCommand "herdr-dot-1" { } ''
    mkdir -p "$out/share/fonts/truetype"
    ${python}/bin/python ${./herdr-dot.py} "$out/share/fonts/truetype/HerdrDot.ttf"
  '';
in
{
  fonts.packages = [ dot ];
}
