# Proposal

## Why

テーブル定義書と ER 図は、ほぼすべてを事実として書ける設計書である（[設計書ごとの抽出](../../../docs/design/design-docs.md)）。
チームが手で保守しているテーブル定義書はマイグレーションに追従しなくなりやすく、コードから作り直せる価値が大きい。
roadmap の四番めの項目で、マイグレーションを持つ公開リポジトリを対象に確かめる。

## What Changes

- `internal/analyze/sql` を新設し、PostgreSQL の DDL（`CREATE TABLE`、`ALTER TABLE`、`CREATE INDEX` など）を自前のパーサで読む。パーサはインターフェースの裏に置く
- golang-migrate と goose のマイグレーションを順に適用した結果としてテーブルを組み立てる。マイグレーションがなければスキーマ定義を、SQL がなければ ORM のモデルの struct タグを読む
- テーブル、列、インデックスのノードと、外部キーの辺、テーブルと対応する Go の型を結ぶ辺を入れる
- `design/database.md` を作る。ER 図とテーブル定義書（列、インデックスと制約、対応する型、用途）を載せる
- テーブルが 15 を超えたらテーブルごとのページに分け、データベースが複数あればスキーマの出どころごとに分ける
- 列名から推定した外部キーは、設定で有効にしたときだけ点線で描く

## Capabilities

### New Capabilities

- `schema-analysis`: マイグレーション、スキーマ定義、ORM のモデルからテーブルの構造を組み立て、構造グラフに入れる
- `database-doc`: 設計書「DB 設計」のページの中身と分け方を扱う

### Modified Capabilities

なし

## Impact

- 新規パッケージ：`internal/analyze/sql`
- `internal/graph`：テーブル、列、インデックスのノードの種類と属性、外部キーの辺、テーブルと型の対応の辺を足す
- 評価の手順：正解のスキーマを得るために、評価のときだけ PostgreSQL と `pg_dump` を使う。本体は PostgreSQL に接続しない
- 前提：縦切りの五つの change と `add-architecture-design`（`pages.yaml` の記録と `--frozen` の扱い）
