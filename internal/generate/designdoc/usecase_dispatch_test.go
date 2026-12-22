package designdoc

import (
	"slices"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/generate/block"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/i18n"
)

func TestUseCasesPage_InterfaceHandler(t *testing.T) {
	g := ifaceHandlerGraph(t)
	p := UseCasesPage(UseCasesInput{Graph: g, Links: nopLinks{}, Depth: 5})
	if p == nil {
		t.Fatal("ページがない")
	}
	md := block.Write(p.Blocks)
	t.Run("入口からインターフェースのメソッドへ実線、そこから二つの実装へ点線が引かれる", func(t *testing.T) {
		for _, line := range []string{"participant p1 as api.Orders.List", "participant p2 as api.memOrders.List", "participant p5 as api.sqlOrders.List",
			"p0->>p1: List", "p1-->>p2: List", "p1-->>p5: List"} {
			if !strings.Contains(md, "  "+line+"\n") {
				t.Errorf("%q がない:\n%s", line, md)
			}
		}
	})
	t.Run("根拠はどれもグラフのノードで、インターフェースと二つの実装を含む", func(t *testing.T) {
		ev := findUseCase(t, UseCases(g, 5, i18n.Ja), "GET /orders").Evidence(g)
		for _, id := range ev {
			if _, ok := g.Node(id); !ok {
				t.Errorf("%s はノードでない", id)
			}
		}
		for _, id := range []string{ifaceAPI + "#Orders", ifaceAPI + "#memOrders.List", ifaceAPI + "#sqlOrders.List"} {
			if !slices.Contains(ev, id) {
				t.Errorf("%s が根拠にない: %v", id, ev)
			}
		}
	})
	t.Run("実装の候補を 1 段めと数える", func(t *testing.T) {
		impls := []string{ifaceAPI + "#memOrders.List", ifaceAPI + "#sqlOrders.List"}
		if u := findUseCase(t, UseCases(g, 1, i18n.Ja), "GET /orders"); !slices.Equal(u.Truncated, impls) || len(u.Calls) != 2 {
			t.Errorf("depth 1: truncated = %v, calls = %v", u.Truncated, u.Calls)
		}
		if u := findUseCase(t, UseCases(g, 2, i18n.Ja), "GET /orders"); !slices.Contains(u.Funcs, ifaceOrder+"#Check") {
			t.Errorf("depth 2: funcs = %v", u.Funcs)
		}
	})
	t.Run("候補から届かない関数には、ユースケースが引かれない", func(t *testing.T) {
		if reach := ReachingUseCases(g, UseCases(g, 5, i18n.Ja), ifaceAPI+"#Routes"); len(reach) != 0 {
			t.Errorf("reach = %v", reach)
		}
	})
}

func TestEndpointStart(t *testing.T) {
	const ep, fn, method = "endpoint", "m/api#Create", "m/api#Handler.Post"
	iface := func(cands ...string) graph.Edge {
		return graph.Edge{From: ep, To: method, Kind: graph.EdgeHandles, Data: graph.HandlesData{Interface: "m/api#Handler", Candidates: cands}}
	}
	for _, c := range []struct {
		name  string
		edges []graph.Edge
		want  string
		cands int
	}{
		{"実装の候補があれば、インターフェースのメソッドが起点になる", []graph.Edge{iface("m/api#a.Post", "m/api#b.Post")}, method, 2},
		{"実装の候補がなければ、起点がない", []graph.Edge{iface()}, "", 0},
		{"処理する関数が決まるハンドラがほかにあれば、それを優先する", []graph.Edge{iface("m/api#a.Post", "m/api#b.Post"), {From: ep, To: fn, Kind: graph.EdgeHandles}}, fn, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := graph.New()
			g.AddNode(graph.Node{ID: ep, Kind: graph.KindEndpoint})
			g.AddNode(graph.Node{ID: fn, Kind: graph.KindFunction})
			for _, e := range c.edges {
				g.AddEdge(e)
			}
			start, d := endpointStart(g, ep)
			if start != c.want || len(d.Candidates) != c.cands {
				t.Errorf("start = %q, dispatch = %+v", start, d)
			}
		})
	}
}
