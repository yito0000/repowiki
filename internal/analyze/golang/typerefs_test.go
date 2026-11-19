package golang

import (
	"testing"

	"github.com/yito0000/repowiki/internal/graph"
)

func TestTypeRefs(t *testing.T) {
	g := analyzeFixture(t, "typerefs", Options{}).Graph
	const p = "example.com/typerefs/order#"
	via := func(from, to string) (string, bool) {
		for _, e := range g.Outgoing(p+from, graph.EdgeTypeRef) {
			if e.To == to {
				d, _ := graph.EdgeAttr[graph.TypeRefData](e)
				return d.Via, true
			}
		}
		return "", false
	}
	cases := []struct {
		name, from, to, via string
	}{
		{"Items []*Item のフィールドから Item への辺がある", "Order", p + "Item", graph.TypeRefField},
		{"マップの値の型にも辺がある", "Order", p + "Customer", graph.TypeRefField},
		{"チャネルの要素の型にも辺がある", "Order", p + "Event", graph.TypeRefField},
		{"埋め込んだ型には埋め込みの属性を持つ辺がある", "Order", p + "Base", graph.TypeRefEmbed},
		{"メソッドの引数の型にはシグネチャの属性を持つ辺がある", "Order", p + "Status", graph.TypeRefSignature},
		{"メソッドの戻り値の型にはシグネチャの属性を持つ辺がある", "Order", p + "Money", graph.TypeRefSignature},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got, ok := via(c.from, c.to); !ok || got != c.via {
				t.Errorf("via = %q, %v; want %q", got, ok, c.via)
			}
		})
	}
	t.Run("標準ライブラリの型 time.Time への辺はない", func(t *testing.T) {
		if _, ok := via("Order", "time#Time"); ok {
			t.Error("edge to time.Time")
		}
	})
}
