# Bash ツールのシェルは zsh

コマンド実行環境は zsh で動作する。bash 前提の記法はエラーにならず意図と異なる挙動になるため、次の点に注意する。

- **単語分割されない**: 引用符なしの `$VAR` は展開時に分割されない（`A="--profile x"; aws $A` は 1 引数扱いになり失敗する）。複数引数やパスは配列 `A=(--profile x); aws "${A[@]}"` にするか直接書く。
- **変数に入れたコマンドを呼ばない**: `$CMD args` ではなく関数で包む。
- **`=` で始まる語はコマンドパス展開**: `echo == x` は `= not found` で止まるため、`echo "== x"` と引用するか `--` を使う。
- **一致しない glob はエラー終了**: `grep -r --include=*.go` は `no matches found` でコマンド自体が走らない。`--include='*.go'` と引用する。
- **予約変数・連動変数を使わない**: `path`・`status`・`cdpath`・`fpath` をループ変数や `read` / `local` に使わない（`path` は `PATH` と連動し、`status` は読み取り専用）。
- **変数直後の `:英字` は修飾子**: `$c:roles` のように解釈されるため、`"${c}:roles"` と波括弧で区切る。

その他の zsh の罠は `~/.config` プロジェクトメモリの `reference_zsh_colon_modifier_pitfall.md` を参照する。
