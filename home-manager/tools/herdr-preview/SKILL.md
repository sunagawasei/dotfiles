---
name: herdr-preview
description: HTML モックやサンプル画面をユーザーに見せるときに、Chrome へ移らず Herdr の tab 内に表示する。画面案の比較、「このモックを見せて」「サンプルを確認したい」のような依頼、UI の確認を求める前に使う。
---

# Herdr 内の HTML プレビュー

ユーザーに HTML を見せるときは、選択を求めない場合もこの手順で表示する。

```sh
herdr-preview open /absolute/path/to/mock.html
```

- 既定では呼び出し元と同じ workspace の新しい tab に開き、その tab へ移る。
- 会話と切り離して残したい場合(複数画面をじっくり比較するなど)は `--workspace` を付けて別の workspace に開く。
- `HERDR_PANE_ID` がない環境では、作業ペインを特定して `--pane <ID>` を渡す。
- 終了コード 0 は初回描画の成功を表す。0 以外のときは表示できていないので、理由を伝えてブラウザ(`open <file>`)へ切り替える。Ghostty で接続していない Herdr もここに含まれる。

複数案は 1 つの HTML にまとめ、`data-view` 属性を持つボタンで切り替えられるようにする。テーマ切替は `data-theme-toggle` 属性のボタンが対象になる。インラインの `onclick` では `scrollTo` ではなく `window.scrollTo` を書く。

表示後は次の操作をユーザーに伝える。

- `j` / `k`、`d` / `u`、`g` / `G`、ホイール: スクロール
- `1`〜`4`: 画面切替
- `t`: テーマ切替
- `+` / `-` / `0`: ズーム
- `r`: リロード(ファイルを保存すると自動でもリロードする)
- クリック: ページの要素を操作
- `q`: 終了して tab を閉じる

後片付けで閉じるのは、この操作で開いた tab / workspace だけにする。
