# Karabiner-Elements（尊師スタイル `sonshi`）詳細リファレンス

`~/.config/karabiner/` は GUI が操作のたびに書き換え、かつ BLE デバイス識別子を含むため `.gitignore` 対象としている。その代わり、profile 2 本の構成・安全な書き換え手順・復旧経路をここに記録する。

## roBa が使えないときの復旧経路

`sonshi on` 中は roBa の接続有無にかかわらず内蔵キーボードが効かない。キーボードなしで戻す経路は 2 つ。

1. Dock の Karabiner-Elements を開き、Profiles タブで `normal` を選ぶ（トラックパッドのみで完結。Dock 配置は `configuration.nix` の `system.defaults.dock.persistent-apps` で宣言）。
2. roBa を再接続する。

### ロック画面で roBa が使えない場合

Dock が使えないため、影響の小さい順に次を選ぶ。

1. Touch ID または Apple Watch でロック解除し、ログイン後に Dock から `normal` に戻す。
2. 外付けキーボードを接続してパスワードを入力する。
3. 最終手段として電源ボタン長押しで強制再起動する（未保存作業や FS 更新破損のリスクあり）。ログイン画面は Karabiner 起動前だが、ログイン後は再び `sonshi` が適用されるため、デスクトップ到達後に Dock から `normal` に戻す。

### 復旧時の注意点

- メニューバーの Karabiner アイコンはノッチ裏へ隠れやすいため復旧経路に数えない。
- Settings ウィンドウ（`Karabiner-Elements.app`）を閉じても終了しても内蔵キーは戻らない。キー入力を捕捉しているのは `Karabiner-Core-Service` と `Karabiner-Console-User-Server`。

## Profile 構成

- **profile `sonshi`**:
  - `complex_modifications` に 1 ルール（`device_if` で `is_built_in_keyboard: true`、`from.any` が `key_code` / `consumer_key_code` / `apple_vendor_keyboard_key_code` / `apple_vendor_top_case_key_code` の manipulator 4 本、各 `modifiers.optional: ["any"]`、`to` なしで入力破棄）。内蔵トラックパッドを生かすため `pointing_button` は含めない。
  - `devices` に roBa（`vendor_id: 7504`, `product_id: 24926`）の `disable_built_in_keyboard_if_exists: true` を置く。
- **profile `normal`**:
  - `complex_modifications.rules` は空 `[]`（Rift 操作の Ctrl+Option は内蔵キーボードの左下段で押せるため Hyper ルール不要）。
  - `disable_built_in_keyboard_if_exists` は既定の `false`。
- **両 profile 共通**:
  - roBa には `ignore: true`（"Modify events" off）を付け、PMW3610 トラックボールのポインタ入力が仮想 HID を経由しないようにする。
  - 内蔵キーボードの `devices` エントリは作らない（既定の "Modify events" on のままにしないとキーを落とせない）。
  - `virtual_hid_keyboard.keyboard_type_v2: "jis"`。
  - Expert タブの `enable_cgeventtap_fallback` は off のまま維持する（on にすると発生元デバイスを判別できない）。

## `karabiner.json` 基準形（保存後形式）

Karabiner は保存のたびにキーを並べ替えて既定値フィールドを落とすため、以下は保存後の形式である（`selected` は選択中の profile 側が `true`）。

```json
{
  "profiles": [
    {
      "complex_modifications": {
        "rules": [
          {
            "description": "尊師モード: 内蔵キーボードのキー入力を捨てる",
            "manipulators": [
              {
                "conditions": [{ "identifiers": [{ "is_built_in_keyboard": true }], "type": "device_if" }],
                "from": { "any": "key_code", "modifiers": { "optional": ["any"] } },
                "type": "basic"
              },
              {
                "conditions": [{ "identifiers": [{ "is_built_in_keyboard": true }], "type": "device_if" }],
                "from": { "any": "consumer_key_code", "modifiers": { "optional": ["any"] } },
                "type": "basic"
              },
              {
                "conditions": [{ "identifiers": [{ "is_built_in_keyboard": true }], "type": "device_if" }],
                "from": { "any": "apple_vendor_keyboard_key_code", "modifiers": { "optional": ["any"] } },
                "type": "basic"
              },
              {
                "conditions": [{ "identifiers": [{ "is_built_in_keyboard": true }], "type": "device_if" }],
                "from": { "any": "apple_vendor_top_case_key_code", "modifiers": { "optional": ["any"] } },
                "type": "basic"
              }
            ]
          }
        ]
      },
      "devices": [
        {
          "disable_built_in_keyboard_if_exists": true,
          "identifiers": { "is_keyboard": true, "is_pointing_device": true, "product_id": 24926, "vendor_id": 7504 },
          "ignore": true
        }
      ],
      "name": "sonshi",
      "selected": true,
      "virtual_hid_keyboard": { "keyboard_type_v2": "jis" }
    },
    {
      "complex_modifications": { "rules": [] },
      "devices": [
        {
          "identifiers": { "is_keyboard": true, "is_pointing_device": true, "product_id": 24926, "vendor_id": 7504 },
          "ignore": true
        }
      ],
      "name": "normal",
      "virtual_hid_keyboard": { "keyboard_type_v2": "jis" }
    }
  ]
}
```

## 設定ファイルの安全な書き換え手順

Karabiner は `karabiner.json` の変更を即座に自動再読込するため、実ファイルを直接編集すると壊れた JSON を先に読み込まれる。Settings ウィンドウを閉じたうえで、同一ディレクトリに候補を作って 2 段検証（JSON 構文 + `karabiner_cli --lint-complex-modifications`）を通し、`mv` で原子置換する。

```bash
d=~/.config/karabiner
t=$(mktemp -d)
cp "$d/karabiner.json" "$d/karabiner.json.bak" &&
  cp "$d/karabiner.json" "$d/karabiner.json.new" &&
  "${EDITOR:-vim}" "$d/karabiner.json.new" &&
  python3 -m json.tool "$d/karabiner.json.new" > /dev/null &&
  python3 -c 'import json,sys; c=json.load(open(sys.argv[1])); json.dump({"title":"lint","rules":[r for p in c["profiles"] for r in p.get("complex_modifications",{}).get("rules",[])]}, open(sys.argv[2],"w"))' \
    "$d/karabiner.json.new" "$t/rules.json" &&
  karabiner_cli --lint-complex-modifications "$t/rules.json" &&
  mv "$d/karabiner.json.new" "$d/karabiner.json" &&
  karabiner_cli --list-profile-names
```

- 戻すときも `mv "$d/karabiner.json.bak" "$d/karabiner.json"` で置換する。
- `karabiner_cli` の実体は `/Library/Application Support/org.pqrs/Karabiner-Elements/bin/karabiner_cli`（PATH 上は `/opt/homebrew/bin/karabiner_cli`）。`sonshi` ラッパーは Nix 環境から呼ばれるため実体の絶対パスを使う。
- macOS 再起動後に profile 選択が維持されるかは未検証。
