// Package cart は shop のインターフェースを使う。
package cart

import "example.com/tt/shop"

// Checkout は注文を保存する。
func Checkout(s shop.Store) error { return s.Save(shop.Order{}) }
