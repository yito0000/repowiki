# Proposal

## Why

テーブル定義書と ER 図は、ほぼすべてを事実として書ける設計書である（[設計書ごとの抽出](../../../docs/design/design-docs.md)）。
チームが手で保守しているテーブル定義書はマイグレーションに追従しなくなりやすく、コードから作り直せる価値が大きい。
roadmap の四番めの項目で、マイグレーションを持つ公開リポジトリを対象に確かめる。

## What Changes

- `internal/analyze/sql` を新設し、PostgreSQL の DDL（`CREATE TABLE`、`ALTER TABLE`、`CREATE INDEX` など）を自前のパーサで読む。
  パーサはインターフェースの裏に置く
- golang-migrate と goose のマイグレーションを順に適用した結果としてテーブルを組み立てる。
  マイグレーションがなければスキーマ定義を、SQL がなければ ORM のモデルの struct タグを読む
- テーブル、列、インデックスのノードと、外部キーの辺、テーブルと対応する Go の型を結ぶ辺を入れる
- `design/database.md` を作る。ER 図とテーブル定義書（列、インデックスと制約、対応する型、用途）を載せる
- テーブルが 15 を超えたらテーブルごとのページに分け、データベースが複数あればスキーマの出どころごとに分ける
- 列名から推定した外部キーは、`.repowiki/config.yaml` の `infer_foreign_keys: true` のときだけ点線で描く

## Non-goals

- PostgreSQL 以外の方言（MySQL、SQLite）と、Atlas の宣言的なスキーマ
- データベースに接続してスキーマを読むこと。本体は PostgreSQL に接続しない
- `DO` ブロック、関数、トリガー、ビューの定義の解釈。数と位置を記録して飛ばす
- WebAssembly 版の libpg_query への差し替え。評価で 5% を超えたときに別の change で行う
- マイグレーションの down 側の読み取り。up 側だけを順に適用する

## Capabilities

### New Capabilities

- `schema-analysis`: マイグレーション、スキーマ定義、ORM のモデルからテーブルの構造を組み立て、構造グラフに入れる
- `database-doc`: 設計書「DB 設計」のページの中身と分け方を扱う

### Modified Capabilities

なし

## Impact

- 新設ファイル:
  - `internal/analyze/sql/parser.go`（`DDLParser` のインターフェースと文の型）、`internal/analyze/sql/pgparse.go`（自前のパーサ）
  - `internal/analyze/sql/migrate.go`（golang-migrate と goose の見つけ方と適用の順序）、`internal/analyze/sql/schema.go`（テーブルの組み立てとノード）
  - `internal/analyze/sql/orm.go`（`gorm` と `db` のタグ、sqlc の生成型との対応）
  - `internal/analyze/sql/testdata/`（マイグレーション、`schema.sql`、ORM のモデル）
  - `internal/designdoc/database.go`（DB 設計のページ）、`internal/summarize/database.go`（用途の説明の呼び出し）
  - `scripts/eval/ddl/`（評価の手順。`go test` には含めない）
- 更新ファイル:
  - `internal/graph/graph.go`、`internal/graph/data.go`、`internal/graph/id.go`（ノードの種類 `table`、`column`、`index`、辺の種類 `foreign-key`、`maps-to`）
  - `cmd/repowiki/check.go` の `analyzeRepo`（sql の解析を呼ぶ）、`cmd/repowiki/llm.go`（用途の説明の呼び出し）、`cmd/repowiki/main.go`（ページの分け方の記録）
  - `internal/config/config.go`（`infer_foreign_keys`）、`internal/render/summaries.go`（`pages.yaml` に `split_databases` を足す）
  - `internal/render/site.go`（`database.md` とテーブルごとのページを足す）
  - `README.md`（構成の一覧、設定の例、出力されるページ）
- golden の再生成: `internal/designdoc/testdata/database*.md` を新設する。`internal/render/testdata/golden` は対象にテーブルがないので変わらない
- 出力・設定の形の変更:
  - wiki に `design/database.md` と、分けた場合の `design/database/<スキーマ>.<テーブル>.md`、`design/database/<出どころ>/` が増える
  - `.repowiki/config.yaml` に `infer_foreign_keys`（既定 `false`）が増える
  - `.repowiki/pages.yaml` に `split_databases`（分けたスキーマの出どころの一覧）が増える
- 後続 proposal への引き継ぎ:
  - テーブルと型の対応の辺 `maps-to` は `add-domain-model-doc` が候補の型の手がかりに使う
  - `DDLParser` のインターフェースは、WebAssembly 版に差し替える change の差し替え点として残す
  - 15 の閾値は 4.3 の結果で見直し、変えた場合は `docs/design/roadmap.md` の未決事項を更新する
- 前提：実装済みの縦切りの五つの change と `add-architecture-design`（`pages.yaml` の記録と `--frozen` の扱い）
