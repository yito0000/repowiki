package summarize

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/analyze/golang"
	"github.com/yito0000/repowiki/internal/generate/designdoc"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/i18n"
)

// 実装の決まらないハンドラの辺の先はノードでないので、インターフェースのパッケージを関係するパッケージとする。
func TestRelatedPackages_InterfaceHandler(t *testing.T) {
	const ep, iface = "http:m/web#routes GET /h", "m/api#Handler"
	g := graph.New()
	g.AddNode(graph.Node{ID: iface, Kind: graph.KindInterface, Data: &graph.DeclData{Package: "m/api"}})
	g.AddNode(graph.Node{ID: "m/web#routes", Kind: graph.KindFunction, Data: &graph.DeclData{Package: "m/web"}})
	g.AddNode(graph.Node{ID: ep, Kind: graph.KindEndpoint, Data: &graph.EndpointData{Method: "GET", Path: "/h", Registrar: "m/web#routes"}})
	g.AddEdge(graph.Edge{From: ep, To: iface + ".ServeHTTP", Kind: graph.EdgeHandles, Data: graph.HandlesData{Interface: iface}})
	if got := relatedPackages(g, []string{ep}); !slices.Equal(got, []string{"m/api", "m/web"}) {
		t.Errorf("packages = %v", got)
	}
}

func TestUseCasePrompt_InterfaceHandler(t *testing.T) {
	res, err := golang.Analyze(context.Background(), golang.Options{RepoRoot: filepath.Join("..", "designdoc", "testdata", "ifacehandler")})
	if err != nil {
		t.Fatal(err)
	}
	g := res.Graph
	const api = "example.com/ifaceshop/api"
	u := useCase(t, designdoc.UseCases(g, 5, i18n.Ja), "GET /orders")
	opts := Options{Graph: g, Models: Models{Page: "opus"}, Language: "ja"}
	prompt, _, allowed, key := UseCasePrompt(opts, Glossary{}, []designdoc.UseCase{u}, nil, 5)
	t.Run("二つの実装への辺が候補として示され、ソースも渡される", func(t *testing.T) {
		for _, impl := range []string{api + "#memOrders.List", api + "#sqlOrders.List"} {
			if !strings.Contains(prompt, "- "+api+"#Orders -> "+impl+" (candidate") || !strings.Contains(prompt, "Function id="+impl+"\n") {
				t.Errorf("%s がプロンプトにない:\n%s", impl, prompt)
			}
		}
	})
	t.Run("インターフェースの宣言が渡される", func(t *testing.T) {
		if !strings.Contains(prompt, "Function id="+api+"#Orders\n") || !strings.Contains(prompt, "type Orders interface") {
			t.Error(prompt)
		}
	})
	t.Run("根拠に使ってよい ID はどれもグラフのノードである", func(t *testing.T) {
		for _, id := range allowed {
			if _, ok := g.Node(id); !ok {
				t.Errorf("%s はノードでない", id)
			}
		}
	})
	t.Run("実装の候補が変わるとキャッシュキーの部品が変わる", func(t *testing.T) {
		one := u
		one.Calls = u.Calls[1:]
		if _, _, _, k := UseCasePrompt(opts, Glossary{}, []designdoc.UseCase{one}, nil, 5); slices.Equal(k, key) {
			t.Error("キーの部品が同じ")
		}
	})
	t.Run("起点のパッケージはインターフェースのパッケージになる", func(t *testing.T) {
		if p := pkgOfDecl(g, u.Start); p != api {
			t.Errorf("pkg = %q", p)
		}
	})
}
