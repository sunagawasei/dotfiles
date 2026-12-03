# Neovim設定規約

## アーキテクチャ

Neovim 0.12の`vim.pack`で動く自前の設定。プラグインの一覧・読み込み順は`lua/config/pack.lua`にだけある。

詳細なドキュメントは`nvim/CLAUDE.md`を参照してください。

## プラグイン追加規約

1. `lua/config/pack.lua`の`plugins`に`{ "owner/repo" }`を足す(`https://github.com/`は自動で付くのでフルURLは入れない。版を固定するときは`version`)
2. `lua/plugins/plugin-name.lua`を作り、設定とキーを直接書く(specは返さない)

```lua
-- lua/plugins/plugin-name.lua
require("plugin-name").setup({
  -- プラグイン設定
})
```

3. `pack.lua`の`modules`にモジュール名を足す。他のプラグインが前提になるなら、その後ろに置く
4. `NVIM_PACK_LOCK_UPDATE=1 nvim`で1度起動し、`nvim-pack-lock.json`の差分をcommitする

削除は`plugins`と`modules`から外し、同じ環境変数で1度起動してから`:lua vim.pack.del({ "<name>" })`を実行する。

## フォーマッター追加

`lua/plugins/conform.lua`の`formatters_by_ft`に追加：

```lua
formatters_by_ft = {
  go = { "gofmt", "goimports" },
  lua = { "stylua" },
  -- 新しいファイルタイプを追加
}
```

## キーマップ追加

`lua/config/keymaps.lua`(プラグイン固有のキーは`lua/plugins/<name>.lua`)に記述する：

```lua
vim.keymap.set("n", "<leader>xx", function()
  -- 機能の実装
end, { desc = "機能の説明" })
```

## モジュラー構造要件

- 1プラグイン = 1ファイル（明確さのため）
- 複雑な設定はサブディレクトリにファイル分割可能
- 設定の再利用性を重視

## キーマップ追加時の衝突確認

追加前に既存の割り当てをgrepで確認する。同じモード・同じスコープのキーは、`pack.lua`の`modules`で後に読む方が勝つ。バッファローカルのキーはグローバルより優先する。

## トラブルシューティング

問題が発生した場合：

```vim
:checkhealth          # 全体のヘルスチェック
:lua vim.pack.update() # 通常起動での更新(適用前に差分を見られる)
:messages             # エラーメッセージ履歴
```

`pack.lua`が「lock と一覧の不一致」や「checkout と lock の不一致」を通知して止まったセッションでは、`vim.pack.update()`を呼ばない。先に lock と一覧を直して再起動する(復旧手順は`nvim/CLAUDE.md`)。

詳細なトラブルシューティングは`nvim/CLAUDE.md`を参照してください。
