# Ghostty IME

Ghostty 1.4.0 を macOS 向けにビルドし、[IME パッチ](patches/macos-use-ime.patch) と [起動時のログイン表示を抑えるパッチ](patches/macos-quiet-initial-login.patch) を適用する。Rift の Development は `com.sunagawasei.ghostty-ime` を開発端末として扱う。Ghostty IME を開くと通常のシェルが起動する。Herdr を使うときはシェルで `herdr` を実行する。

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

配備後は、通常起動で使う設定を読み戻す。`macos-use-ime = false` と `auto-update = off` が表示され、`initial-command` の行がないことを確認する。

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

### Herdr の画面構成と使い方

仕事の日は WS1 で一日のタスクを整理し、そこから Claude Code や Codex に個別の作業を引き継ぐことが多い。
作業先を選ぶときは左の SPACES を主に見ていて、Agents 一覧はほとんど使わない。
WS 番号は `01`、`02` と桁を揃え、日次 WS も自動で付いた作業名で見分ける。
日次 WS も他の WS と同じように、作業名の下にエージェントの状態とディレクトリ名を表示する。
SPACES の作業名と WORKLOG の案件名は、折り返した行を半角 2 列分下げる。`Datadog` のような英単語は、1 行に収まる限り途中で分けない。
各作業の進捗はタスク一覧で追い、計測中の案件と開始時刻・経過時間はタスク一覧を閉じていても左下の WORKLOG で確認する。

端末らしい装飾は今の配色を保ち、文字や記号の形で操作対象を区別するのが好み。
たとえば WS 件数とタブ番号がどちらも `01` のとき、件数は四角い表示のまま、選択中のタブだけを斜めのタグにすると見分けやすい。
Codex、Claude Code、Cursor Agent、Neovim のペインは二重枠とドット書体のアプリ名で区別し、モデル名やファイル名は各アプリ内で見る。
下段の TASKS も同じ番号付きの見出しに揃える。見出しの分だけペインを1行広げて、件数とタスク2行を読めるようにする。

### Herdr のタブ切り替えを検証する

macOS 版 Ghostty では、`Ctrl+Tab` を `unbind` しても端末へ届かない場合がある。
Ghostty IME の設定では `Ctrl+Tab` と `Ctrl+Shift+Tab` を CSI u で明示的に送る。 [Ghostty の報告](https://github.com/ghostty-org/ghostty/issues/7051) · [設定](config.ghostty)

1. Ghostty IME で設定を再読み込みし、同じバイナリの `+list-keybinds --plain` で両キーの割り当てを確認する。
2. タブが2つあるテスト用の Herdr を Ghostty IME で起動する。
   Ghostty の AppleScript でテスト用端末に `send key "tab" modifiers "control"` と `send key "tab" modifiers "control,shift"` を順に送る。
   各入力の後にテスト用セッションを指定して `herdr --session <名前> workspace list` を実行し、`active_tab_id` が次のタブへ移ってから元に戻ることを確認する。
3. roBa と macOS のキー処理まで含める場合は、実機で `Lang1+R` と `Lang1+W` を押して同じ切り替えを確認する。
   AppleScript のキー入力は Ghostty に直接届く。
