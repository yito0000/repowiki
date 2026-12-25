// Package shop は、メソッドの引数に自分のパッケージの型を使うインターフェースを持つ。
package shop

// Order は注文。
type Order struct{ ID int64 }

// Store は注文を保存する。
type Store interface{ Save(o Order) error }
