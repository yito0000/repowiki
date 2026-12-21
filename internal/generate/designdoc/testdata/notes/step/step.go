// Package step は、深さ 2 でどちらもその先を描かない二つの関数を持つ。
package step

func A() { C() }
func B() { C() }
func C() {}
