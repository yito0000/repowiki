// Package ship は shop を import し、shop の型を使うインターフェースを持つ。
package ship

import "example.com/tt/shop"

// Carrier は注文の品を送る。
type Carrier interface{ Send(o shop.Order) error }

// Deliver は空の注文を送る。
func Deliver(c Carrier) error { return c.Send(shop.Order{}) }
