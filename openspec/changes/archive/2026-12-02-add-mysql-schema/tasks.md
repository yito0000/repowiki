# Tasks

## 1. MySQL の DDL の読み取り

- [x] 1.1 `internal/analyze/sql/parser.go` を更新し、コメント、テーブル定義の中のインデックス、列の位置、MySQL の操作の種類を足す。完了の判定：`go build ./...` が通る
- [x] 1.2 `internal/analyze/sql/mysqlparse.go` を新設し（識別子の読み取りは `internal/analyze/sql/pgparse.go` を更新して共用）、MySQL のトークンの切り出し（バッククォート、`"`、`\`、`#`、`/*!`、`DELIMITER`）を書く。完了の判定：1.6 のテストが通る
- [x] 1.3 `internal/analyze/sql/mysqlparse.go` に `CREATE TABLE` の読み取りを足す。完了の判定：1.6 のテストが通る
- [x] 1.4 `internal/analyze/sql/mysqlparse.go` に `ALTER TABLE` の読み取りを足す。完了の判定：1.6 のテストが通る
- [x] 1.5 `internal/analyze/sql/mysqlparse.go` に `CREATE INDEX`、`DROP TABLE`、`DROP INDEX ... ON`、`RENAME TABLE` の読み取りを足す。完了の判定：1.6 のテストが通る
- [x] 1.6 `internal/analyze/sql/mysqlparse_test.go` を新設する。完了の判定：`go test ./internal/analyze/sql/...` が通る
  - issue 6 の `CREATE TABLE` が、飛ばした文なしで、列、主キー、インデックス、外部キー、コメントになる
  - `ENUM('Pending')` の値の大文字が型に残る
  - `KEY`、`INDEX`、`UNIQUE KEY`、`FULLTEXT KEY`、名前のない `KEY` が列にならない
  - `PRIMARY KEY (id) USING BTREE` と `PRIMARY KEY USING BTREE (id)` の両方を読む
  - 長さと順序のある列（`name(20) DESC`）の名前からバッククォートが外れる
  - `ON UPDATE`、`DEFAULT 'it''s'`、`DEFAULT 'a\'b'` を読む
  - `CHARACTER SET`、`COLLATE`、`GENERATED ALWAYS AS (...) STORED` のある列の、型と後ろの `COMMENT` を読む
  - コメントの文言の中の `;`、`,`、`)` で文や列が分かれない
  - `ADD COLUMN ... AFTER`、`FIRST`、`ADD COLUMN (a INT, b INT)`、`MODIFY`、`CHANGE`、`RENAME COLUMN`、`RENAME INDEX`
  - `ADD KEY`、`ADD UNIQUE`、`DROP KEY`、`DROP PRIMARY KEY`、`DROP FOREIGN KEY`
  - `COMMENT='...'` と `ENGINE=InnoDB` だけの `ALTER TABLE`
  - `#` のコメント、`/*!40101 SET ... */;`、`LOCK TABLES`、`USE` が飛ばした文に数えられない
  - `DELIMITER` で区切ったトリガーが一つの飛ばした文になり、後の `CREATE TABLE` を読む

## 2. 方言の判定とテーブルの組み立て

- [x] 2.1 `internal/analyze/sql/dialect.go` を新設し、出どころのファイルの内容から方言を返す関数を書く。完了の判定：2.2 のテストが通る
- [x] 2.2 `internal/analyze/sql/dialect_test.go` を新設する。完了の判定：`go test ./internal/analyze/sql/...` が通る
  - バッククォート、`AUTO_INCREMENT`、`ENGINE=`、`INT UNSIGNED`、列の `ENUM(`、`COMMENT '...'` のそれぞれで MySQL になる
  - コメント、文字列、ドル記号の引用の中のバッククォートでは PostgreSQL のままになる
  - `CREATE TYPE ... AS ENUM (` と `COMMENT ON TABLE ... IS '...'` では PostgreSQL のままになる
  - 二つめのファイルにだけ固有の書き方があっても、出どころ全体が MySQL になる
- [x] 2.3 `internal/graph/data.go` を更新し、`TableData` に方言（MySQL のときだけ値を持つ）と、表示名を返すメソッドを足す。完了の判定：`go test ./internal/graph/...` が通る
- [x] 2.4 `internal/analyze/sql/schema.go` の `Analyze` を更新し、`Options.Parser` の指定がなければ、出どころの方言でパーサを選ぶ。完了の判定：2.7 のテストが通る
- [x] 2.5 `internal/analyze/sql/schema.go` の `apply` と `alter` を更新し、コメント、インデックス、列の位置、新しい操作を適用する。完了の判定：2.7 のテストが通る
- [x] 2.6 `internal/analyze/sql/schema.go` を更新し、MySQL の出どころでは、列名の大文字と小文字を区別せず、インデックスの鍵と ID にテーブル名を含める。完了の判定：2.7 のテストが通る
- [x] 2.7 `internal/analyze/sql/mysql_schema_test.go` を新設し、`testdata/mysql/`、`testdata/mysqlmigrate/`、`testdata/mixed/` を使うテストを書く。完了の判定：`go test ./internal/analyze/sql/...` が通る
  - issue 6 のテーブルに、外部キーの辺とインデックスのノードとコメントができる
  - `ADD COLUMN ... AFTER` と `CHANGE` の結果が、列の順、名前、主キー、インデックスに反映される
  - 二つのテーブルの同じ名前のインデックスが、両方残る
  - 外部キーのない `customer_id` に、推定の外部キーの辺ができる
  - MySQL と PostgreSQL の出どころが並ぶリポジトリで、それぞれの方言で読まれる

## 3. DB 設計のページ

- [x] 3.1 `internal/designdoc/database.go` の見出し、ER 図、外部キーの列、制約の表を、表示名を使うように更新する。完了の判定：3.3 のテストが通る
- [x] 3.2 `internal/designdoc/domain.go` と `internal/summarize/database.go` のテーブル名を、表示名に更新する。完了の判定：既存のテストが変更なしで通る
- [x] 3.3 `internal/designdoc/database_test.go` にテストを足す。完了の判定：`go test ./internal/designdoc/...` が通る
  - MySQL のテーブルの見出し、ER 図、外部キーの表示に `public.` が現れない
  - テーブルを分けた MySQL の出どころで、ページのパスが `public.<テーブル名>.md`、見出しが `<テーブル名>` になる
  - スキーマ名を書いた MySQL のテーブルは、スキーマ名を付けて載る
- [x] 3.4 `README.md` の `internal/analyze/sql` の行と、`docs/design/design-docs.md` の対応する SQL の説明を更新する。完了の判定：目視

## 4. テストの確認

- [x] 4.1 `go vet ./...` を実行する。完了の判定：何も報告されない
- [x] 4.2 `go test ./...` を実行する。完了の判定：すべてのパッケージが `ok` になる
- [x] 4.3 `git status` で、既存の golden が変わっていないことを確かめる。完了の判定：`testdata` の既存の golden に差分がない
- [x] 4.4 issue 6 の SQL を置いたリポジトリで `generate --no-llm` を実行する。完了の判定：`design/database.md` に `orders` が載り、`key` の列がなく、飛ばした文の記載がない
- [x] 4.5 `go run ./cmd/repowiki generate . --out <一時ディレクトリ> --no-llm` で自分自身を生成する。完了の判定：終了コード 0
