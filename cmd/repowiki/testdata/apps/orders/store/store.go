// Package store reads and writes the orders in MySQL.
package store

import (
	"context"
	"database/sql"
)

// Store wraps the database.
type Store struct{ DB *sql.DB }

// AddCustomer inserts a customer and returns its ID.
func (s *Store) AddCustomer(ctx context.Context, name string) (int64, error) {
	res, err := s.DB.ExecContext(ctx, "INSERT INTO customers (name) VALUES (?)", name)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// AddOrder inserts a pending order of the customer.
func (s *Store) AddOrder(ctx context.Context, customerID int64) error {
	_, err := s.DB.ExecContext(ctx, "INSERT INTO orders (customer_id) VALUES (?)", customerID)
	return err
}
