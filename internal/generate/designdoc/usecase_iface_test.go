package designdoc

import (
	"context"
	"path/filepath"
	"slices"
	"testing"

	"github.com/yito0000/repowiki/internal/analyze/golang"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/i18n"
)

const (
	ifaceAPI   = "example.com/ifaceshop/api"
	ifaceOrder = "example.com/ifaceshop/order"
)

// ifaceHandlerGraph は testdata/ifacehandler を解析する。実装が二つあるインターフェースのメソッドを、ハンドラとして登録している。
func ifaceHandlerGraph(t *testing.T) *graph.Graph {
	t.Helper()
	res, err := golang.Analyze(context.Background(), golang.Options{RepoRoot: filepath.Join("testdata", "ifacehandler")})
	if err != nil {
		t.Fatal(err)
	}
	return res.Graph
}

// Issue #69：ハンドラの実装を一つに決められないエンドポイントが、ユースケースのページから黙って落ちていた。
// API 仕様のページは候補の実装を挙げており、シーケンス図も候補の呼び出しを点線で描く方針なので、ユースケースからも落とさない。
func TestUseCasesInterfaceHandler(t *testing.T) {
	g := ifaceHandlerGraph(t)
	impls := []string{ifaceAPI + "#memOrders.List", ifaceAPI + "#sqlOrders.List"}
	for _, id := range impls {
		if _, ok := g.Node(id); !ok {
			t.Fatalf("前提：実装のメソッド %s がグラフにない", id)
		}
	}
	eps := g.NodesOfKind(graph.KindEndpoint)
	if len(eps) != 1 {
		t.Fatalf("前提：エンドポイントが一つでない: %v", eps)
	}
	hs := g.Outgoing(eps[0].ID, graph.EdgeHandles)
	if len(hs) != 1 {
		t.Fatalf("前提：handles の辺が一つでない: %v", hs)
	}
	if hd, ok := graph.EdgeAttr[graph.HandlesData](hs[0]); !ok || !slices.Equal(hd.Candidates, impls) {
		t.Fatalf("前提：handles の辺がインターフェースのメソッドを指し、二つの実装を候補に持つはず: %+v", hs[0])
	}
	ucs := UseCases(g, 5, i18n.Ja)

	t.Run("実装が二つあるインターフェースのメソッドを登録したエンドポイントもユースケースになる", func(t *testing.T) {
		findUseCase(t, ucs, "GET /orders")
	})

	t.Run("どちらの実装も候補の呼び出しとして辿られ、その先の規則まで届く", func(t *testing.T) {
		u := findUseCase(t, ucs, "GET /orders")
		for _, impl := range impls {
			if !slices.ContainsFunc(u.Calls, func(e graph.Edge) bool { return e.To == impl && isCandidate(e) }) {
				t.Errorf("%s への候補の呼び出しがない: %v", impl, u.Calls)
			}
		}
		if !slices.Contains(u.Funcs, ifaceOrder+"#Check") {
			t.Errorf("実装の先の order.Check まで辿られていない: %v", u.Funcs)
		}
	})

	t.Run("ビジネスロジックの規則から、候補を経由して届くユースケースとして引ける", func(t *testing.T) {
		reach := ReachingUseCases(g, ucs, ifaceOrder+"#Check")
		i := slices.IndexFunc(reach, func(r RuleReach) bool { return r.UseCase.Title == "GET /orders" })
		if i < 0 {
			t.Fatalf("order.Check に届くユースケースに GET /orders がない: %v", reach)
		}
		if !reach[i].ViaCandidate {
			t.Errorf("インターフェースの実装を経由して届くのに、候補の経由と示されていない")
		}
	})

	t.Run("利用の流れの入口でも、ユースケースのページに節があると示される", func(t *testing.T) {
		for _, e := range UsageEntries(g, ucs) {
			if e.Title == "GET /orders" && !e.InUseCases {
				t.Errorf("GET /orders がユースケースのページにない入口として扱われている")
			}
		}
	})
}
