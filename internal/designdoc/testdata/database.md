# DB 設計

golang-migrate のマイグレーション `db/migrations` から組み立てた 3 のテーブルの ER 図とテーブル定義書を示す。マイグレーション 3 本の up 側を番号の順に適用した結果である。

解釈できずに飛ばした文が 1 ある（[`000002_add_status.up.sql:5`](db/migrations/000002_add_status.up.sql)）。関数、トリガー、ビュー、DO ブロックなどで、テーブル定義書には反映していない。

## ER 図

```mermaid
erDiagram
  e0["public.customers"] {
    bigserial id PK
  }
  e1["public.order_items"] {
    bigserial id PK
    bigint order_id FK
  }
  e2["public.orders"] {
    bigserial id PK
  }
  e1 }o--|| e2 : "order_id"
```

## テーブル定義

### public.customers

定義：[`db/migrations/000001_create_orders.up.sql`](db/migrations/000001_create_orders.up.sql)

#### 列

| 列 | 型 | NULL | 既定値 | キー | コメント |
| --- | --- | --- | --- | --- | --- |
| `id` | `bigserial` | 不可 |  | PK |  |
| `name` | `text` | 不可 |  |  |  |

#### インデックスと制約

| 名前 | 種類 | 列 | 定義 |
| --- | --- | --- | --- |
|  | 主キー | `id` |  |

### public.order_items

定義：[`db/migrations/000010_add_items.up.sql`](db/migrations/000010_add_items.up.sql)

#### 列

| 列 | 型 | NULL | 既定値 | キー | コメント |
| --- | --- | --- | --- | --- | --- |
| `id` | `bigserial` | 不可 |  | PK |  |
| `order_id` | `bigint` | 不可 |  | FK → `public.orders.id` |  |
| `quantity` | `int` | 不可 |  |  |  |

#### インデックスと制約

| 名前 | 種類 | 列 | 定義 |
| --- | --- | --- | --- |
|  | 主キー | `id` |  |
|  | 外部キー | `order_id` | → `public.orders` (`id`) |
|  | チェック制約 |  | `quantity > 0` |

### public.orders

定義：[`db/migrations/000001_create_orders.up.sql`](db/migrations/000001_create_orders.up.sql)

#### 列

| 列 | 型 | NULL | 既定値 | キー | コメント |
| --- | --- | --- | --- | --- | --- |
| `id` | `bigserial` | 不可 |  | PK |  |
| `customer_id` | `bigint` | 不可 |  |  |  |
| `status` | `text` | 不可 | `'new'` |  | 注文の状態 |

#### インデックスと制約

| 名前 | 種類 | 列 | 定義 |
| --- | --- | --- | --- |
|  | 主キー | `id` |  |
| [`orders_status_idx`](db/migrations/000002_add_status.up.sql) | インデックス | `status` |  |
