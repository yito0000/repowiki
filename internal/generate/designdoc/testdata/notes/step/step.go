// Package step は、leaf の呼び出しまでの段数が違う関数を持つ。
package step

import "example.com/notes/leaf"

func A() { C() }
func B() { C() }
func C() { leaf.L() }
func D() { leaf.L() }
