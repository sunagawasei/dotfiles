{ pkgs, ... }:
let
  python = pkgs.python3.withPackages (ps: [ ps.fonttools ]);
  dot = pkgs.runCommand "herdr-dot-1" { } ''
    mkdir -p "$out/share/fonts/truetype"
    ${python}/bin/python ${./herdr-dot.py} "$out/share/fonts/truetype/HerdrDot.ttf"
  '';
  # fetchzip は最上位の geist-font/ を取り除く。
  geist = pkgs.fetchzip {
    url = "https://github.com/vercel/geist-font/releases/download/v1.10.0/geist-font-v1.10.0.zip";
    hash = "sha256-0v/f+pXZr8KnNhTXC7xqGiTBS1DLT2wV8VeUf92Ib24=";
  };
  pixel = pkgs.runCommand "herdr-pixel-1" { } ''
    mkdir -p "$out/share/fonts/truetype"
    ${python}/bin/python ${./herdr-pixel.py} \
      ${geist}/GeistPixel/ttf/GeistPixel-Square.ttf \
      "$out/share/fonts/truetype/HerdrPixel.ttf"
  '';
in
{
  fonts.packages = [
    dot
    pixel
  ];
}
