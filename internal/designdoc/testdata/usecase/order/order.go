// Package order は注文のモデルと処理。
package order

import (
	"context"
	"errors"
)

// Order は一回の注文。
type Order struct {
	id    string
	Items []string
}

// ID は注文の ID を返す。
func (o Order) ID() string { return o.id }

// Validate は注文が受け付けられるかを確かめる。
func (o Order) Validate() error {
	if len(o.Items) == 0 {
		return errors.New("order has no items")
	}
	return nil
}

// Store は注文を保存する。
type Store interface {
	Save(ctx context.Context, o Order) error
}

// Service は注文の処理。
type Service struct{ Store Store }

// Create は注文を受け付けて保存する。
func (s *Service) Create(ctx context.Context, o Order) error {
	if err := o.Validate(); err != nil {
		return err
	}
	return s.Store.Save(ctx, o)
}

// Update は注文を検証して保存し直す。
func (s *Service) Update(ctx context.Context, o Order) error {
	if err := o.Validate(); err != nil {
		return err
	}
	return s.Store.Save(ctx, o)
}
