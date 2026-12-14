# DB 設計

スキーマ定義 `db/schema.sql` から組み立てた 2 のテーブルの ER 図とテーブル定義書を示す。

## ER 図

```mermaid
erDiagram
  e0["customers"] {
    bigint_unsigned id PK
  }
  e1["orders"] {
    bigint_unsigned id PK
    bigint_unsigned customer_id FK
  }
  e1 }o--|| e0 : "customer_id"
```

## テーブル定義

### customers

定義：[`db/schema.sql`](../../db/schema.sql#L1)

#### 列

| 列 | 型 | NULL | 既定値 | キー | コメント |
| --- | --- | --- | --- | --- | --- |
| `id` | `bigint unsigned` | 不可 | `AUTO_INCREMENT` | PK |  |
| `name` | `varchar(255)` | 不可 |  |  |  |

#### インデックスと制約

| 名前 | 種類 | 列 | 定義 |
| --- | --- | --- | --- |
|  | 主キー | `id` |  |

### orders

定義：[`db/schema.sql`](../../db/schema.sql#L7)

コメント：orders placed by customers

#### 列

| 列 | 型 | NULL | 既定値 | キー | コメント |
| --- | --- | --- | --- | --- | --- |
| `id` | `bigint unsigned` | 不可 | `AUTO_INCREMENT` | PK |  |
| `customer_id` | `bigint unsigned` | 不可 |  | FK → `customers.id` |  |
| `status` | `enum('pending', 'paid', 'shipped')` | 不可 | `'pending'` |  |  |
| `created_at` | `datetime` | 不可 | `CURRENT_TIMESTAMP` |  |  |

#### インデックスと制約

| 名前 | 種類 | 列 | 定義 |
| --- | --- | --- | --- |
|  | 主キー | `id` |  |
| `fk_orders_customer` | 外部キー | `customer_id` | → `customers` (`id`) |
| [`idx_orders_customer_id`](../../db/schema.sql#L7) | インデックス | `customer_id` |  |
