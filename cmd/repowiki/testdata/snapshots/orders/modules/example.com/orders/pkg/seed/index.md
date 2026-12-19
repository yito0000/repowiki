# example.com/orders/seed

Module [example.com/orders](../../index.md), directory [seed](../../../../../../seed)

Package seed fills the database with sample data, from the seed command and from tests.

## Public API

| Declaration | Kind | Overview |
| --- | --- | --- |
| [`func NewTestSeeder(tb testing.TB, s *store.Store) Seeder`](../../../../../../seed/testing.go#L17) | Function | NewTestSeeder returns a seeder that reports to the test. |
| [`type Quiet struct`](../../../../../../seed/seed.go#L39) | Type | Quiet reports nothing. |
| [`func (Quiet) Helper()`](../../../../../../seed/seed.go#L41) | Method |  |
| [`func (Quiet) Logf(format string, args ...any)`](../../../../../../seed/seed.go#L42) | Method |  |
| [`type Reporter interface`](../../../../../../seed/seed.go#L11) | Interface | Reporter receives the progress. |
| [`type Seeder struct`](../../../../../../seed/seed.go#L17) | Type | Seeder inserts the sample data. |
| [`func (s Seeder) Run(ctx context.Context) error`](../../../../../../seed/seed.go#L23) | Method | Run inserts the sample customers and their orders. |
| [`type T struct`](../../../../../../seed/testing.go#L11) | Type | T reports to a test. |
| [`func (t T) Helper()`](../../../../../../seed/testing.go#L13) | Method |  |
| [`func (t T) Logf(format string, args ...any)`](../../../../../../seed/testing.go#L14) | Method |  |

## Imported packages

| Package | Origin |
| --- | --- |
| `context` | Standard library |
| [example.com/orders/store](../store/index.md) | This repository |
| `testing` | Standard library |

## Files

| File | Lines | Declarations | Remarks |
| --- | --- | --- | --- |
| [seed.go](../../../../../../seed/seed.go#L1) | 42 | 6 |  |
| [testing.go](../../../../../../seed/testing.go#L1) | 19 | 4 |  |
