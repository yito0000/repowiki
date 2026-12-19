package designdoc

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/generate/block"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

const apiReg = "example.com/mod/api#Routes"

func apiGraph() *graph.Graph {
	g := graph.New()
	g.AddNode(graph.Node{ID: apiReg, Kind: graph.KindFunction, Name: "Routes", Location: graph.Location{File: "api/routes.go", StartLine: 10}, Data: &graph.DeclData{Package: "example.com/mod/api"}})
	g.AddNode(graph.Node{ID: "example.com/mod/api#orders", Kind: graph.KindFunction, Name: "orders", Location: graph.Location{File: "api/orders.go", StartLine: 5}, Data: &graph.DeclData{Package: "example.com/mod/api"}})
	ep := func(method, path string, d graph.EndpointData, handler string) string {
		d.Method, d.Path = method, path
		if d.Registrar == "" && !d.ViaImport {
			d.Registrar = apiReg
		}
		id := graph.EndpointID(apiReg, method, path)
		if d.ViaImport {
			id = graph.EndpointID(d.Source+"#init", method, path)
		}
		g.AddNode(graph.Node{ID: id, Kind: graph.KindEndpoint, Name: method + " " + path, Location: graph.Location{File: "api/routes.go", StartLine: 12}, Data: &d})
		if handler != "" {
			g.AddEdge(graph.Edge{From: id, To: handler, Kind: graph.EdgeHandles})
		}
		return id
	}
	ep("GET", "/orders", graph.EndpointData{}, "example.com/mod/api#orders")
	ep("POST", "/orders", graph.EndpointData{}, "example.com/mod/api#orders")
	ep("ANY", "/debug/pprof/", graph.EndpointData{ViaImport: true, Source: "net/http/pprof", Exposure: graph.Exposed}, "")
	ep("ANY", "/debug/vars", graph.EndpointData{ViaImport: true, Source: "expvar", Exposure: graph.ExposureUnknown}, "")
	ep("ANY", "/debug/hidden", graph.EndpointData{ViaImport: true, Source: "example.com/x/debug", Exposure: graph.NotExposed}, "")
	g.AddNode(graph.Node{ID: "net/http/httputil#NewSingleHostReverseProxy", Kind: graph.KindExternal, Name: "NewSingleHostReverseProxy",
		Data: &graph.ExternalData{Package: "net/http/httputil", Name: "NewSingleHostReverseProxy", Doc: "NewSingleHostReverseProxy returns a new ReverseProxy that routes URLs to the scheme, host, and base path provided in target. See RFC 7230.", Standard: true, Version: "go1.27.0"}})
	ep("ANY", "/api/", graph.EndpointData{}, "net/http/httputil#NewSingleHostReverseProxy")
	ep("GET", "/users", graph.EndpointData{PrefixUnknown: true}, "")
	op := graph.APIOperationID("api/openapi.yaml", "GET", "/orders")
	g.AddNode(graph.Node{ID: op, Kind: graph.KindAPIOperation, Name: "GET /orders", Location: graph.Location{File: "api/openapi.yaml", StartLine: 3},
		Data: &graph.APIOperationData{File: "api/openapi.yaml", Method: "GET", Path: "/orders", Responses: []graph.APIResponse{{Status: "200", Schema: "Order[]"}}}})
	g.AddEdge(graph.Edge{From: op, To: graph.EndpointID(apiReg, "GET", "/orders"), Kind: graph.EdgeSpecifies})
	orphan := graph.APIOperationID("api/openapi.yaml", "DELETE", "/orders/{id}")
	g.AddNode(graph.Node{ID: orphan, Kind: graph.KindAPIOperation, Name: "DELETE /orders/{id}", Location: graph.Location{File: "api/openapi.yaml", StartLine: 20},
		Data: &graph.APIOperationData{File: "api/openapi.yaml", Method: "DELETE", Path: "/orders/{id}"}})
	g.AddNode(graph.Node{ID: "grpc:example.com/mod/pb#OrderService", Kind: graph.KindService, Name: "OrderService", Data: &graph.ServiceData{Name: "OrderService"}})
	m := graph.RPCMethodID("proto/order.proto", "OrderService", "Get")
	g.AddNode(graph.Node{ID: m, Kind: graph.KindRPCMethod, Name: "OrderService.Get", Location: graph.Location{File: "proto/order.proto", StartLine: 6},
		Data: &graph.RPCMethodData{File: "proto/order.proto", Service: "OrderService", Method: "Get", Request: "GetRequest", Response: "Order"}})
	g.AddEdge(graph.Edge{From: m, To: "grpc:example.com/mod/pb#OrderService", Kind: graph.EdgeSpecifies})
	return g
}

func apiPage(t *testing.T, desc map[string][]llm.Block) (string, *Page) {
	t.Helper()
	p := API(APIInput{Graph: apiGraph(), Links: nopLinks{}, Descriptions: desc})
	if p == nil {
		t.Fatal("page must be built")
	}
	return block.Write(p.Blocks), p
}

