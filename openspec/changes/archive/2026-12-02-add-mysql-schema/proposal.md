# Proposal

## Why

MySQL と MariaDB のスキーマ定義からは、`design/database.md` が正しく作られない
（[issue 6](https://github.com/yito0000/repowiki/issues/6)）。
識別子がバッククォートで囲まれていると文ごと読み飛ばされ、囲まれていないと、テーブル定義の中の `KEY` が `key` という名前の列として載る。
後者は、存在しない列を事実として書いてしまう誤りである。

## What Changes

- スキーマの出どころごとに、SQL の書き方から PostgreSQL か MySQL かを判定し、MySQL なら MySQL の DDL として読む
- MySQL の `CREATE TABLE`、`ALTER TABLE`、`CREATE INDEX`、`DROP`、`RENAME TABLE` を読む
- テーブルと列の `COMMENT` を、DDL のコメントとして載せる
- MySQL のテーブルは、スキーマ名が書かれていなければ、ページに `public.` を付けずに載せる

## Non-goals

- 方言を設定で指定すること。判定を誤る実例が出たときに検討する
- SQLite など、ほかの方言
- ストアドプロシージャ、トリガー、イベント、ビューの解釈。飛ばした文として数える
- パーティションの定義と、`ENGINE`、`CHARSET` などのコメント以外のテーブルオプションをページに載せること
- バージョンを指定するコメント（`/*!40101 ... */`）の中の文
- 実際の MySQL から取り出したスキーマとの比較（`scripts/eval/ddl`）
- golang-migrate と goose 以外のマイグレーションのツール

## Capabilities

### New Capabilities

なし。

### Modified Capabilities

- `schema-analysis`: 方言の判定と、MySQL の DDL の要件を足す
- `database-doc`: MySQL のテーブルの名前の表示を足す

## Impact

- 新設ファイル:
  - `internal/analyze/sql/dialect.go`（方言の判定）、`internal/analyze/sql/dialect_test.go`
  - `internal/analyze/sql/mysqlparse.go`（MySQL のトークンと文の読み取り）、`internal/analyze/sql/mysqlparse_test.go`
  - `internal/analyze/sql/mysql_schema_test.go`、`internal/analyze/sql/testdata/mysql/`、`internal/analyze/sql/testdata/mysqlmigrate/`、`internal/analyze/sql/testdata/mixed/`
- 更新ファイル:
  - `internal/analyze/sql/parser.go`（コメント、テーブル定義の中のインデックス、列の位置、操作の種類）
  - `internal/analyze/sql/pgparse.go`（識別子の大文字と小文字を保つ読み方）
  - `internal/analyze/sql/schema.go`（パーサの選択、新しい操作の適用、インデックスの鍵と ID）
  - `internal/graph/data.go`（`TableData` の方言と表示名）
  - `internal/designdoc/database.go`、`internal/designdoc/domain.go`、`internal/summarize/database.go`（表示名）
  - `internal/designdoc/database_test.go`
  - `README.md`（`internal/analyze/sql` の行）、`docs/design/design-docs.md`（DB 設計の節）
- golden の再生成: 既存の golden は変わらない。MySQL の表示は `internal/designdoc/database_test.go` の個別のケースで確かめる
- 出力・設定の形の変更: MySQL のリポジトリで `design/database.md` が増える。ページのパスとノード ID の形は PostgreSQL と同じで、`.repowiki/` の設定項目は増えない
- 後続 proposal への引き継ぎ: 方言の指定の設定と、実際の MySQL との比較は、判定や解析を誤る実例が出たときに別の change にする
