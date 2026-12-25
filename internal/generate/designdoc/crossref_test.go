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
		{"外部のパッケージと名前が重なると、別名がどちらに付いたか決められない", "func F(o order.Order)", []string{order, "example.com/ext/order"}, nil},
		{"外部のパッケージの名前は、版の要素を除いて見る", "func F(o order.Order)", []string{order, "example.com/ext/order/v2"}, nil},
		{"gopkg.in の版も除く", "func F(o order.Order)", []string{order, "gopkg.in/order.v3"}, nil},
		{"型引数の名前はドメインの型ではない", "func F[Order any](x Order) Order", nil, nil},
		{"受け手の型引数の名前もドメインの型ではない", "func (b *Box[Order]) F() Order", nil, nil},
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

// addFunc は、Order を引数に取り分岐を持つ関数（規則の候補）を足し、from から呼ぶ。
func addFunc(g *graph.Graph, pkg, file, name, from string, candidate bool) string {
	id := graph.DeclID(pkg, name)
	g.AddNode(graph.Node{ID: id, Kind: graph.KindFunction, Name: name, Location: graph.Location{File: file},
		Data: &graph.DeclData{Package: pkg, Signature: "func " + name + "(o Order)", Source: "func " + name + "(o Order) { if true {} }"}})
	g.AddEdge(graph.Edge{From: from, To: id, Kind: graph.EdgeCalls, Data: graph.CallsData{Candidate: candidate}})
	return id
}

func addEndpoint(g *graph.Graph, registrar, p, handler string) string {
	id := graph.EndpointID(registrar, "GET", p)
	g.AddNode(graph.Node{ID: id, Kind: graph.KindEndpoint, Data: &graph.EndpointData{Method: "GET", Path: p}})
	g.AddEdge(graph.Edge{From: id, To: handler, Kind: graph.EdgeHandles})
	return id
}

// TestUseCasesPage_SameNames は、同じ名前の型と規則が別のパッケージにあるとき、ユースケースの節のリンクがそれぞれの節を指すことを確かめる。
func TestUseCasesPage_SameNames(t *testing.T) {
	g, f := sigGraph("func F(a order.Order, b billing.Order)", "example.com/s/order", "example.com/s/billing")
	addEndpoint(g, "r", "/x", f)
	const v1, v2 = "example.com/s/order", "example.com/s/v2/order"
	rules := map[string][]llm.Block{
		addFunc(g, v1, "order/x.go", "Check", f, false):   {{Text: "x"}},
		addFunc(g, v2, "v2/order/x.go", "Check", f, true): {{Text: "x"}},
	}
	types := []string{"example.com/s/billing#Order", v1 + "#Order", v2 + "#Order"}
	md := block.Write(UseCasesPage(UseCasesInput{Graph: g, Links: nopLinks{}, DomainTypes: types, Rules: rules}).Blocks)
	for _, want := range []string{
		"- 登場するドメインの型：[`Order`](design/domain-model.md#order)、[`Order`](design/domain-model.md#order-1)\n",
		"- 通る規則：[`order.Check`](design/business-logic.md#ordercheck)\n",
		"- 候補の呼び出しの先でだけ通る規則：[`order.Check`](design/business-logic.md#ordercheck-1)\n",
	} {
		if !strings.Contains(md+"\n", want) {
			t.Errorf("lacks %q:\n%s", want, md)
		}
	}
	// 関数の値の候補は、呼ばれる無名関数を囲む関数のことが多く、そのシグネチャの型が登場するとは言えない
	if strings.Contains(md, "候補の呼び出しの先にだけ登場するドメインの型") {
		t.Errorf("関数の値の候補のシグネチャを数えている:\n%s", md)
	}
}

// TestUseCaseRules_BeyondDepth は、図の深さの上限より先にある規則も、ユースケースの節に載ることを確かめる。
func TestUseCaseRules_BeyondDepth(t *testing.T) {
	g, f := sigGraph("func F()")
	addEndpoint(g, "r", "/x", f)
	last := f
	for _, name := range []string{"A", "B", "C"} {
		last = addFunc(g, "example.com/s/order", "order/x.go", name, last, false)
	}
	u := findUseCase(t, UseCases(g, 2, i18n.Ja), "GET /x")
	if slices.Contains(u.Funcs, last) {
		t.Fatalf("前提：%s は図の外にあるはず: %v", last, u.Funcs)
	}
	if got := useCaseRules(g, u, []string{last}); !slices.Equal(got, []ConceptRef{{last, false}}) {
		t.Errorf("rules = %+v", got)
	}
}

