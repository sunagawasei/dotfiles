# 節約モード

Anthropicプランの消費を抑える運用。通常モードとの違いは段5(実装)だけで、組み込みの実装subagentからメインセッション自身へ担当を替える。段2・段3と段9の査読ループ(codex-review↔finding-triage)は通常モードでも同じ構成のため、モードで変わらない。委譲フローは段1〜11のまま1本で、担当者だけが入れ替わる。別フロー・別skillではない。

**段5をメインが自分で実装するため、段6(受け入れ検査)・段8(author再分類)は成立しない** — 実装主体と検査主体が同一になり、最初からauthor:mainとして段9へ進む。段9の査読はcodex-reviewのままで、メインが書いたコードをcodex-reviewが査読する構図はvendorが異なる(Anthropic/ChatGPT)ため、通常モードと同じ独立性を保つ。

## 人員配置

| 段 | 通常モード | 節約モード | 課金プール(節約モード時) |
|---|---|---|---|
| 段2 プラン査読 | codex-review | codex-review(変更なし) | ChatGPT |
| 段3 指摘の振り分け(ループ) | finding-triage (claude-code, opus・effort medium) | finding-triage(変更なし) | Anthropic(opus) |
| 段5 実装 | general-purpose (Agent tool, sonnet) | メインセッション自身(委譲しない) | メインの実行環境に準ずる |
| 段9 diff査読 | codex-review | codex-review(変更なし) | ChatGPT |
| 段9 指摘の振り分け(ループ) | finding-triage (claude-code, opus・effort medium) | finding-triage(変更なし) | Anthropic(opus) |
| 段10 修正の担当 | メインが振り分け(3経路。段9のループで採用されたfindingが対象) | メインが直す(実装主体が単一のため`[design-level]`以外の宛先は常にメイン自身) | メインの実行環境に準ずる |
| メイン | Opus | 変更なし(実行環境は起動時にユーザーが選ぶ。固定しない) | 不定 |

段11の検収とcommitは通常モードと同一。

## 発動条件

ユーザーの明示指示があるときだけ切り替える。タスクの途中でモードを切り替えない。

## 起動手順

`ensure-*`スクリプトは既存workerの生存確認を兼ねる(生きていれば再実行してもno-op)。

### finding-triage(claude-code、査読ループの調停役。通常モードでも同じ手順)

```bash
~/.agents/skills/agmsg/scripts/ensure-headless.sh claude-code <project> finding-triage
```

config設定済み: `spawn.claude_model.finding-triage: opus` / `spawn.claude_effort.finding-triage: medium` / `spawn.claude_turn_timeout.finding-triage: 1800`。read-onlyはsandboxのrepo write拒否で担保する(SKILL.md段3節)。

### readiness照合

finding-triageとcodex-reviewはagmsg経由でdispatchする相手(査読ループで互いにも送信する)なので、SKILL.mdの通常規約を両方に適用する: registrationが期待typeでちょうど1件あること、かつ当該spawn世代以降の返信実績があること。`ensure-*`はsession team不在でもexit 0のno-opになるため、exit codeだけを準備完了の証拠にしない。

### role fileの世代

role fileはspawn時に`run/`配下へコピーされ、稼働中のworkerには反映されない(SKILL.md段3節)。role fileを変えた後の初回起動はdespawn→respawnする。

## 段10

finding-triageが**採用**と判断した指摘は、メインが自分で直して段9へ再投入する(実装主体が単一のため、通常モードの`[subtask:<id>]`/`[author:main]`の2経路は発生せず、`[design-level]`ラベルでない限り宛先は常にメイン自身)。`[design-level]`ラベルで採用された指摘は通常モードと同じく該当taskを終端し、新規`[task:<id>]`を発行して段1から再起動する。finding-triageが**見送り**と判断した指摘は、理由を記録してcommitに進む。**別タスク**と判断された指摘は、今回のtaskを終端せず新規`[task:<id>]`として別途扱う。

## 通常モードへ戻す

段5の実装を組み込みsubagentへ委譲する。finding-triageは通常モードでも使うので、despawnは不要。spawn済みのworkerを片付けるときだけ次を使う。

```bash
~/.agents/skills/agmsg/scripts/despawn.sh <team> claude finding-triage(headless起動でplacement recordが無く失敗したら、`run/`配下の`finding-triage`のbridge pidをidle確認のうえkillする)
```

despawn前にin-flight dispatchを棚卸しする(同名workerを後から再spawnすると旧dispatchが再駆動される。SKILL.md「共通の不変条件」節)。SessionEnd teardownでもsession teamのheadless worker全員が回収される。

## 残存リスク

- finding-triageが段2・段3と段9の振り分けの両方を兼ねる。同じ観点の見落としがある場合、両方の判断に影響しうる
- メインが実装も検査も兼ねるため、通常モードの段6が想定する「申告外ファイルの突き合わせ」のような第三者チェックが働かない。段9のcodex-review査読が唯一の外部チェックになる
- codex経由がAnthropicプランを消費しないという前提は未測定の推論
- 査読ループの調停役のfinding-triageはAnthropicのclaude-code枠をopus(effort medium)で消費する(通常モードでも同じ)
- ループはcodex-reviewとfinding-triageが互いに送信し合うため、片方が止まるとメインには最終結果が届かないまま黙って止まる(SKILL.md「査読ループ」のメインの待ち方)
