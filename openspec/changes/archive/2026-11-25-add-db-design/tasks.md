# Tasks

## 1. DDL の解析

- [x] 1.1 `internal/graph/graph.go` と `internal/graph/data.go` を更新し、ノードの種類 `table`、`column`、`index` と属性、辺の種類 `foreign-key`、`maps-to` を足す。完了の判定：`go build ./...` が通る
- [x] 1.2 `internal/graph/id.go` を更新し、スキーマの出どころを含むテーブルと列の ID を作る関数を足す。完了の判定：`go build ./...` が通る
- [x] 1.3 `internal/graph/graph_test.go` に直列化のテストを足す。完了の判定：`go test ./internal/graph/...` が通る
  - 列の定義の順が直列化の後も保たれる
  - 出どころの違う同名のテーブルの ID が衝突しない
- [x] 1.4 `internal/analyze/sql/parser.go` を新設し、`DDLParser` のインターフェースと文の型を定義する。完了の判定：`go build ./...` が通る
- [x] 1.5 `internal/analyze/sql/pgparse.go` を新設し、`CREATE TABLE`、`ALTER TABLE`、`CREATE INDEX`、`COMMENT ON` を読む。解釈できない文は数と位置を記録して飛ばす。完了の判定：1.6 のテストが通る
- [x] 1.6 `internal/analyze/sql/pgparse_test.go` を新設し、文ごとのテーブル駆動テストを書く。完了の判定：`go test ./internal/analyze/sql/...` が通る
  - 列、型、NULL の可否、既定値、主キー、一意制約、外部キーが読める
  - `ALTER TABLE ... ADD COLUMN` と `DROP COLUMN` が読める
  - `COMMENT ON COLUMN` が列のコメントになる
  - `DO` ブロックは飛ばされ、数と位置が記録される

## 2. テーブルの組み立て

- [x] 2.1 `internal/analyze/sql/migrate.go` を新設し、golang-migrate と goose のマイグレーションの見つけ方と適用の順序を実装する。完了の判定：2.2 のテストが通る
- [x] 2.2 `internal/analyze/sql/migrate_test.go` を新設し、`internal/analyze/sql/testdata/migrate/` と `testdata/goose/` でテストする。完了の判定：`go test ./internal/analyze/sql/...` が通る
  - 後のマイグレーションで足した列が、テーブルの最後の列として入る
  - goose の `-- +goose Up` と `-- +goose Down` の区切りで、up 側だけが適用される
- [x] 2.3 `internal/analyze/sql/schema.go` を新設し、テーブル、列、インデックスのノードと外部キーの辺を構造グラフに入れる。完了の判定：2.4 のテストが通る
- [x] 2.4 `internal/analyze/sql/schema_test.go` を新設する。完了の判定：`go test ./internal/analyze/sql/...` が通る
  - `schema.sql` だけがあるリポジトリで、テーブルが組み立てられる
  - サービスごとのマイグレーションで、出どころの違うテーブルが別のノードになる
- [x] 2.5 `internal/analyze/sql/orm.go` を新設し、ORM のモデル（`gorm` と `db` のタグ、`TableName` メソッド）と sqlc の生成型から `maps-to` の辺を張り、列名から外部キーを推定する。完了の判定：2.6 のテストが通る
- [x] 2.6 `internal/analyze/sql/orm_test.go` を新設する。完了の判定：`go test ./internal/analyze/sql/...` が通る
  - SQL がなく ORM のモデルだけがあるとき、struct タグからテーブルが組み立てられる
  - sqlc の生成型とテーブルが結ばれる
  - 制約のない `orders.customer_id` から、推定の外部キーが属性付きで入る
- [x] 2.7 `cmd/repowiki/check.go` の `analyzeRepo` を更新し、sql の解析を呼ぶ。完了の判定：`go test ./cmd/repowiki/...` が通る

## 3. DB 設計のページ