// TestUseCaseAnchors は、見出しから同じアンカーができるユースケースへのリンクが、どのページからも正しい節を指すことを確かめる。
func TestUseCaseAnchors(t *testing.T) {
	g, f := sigGraph("func F(o Order)")
	const api = "example.com/s/api"
	other := graph.DeclID(api, "Other")
	g.AddNode(graph.Node{ID: other, Kind: graph.KindFunction, Name: "Other", Data: &graph.DeclData{Package: api, Signature: "func Other()"}})
	addEndpoint(g, "r", "/users", other)
	slash := addEndpoint(g, "r", "/users/", f)
	rule := addFunc(g, api, "api/api.go", "Check", f, false)
	types := []string{api + "#Order"}
	const want = "[GET /users/](design/usecases.md#get-users-1)"
	llmBlock := func(string, llm.Block) block.Block { return block.Block{} }
	for name, p := range map[string]*Page{
		"ドメインモデル":  Domain(DomainInput{Graph: g, Links: nopLinks{}, Domain: domainReg(types...)}),
		"ビジネスロジック": BusinessLogic(BusinessLogicInput{Graph: g, Links: nopLinks{}, DomainTypes: types, Rules: map[string][]llm.Block{rule: {{Text: "x"}}}}),
		"利用の流れ":    UsageFlowsPage(UsageFlowsInput{Graph: g, Links: nopLinks{}, LLMBlock: llmBlock, Flows: []UsageFlow{{Title: "x", Steps: []UsageStep{{Entry: slash}}}}}),
	} {
		if md := block.Write(p.Blocks); !strings.Contains(md, want) {
			t.Errorf("%s lacks %q:\n%s", name, want, md)
		}
	}
}

// TestDomain_SharedMethod は、一つのメソッドが二つの gRPC サービスを実装していても、両方のユースケースが並ぶことを確かめる。
func TestDomain_SharedMethod(t *testing.T) {
	g, _ := sigGraph("func F()")
	const api = "example.com/s/api"
	m := graph.MethodID(api, "Order", "Get")
	g.AddNode(graph.Node{ID: m, Kind: graph.KindMethod, Name: "Order.Get", Data: &graph.DeclData{Package: api, Receiver: "Order", Exported: true, Signature: "func (o Order) Get()"}})
	for _, s := range []string{"A", "B"} {
		g.AddNode(graph.Node{ID: "svc:" + s, Kind: graph.KindService, Data: &graph.ServiceData{Name: s}})
		g.AddEdge(graph.Edge{From: "svc:" + s, To: api + "#Order", Kind: graph.EdgeServes})
	}
	md := block.Write(Domain(DomainInput{Graph: g, Links: nopLinks{}, Domain: domainReg(api + "#Order")}).Blocks)
	if want := "登場するユースケース：[A.Get](design/usecases.md#aget)、[B.Get](design/usecases.md#bget)"; !strings.Contains(md, want) {
		t.Errorf("lacks %q:\n%s", want, md)
	}
}

func TestConceptsOf(t *testing.T) {
	g, f := sigGraph("func F(o Order)")
	addEndpoint(g, "r", "/x", f)
	const api = "example.com/s/api"
	near := addFunc(g, api, "api/api.go", "Near", f, false)
	addFunc(g, api, "api/api.go", "Other", f, false)
	cand := addFunc(g, api, "api/api.go", "Cand", f, true)
	far := addFunc(g, api, "api/api.go", "Far", near, false)
	ucs := UseCases(g, 2, i18n.Ja)
	got := ConceptsOf(g, ucs, []string{api + "#Order"}, []string{cand, far, near})["http:r GET /x"]
	if want := []ConceptRef{{api + "#Order", false}}; !slices.Equal(got.Types, want) {
		t.Errorf("types = %+v, want %+v", got.Types, want)
	}
	// 深さの上限の先にある Far はソースを渡さないので含めない。Other は規則の候補ではない
	if want := []ConceptRef{{cand, true}, {near, false}}; !slices.Equal(got.Rules, want) {
		t.Errorf("rules = %+v, want %+v", got.Rules, want)
	}
}

