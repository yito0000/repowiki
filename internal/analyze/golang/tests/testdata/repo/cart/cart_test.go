package cart

import "example.com/tt/shop"

type fakeStore struct{}

func (fakeStore) Save(shop.Order) error { return nil }
