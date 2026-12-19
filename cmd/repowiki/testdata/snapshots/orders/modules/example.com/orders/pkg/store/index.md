# example.com/orders/store

Module [example.com/orders](../../index.md), directory [store](../../../../../../store)

Package store reads and writes the orders in MySQL.

## Public API

| Declaration | Kind | Overview |
| --- | --- | --- |
| [`type Store struct`](../../../../../../store/store.go#L10) | Type | Store wraps the database. |
| [`func (s *Store) AddCustomer(ctx context.Context, name string) (int64, error)`](../../../../../../store/store.go#L13) | Method | AddCustomer inserts a customer and returns its ID. |
| [`func (s *Store) AddOrder(ctx context.Context, customerID int64) error`](../../../../../../store/store.go#L22) | Method | AddOrder inserts a pending order of the customer. |

## Imported packages

| Package | Origin |
| --- | --- |
| `context` | Standard library |
| `database/sql` | Standard library |

## Files

| File | Lines | Declarations | Remarks |
| --- | --- | --- | --- |
| [store.go](../../../../../../store/store.go#L1) | 25 | 3 |  |
