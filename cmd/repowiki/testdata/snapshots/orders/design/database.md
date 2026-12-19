# Database design

This page shows the ER diagram and table definitions built from the schema definition `db/schema.sql` (tables: 2).

## ER diagram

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

## Table definitions

### customers

Defined in [`db/schema.sql`](../../db/schema.sql#L1)

#### Columns

| Column | Type | NULL | Default | Key | Comment |
| --- | --- | --- | --- | --- | --- |
| `id` | `bigint unsigned` | No | `AUTO_INCREMENT` | PK |  |
| `name` | `varchar(255)` | No |  |  |  |

#### Indexes and constraints

| Name | Kind | Columns | Definition |
| --- | --- | --- | --- |
|  | Primary key | `id` |  |

### orders

Defined in [`db/schema.sql`](../../db/schema.sql#L7)

Comment: orders placed by customers

#### Columns

| Column | Type | NULL | Default | Key | Comment |
| --- | --- | --- | --- | --- | --- |
| `id` | `bigint unsigned` | No | `AUTO_INCREMENT` | PK |  |
| `customer_id` | `bigint unsigned` | No |  | FK → `customers.id` |  |
| `status` | `enum('pending', 'paid', 'shipped')` | No | `'pending'` |  |  |
| `created_at` | `datetime` | No | `CURRENT_TIMESTAMP` |  |  |

#### Indexes and constraints

| Name | Kind | Columns | Definition |
| --- | --- | --- | --- |
|  | Primary key | `id` |  |
| `fk_orders_customer` | Foreign key | `customer_id` | → `customers` (`id`) |
| [`idx_orders_customer_id`](../../db/schema.sql#L7) | Index | `customer_id` |  |
