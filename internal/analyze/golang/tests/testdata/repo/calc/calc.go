// Package calc はテストの構造を確かめるための本体。
package calc

import "errors"

// Run は 1 を返す。
func Run() int { return 1 }

// Parse は文字列を数にする。
func Parse(s string) (int, error) {
	if len(s) == 0 {
		return 0, errors.New("empty")
	}
	return len(s), nil
}

// Store は値を取り出す。
type Store interface{ Get(key string) string }

// Lookup は Store から値を取り出す。
func Lookup(s Store, key string) string { return s.Get(key) }
