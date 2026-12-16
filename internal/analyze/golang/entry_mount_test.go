package golang

import "testing"

// chi の Mount は URL のパスを変えないので、Mount した ServeMux はパスを全体で書く。
// その登録に Mount の前置きを重ねて付けない（http.StripPrefix で渡したときだけ付ける。#35）。
func TestEntry_ChiMountServeMux(t *testing.T) {
	g := analyzeFixture(t, "entry", Options{}).Graph
	const api = "example.com/entry/api"
	checkRoutes(t, g, api+"#stdMux", map[string]string{
		"ANY /std/report": api + "#health",
	})
}

// chi の Mount の内側で http.StripPrefix に渡したとき、StripPrefix は URL のパスに残る前置きを全体で書くので、
// Mount の前置きを重ねない。二段なので前置きを特定できないものとする。
func TestEntry_ChiMountThenStripPrefix(t *testing.T) {
	g := analyzeFixture(t, "entry", Options{}).Graph
	const api = "example.com/entry/api"
	checkRoutes(t, g, api+"#chiThenStripMux", map[string]string{
		"ANY /api/v2/accounts": api + "#health",
	}, "ANY /api/v2/accounts")
}

// http.StripPrefix の内側で chi の Mount に ServeMux を渡したとき、ServeMux は StripPrefix が外した後のパスを全体で書くので、
// 外された前置きだけを付ける。二段なので前置きを特定できないものとする。
func TestEntry_StripPrefixThenChiMountServeMux(t *testing.T) {
	g := analyzeFixture(t, "entry", Options{}).Graph
	const api = "example.com/entry/api"
	checkRoutes(t, g, api+"#stripThenChiMux", map[string]string{
		"ANY /old/rep/daily": api + "#health",
	}, "ANY /old/rep/daily")
}
