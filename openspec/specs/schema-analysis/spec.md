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

### Requirement: SQL の方言の判定

スキーマの出どころごとに、すべてのファイルを合わせて、SQL の方言を PostgreSQL か MySQL に判定しなければならない（SHALL）。
文字列とコメントの外に MySQL に固有の書き方が一つでもあれば MySQL とし、なければ PostgreSQL としなければならない（SHALL）。
固有の書き方は、バッククォートの識別子、`AUTO_INCREMENT`、`ENGINE=`、整数型の `UNSIGNED`、列の定義の `ENUM(...)`、文字列を続けた `COMMENT` とする。

#### Scenario: バッククォートで囲んだ識別子

- **WHEN** スキーマ定義に ``CREATE TABLE `orders` (...)`` がある
- **THEN** MySQL と判定され、`orders` のテーブルのノードができる

#### Scenario: PostgreSQL のコメントの中のバッククォート

- **WHEN** PostgreSQL のマイグレーションの `--` のコメントと文字列にだけバッククォートがあり、`CREATE TYPE status AS ENUM ('a')` がある
- **THEN** PostgreSQL と判定される

#### Scenario: 出どころごとの方言

- **WHEN** `services/a/migrations` が MySQL の書き方で、`services/b/migrations` が PostgreSQL の書き方である
- **THEN** 二つの出どころは、それぞれの方言で読まれる

### Requirement: MySQL のテーブルの定義

MySQL と判定した出どころでは、`CREATE TABLE` の列、主キー、一意制約、外部キー、チェック制約と、テーブル定義の中の `KEY` と `INDEX` を読まなければならない（SHALL）。
`KEY` と `INDEX` を列として扱ってはならない（MUST NOT）。
列の型は `ENUM` の値の大文字と小文字を保ち、`AUTO_INCREMENT` と `ON UPDATE` は既定値の属性に含めなければならない（SHALL）。

#### Scenario: KEY とテーブルオプションのある定義

- **WHEN** `BIGINT UNSIGNED` の `id`、`ENUM('pending', 'paid')` の `status`、`KEY`、`FOREIGN KEY`、テーブルオプションを持つ `CREATE TABLE` がある
- **THEN** 列、主キー、外部キーの辺、インデックスのノードができ、飛ばした文は 0 である
- **THEN** `id` の型は `bigint unsigned`、既定値は `AUTO_INCREMENT` になる

#### Scenario: 長さを指定したキー

- **WHEN** 列 `name` に対して ``UNIQUE KEY `uk_name` (`name`(20))`` がある
- **THEN** `uk_name` の一意インデックスのノードができ、列は `name(20)` になる

#### Scenario: 別のテーブルの同じ名前のインデックス

- **WHEN** `orders` と `payments` がどちらも `idx_user_id` のインデックスを持つ
- **THEN** 二つのインデックスのノードができる

### Requirement: MySQL のコメント

MySQL と判定した出どころでは、テーブルオプションの `COMMENT` と列の `COMMENT` を、テーブルと列のノードのコメントの属性に持たせなければならない（SHALL）。

#### Scenario: テーブルと列のコメント

- **WHEN** `orders` に列の `COMMENT '注文の状態'` と、テーブルオプションの `COMMENT='顧客の注文'` がある
- **THEN** 列とテーブルのノードは、それぞれの文言をコメントの属性に持つ

### Requirement: MySQL の変更の適用

MySQL と判定した出どころでは、`ALTER TABLE` による列、キー、制約の追加、変更、削除と、`CREATE INDEX`、`DROP INDEX ... ON`、`RENAME TABLE` を順に適用しなければならない（SHALL）。
列の追加と変更の `FIRST` と `AFTER` は、列の順に反映しなければならない（SHALL）。

#### Scenario: 列を途中に足す

- **WHEN** 列が `id`、`note` の `orders` に ``ALTER TABLE `orders` ADD COLUMN `status` INT AFTER `id` `` を適用する
- **THEN** 列の順は `id`、`status`、`note` になる

#### Scenario: 列の名前と型を変える

- **WHEN** ``ALTER TABLE `orders` CHANGE `note` `memo` VARCHAR(255) NOT NULL COMMENT 'メモ'`` を適用する
- **THEN** 列 `note` は `memo` になり、型、NULL の可否、コメントが新しい定義になる

#### Scenario: トリガーの定義

- **WHEN** `DELIMITER` で区切った `CREATE TRIGGER` がある
- **THEN** 一つの定義が一つの飛ばした文として記録され、その後の文は読まれる
