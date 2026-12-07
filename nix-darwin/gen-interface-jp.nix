{ pkgs, ... }:
let
  genInterfaceJP = pkgs.stdenvNoCC.mkDerivation (finalAttrs: {
    pname = "gen-interface-jp";
    version = "0.8.1";

    src = pkgs.fetchurl {
      url = "https://github.com/yamatoiizuka/gen-interface-jp/releases/download/v${finalAttrs.version}/GenInterfaceJP-${finalAttrs.version}.zip";
      hash = "sha256-u1xg2kw/nNqd08tQHy2k6oKhidWQj916qH8+gIq7uuQ=";
    };
    nativeBuildInputs = [ pkgs.unzip ];
    installPhase = ''
      runHook preInstall
      install -Dm644 "Gen Interface JP/"*.ttf -t "$out/share/fonts/truetype"
      install -Dm644 OFL.txt "$out/share/licenses/gen-interface-jp/OFL.txt"
      runHook postInstall
    '';
  });

  # Safari の Web ページからローカルフォントを参照できないため、CSS に埋め込む。
  safariStyles = pkgs.runCommand "gen-interface-jp-safari" { nativeBuildInputs = [ pkgs.woff2 ]; } ''
    embed_font() {
      cp "${genInterfaceJP}/share/fonts/truetype/GenInterfaceJP-$1.ttf" "$1.ttf"
      woff2_compress "$1.ttf" >&2
      printf '@font-face { font-family: "Gen Interface JP User"; font-weight: %s; src: url("data:font/woff2;base64,' "$2"
      base64 -w 0 "$1.woff2"
      printf '") format("woff2"); }\n'
    }

    mkdir -p "$out"
    {
      embed_font Regular 400
      embed_font Bold 700
      cat <<'CSS'
    :where(body, p, h1, h2, h3, h4, h5, h6, li, dt, dd, blockquote, figcaption, td, th),
    [data-testid="tweetText"],
    [data-testid="tweetText"] :is(span, a) {
      font-family: "Gen Interface JP User", sans-serif !important;
    }
    CSS
    } > "$out/Gen Interface JP.css"
  '';
in
{
  fonts.packages = [ genInterfaceJP ];
  # Safari は選択時にリンク先の Nix ストアパスを保存する。
  # CSS の変更を適用した後は「設定 → 詳細 → スタイルシート」でこのファイルを選び直す。
  environment.etc."safari/Gen Interface JP.css".source = "${safariStyles}/Gen Interface JP.css";
}
