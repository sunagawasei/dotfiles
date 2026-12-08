# Ghostty IME

Ghostty 1.4.0 を macOS 向けにビルドし、[IME パッチ](patches/macos-use-ime.patch) と [起動時のログイン表示を抑えるパッチ](patches/macos-quiet-initial-login.patch) を適用する。Rift の Development は `com.sunagawasei.ghostty-ime` を開発端末として扱う。Ghostty IME を開くと、最初のタブで `Last login:` を表示せずに既存の Herdr セッションに接続する。

Herdr の通知は、表示中のタブで発生したものも Ghostty IME に送る。Ghostty IME は [前面通知パッチ](patches/macos-show-foreground-notifications.patch) により、操作中のウィンドウでも端末通知のバナーを表示する。

## 再ビルド

Xcode の macOS SDK と Metal Toolchain、Zig 0.17.0、gettext の `msgfmt` を用意する。Ghostty はタグ `v1.4.0`、コミット `83fb95624b0439ee660c2679b43b38c8b63769cd` を使う。

アプリ専用設定のディレクトリ名は、ビルド時の `src/build_config.zig` の `bundle_id` で決まる。`Info.plist` の `CFBundleIdentifier` も同じ値に揃える。

```sh
git clone --depth 1 --branch v1.4.0 https://github.com/ghostty-org/ghostty.git ghostty-build
cd ghostty-build
git apply "$HOME/.config/ghostty/patches/macos-omit-notification-subtitle.patch"
git apply "$HOME/.config/ghostty/patches/macos-show-foreground-notifications.patch"
git apply "$HOME/.config/ghostty/patches/macos-use-ime.patch"
git apply "$HOME/.config/ghostty/patches/macos-quiet-initial-login.patch"
sed -i '' 's/^pub const bundle_id = "com\.mitchellh\.ghostty";$/pub const bundle_id = "com.sunagawasei.ghostty-ime";/' src/build_config.zig
PATH="/usr/bin:/bin:$PATH" zig build -Doptimize=ReleaseFast -Dxcframework-target=native
```

`zig-out/Ghostty.app` を `Ghostty IME.app` としてコピーし、コピーしたアプリに識別子と署名を設定する。

```sh
app="$PWD/Ghostty IME.app"
ditto zig-out/Ghostty.app "$app"
/usr/libexec/PlistBuddy \
  -c 'Set :CFBundleIdentifier com.sunagawasei.ghostty-ime' \
  -c 'Set :CFBundleName Ghostty IME' \
  -c 'Set :CFBundleDisplayName Ghostty IME' "$app/Contents/Info.plist"
codesign --force --sign - "$app"
codesign --verify --deep --strict "$app"
```

ホームの `Applications/Ghostty IME.app` に配備する。Home Manager がアプリ専用の設定を配置し、アプリ内の IME と自動更新を無効にする。

配備後は、通常起動で使う設定を読み戻す。`macos-use-ime = false` と `auto-update = off` が表示され、`initial-command` が Herdr を指すことを確認する。

```sh
"$HOME/Applications/Ghostty IME.app/Contents/MacOS/ghostty" +show-config --no-pager \
  | rg '^(macos-use-ime|auto-update|initial-command) = '
```

Rift の割り当てを変更したら、`rift-cli query workspaces` で起動済みのウィンドウの所属も確認する。移動が必要なときは `rift-cli query windows` の `window_server_id` で対象を指定する。

更新するときは新しい版にパッチを当て直し、直接入力、日本語配列の記号、Herdr のキー操作を確認する。

## 操作

- タブの作成・切り替え、コピーモード、クイックコピーは Herdr のキーを使う。
- `Cmd+P` で Ghostty のコマンドパレットを開く。 `Cmd+F` で端末の履歴を検索する。
- `Ctrl+Shift+Space` は Herdr の Quick Select でペインに表示中の候補をコピーする。

新しい環境では Quick Select を導入し、起動中の Herdr に設定を再読み込みする。

```sh
herdr plugin install choplin/herdr-quickselect --ref 5e14c0097345adfed51153ec8ab6f3fd85421638
herdr server reload-config
```
