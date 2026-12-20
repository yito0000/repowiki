package summarize

import (
	"fmt"
	"slices"
	"testing"

	"github.com/yito0000/repowiki/internal/generate/designdoc"
	"github.com/yito0000/repowiki/internal/graph"
)

// TestEntryMatcher は、入口がテストのソースと文書の本文に現れる書き方と、似ているが別の入口である書き方を区別することを確かめる。
func TestEntryMatcher(t *testing.T) {
	endpoint := func(path string) graph.Node {
		return graph.Node{ID: "ep", Kind: graph.KindEndpoint, Data: &graph.EndpointData{Method: "GET", Path: path}}
	}
	cases := []struct {
		name    string
		entry   graph.Node
		yes, no []string
	}{
		{"パス", endpoint("/products"),
			[]string{`get(t, "/products")`, `srv.URL + "/products?page=2"`, "curl http://localhost:8080/products", "`GET /products`を呼ぶ。", "/products",
				"| GET | /products |", `fmt.Sprintf("%s/products", srv.URL)`, "$BASE/products", "${BASE}/products", "{{base_url}}/products", "/products: 一覧"},
			[]string{"/products-old", "/products/1", `"/products/" + id`, `"/products" + "/new"`, "/productsets", "/admin/products", "/shops/{id}/products", "/products:batch", "products", ""}},
		{"引数で終わるパス", endpoint("/products/{id}"),
			[]string{"/products/1", "GET /products/{id}", "/products/:id", "/products/<id>", `"/products/" + id`, `"/products/"+strconv.Itoa(p.ID), nil)`, `fmt.Sprintf("/products/%d", id)`, `"/products/" + id + "?full=1"`},
			[]string{"/products", "/products/", "/products/1/images", `"/products/" + id + "/images"`, `"/products/"+url.PathEscape(id)+"/images"`}},
		{"引数を挟むパス", endpoint("/products/:id/images"),
			[]string{"/products/1/images", `"/products/" + id + "/images"`, `"/products/"+strconv.FormatInt(p.ID, 10)+"/images"`, "/products/{id}/images", "/products/%d/images"},
			[]string{"/products/images", "/products/1", "/products/1/images/2", `"/products/" + id`, `"/products/" + id, "/images"`}},
		{"正規表現の付いた引数", endpoint("/orders/{id:[0-9]+}"), []string{"/orders/42", "/orders/{id:[0-9]+}"}, []string{"/orders"}},
		{"* の引数", endpoint("/files/*"), []string{"/files/a.txt", "/files/*"}, []string{"/files"}},
		{"/ で終わるパス", endpoint("/orders/"), []string{"/orders/", `"/orders"`, `"/orders" + "?page=2"`}, []string{"/orders/1", `"/orders/" + id`}},
		{"{$} で終わるパス", endpoint("/orders/{$}"), []string{"/orders/"}, []string{"/orders/1"}},
		{"引数でない部分がないパス", endpoint("/"), nil, []string{"/", `"/"`, "/products"}},
		{"引数だけのパス", endpoint("/{id}"), nil, []string{"/1", "/{id}"}},
		{"コマンド", graph.Node{ID: "cli:app user add", Kind: graph.KindCommand, Data: &graph.CommandData{Path: "app user add"}},
			[]string{"$ app user add --name x", "`app user add`", "bin/app  user add"},
			[]string{"app user", "app user address", "app user add-all", "myapp user add", "user add"}},
		{"gRPC のメソッド", graph.Node{ID: "p#server.CreateOrder", Kind: graph.KindMethod, Name: "server.CreateOrder", Data: &graph.DeclData{Package: "p", Receiver: "server"}},
			[]string{"client.CreateOrder(ctx, req)", "OrderService/CreateOrder"},
			[]string{"client.CreateOrders(ctx)", "RecreateOrder", "createOrder"}},
		{"main", graph.Node{ID: "p#main", Kind: graph.KindFunction, Name: "main", Data: &graph.DeclData{Package: "p"}}, nil, []string{"main", "func main()"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := graph.New()
			if err := g.AddNode(c.entry); err != nil {
				t.Fatal(err)
			}
			m := newEntryMatcher(g, c.entry.ID)
			for _, text := range c.yes {
				if m == nil || !m.match(text) {
					t.Errorf("%q must match", text)
				}
			}
			for _, text := range c.no {
				if m != nil && m.match(text) {
					t.Errorf("%q must not match", text)
				}
			}
		})
	}
}

