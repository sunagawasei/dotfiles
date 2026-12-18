{ fetchurl, lib, makeBinaryWrapper, nodejs_24, runCommand }:
let
  # nixpkgs の更新を待たず、npm の dist.integrity で配布物を固定する。
  npm = name: version: hash: fetchurl {
    url = "https://registry.npmjs.org/${name}/-/${baseNameOf name}-${version}.tgz";
    inherit hash;
  };
  cli = { name, version, hash, bin, deps ? { } }:
    runCommand "${name}-${version}" {
      inherit version;
      pname = name;
      nativeBuildInputs = [ makeBinaryWrapper ];
    } ''
      dir="$out/lib/node_modules/${name}"
      mkdir -p "$dir" "$out/bin"
      tar -xzf ${npm name version hash} -C "$dir" --strip-components=1
      ${lib.concatStrings (lib.mapAttrsToList (dep: src: ''
        mkdir -p "$dir/node_modules/${dep}"
        tar -xzf ${src} -C "$dir/node_modules/${dep}" --strip-components=1
      '') deps)}
      makeBinaryWrapper ${nodejs_24}/bin/node "$out/bin/${bin}" --add-flags "$dir/bin/${bin}"
      "$out/bin/${bin}" --version | grep -F '${version}'
    '';
  oxfmtVersion = "0.83.0";
in
{
  aws-cdk-cli = cli {
    name = "aws-cdk";
    bin = "cdk";
    version = "2.1151.0";
    hash = "sha512-4oR/AQfajnFs5x69z/u6qgsimrG9Wv5feqjCqnhIbdojRqJKnAJBW8lqFgV/+7BWfptKlZyByM/3f33Dgy0D0A==";
  };
  oxfmt = cli {
    name = "oxfmt";
    bin = "oxfmt";
    version = oxfmtVersion;
    hash = "sha512-adO1lpcbDm74FxJyBCbVUmYGP7I2mNYk+7nph3lcKVgmRklELS3x2dXVB0Os/tVN3DxY/13bWqGaXxRcKismSA==";
    deps = {
      "@oxfmt/binding-darwin-arm64" = npm "@oxfmt/binding-darwin-arm64" oxfmtVersion
        "sha512-dobCsYvoc0pVY8c0I8MDZRbAnqmqThbCw4m+wOWjcP1syaPrPXtE9rSHeD101nPIB5N9YEUCnCpN2lLReh/xyA==";
      tinypool = npm "tinypool" "2.2.0"
        "sha512-jBrmx4lYmaC9k/mgPbylxs7kBUxHtD8256up+HjLaDFfXScKJQyil+SWXSvhAtT7XHo+yTVlpB81PGmHP8oLSQ==";
    };
  };
}
