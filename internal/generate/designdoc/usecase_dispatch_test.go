package designdoc

import (
	"context"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/analyze/golang"
	"github.com/yito0000/repowiki/internal/generate/block"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/i18n"
)

// ServeHTTP を持つインターフェース型の値を mux.Handle に渡す登録も、h.ServeHTTP を mux.HandleFunc に渡す登録と同じに載せる。
func TestUseCases_InterfaceValueHandler(t *testing.T) {
	const api = "example.com/handlervalue/api"
	res, err := golang.Analyze(context.Background(), golang.Options{RepoRoot: filepath.Join("..", "..", "analyze", "golang", "testdata", "handlervalue")})
	if err != nil {
		t.Fatal(err)
	}
	g := res.Graph
	ucs := UseCases(g, 5, i18n.Ja)
	for _, title := range []string{"GET /two", "GET /wrapped", "GET /field"} {
		u := findUseCase(t, ucs, title)
		if u.Start != api+"#Two" || !slices.Equal(u.Candidates, []string{api + "#TwoA.ServeHTTP", api + "#TwoB.ServeHTTP"}) {
			t.Errorf("%s: start = %q, candidates = %v", title, u.Start, u.Candidates)
		}
		for _, f := range []string{api + "#listA", api + "#listB"} {
			if !slices.Contains(u.Funcs, f) {
				t.Errorf("%s: %s がない: %v", title, f, u.Funcs)
			}
		}
	}
	page := block.Write(API(APIInput{Graph: g, Links: nopLinks{}}).Blocks)
	for path, want := range map[string][]string{
		"/two":      {"api.Two.ServeHTTP`](api/api.go)（インターフェース）", "候補：[`api.TwoA.ServeHTTP`](api/api.go)、[`api.TwoB.ServeHTTP`](api/api.go)"},
		"/uncalled": {"api.Uncalled.ServeHTTP`](api/api.go)（インターフェース）", "ハンドラの実装を一つに決められなかった |"},
		"/external": {"外部の"},
	} {
		var row string
		for _, l := range strings.Split(page, "\n") {
			if strings.Contains(l, "`"+path+"`") {
				row = l
			}
		}
		for _, w := range want {
			if !strings.Contains(row, w) {
				t.Errorf("%s に %q がない: %s", path, w, row)
			}
		}
	}
}

func TestUseCases_Candidates(t *testing.T) {
	g := ifaceHandlerGraph(t)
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
	t.Run("起点はグラフのノードで、処理するパッケージの宣言を指す", func(t *testing.T) {
		u := findUseCase(t, UseCases(g, 5, i18n.Ja), "GET /orders")
		n, _ := g.Node(u.Start)
		if dd, ok := graph.Data[*graph.DeclData](n); !ok || dd.Package != ifaceAPI {
			t.Errorf("start = %q (%+v)", u.Start, n)
		}
	})
	t.Run("入口の矢印には、インターフェースではなくメソッドの名前が書かれる", func(t *testing.T) {
		md := block.Write(UseCasesPage(UseCasesInput{Graph: g, Links: nopLinks{}, Depth: 5}).Blocks)
		if !regexp.MustCompile(`(?m)^\s*p0->>\w+: List$`).MatchString(md) {
			t.Error(md)
		}
	})
	t.Run("候補から届かない関数には、ユースケースが引かれない", func(t *testing.T) {
		if reach := ReachingUseCases(g, UseCases(g, 5, i18n.Ja), ifaceAPI+"#Routes"); len(reach) != 0 {
			t.Errorf("reach = %v", reach)
		}
	})
}

func TestEndpointStart(t *testing.T) {
	const ep, fn, handler = "endpoint", "m/api#Create", "m/api#Handler"
	iface := func(cands ...string) graph.Edge {
		return graph.Edge{From: ep, To: handler + ".Post", Kind: graph.EdgeHandles, Data: graph.HandlesData{Interface: handler, Candidates: cands}}
	}
	for _, c := range []struct {
		name  string
		edges []graph.Edge
		want  string
		cands int
	}{
		{"実装の候補があれば、宣言したインターフェースが起点になる", []graph.Edge{iface("m/api#a.Post", "m/api#b.Post")}, handler, 2},
		{"インターフェースのハンドラが複数あれば、最初のものが起点になる", []graph.Edge{iface("m/api#a.Post", "m/api#b.Post"),
			{From: ep, To: "m/api#Zoo.Post", Kind: graph.EdgeHandles, Data: graph.HandlesData{Interface: "m/api#Zoo", Candidates: []string{"m/api#c.Post"}}}}, handler, 2},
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
			start, cands := endpointStart(g, ep)
			if start != c.want || len(cands) != c.cands {
				t.Errorf("start = %q, cands = %v", start, cands)
			}
		})
	}
}

// ロギングなどで同じインターフェースの実装を包むと、候補が別の候補を呼ぶ。
func TestUseCases_CandidateCallsCandidate(t *testing.T) {
	const ep, iface, wrap, impl, step, check = "endpoint", "m/api#Orders", "m/api#logging.List", "m/api#sql.List", "m/api#step", "m/order#Check"
	g := graph.New()
	g.AddNode(graph.Node{ID: ep, Kind: graph.KindEndpoint, Data: &graph.EndpointData{Method: "GET", Path: "/orders"}})
	g.AddNode(graph.Node{ID: iface, Kind: graph.KindInterface})
	for _, id := range []string{wrap, impl} {
		g.AddNode(graph.Node{ID: id, Kind: graph.KindMethod})
	}
	for _, id := range []string{step, check} {
		g.AddNode(graph.Node{ID: id, Kind: graph.KindFunction})
	}
	g.AddEdge(graph.Edge{From: ep, To: iface + ".List", Kind: graph.EdgeHandles, Data: graph.HandlesData{Interface: iface, Candidates: []string{wrap, impl}}})
	g.AddEdge(graph.Edge{From: wrap, To: impl, Kind: graph.EdgeCalls, Data: graph.CallsData{Candidate: true}})
	g.AddEdge(graph.Edge{From: impl, To: step, Kind: graph.EdgeCalls, Data: graph.CallsData{}})
	g.AddEdge(graph.Edge{From: step, To: check, Kind: graph.EdgeCalls, Data: graph.CallsData{}})
	u := findUseCase(t, UseCases(g, 3, i18n.Ja), "GET /orders")
	t.Run("包まれた実装も 1 段めと数え、上限まで辿る", func(t *testing.T) {
		if !slices.Contains(u.Funcs, check) || len(u.Truncated) != 0 {
			t.Errorf("funcs = %v, truncated = %v", u.Funcs, u.Truncated)
		}
	})
	t.Run("候補から別の候補への呼び出しも残り、同じ辺は重ならない", func(t *testing.T) {
		var got []string
		for _, e := range u.Calls {
			got = append(got, e.From+" -> "+e.To)
		}
		want := []string{iface + " -> " + wrap, wrap + " -> " + impl, iface + " -> " + impl, impl + " -> " + step, step + " -> " + check}
		if !slices.Equal(got, want) {
			t.Errorf("calls = %v", got)
		}
	})
}