// clueGraph は、POST /orders、GET /orders、GET /orders/{id} と、それを使うテストと文書からなるグラフを作る。
func clueGraph(t *testing.T) (*graph.Graph, []designdoc.UsageEntry) {
	t.Helper()
	g := graph.New()
	add := func(n graph.Node) {
		if err := g.AddNode(n); err != nil {
			t.Fatal(err)
		}
	}
	var entries []designdoc.UsageEntry
	for _, e := range [][2]string{{"GET", "/orders"}, {"GET", "/orders/{id}"}, {"POST", "/orders"}} {
		id := e[0] + " " + e[1]
		add(graph.Node{ID: id, Kind: graph.KindEndpoint, Name: id, Data: &graph.EndpointData{Method: e[0], Path: e[1]}})
		entries = append(entries, designdoc.UsageEntry{ID: id, Title: id})
	}
	add(graph.Node{ID: "test:flow", Kind: graph.KindTestFunc, Name: "TestFlow", Data: &graph.TestFuncData{Source: `func TestFlow(t *testing.T) { id := post("/orders"); get("/orders/" + id) }`}})
	add(graph.Node{ID: "test:one", Kind: graph.KindTestFunc, Name: "TestOne", Data: &graph.TestFuncData{Source: `func TestOne(t *testing.T) { get("/orders/1") }`}})
	add(graph.Node{ID: "doc:README.md#list", Kind: graph.KindDocSection, Name: "list", Data: &graph.DocSectionData{File: "README.md", Headings: []string{"list"}, Body: "```bash\ncurl localhost:8080/orders\n```"}})
	return g, entries
}

func TestUsageClues(t *testing.T) {
	g, entries := clueGraph(t)
	ids := func(cs []usageClue) []string {
		var out []string
		for _, c := range cs {
			out = append(out, c.id)
		}
		return out
	}
	got := usageClues(g, entries)
	// 現れる入口の多い順。一つのパスの GET と POST は二つと数える。入口が一つだけのテストは手掛かりにならない
	if want := []string{"test:flow", "doc:README.md#list"}; !slices.Equal(ids(got), want) {
		t.Fatalf("clues = %v, want %v", ids(got), want)
	}
	if want := []string{"GET /orders", "GET /orders/{id}", "POST /orders"}; !slices.Equal(got[0].entries, want) {
		t.Errorf("entries = %v, want %v", got[0].entries, want)
	}

	t.Run("数の上限を超えた分は、現れる入口の少ないものから外す", func(t *testing.T) {
		for i := range usageClueLimit {
			id := fmt.Sprintf("doc:many.md#%02d", i)
			if err := g.AddNode(graph.Node{ID: id, Kind: graph.KindDocSection, Data: &graph.DocSectionData{Body: "/orders"}}); err != nil {
				t.Fatal(err)
			}
		}
		got := ids(usageClues(g, entries))
		if len(got) != usageClueLimit || got[0] != "test:flow" || slices.Contains(got, fmt.Sprintf("doc:many.md#%02d", usageClueLimit-1)) {
			t.Errorf("clues = %v", got)
		}
	})

	t.Run("一つのパスのメソッド違いが多いものより、違うパスが多く現れるものを残す", func(t *testing.T) {
		g, entries := clueGraph(t)
		for _, m := range []string{"GET", "PUT", "PATCH", "DELETE"} {
			id := m + " /users/{id}"
			if err := g.AddNode(graph.Node{ID: id, Kind: graph.KindEndpoint, Name: id, Data: &graph.EndpointData{Method: m, Path: "/users/{id}"}}); err != nil {
				t.Fatal(err)
			}
			entries = append(entries, designdoc.UsageEntry{ID: id, Title: id})
		}
		for i := range usageClueLimit {
			if err := g.AddNode(graph.Node{ID: fmt.Sprintf("test:a%02d", i), Kind: graph.KindTestFunc, Data: &graph.TestFuncData{Source: `get("/users/1")`}}); err != nil {
				t.Fatal(err)
			}
		}
		if got := ids(usageClues(g, entries)); len(got) != usageClueLimit || got[0] != "test:flow" {
			t.Errorf("clues = %v, want test:flow first", got)
		}
	})
}