// TestUseCasesPage_FlowConcepts は、流れの説明の段落ごとに、根拠に挙がった型と規則の節へのリンクが付くことを確かめる。
func TestUseCasesPage_FlowConcepts(t *testing.T) {
	g := usecaseGraph(t)
	order, validate, create := shopOrder+"#Order", shopOrder+"#Order.Validate", shopOrder+"#Service.Create"
	post := findUseCase(t, UseCases(g, 5, i18n.Ja), "POST /orders")
	deep := findUseCase(t, UseCases(g, 5, i18n.Ja), "GET /deep")
	in := UseCasesInput{Graph: g, Links: nopLinks{}, Depth: 5, DomainTypes: []string{order, shopStore + "#memStore"},
		Rules:    map[string][]llm.Block{validate: {{Text: "x", Target: validate}}},
		LLMBlock: func(_ string, b llm.Block) block.Block { return block.Block{Kind: block.Paragraph, Text: b.Text} },
		Descriptions: map[string][]llm.Block{
			post.ID: {
				{Text: "受け取る。", Evidence: []string{create}},
				{Text: "確かめる。", Evidence: []string{validate, order}},
				{Text: "保存する。", Evidence: []string{order, create}},
				{Text: "規則だけ。", Evidence: []string{validate}},
			},
			deep.ID: {{Text: "型は登場しない。", Evidence: []string{order, validate}}},
		}}
	const typeLink, ruleLink = "[`Order`](design/domain-model.md#order)", "[`order.Order.Validate`](design/business-logic.md#orderordervalidate)"
	md := block.Write(UseCasesPage(in).Blocks)
	t.Run("説明の順に、段落ごとの型と規則へのリンクが並ぶ", func(t *testing.T) {
		want := "受け取る。\n\n確かめる。（ドメインの型：" + typeLink + "。規則：" + ruleLink + "）\n\n保存する。（ドメインの型：" + typeLink + "）\n\n規則だけ。（規則：" + ruleLink + "）\n"
		if s := sectionOf(t, md, "## POST /orders"); !strings.Contains(s, want) {
			t.Errorf("lacks %q:\n%s", want, s)
		}
	})
	t.Run("ユースケースに登場しない型と規則は、根拠にあってもリンクにしない", func(t *testing.T) {
		if s := sectionOf(t, md, "## GET /deep"); !strings.Contains(s, "型は登場しない。\n") {
			t.Error(s)
		}
	})
	t.Run("規則に選ばれなかった関数はリンクにしない", func(t *testing.T) {
		in.Rules = nil
		if s := block.Write(UseCasesPage(in).Blocks); strings.Contains(s, "規則：") || !strings.Contains(s, "確かめる。（ドメインの型："+typeLink+"）\n") {
			t.Error(s)
		}
	})
	t.Run("候補の呼び出しの先にだけある型と規則には、候補と添える", func(t *testing.T) {
		save := shopStore + "#sqlStore.Save"
		cand := in
		cand.Rules = map[string][]llm.Block{save: {{Text: "x", Target: save}}}
		cand.Descriptions = map[string][]llm.Block{post.ID: {{Text: "保存する。", Evidence: []string{order, shopStore + "#memStore", save}}}}
		s := sectionOf(t, block.Write(UseCasesPage(cand).Blocks), "## POST /orders")
		if want := "保存する。（ドメインの型：" + typeLink + "、[`memStore`](design/domain-model.md#memstore)（候補）。規則：[`store.sqlStore.Save`](design/business-logic.md#storesqlstoresave)（候補））\n"; !strings.Contains(s, want) {
			t.Errorf("lacks %q:\n%s", want, s)
		}
	})
	t.Run("もとの説明は書き換えない", func(t *testing.T) {
		if got := in.Descriptions[post.ID][1].Text; got != "確かめる。" {
			t.Errorf("text = %q", got)
		}
	})
}
