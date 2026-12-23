package designdoc

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/generate/block"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/i18n"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

// sectionOf は、md のうち heading の行から、同じ深さか浅い次の見出しまでを返す。
func sectionOf(t *testing.T, md, heading string) string {
	t.Helper()
	_, rest, ok := strings.Cut("\n"+md, "\n"+heading+"\n")
	if !ok {
		t.Fatalf("no heading %q in:\n%s", heading, md)
	}
	level := strings.Index(heading, " ")
	var out []string
	for _, line := range strings.Split(rest, "\n") {
		if n := len(line) - len(strings.TrimLeft(line, "#")); n > 0 && n <= level && strings.HasPrefix(line[n:], " ") {
			break
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

func TestUseCaseTypes(t *testing.T) {
	g := usecaseGraph(t)
	types := []string{shopOrder + "#Order", shopOrder + "#Service", shopStore + "#memStore", shopStore + "#sqlStore"}
	ucs := UseCases(g, 5, i18n.Ja)
	for _, tt := range []struct {
		name, useCase string
		depth         int
		want          []ConceptRef
	}{
		{"候補の実装の型だけが、候補の先に登場すると示される", "POST /orders", 5, []ConceptRef{
			{shopOrder + "#Order", false}, {shopOrder + "#Service", false}, {shopStore + "#memStore", true}, {shopStore + "#sqlStore", true}}},
		{"ドメインの型に触れないユースケースには何も登場しない", "GET /deep", 5, nil},
		{"深さの上限の先にある型は登場しない", "POST /orders", 2, []ConceptRef{{shopOrder + "#Order", false}, {shopOrder + "#Service", false}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			u := findUseCase(t, ucs, tt.useCase)
			if tt.depth != 5 {
				u = findUseCase(t, UseCases(g, tt.depth, i18n.Ja), tt.useCase)
			}
			if got := UseCaseTypes(g, u, types); !slices.Equal(got, tt.want) {
				t.Errorf("types = %+v, want %+v", got, tt.want)
			}
		})
	}
}

// sigGraph は、order と billing の二つのパッケージに同じ名前の型 Order を持ち、api の関数 F のシグネチャを sig にしたグラフ。
func sigGraph(sig string, imports ...string) (*graph.Graph, string) {
	g := graph.New()
	for _, p := range []string{"order", "billing", "v2/order"} {
		id := "example.com/s/" + p
		g.AddNode(graph.Node{ID: id, Kind: graph.KindPackage, Data: &graph.PackageData{ImportPath: id, Name: p[strings.LastIndex(p, "/")+1:]}})
		addFile(g, id, p+"/x.go", graph.FileData{})
		addType(g, id, p+"/x.go", "Order")
	}
	addFile(g, "example.com/s/api", "api/api.go", graph.FileData{Imports: imports})
	addType(g, "example.com/s/api", "api/api.go", "Order")
	f := graph.DeclID("example.com/s/api", "F")
	g.AddNode(graph.Node{ID: f, Kind: graph.KindFunction, Name: "F", Location: graph.Location{File: "api/api.go"}, Data: &graph.DeclData{Package: "example.com/s/api", Signature: sig}})
	return g, f
}

func TestSignatureTypes(t *testing.T) {
	const order, billing, v2, api = "example.com/s/order", "example.com/s/billing", "example.com/s/v2/order", "example.com/s/api"
	all := []string{api + "#Order", billing + "#Order", order + "#Order", v2 + "#Order"}
	for _, tt := range []struct {
		name, sig string
		imports   []string
		want      []string
	}{
		{"import したパッケージの型だけを選び、同じ名前の型と取り違えない", "func F(o order.Order)", []string{order, billing}, []string{order + "#Order"}},
		{"修飾のない名前は同じパッケージの型を指す", "func F(o *Order) error", []string{order}, []string{api + "#Order"}},
		{"戻り値、スライス、map、型引数の中も見る", "func F() (map[string][]billing.Order, Page[order.Order])", []string{order, billing}, []string{billing + "#Order", order + "#Order"}},
		{"引数の名前は型ではない", "func F(Order int, f func(Order string))", nil, nil},
		{"import していないパッケージの名前は決められない", "func F(o order.Order)", []string{"example.com/other/order"}, nil},
		{"同じ名前のパッケージを二つ import すると決められない", "func F(o order.Order)", []string{order, v2}, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			g, f := sigGraph(tt.sig, tt.imports...)
			if got := signatureTypes(g, f, all); !slices.Equal(got, tt.want) {
				t.Errorf("types = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestCrossReferences は、ユースケースから型と規則へ、型からユースケースへたどれることを確かめる。
func TestCrossReferences(t *testing.T) {
	g := usecaseGraph(t)
	order, validate := shopOrder+"#Order", shopOrder+"#Order.Validate"
	types := []string{order, shopStore + "#memStore"}
	rules := map[string][]llm.Block{validate: {{Text: "x", Target: validate}}, shopOrder + "#Order.ID": {{Text: "候補でない"}}}
	ucPage := block.Write(UseCasesPage(UseCasesInput{Graph: g, Links: nopLinks{}, Depth: 5, DomainTypes: types, Rules: rules}).Blocks)
	domPage := block.Write(Domain(DomainInput{Graph: g, Links: nopLinks{}, Depth: 5, Domain: domainReg(types...)}).Blocks)

	t.Run("ユースケースの節から型と規則の節へたどれる", func(t *testing.T) {
		s := sectionOf(t, ucPage, "## POST /orders")
		for _, want := range []string{
			"- 登場するドメインの型：[`Order`](design/domain-model.md#order)\n",
			"- 候補の呼び出しの先にだけ登場するドメインの型：[`memStore`](design/domain-model.md#memstore)\n",
			"- 通る規則：[`order.Order.Validate`](design/business-logic.md#orderordervalidate)\n",
		} {
			if !strings.Contains(s+"\n", want) {
				t.Errorf("lacks %q:\n%s", want, s)
			}
		}
	})
	t.Run("型にも規則にも届かないユースケースには一覧がない", func(t *testing.T) {
		if s := sectionOf(t, ucPage, "## GET /deep"); strings.Contains(s, "登場する") || strings.Contains(s, "通る規則") {
			t.Error(s)
		}
	})
	t.Run("型の節からユースケースの節へたどれる", func(t *testing.T) {
		if s := sectionOf(t, domPage, "### Order"); !strings.Contains(s, "- 登場するユースケース：[POST /orders](design/usecases.md#post-orders)、[PUT /orders/{id}](design/usecases.md#put-ordersid)") {
			t.Error(s)
		}
		if s := sectionOf(t, domPage, "### memStore"); !strings.Contains(s, "- 候補の呼び出しの先にだけ登場するユースケース：[POST /orders]") {
			t.Error(s)
		}
	})
	t.Run("規則の節に載るユースケースと、ユースケースの節に載る規則が一致する", func(t *testing.T) {
		biz := block.Write(BusinessLogic(BusinessLogicInput{Graph: g, Links: nopLinks{}, Depth: 5, DomainTypes: types, Rules: rules}).Blocks)
		for _, u := range UseCases(g, 5, i18n.Ja) {
			fromRule := strings.Contains(biz, "["+u.Title+"]")
			fromUseCase := strings.Contains(sectionOf(t, ucPage, "## "+u.Title), "`order.Order.Validate`")
			if fromRule != fromUseCase {
				t.Errorf("%s: rule page %v, use case page %v", u.Title, fromRule, fromUseCase)
			}
		}
	})
	t.Run("--no-llm では型も規則もないので一覧がない", func(t *testing.T) {
		md := block.Write(UseCasesPage(UseCasesInput{Graph: g, Links: nopLinks{}, Depth: 5}).Blocks)
		if strings.Contains(md, "登場する") || strings.Contains(md, "通る規則") {
			t.Error(md)
		}
	})
}

// TestTypeAnchors は、同じ名前の型が別のパッケージにあるとき、二つめの節へのリンクが一つめを指さないことを確かめる。
func TestTypeAnchors(t *testing.T) {
	g, _ := sigGraph("func F()")
	a, b := "example.com/s/billing#Order", "example.com/s/order#Order"
	got := typeAnchors(g, i18n.Ja, []string{b, a})
	if got[a] != "order" || got[b] != "order-1" {
		t.Errorf("anchors = %v", got)
	}
	// ページの節の順が、アンカーの番号の付け方と一致する
	md := block.Write(Domain(DomainInput{Graph: g, Links: nopLinks{}, Domain: domainReg(b, a)}).Blocks)
	if i, j := strings.LastIndex(md, "s/billing`"), strings.LastIndex(md, "s/order`"); i < 0 || i > j {
		t.Errorf("the sections are not in the order of the anchors:\n%s", md)
	}
}

func TestDomain_UseCaseLimit(t *testing.T) {
	g, f := sigGraph("func F(o Order)")
	for i := range typeUseCaseLimit + 2 {
		id := graph.EndpointID("example.com/s/api#Routes", "GET", fmt.Sprintf("/p%02d", i))
		g.AddNode(graph.Node{ID: id, Kind: graph.KindEndpoint, Data: &graph.EndpointData{Method: "GET", Path: fmt.Sprintf("/p%02d", i)}})
		g.AddEdge(graph.Edge{From: id, To: f, Kind: graph.EdgeHandles})
	}
	md := block.Write(Domain(DomainInput{Graph: g, Links: nopLinks{}, Domain: domainReg("example.com/s/api#Order")}).Blocks)
	if !strings.Contains(md, "[GET /p09]") || strings.Contains(md, "[GET /p10]") || !strings.Contains(md, " ほか 2 件") {
		t.Errorf("上限まで並べ、残りは数だけを書く:\n%s", md)
	}
}
