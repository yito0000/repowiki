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
