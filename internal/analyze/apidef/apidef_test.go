package apidef

import (
	"slices"
	"testing"

	"github.com/yito0000/repowiki/internal/graph"
)

func analyzeFixture(t *testing.T, g *graph.Graph) *graph.Graph {
	t.Helper()
	if g == nil {
		g = graph.New()
	}
	if err := Analyze("testdata/openapi", "", g, func(s string) { t.Log(s) }); err != nil {
		t.Fatal(err)
	}
	return g
}

func TestOpenAPI(t *testing.T) {
	g := analyzeFixture(t, nil)
	t.Run("paths./orders/{id}.get がレスポンスのスキーマ Order を属性に持つノードになる", func(t *testing.T) {
		n, ok := g.Node(graph.APIOperationID("api/openapi.yaml", "GET", "/orders/{id}"))
		d, _ := graph.Data[*graph.APIOperationData](n)
		if !ok || d.OperationID != "getOrder" || !slices.Contains(d.Responses, graph.APIResponse{Status: "200", Schema: "Order"}) {
			t.Errorf("node = %+v, data = %+v", n, d)
		}
	})
	t.Run("Swagger 2 の swagger.json も同じ形のノードになる", func(t *testing.T) {
		n, ok := g.Node(graph.APIOperationID("swagger.json", "GET", "/v1/orders/{id}"))
		d, _ := graph.Data[*graph.APIOperationData](n)
		if !ok || !slices.Contains(d.Responses, graph.APIResponse{Status: "200", Schema: "Order"}) {
			t.Errorf("node = %+v, data = %+v", n, d)
		}
	})
	t.Run("リポジトリの外を指す $ref は辿らず名前だけが残る", func(t *testing.T) {
		n, _ := g.Node(graph.APIOperationID("api/openapi.yaml", "POST", "/orders"))
		d, _ := graph.Data[*graph.APIOperationData](n)
		if d == nil || !slices.Equal(d.Request, []string{"https://example.com/schemas/new-order.json"}) {
			t.Errorf("data = %+v", d)
		}
	})
	t.Run("openapi も swagger も持たない YAML は読まない", func(t *testing.T) {
		if len(g.NodesOfKind(graph.KindAPIOperation)) != 3 {
			t.Errorf("operations = %v", g.NodesOfKind(graph.KindAPIOperation))
		}
	})
}

func TestLink(t *testing.T) {
	g := graph.New()
	ep := func(method, path string) string {
		id := graph.EndpointID("example.com/mod/api#Routes", method, path)
		g.AddNode(graph.Node{ID: id, Kind: graph.KindEndpoint, Data: &graph.EndpointData{Method: method, Path: path}})
		return id
	}
	get := ep("GET", "/orders/{orderId}")
	del := ep("DELETE", "/orders/{id}")
	g.AddNode(graph.Node{ID: "grpc:example.com/mod/pb#OrderService", Kind: graph.KindService, Data: &graph.ServiceData{Name: "OrderService"}})
	analyzeFixture(t, g)
	specified := func(id string) []string {
		var out []string
		for _, e := range g.Incoming(id, graph.EdgeSpecifies) {
			out = append(out, e.From)
		}
		return out
	}
	t.Run("OpenAPI の GET /orders/{id} とコードの GET /orders/{orderId} が結ばれる", func(t *testing.T) {
		if got := specified(get); !slices.Contains(got, graph.APIOperationID("api/openapi.yaml", "GET", "/orders/{id}")) {
			t.Errorf("specified by %v", got)
		}
	})
	t.Run("proto の OrderService.Get がコードの OrderService と結ばれる", func(t *testing.T) {
		if got := specified("grpc:example.com/mod/pb#OrderService"); !slices.Contains(got, graph.RPCMethodID("proto/order.proto", "OrderService", "Get")) {
			t.Errorf("specified by %v", got)
		}
		n, _ := g.Node(graph.RPCMethodID("proto/order.proto", "OrderService", "Watch"))
		d, _ := graph.Data[*graph.RPCMethodData](n)
		if d == nil || !d.StreamsResponse || d.Package != "order.v1" {
			t.Errorf("Watch = %+v", d)
		}
	})
	t.Run("メソッドが違えば結ばれない", func(t *testing.T) {
		if got := specified(del); len(got) != 0 {
			t.Errorf("specified by %v", got)
		}
	})
}

func TestNormalizePath(t *testing.T) {
	for in, want := range map[string]string{"/orders/{id}": "/orders/{}", "/orders/:id/": "/orders/{}", "/": "/", "/a/{id:[0-9]+}": "/a/{}",
		"/static/*filepath": "/static/{}", "/static/{filepath}": "/static/{}", "/static/*": "/static/*"} {
		if got := NormalizePath(in); got != want {
			t.Errorf("%s: got %s, want %s", in, got, want)
		}
	}
}
