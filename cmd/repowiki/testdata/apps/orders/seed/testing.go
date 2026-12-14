package seed

import (
	"testing"

	"example.com/orders/store"
)

// T reports to a test. It is not in a _test.go file so that the tests of other packages can use it.
// #16 (open): the use case of the seed command should not reach it, but it does today.
type T struct{ TB testing.TB }

func (t T) Helper()                         { t.TB.Helper() }
func (t T) Logf(format string, args ...any) { t.TB.Logf(format, args...) }

// NewTestSeeder returns a seeder that reports to the test.
func NewTestSeeder(tb testing.TB, s *store.Store) Seeder {
	return Seeder{Store: s, Reporter: T{TB: tb}}
}
