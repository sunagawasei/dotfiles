---
paths:
  - "**/*.go"
  - "**/go.mod"
  - "**/go.sum"
---

# Go 言語規約

公式の [Effective Go](https://go.dev/doc/effective_go) と [Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments) に沿って、慣用的で読みやすい Go を書く。

## 設計・実装方針

- **Go バージョン**: 常に最新安定版を使う。
- **標準ライブラリ優先**: 標準ライブラリで足りる処理に外部ライブラリを入れない。
- **依存性注入**: テストしやすさを保つため、外部依存は注入できる形にする。
- **テスト生成**: 明示的に指示された場合だけ新規テストを作成する。

## テストと検証

- テスト関数は `Test*`、ベンチマークは `Benchmark*`、ファイル名は `*_test.go` とする。
- サブテストは `t.Run()` を使う（テーブル駆動テストは必須ではない）。
- ビルドとテストの確認は `go test` のみでよい（`go test` が内部でビルドするため、別途 `go build` を重ねない）。
- リポジトリを変更せず一時的なテストやログ出力を差し込むときは、`go test -overlay` / `go build -overlay` で scratchpad 上のファイルを適用し、キャッシュによる誤判定を防ぐため必ず `-count=1` を付ける。
