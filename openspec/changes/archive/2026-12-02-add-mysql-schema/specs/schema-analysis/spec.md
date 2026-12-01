# Spec Delta

## ADDED Requirements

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
