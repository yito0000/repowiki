// Package order は型の参照の辺を確かめるための注文のモデル。
package order

import "time"

type Base struct{ ID string }

type Item struct{ SKU string }

type Customer struct{ Name string }

type Status int

type Event struct{ Name string }

type Order struct {
	Base
	Items    []*Item
	ByCode   map[string]Customer
	Events   chan Event
	PlacedAt time.Time
}

// Total は注文の合計を返す。
func (o *Order) Total(s Status) (Money, error) { return Money{}, nil }

type Money struct{ Amount int64 }
