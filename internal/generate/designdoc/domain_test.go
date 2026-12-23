package designdoc

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/generate/block"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/graph/registry"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

const dm = "example.com/shop/order"

func addType(g *graph.Graph, pkg, file, name string) string {
	id := graph.DeclID(pkg, name)
	g.AddNode(graph.Node{ID: id, Kind: graph.KindType, Name: name, Location: graph.Location{File: file, StartLine: 1}, Data: &graph.DeclData{Package: pkg, Exported: true}})
	g.AddEdge(graph.Edge{From: file, To: id, Kind: graph.EdgeContains})
	return id
}

func addFile(g *graph.Graph, pkg, file string, fd graph.FileData) {
	if _, ok := g.Node(pkg); !ok {
		g.AddNode(graph.Node{ID: pkg, Kind: graph.KindPackage, Data: &graph.PackageData{ImportPath: pkg}})
	}
	fd.Path = file
	g.AddNode(graph.Node{ID: file, Kind: graph.KindFile, Data: &fd})
	g.AddEdge(graph.Edge{From: pkg, To: file, Kind: graph.EdgeContains})
}

func domainGraph() *graph.Graph {
	g := graph.New()
	addFile(g, dm, "order/order.go", graph.FileData{})
	addFile(g, dm, "order/http.go", graph.FileData{})
	addFile(g, dm, "order/order_test.go", graph.FileData{Test: true})
	addFile(g, dm, "order/gen.go", graph.FileData{Generated: true})
	addFile(g, "example.com/shop/api", "api/api.go", graph.FileData{})
	order := addType(g, dm, "order/order.go", "Order")
	customer := addType(g, dm, "order/order.go", "Customer")
	addType(g, dm, "order/http.go", "createOrderRequest")
	addType(g, dm, "order/order_test.go", "fakeOrder")
	addType(g, dm, "order/gen.go", "OrderProto")
	g.AddEdge(graph.Edge{From: order, To: customer, Kind: graph.EdgeTypeRef, Data: graph.TypeRefData{Via: graph.TypeRefField, Name: "Customer"}})
	g.AddEdge(graph.Edge{From: "api/api.go", To: customer, Kind: graph.EdgeReferences})
	// createOrderRequest をハンドラと同じファイルに置き、メソッドを持たせる
	h := graph.DeclID(dm, "create")
	g.AddNode(graph.Node{ID: h, Kind: graph.KindFunction, Name: "create", Location: graph.Location{File: "order/http.go"}, Data: &graph.DeclData{Package: dm}})
	ep := graph.EndpointID(dm+"#Routes", "POST", "/orders")
	g.AddNode(graph.Node{ID: ep, Kind: graph.KindEndpoint, Data: &graph.EndpointData{Method: "POST", Path: "/orders"}})
	g.AddEdge(graph.Edge{From: ep, To: h, Kind: graph.EdgeHandles})
	g.AddNode(graph.Node{ID: graph.MethodID(dm, "createOrderRequest", "Validate"), Kind: graph.KindMethod, Data: &graph.DeclData{Package: dm, Receiver: "createOrderRequest"}})
	g.AddNode(graph.Node{ID: graph.MethodID(dm, "fakeOrder", "X"), Kind: graph.KindMethod, Data: &graph.DeclData{Package: dm, Receiver: "fakeOrder"}})
	g.AddNode(graph.Node{ID: graph.MethodID(dm, "OrderProto", "X"), Kind: graph.KindMethod, Data: &graph.DeclData{Package: dm, Receiver: "OrderProto"}})
	table := graph.TableID("db/migrations", "public", "orders")
	g.AddNode(graph.Node{ID: table, Kind: graph.KindTable, Data: &graph.TableData{Schema: "public", Name: "orders"}})
	g.AddEdge(graph.Edge{From: order, To: table, Kind: graph.EdgeMapsTo, Data: graph.MapsToData{Via: "db"}})
	return g
}

func TestDomainCandidates(t *testing.T) {
	got := DomainCandidates(domainGraph())
	t.Run("ハンドラの中でリクエストの本文の読み取りにだけ使われる createOrderRequest は候補に入らない", func(t *testing.T) {
		if slices.Contains(got, dm+"#createOrderRequest") {
			t.Errorf("candidates = %v", got)
		}
	})
	t.Run("orders のテーブルと対応づいた Order は候補に入る", func(t *testing.T) {
		if !slices.Contains(got, dm+"#Order") {
			t.Errorf("candidates = %v", got)
		}
	})
	t.Run("生成コードの型とテストファイルの型は候補に入らない", func(t *testing.T) {
		if slices.Contains(got, dm+"#fakeOrder") || slices.Contains(got, dm+"#OrderProto") {
			t.Errorf("candidates = %v", got)
		}
	})
	t.Run("二つのパッケージから参照される Customer は候補に入る", func(t *testing.T) {
		if !slices.Contains(got, dm+"#Customer") {
			t.Errorf("candidates = %v", got)
		}
	})
}