- [x] 3.1 `internal/config/config.go` を更新し、`infer_foreign_keys`（既定 `false`）を読む。完了の判定：`internal/config/config_test.go` に足したテストが通る
- [x] 3.2 `internal/designdoc/database.go` を新設し、テーブル定義書と ER 図を事実から書き出す。完了の判定：3.5 のテストが通る
- [x] 3.3 `internal/summarize/database.go` を新設し、DDL のコメントがないテーブルの用途の説明を書かせる。キャッシュキーは design.md のとおりにする。完了の判定：3.6 のテストが通る
- [x] 3.4 `internal/render/summaries.go` を更新し、`pages.yaml` の `split_databases` を読み書きする。完了の判定：`go test ./internal/render/...` が通る
- [x] 3.5 `internal/designdoc/database_test.go` を新設し、golden を `internal/designdoc/testdata/database.md` に置く。完了の判定：`go test ./internal/designdoc/...` が通る
  - `--no-llm` では、用途の列が DDL のコメントだけで埋まる
  - 推定の外部キーは既定では描かれず、`infer_foreign_keys: true` で点線になる
  - 40 のテーブルで上限が 30 のとき、参照の多い 30 が図に載り、残りの 10 が図の下に一覧で載る
  - 20 のテーブルで、`database.md` が ER 図と目次になり、テーブルごとのページが出る
  - 前回分けたデータベースのテーブルが 12 に減っても、分けたまま出る
  - データベースが二つあると、`design/database/<出どころ>/` に分かれる
  - 飛ばした文があると、その数がページに出る
- [x] 3.6 `internal/summarize/summarize_test.go` に、偽の LLM の実装で用途の説明を確かめるテストを足す。完了の判定：`go test ./internal/summarize/...` が通る
  - コメントのある列は LLM に渡されない
  - 列を一つ足すと、そのデータベースの説明だけが作り直される
- [x] 3.7 `cmd/repowiki/llm.go` と `cmd/repowiki/main.go` を更新し、用途の説明の呼び出しと、`--frozen` で `split_databases` を書き換えない扱いを足す。完了の判定：`go test ./cmd/repowiki/...` が通る
- [x] 3.8 `internal/render/site.go` を更新し、DB 設計のページを足す。完了の判定：`go build ./...` が通る
- [x] 3.9 `go test ./internal/designdoc/... ./internal/render/... -update` で golden を再生成する。完了の判定：`git diff internal/designdoc/testdata internal/render/testdata` の差分が `database*.md` の追加だけである
- [x] 3.10 `README.md` の構成の一覧に `internal/analyze/sql` を、設定の例に `infer_foreign_keys` を、使い方に `design/database.md` を足す。完了の判定：目視

## 4. 評価と結合の確認

- [x] 4.1 `scripts/eval/ddl/` に、PostgreSQL に適用した正解と自前のパーサの結果を比べる評価のスクリプトを作る。完了の判定：手元の PostgreSQL で一つのリポジトリについて形を誤ったテーブルの数が出る
- [x] 4.2 4.1 のスクリプトを公開リポジトリ 5〜10 個で動かす。完了の判定：形を誤ったテーブルの割合と誤りの原因の構文が design.md にある
- [x] 4.3 4.2 の割合が 5% を超えた場合、飛ばす規則を足すか WebAssembly 版に差し替えるかを決める。完了の判定：決めた理由が design.md にある（5% 以下なら、その旨を書く）
- [x] 4.4 公開リポジトリの出力を読み、ページを分けるテーブル数 15 が妥当かを確かめる。完了の判定：目視の結果と、変える場合の新しい値が design.md にある

## 5. テストの確認

- [x] 5.1 `go vet ./...` を実行する。完了の判定：何も報告されない
- [x] 5.2 `go test ./...` を実行する。完了の判定：すべてのパッケージが `ok` になる
- [x] 5.3 `go run ./cmd/repowiki generate . --out <一時ディレクトリ> --no-llm` で自分自身を生成する。完了の判定：終了コード 0 で、テーブルのない自分自身では `design/database.md` が作られない
