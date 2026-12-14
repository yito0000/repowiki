# example.com/orders/store

モジュール [example.com/orders](../../index.md)、ディレクトリ [store](../../../../../../store)

Package store reads and writes the orders in MySQL.

## 公開 API

| 宣言 | 種類 | 概要 |
| --- | --- | --- |
| [`type Store struct`](../../../../../../store/store.go#L10) | 型 | Store wraps the database. |
| [`func (s *Store) AddCustomer(ctx context.Context, name string) (int64, error)`](../../../../../../store/store.go#L13) | メソッド | AddCustomer inserts a customer and returns its ID. |
| [`func (s *Store) AddOrder(ctx context.Context, customerID int64) error`](../../../../../../store/store.go#L22) | メソッド | AddOrder inserts a pending order of the customer. |

## 依存先のパッケージ

| パッケージ | 種別 |
| --- | --- |
| `context` | 標準ライブラリ |
| `database/sql` | 標準ライブラリ |

## ファイル

| ファイル | 行数 | 宣言 | 備考 |
| --- | --- | --- | --- |
| [store.go](../../../../../../store/store.go#L1) | 25 | 3 |  |
