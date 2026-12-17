package summarize

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/cache"
)

func TestUndefinedEndpoints_InterfaceHandler(t *testing.T) {
	g := graph.New()
	const pkg = "example.com/mod/api"
	g.AddNode(graph.Node{ID: pkg + "#Handler", Kind: graph.KindInterface, Name: "Handler", Data: &graph.DeclData{Package: pkg}})
	id := graph.EndpointID(pkg+"#Routes", "POST", "/items")
	g.AddNode(graph.Node{ID: id, Kind: graph.KindEndpoint, Data: &graph.EndpointData{Method: "POST", Path: "/items", Registrar: pkg + "#Routes"}})
	g.AddEdge(graph.Edge{From: id, To: pkg + "#Handler.Post", Kind: graph.EdgeHandles, Data: graph.HandlesData{Interface: pkg + "#Handler"}})
	if got := UndefinedEndpoints(g); len(got) != 0 {
		t.Errorf("an endpoint without a single implementation must not be described: %v", got)
	}
}

func TestRepoHandlers_TypeHandler(t *testing.T) {
	g := graph.New()
	const pkg = "example.com/mod/api"
	typ, method := pkg+"#files", pkg+"#files.ServeHTTP"
	g.AddNode(graph.Node{ID: typ, Kind: graph.KindType, Name: "files", Data: &graph.DeclData{Package: pkg, Source: "type files struct{}"}})
	g.AddNode(graph.Node{ID: method, Kind: graph.KindMethod, Name: "files.ServeHTTP", Data: &graph.DeclData{Package: pkg, Source: "func (files) ServeHTTP(w http.ResponseWriter, r *http.Request) {}"}})
	plain := pkg + "#plain"
	g.AddNode(graph.Node{ID: plain, Kind: graph.KindType, Name: "plain", Data: &graph.DeclData{Package: pkg, Source: "type plain struct{}"}})
	for to, want := range map[string]string{typ: method, plain: plain} {
		id := graph.EndpointID(pkg+"#Routes", "GET", "/"+to)
		g.AddNode(graph.Node{ID: id, Kind: graph.KindEndpoint, Data: &graph.EndpointData{Method: "GET", Path: "/" + to, Registrar: pkg + "#Routes"}})
		g.AddEdge(graph.Edge{From: id, To: to, Kind: graph.EdgeHandles})
		if hs := repoHandlers(g, id); len(hs) != 1 || hs[0].ID != want {
			t.Errorf("%s: handlers = %v, want %s", to, hs, want)
		}
	}
}

func TestDescribeEndpoints(t *testing.T) {
	g := graph.New()
	h := "example.com/mod/api#createOrder"
	g.AddNode(graph.Node{ID: h, Kind: graph.KindFunction, Name: "createOrder", Data: &graph.DeclData{Package: "example.com/mod/api", Source: "func createOrder(w http.ResponseWriter, r *http.Request) {}"}})
	post := graph.EndpointID("example.com/mod/api#Routes", "POST", "/orders")
	get := graph.EndpointID("example.com/mod/api#Routes", "GET", "/orders")
	for _, id := range []string{post, get} {
		g.AddNode(graph.Node{ID: id, Kind: graph.KindEndpoint, Data: &graph.EndpointData{Method: strings.Fields(id)[1], Path: "/orders", Registrar: "example.com/mod/api#Routes"}})
		g.AddEdge(graph.Edge{From: id, To: h, Kind: graph.EdgeHandles})
	}
	op := graph.APIOperationID("api/openapi.yaml", "GET", "/orders")
	g.AddNode(graph.Node{ID: op, Kind: graph.KindAPIOperation, Data: &graph.APIOperationData{Method: "GET", Path: "/orders"}})
	g.AddEdge(graph.Edge{From: op, To: get, Kind: graph.EdgeSpecifies})

	repo := t.TempDir()
	fake := &recorder{}
	opts := Options{Client: fake, Store: &cache.Store{Root: filepath.Join(repo, ".repowiki")}, Models: Models{Page: "opus"}}
	res := DescribeEndpoints(context.Background(), opts, g)
	if res.Calls != 1 || len(res.Failed) != 0 {
		t.Fatalf("result = %+v", res)
	}
	checkPromptGolden(t, "api", fake.calls[0].Prompt)
	t.Run("OpenAPI のない POST /orders の説明の根拠がハンドラになる", func(t *testing.T) {
		if b := res.Endpoints[post]; len(b) != 1 || !slices.Contains(b[0].Evidence, h) {
			t.Errorf("blocks = %+v", b)
		}
	})
	t.Run("OpenAPI と結ばれたエンドポイントは LLM に渡されない", func(t *testing.T) {
		if slices.Contains(fake.calls[0].Targets, get) || strings.Contains(fake.calls[0].Prompt, "method=GET") {
			t.Errorf("targets = %v", fake.calls[0].Targets)
		}
	})
	t.Run("二回目はキャッシュから読む", func(t *testing.T) {
		if res := DescribeEndpoints(context.Background(), opts, g); res.Calls != 0 || len(res.Endpoints[post]) != 1 {
			t.Errorf("second run = %+v", res)
		}
	})
}
