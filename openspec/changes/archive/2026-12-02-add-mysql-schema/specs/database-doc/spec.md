# Spec Delta

## ADDED Requirements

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