func TestAPI_InterfaceHandler(t *testing.T) {
	const pkg = "example.com/mod/api"
	for _, c := range []struct {
		name  string
		cands []string
		want  string
	}{
		{"候補が二つ", []string{pkg + "#A.PostItem", pkg + "#B.PostItem"}, "ハンドラの実装を一つに決められなかった（候補：[`api.A.PostItem`](api/a.go)、[`api.B.PostItem`](api/a.go)） |"},
		{"候補なし", nil, "ハンドラの実装を一つに決められなかった |"},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := graph.New()
			g.AddNode(graph.Node{ID: pkg + "#Handler", Kind: graph.KindInterface, Name: "Handler", Location: graph.Location{File: "api/a.go", StartLine: 3}})
			for _, m := range []string{"A", "B"} {
				g.AddNode(graph.Node{ID: pkg + "#" + m + ".PostItem", Kind: graph.KindMethod, Name: m + ".PostItem", Location: graph.Location{File: "api/a.go", StartLine: 9}})
			}
			id := graph.EndpointID(pkg+"#Routes", "POST", "/items")
			g.AddNode(graph.Node{ID: id, Kind: graph.KindEndpoint, Data: &graph.EndpointData{Method: "POST", Path: "/items"}})
			g.AddEdge(graph.Edge{From: id, To: pkg + "#Handler.PostItem", Kind: graph.EdgeHandles, Data: graph.HandlesData{Interface: pkg + "#Handler", Candidates: c.cands}})
			// 説明が渡されても、実装の決まらないハンドラの行には書かない
			desc := map[string][]llm.Block{id: {{Text: "説明", Evidence: []string{id}}}}
			text := block.Write(API(APIInput{Graph: g, Links: nopLinks{}, Descriptions: desc}).Blocks)
			if !strings.Contains(text, "[`api.Handler.PostItem`](api/a.go)（インターフェース）") || !strings.Contains(text, c.want) {
				t.Errorf("page:\n%s", text)
			}
			if strings.Contains(text, "外部の") || strings.Contains(text, "| 説明 |") {
				t.Errorf("the handler must not be external nor described:\n%s", text)
			}
		})
	}
}

func TestAPI_NoEndpoints(t *testing.T) {
	if p := API(APIInput{Graph: graph.New(), Links: nopLinks{}}); p != nil {
		t.Errorf("page = %+v", p)
	}
}

func TestAPI_Golden(t *testing.T) {
	post := graph.EndpointID(apiReg, "POST", "/orders")
	got, p := apiPage(t, map[string][]llm.Block{post: {{Section: "io", Target: post, Text: "注文の JSON を受け取り、作った注文を返す。", Evidence: []string{"example.com/mod/api#orders"}}}})
	golden := filepath.Join("testdata", "api.md")
	if *update {
		os.WriteFile(golden, []byte(got), 0o644)
	}
	want, _ := os.ReadFile(golden)
	if got != string(bytes.ReplaceAll(want, []byte("\r\n"), []byte("\n"))) {
		t.Errorf("differs from golden (run go test -update):\n%s", got)
	}
	row := func(path, method string) block.Block {
		for _, b := range p.Blocks {
			if b.Kind == block.Row && !b.Header && len(b.Cells) == 6 && b.Cells[0] == method && b.Cells[1] == "`"+path+"`" {
				return b
			}
		}
		t.Fatalf("no row %s %s", method, path)
		return block.Block{}
	}
	t.Run("ハンドラ内で GET と POST に分岐する /orders が二行で載る", func(t *testing.T) {
		row("/orders", "GET")
		if r := row("/orders", "POST"); r.Basis != block.Judgment || !strings.Contains(r.Cells[4], "注文の JSON") {
			t.Errorf("POST row = %+v", r)
		}
	})
	t.Run("pprof が公開されていると登録元 net/http/pprof を示して載る", func(t *testing.T) {
		if r := row("/debug/pprof/", "ANY"); !strings.Contains(r.Cells[2], "import による登録（`net/http/pprof`）") {
			t.Errorf("row = %+v", r)
		}
	})
	t.Run("公開の判定が unknown のものは判定できなかったことを書いて載る", func(t *testing.T) {
		if r := row("/debug/vars", "ANY"); !strings.Contains(r.Cells[5], "判定できなかった") {
			t.Errorf("row = %+v", r)
		}
	})
	t.Run("公開されていないと判定されたものは載らない", func(t *testing.T) {
		if strings.Contains(got, "/debug/hidden") {
			t.Error(got)
		}
	})
	t.Run("ReverseProxy を登録した /api/ は外部のハンドラとして載り、転送の処理は書かれない", func(t *testing.T) {
		r := row("/api/", "ANY")
		if !strings.Contains(r.Cells[3], "httputil.NewSingleHostReverseProxy") || r.Cells[4] != "" || r.Basis != block.Fact || !strings.Contains(r.Cells[3], "RFC 7230") {
			t.Errorf("row = %+v", r)
		}
	})
	t.Run("前置きを特定できない GET /users はパスのまま載り、特定できなかったことが書かれる", func(t *testing.T) {
		if r := row("/users", "GET"); !strings.Contains(r.Cells[5], "前置きを静的に特定できない") {
			t.Errorf("row = %+v", r)
		}
	})
}
