# schema-analysis Specification

## Purpose
マイグレーション、スキーマ定義、ORM のモデルからテーブルの構造を組み立て、構造グラフに入れる。
後から足された列や消された列を取りこぼさないように、マイグレーションは順に適用した結果を使う。

## Requirements

### Requirement: マイグレーションを順に適用する

golang-migrate（`<番号>_<名前>.up.sql`）と goose（`-- +goose Up` の区切り）のマイグレーションを、番号の順に適用した結果としてテーブルを組み立てなければならない（SHALL）。
down のマイグレーションを適用してはならない（MUST NOT）。

#### Scenario: 後のマイグレーションで列を足す

- **WHEN** `000001_create_orders.up.sql` で `orders` を作り、`000002_add_status.up.sql` で `ALTER TABLE orders ADD COLUMN status text` を行う
- **THEN** `orders` のテーブルは `status` の列を持つ

#### Scenario: goose の区切り

- **WHEN** goose のマイグレーションのファイルに `-- +goose Up` と `-- +goose Down` の両方がある
- **THEN** `Up` の側の文だけが適用される

### Requirement: スキーマ定義と ORM のモデル

マイグレーションがなくスキーマ定義のファイルだけがある場合は、それを読んでテーブルを組み立てなければならない（SHALL）。
SQL がなく ORM のモデルだけがある場合は、struct タグ（`gorm`、`db`）からテーブルを組み立てなければならない（SHALL）。

#### Scenario: schema.sql だけがある

- **WHEN** `db/schema.sql` に `CREATE TABLE` がありマイグレーションがない
- **THEN** `schema.sql` からテーブルが組み立てられる

### Requirement: テーブルと列のノード

テーブル、列、インデックスをノードにし、テーブルの ID は `db:<スキーマの出どころ>#<スキーマ>.<テーブル>`、列の ID は `db:<スキーマの出どころ>#<スキーマ>.<テーブル>.<列>` としなければならない（SHALL）。
スキーマ名を書いていないテーブルは `public` としなければならない（SHALL）。
列の型、NULL の可否、既定値、主キーかどうかを属性に持たせ、列は定義の順を保たなければならない（SHALL）。

#### Scenario: サービスごとのマイグレーション

- **WHEN** `services/a/migrations` と `services/b/migrations` がどちらも `users` のテーブルを作る
- **THEN** `db:services/a/migrations#public.users` と `db:services/b/migrations#public.users` の二つのノードができる

### Requirement: 外部キーの辺

外部キー制約を、参照する列から参照される列への辺として入れなければならない（SHALL）。
列名からの推定による外部キーは、推定の属性を持つ辺として入れ、制約による辺と区別しなければならない（SHALL）。

#### Scenario: 制約のない customer_id

- **WHEN** `orders.customer_id` に外部キー制約がなく、`customers` のテーブルに `id` の主キーがある
- **THEN** `orders.customer_id` から `customers.id` への辺が、推定の属性を持って入る

### Requirement: テーブルと型の対応

ORM のモデル（`gorm` のタグ、`TableName` メソッド）と sqlc の生成型から、テーブルとそれを読み書きする Go の型を結ぶ辺を入れなければならない（SHALL）。

#### Scenario: sqlc の生成型

- **WHEN** sqlc が `orders` のテーブルから型 `Order` を生成している
- **THEN** `orders` のテーブルと型 `Order` を結ぶ辺がある

### Requirement: 解釈できない文

パーサが解釈できない文は飛ばし、スキーマの出どころごとに飛ばした文の数と位置を記録しなければならない（SHALL）。

#### Scenario: DO ブロック

- **WHEN** マイグレーションに `DO $$ ... $$;` のブロックがある
- **THEN** その文は飛ばされ、飛ばした文の数が 1 として記録される

### Requirement: DDL のコメント

`COMMENT ON TABLE` と `COMMENT ON COLUMN` のコメントを、テーブルと列のノードの属性に持たせなければならない（SHALL）。

#### Scenario: 列のコメント

- **WHEN** `COMMENT ON COLUMN orders.status IS '注文の状態'` がある
- **THEN** `orders.status` の列のノードは、コメント「注文の状態」を属性に持つ