// 実装の決まらないハンドラでは、インターフェースを宣言したファイルをハンドラのファイルとする。
func TestDomainCandidates_InterfaceHandler(t *testing.T) {
	g := domainGraph()
	const file = "order/iface.go"
	addFile(g, dm, file, graph.FileData{})
	req := addType(g, dm, file, "updateOrderRequest")
	g.AddNode(graph.Node{ID: graph.MethodID(dm, "updateOrderRequest", "Validate"), Kind: graph.KindMethod, Data: &graph.DeclData{Package: dm, Receiver: "updateOrderRequest"}})
	if !slices.Contains(DomainCandidates(g), req) {
		t.Fatal("前提：ハンドラがなければ候補に入る")
	}
	iface := graph.DeclID(dm, "Handler")
	g.AddNode(graph.Node{ID: iface, Kind: graph.KindInterface, Name: "Handler", Location: graph.Location{File: file}, Data: &graph.DeclData{Package: dm}})
	ep := graph.EndpointID(dm+"#Routes", "PUT", "/orders")
	g.AddNode(graph.Node{ID: ep, Kind: graph.KindEndpoint, Data: &graph.EndpointData{Method: "PUT", Path: "/orders"}})
	g.AddEdge(graph.Edge{From: ep, To: iface + ".Update", Kind: graph.EdgeHandles, Data: graph.HandlesData{Interface: iface}})
	if got := DomainCandidates(g); slices.Contains(got, req) {
		t.Errorf("candidates = %v", got)
	}
}

func domainReg(ids ...string) *registry.Registry {
	return &registry.Registry{Units: []registry.Unit{{Slug: "order", Title: "注文", Members: ids}}}
}

func TestDomain_Golden(t *testing.T) {
	g := domainGraph()
	order, customer := dm+"#Order", dm+"#Customer"
	p := Domain(DomainInput{Graph: g, Links: nopLinks{}, Domain: domainReg(order, customer),
		Descriptions: map[string][]llm.Block{order: {{Text: "顧客が出した一回の注文。", Target: order, Evidence: []string{order}}}},
		LLMBlock: func(from string, b llm.Block) block.Block {
			return block.Block{Kind: block.Paragraph, Text: b.Text, Basis: block.Judgment, Evidence: b.Evidence}
		},
		TablePage: func(string) string { return "design/database.md" }})
	if p == nil {
		t.Fatal("page must be built")
	}
	got := block.Write(p.Blocks)
	golden := filepath.Join("testdata", "domain-model.md")
	if *update {
		os.WriteFile(golden, []byte(got), 0o644)
	}
	want, _ := os.ReadFile(golden)
	if got != string(bytes.ReplaceAll(want, []byte("\r\n"), []byte("\n"))) {
		t.Errorf("differs from golden (run go test -update):\n%s", got)
	}
	t.Run("Order のフィールドの型が Customer ならクラス図に関係が描かれる", func(t *testing.T) {
		if !strings.Contains(got, "classDiagram") || !strings.Contains(got, " --> ") {
			t.Error(got)
		}
	})
	t.Run("Order の項には DB 設計のページの orders へのリンクだけが置かれる", func(t *testing.T) {
		if !strings.Contains(got, "対応するテーブル：[`public.orders`](design/database.md)") || strings.Contains(got, "customer_id") {
			t.Error(got)
		}
	})
}

func TestDomain_Limit(t *testing.T) {
	g := graph.New()
	addFile(g, dm, "order/many.go", graph.FileData{})
	var ids []string
	for i := 0; i < 5; i++ {
		ids = append(ids, addType(g, dm, "order/many.go", fmt.Sprintf("T%d", i)))
	}
	// T4 がもっとも多く参照される
	for i := 0; i < 4; i++ {
		g.AddEdge(graph.Edge{From: ids[i], To: ids[4], Kind: graph.EdgeTypeRef, Data: graph.TypeRefData{Via: graph.TypeRefField}})
	}
	md := block.Write(Domain(DomainInput{Graph: g, Links: nopLinks{}, Domain: domainReg(ids...), MaxNodes: 3}).Blocks)
	diagram := md[strings.Index(md, "classDiagram"):strings.Index(md, "図の上限")]
	if !strings.Contains(diagram, `"T4"`) || strings.Contains(diagram, `"T3"`) || !strings.Contains(md, "- `T3`") {
		t.Errorf("型の数が上限を超えると参照の多い順に上限まで描かれ、残りが一覧に載る:\n%s", md)
	}
}

func TestDomain_NoPage(t *testing.T) {
	g := domainGraph()
	if p := Domain(DomainInput{Graph: g, Links: nopLinks{}, Domain: &registry.Registry{}}); p != nil {
		t.Error("ドメインの型がなければページが作られない")
	}
	if p := Domain(DomainInput{Graph: g, Links: nopLinks{}}); p != nil {
		t.Error("--no-llm ではページが作られない")
	}
	if p := Domain(DomainInput{Graph: g, Links: nopLinks{}, Domain: domainReg(dm + "#create")}); p != nil {
		t.Error("型でない members は使われない")
	}
}
