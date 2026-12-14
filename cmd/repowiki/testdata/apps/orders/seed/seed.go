// Package seed fills the database with sample data, from the seed command and from tests.
package seed

import (
	"context"

	"example.com/orders/store"
)

// Reporter receives the progress.
type Reporter interface {
	Helper()
	Logf(format string, args ...any)
}

// Seeder inserts the sample data.
type Seeder struct {
	Store    *store.Store
	Reporter Reporter
}

// Run inserts the sample customers and their orders.
func (s Seeder) Run(ctx context.Context) error {
	s.Reporter.Helper()
	for _, name := range []string{"alice", "bob"} {
		id, err := s.Store.AddCustomer(ctx, name)
		if err != nil {
			return err
		}
		if err := s.Store.AddOrder(ctx, id); err != nil {
			return err
		}
		s.Reporter.Logf("seeded %s", name)
	}
	return nil
}

// Quiet reports nothing. The seed command uses it.
type Quiet struct{}

func (Quiet) Helper()                         {}
func (Quiet) Logf(format string, args ...any) {}
