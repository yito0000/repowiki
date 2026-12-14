# example.com/orders/seed

モジュール [example.com/orders](../../index.md)、ディレクトリ [seed](../../../../../../seed)

Package seed fills the database with sample data, from the seed command and from tests.

## 公開 API

| 宣言 | 種類 | 概要 |
| --- | --- | --- |
| [`func NewTestSeeder(tb testing.TB, s *store.Store) Seeder`](../../../../../../seed/testing.go#L17) | 関数 | NewTestSeeder returns a seeder that reports to the test. |
| [`type Quiet struct`](../../../../../../seed/seed.go#L39) | 型 | Quiet reports nothing. |
| [`func (Quiet) Helper()`](../../../../../../seed/seed.go#L41) | メソッド |  |
| [`func (Quiet) Logf(format string, args ...any)`](../../../../../../seed/seed.go#L42) | メソッド |  |
| [`type Reporter interface`](../../../../../../seed/seed.go#L11) | インターフェース | Reporter receives the progress. |
| [`type Seeder struct`](../../../../../../seed/seed.go#L17) | 型 | Seeder inserts the sample data. |
| [`func (s Seeder) Run(ctx context.Context) error`](../../../../../../seed/seed.go#L23) | メソッド | Run inserts the sample customers and their orders. |
| [`type T struct`](../../../../../../seed/testing.go#L11) | 型 | T reports to a test. |
| [`func (t T) Helper()`](../../../../../../seed/testing.go#L13) | メソッド |  |
| [`func (t T) Logf(format string, args ...any)`](../../../../../../seed/testing.go#L14) | メソッド |  |

## 依存先のパッケージ

| パッケージ | 種別 |
| --- | --- |
| `context` | 標準ライブラリ |
| [example.com/orders/store](../store/index.md) | リポジトリ内 |
| `testing` | 標準ライブラリ |

## ファイル

| ファイル | 行数 | 宣言 | 備考 |
| --- | --- | --- | --- |
| [seed.go](../../../../../../seed/seed.go#L1) | 42 | 6 |  |
| [testing.go](../../../../../../seed/testing.go#L1) | 19 | 4 |  |
