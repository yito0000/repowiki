// Package sub は、別のモジュールの shop のインターフェースを使う。
package sub

import "example.com/tt/shop"

// Checkout は注文を保存する。
func Checkout(s shop.Store) error { return s.Save(shop.Order{}) }
