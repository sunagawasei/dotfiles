{ pkgs, ... }:
{
  home.packages = [
    (pkgs.runCommand "task-board" { nativeBuildInputs = [ pkgs.go ]; } ''
      export GO111MODULE=off
      export GOCACHE="$TMPDIR/go-cache"
      cd ${../../scripts/cmd/task-board}
      mkdir -p "$out/bin"
      go build -trimpath -o "$out/bin/task-board" .
    '')
  ];
}
