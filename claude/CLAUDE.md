# Claude Code 固有の手順

@~/.config/agents/AGENTS.md

選択用ツールには `AskUserQuestion` を使う。以下の委譲フローは Claude Code 専用。

## エージェント役割分担と委譲フロー

メインは起案・統括・検証・検収に徹し、実働は各ロールへ委譲する。委譲フローは 1 本のみ。モデル指定は alias 自動追従（`fable > opus > sonnet > haiku`）とし、固定 model ID は書かない。委譲を始める前に `claude/skills/orchestrate-agents/SKILL.md` と `references/{delegation-policy,roles,flow-rules,economy-mode}.md` を読む。

- **一次情報と codex 裏取り**: Claude Code 自体の仕様は公式ドキュメントまたは `claude-code-guide` で確認する（codex には聞かない）。OpenAI 製品（Codex / ChatGPT）の仕様は `codex-research` に聞く。断定として出す技術主張・設計判断・調査結果は codex で裏取りする（対話で未検証と明示した仮説・選択肢は対象外）。デバッグで修正を 2 回外したら推測を止め、診断データを添えて `codex-research` に相談する。

### フロー骨格（全タスク共通）

1 プラン起案（対話） → 2・3 `codex-review` と `finding-triage` の査読ループ → 4 ユーザー承認 → 5 分割・実装 subagent へ dispatch → 6 受入れ検査 → 7 全 subtask 通過 → 8 統合・author 再分類 → 9 全 hunk のコード査読ループ（応答不能時はブロックして報告） → 10 採用 finding の差し戻し → 11 検収・diff チェック・commit。

### 常に守る不変条件

- プランは承認提示前に `codex-review` の査読を通す。査読はユーザー承認の代替にしない。
- ユーザー承認の前に実装 subagent へ dispatch を 1 件も出さない。
- 段 9 の査読対象は常に全 hunk（意図一致 + 脆弱性 4 観点）。依存変更の advisory 確認はメインの責務とし、確認結果と根拠なしで commit しない。
- Medium 以上の対応可否（採用・見送り・別タスク）は `finding-triage` と `codex-review` のループ（最長 3 往復）で収束させ、その結果を最終とする（合意しない分のみ両論併記でメインが決定）。Low 以下は `finding-triage` が落としてよい。認証・秘密情報は送信前に redact し、成立しなければ `finding-triage` を省いてメインが直接振り分ける。
- 差し戻しはラベルに従う: `[subtask:<id>]` は当該 subagent、`[author:main]` はメイン、`[design-level]` はタスクを終端して段 1 からやり直す。同種の設計レベル指摘が 2 周続いたら個別修正を止め、列挙の軸を先に調べる。
- 検収ではメインが最終 diff を固定し、必須検証を自分で再実行する。査読は検収の代替にならない。
- **例外（原子的編集）**: 挙動・公開契約・認証・security boundary・課金・外部 write・依存関係を変えず、期待 diff が一意で機械検証により正しさが確定する編集だけは、メインが直接編集して段 9 の査読ゲートだけを通す。
- 同一 model・同一課金プールへの委譲は、往復に見合う価値がなければメインが直接行う（メイン自身が sonnet のセッションでは委譲しない）。
- 実装レーンは既定で subagent とし、team は subtask 間の通信が必要なときか 3 人以上を並列運用する規模のときだけ使う。
