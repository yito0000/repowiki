// Package deep は深い呼び出しの連なり。
package deep

func D1() { D2() }
func D2() { D3() }
func D3() { D4() }
func D4() { D5() }
func D5() { D6() }
func D6() { D7() }
func D7() {}
