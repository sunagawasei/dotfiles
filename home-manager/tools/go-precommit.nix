{ pkgs, ... }:
let
  goPrecommit = pkgs.runCommand "go-precommit" { nativeBuildInputs = [ pkgs.go ]; } ''
    export GO111MODULE=off
    export GOCACHE="$TMPDIR/go-cache"
    cd ${../../scripts/cmd/go-precommit}
    mkdir -p "$out/bin"
    go build -trimpath -o "$out/bin/go-precommit" .
  '';
in
{
  home.packages = [ goPrecommit ];

  programs.git.settings.hook.go-diagnostics = {
    event = "pre-commit";
    command = "${goPrecommit}/bin/go-precommit";
  };
}
