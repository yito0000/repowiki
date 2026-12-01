# database-doc Specification

## Purpose
設計書「DB 設計」のページの中身と分け方を定める。
ER 図とテーブル定義書を事実から書き、LLM にはテーブルと列の用途の説明だけを書かせる。

## Requirements

### Requirement: DB 設計のページ

テーブルが一つ以上あれば `design/database.md` を作り、なければ作ってはならない（MUST NOT）。
テーブル定義書には、テーブルごとに列（名前、型、NULL の可否、既定値、主キー、外部キー）、インデックスと制約、対応する型を事実として書かなければならない（SHALL）。

#### Scenario: --no-llm で生成する

- **WHEN** マイグレーションを持つリポジトリで `generate --no-llm` を実行する
- **THEN** `design/database.md` に ER 図と、用途の列を除いたテーブル定義書が載る

### Requirement: 用途の説明

テーブルと列の用途は、DDL のコメントがあればそれを事実として載せ、なければ LLM が対応する型の使われ方から書いた説明を、表の説明の列に載せなければならない（SHALL）。

#### Scenario: コメントのある列とない列

- **WHEN** `orders.status` にだけ DDL のコメントがある
- **THEN** `status` の用途はコメントの文言で載り、ほかの列の用途は LLM の説明として、判断であることを示す列に載る

### Requirement: ER 図

ER 図は Mermaid の `erDiagram` で、外部キー制約の辺から関係を描かなければならない（SHALL）。
推定の外部キーは、既定では描いてはならず（MUST NOT）、`.repowiki/config.yaml` の `infer_foreign_keys: true` で有効にしたときだけ点線で描かなければならない（SHALL）。

#### Scenario: 推定の外部キーを有効にする

- **WHEN** 推定の外部キーを有効にして、制約のない `orders.customer_id` があるリポジトリを生成する
- **THEN** ER 図に `orders` と `customers` の関係が点線で描かれる

### Requirement: 図の大きさ

ER 図のテーブルの数が上限を超えたら、参照の多い順に上限まで載せ、残りのテーブルは図の下に一覧で示さなければならない（SHALL）。
データベースが複数あれば、先にデータベースごとに分けてから上限を当てなければならない（SHALL）。

#### Scenario: 40 のテーブル

- **WHEN** 一つのデータベースに 40 のテーブルがあり、上限が 30 である
- **THEN** ER 図には参照の多い 30 のテーブルが載り、残りの 10 は図の下に一覧で載る

### Requirement: ページの分け方

テーブルが 30 を超えるデータベースは、`database.md` を ER 図と目次のページにし、テーブル定義書を `design/database/<スキーマ>.<テーブル名>.md` に分けなければならない（SHALL）。
データベースが複数あれば、スキーマの出どころごとに `design/database/<出どころの slug>/` を切り、その下に同じ形で置かなければならない（SHALL）。
分けたことは `.repowiki/pages.yaml` の `split_databases` に記録し、テーブルが 30 以下に減っても分けたまま出さなければならない（SHALL）。

#### Scenario: テーブルが 40 ある

- **WHEN** 一つのデータベースに 40 のテーブルがある
- **THEN** `design/database.md` は ER 図と目次になり、各テーブルの定義書は `design/database/public.<テーブル名>.md` に出る

#### Scenario: テーブルが減る

- **WHEN** 前回分けたデータベースのテーブルが 12 に減る
- **THEN** テーブル定義書はテーブルごとのページのまま出る

### Requirement: 解釈できなかった文の表示

解釈できずに飛ばした文があれば、その数をスキーマの出どころごとにページに書かなければならない（SHALL）。

#### Scenario: 飛ばした文がある

- **WHEN** マイグレーションのうち 3 つの文を解釈できなかった
- **THEN** ページに、解釈できなかった文が 3 つあることが書かれる

### Requirement: MySQL のテーブルの名前

MySQL と判定した出どころのテーブルのうち、定義にスキーマ名が書かれていないものは、ページの見出し、ER 図、参照の表示でスキーマ名を付けずに載せなければならない（SHALL）。
ページのパスとノードの ID は、ほかの方言と同じ形にしなければならない（SHALL）。

#### Scenario: スキーマ名のないテーブル

- **WHEN** MySQL の ``CREATE TABLE `orders` `` からテーブル定義書を作る
- **THEN** 見出しと ER 図のテーブル名は `orders` になり、`public.orders` とは書かれない

#### Scenario: 表を分けたページ

- **WHEN** MySQL の出どころに 40 のテーブルがあり、`orders` がその一つである
- **THEN** `orders` の定義書は `design/database/public.orders.md` に出て、見出しは `orders` になる

#### Scenario: PostgreSQL のテーブル

- **WHEN** PostgreSQL の `CREATE TABLE orders` からテーブル定義書を作る
- **THEN** 見出しはこれまでと同じ `public.orders` になる
