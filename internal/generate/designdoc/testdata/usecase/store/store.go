// Package store は注文の保存先。
package store

import (
	"context"
	"database/sql"

	"example.com/shop/order"
)

type memStore struct{}

func (memStore) Save(ctx context.Context, o order.Order) error { return nil }

type sqlStore struct{ db *sql.DB }

func (s sqlStore) Save(ctx context.Context, o order.Order) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO orders DEFAULT VALUES")
	return err
}

// New は保存先を返す。
func New(db *sql.DB, mem bool) order.Store {
	if mem {
		return memStore{}
	}
	return sqlStore{db: db}
}
