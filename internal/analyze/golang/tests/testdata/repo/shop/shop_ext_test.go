package shop_test

import (
	"example.com/tt/ship"
	"example.com/tt/shop"
)

type extStore struct{}

func (*extStore) Save(shop.Order) error { return nil }

// fakeCarrier は、shop を import する別のパッケージのインターフェースを実装する。
type fakeCarrier struct{}

func (fakeCarrier) Send(shop.Order) error { return nil }

var _ = ship.Deliver(fakeCarrier{})
