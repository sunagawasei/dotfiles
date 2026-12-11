---
name: report-note
description: 次回の /report で Notion レポートへ挿入する伝達事項を、work-management の docs/report-notes/ へ保存する。
---

# report-note スキル

`work-management` リポジトリの `/report` スキル（Step 2.5）が読み取るメモを `~/work/work-management/docs/report-notes/` へ保存する。Notion への実際の挿入と消化済みへの更新は `/report` 側が行うため、このスキルは保存までを担当する。

どの作業ディレクトリから呼び出しても、保存先は `~/work/work-management/docs/report-notes/` に固定する（auto memory や現在の作業ディレクトリには保存しない）。

## ワークフロー

### 1. 内容の確認

引数があればそれを使う。なければユーザーに「何を残しておきたいか」を確認する。

### 2. メモファイルの作成

`~/work/work-management/docs/report-notes/report_note_<slug>.md` を作成する（`<slug>` は内容から kebab-case で決める）。1 ファイル 1 トピックとし、複数の伝達事項がある場合はファイルを分ける。

```markdown
---
name: report-note-<slug>
description: <一行要約>
status: pending
---

<伝えたい内容。関連リンクがあれば含める>

**Why:** 次回の /report 実行時に Notion レポートへ挿入するため（記録日: <YYYY-MM-DD>）。
**How to apply:** /report Step 2.5 で読み取り、該当プロジェクト配下へ箇条書きで挿入する。反映後は status を consumed にし、短い消化済み記録へ置き換える。
```

### 3. README へのリンク追加

`~/work/work-management/docs/report-notes/README.md` に、作成したファイルへの相対リンクを追記する（既存項目は消さない）。

```markdown
- [<一行要約>](report_note_<slug>.md)
```

### 4. 完了報告

保存したファイル名と内容を簡潔に伝え、次回の `/report` で取り込まれて `status: consumed` に更新される旨を報告する。

## 使用例

```text
/report-note cos-haproxy の state wasabi 化と CI/CD 整備が完了（PR: https://github.com/cycloud-io/cos-haproxy-monitoring/pull/15）
```

→ `~/work/work-management/docs/report-notes/report_note_cos-haproxy-wasabi.md` を作成し、同ディレクトリの `README.md` に相対リンクを追記する。
