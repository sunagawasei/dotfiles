---
name: nvim-usage-audit
description: usage-tracker.jsonの実測でnvimの未使用キー・プラグインを棚卸しする手順
---

# nvim使用状況の棚卸し

`nvim/lua/config/usage-tracker.lua` が貯めた実測データ（`~/.local/share/nvim/usage-tracker.json`）から、未使用のキーバインド・プラグインを判定して撤去する。

## 鉄則

**0回の原因を「使っていない」と「そもそも到達できない」に必ず分ける。** 1回目（2026-08-11）はこれで配線バグを2件発見した。neotestは1ヶ月押しても起動できない状態で、octoの3キーは起動ごとに勝者が変わる衝突だった。数字だけで撤去すると原因を取り違える。

## ワークフロー

### 1. 実マッピング表を取る

`references/audit.lua` を使う。起動済みのnvimが持つ全modeのマッピングと、開いたバッファのローカルマッピングを書き出し、トラッカーのカウントと並べる。プラグインは起動時にすべて読み込むので（`nvim/CLAUDE.md`）、読み込み待ちのための操作は要らない。

```bash
DUMP_OUT=/tmp/audit.json TRACKER=~/.local/share/nvim/usage-tracker.json \
  nvim --headless --cmd 'let g:usage_tracker_disable = 1' \
  <実ファイル> -c 'luafile <path>/references/audit.lua' -c 'qa!'
```

**実ファイルを1つ開くこと。** ファイルタイプ別のバッファローカルのキー（markdownのキー等）は、そのファイルを開かないと載らない。ファイルタイプごとに開いて回す。

### 2. lhsraw基準で突き合わせる

トラッカーは `mode:display` で数える。**表記文字列で突き合わせると誤判定する** — `<S-h>` と `H` は同一キー（`nvim_replace_termcodes` で確認できる）。必ず `lhsraw` をhex化して結合キーにする。

同様に `<C-/>` は0回に見えるが、端末はCtrl+/を `<C-_>` として送るため実体は使われている。**別名ペアは0回でも撤去してはいけない。**

### 3. 曖昧なキーは自動判定から外す

同一 `(mode, lhsraw)` に複数の定義がある、またはバッファローカルのキーは、どの定義が実行されたか帰属できない。未使用リストから外して別枠で人間が判断する。

### 4. 定義元を探して撤去する

`require` 経由で読み込んだLuaの定義は、定義元がすべて `init.lua` に潰れる（`nvim_get_keymap` の `sid`）。定義元は `rg -n --fixed-strings '<lhs>' nvim/lua` か desc で探す。

- **自前定義**（`lua/plugins/<name>.lua`、`lua/config/keymaps.lua`） → 該当行を直接消す
- **プラグインが自分で張るキー**（`vim.keymap.set` をプラグイン側が呼ぶもの） → 消したい読み込み側のファイル（`lua/plugins/<name>.lua`）の setup の後に `vim.keymap.del` を書く。設定で止められるプラグインは設定で止める
- **Neovim本体・同梱ftplugin由来のキー** → `vim.keymap.del` かftpluginの無効化が要る。まず本当に消したいかを本人に確認する

### 5. 検証は「消えたか」ではなく「遷移したか」で見る

同じキーを別の定義が持っていると、消した後にそちらが生きる（プラグイン側の既定のキー、ftpluginのキー）。**キーの有無ではなく、期待するrhs・descへ遷移したかを合格条件にする。**

適用前後で手順1の表を取り、期待した削除件数とちょうど一致すること・想定外の増減がないことを確認する。

### 6. 削除台帳をコミットメッセージに残す

削除したキーは押しても記録されないため、次回の棚卸しでは検出できない。キー・最終使用日・削除理由・代替手段をコミットメッセージに残すのが唯一の記録になる。

## 落とし穴

- **`--startuptime` は `--headless` より前に置く**。後ろだとログが書かれない
- **検証で起動するnvimには必ず `--cmd 'let g:usage_tracker_disable = 1'`**。付け忘れると計測データを汚染する
- **`vim.keymap.set` のラップで出自を取ろうとしない**。ラップを呼ぶ側のファイルが記録されるだけで、定義元の特定にならない
- 現行トラッカーの `build_registry` は全modeを1エントリに併合しdesc/scopeを持たない。レジストリを永続化する拡張をするなら、この構造から作り直しが要る

## 関連

- 経緯と残課題: メモリ `project_nvim_usage_tracker.md`
- vim.packの運用と罠: `nvim/CLAUDE.md`
