// Package order は注文の規則。
package order

import "errors"

// Order は注文。
type Order struct{ Qty int }

// Check は注文の数量を検証する。
func Check(o Order) error {
	if o.Qty <= 0 {
		return errors.New("qty must be positive")
	}
	return nil
}
