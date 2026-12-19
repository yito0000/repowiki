package designdoc

import (
	"slices"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/generate/block"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/i18n"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

// TestUsageEntries は、処理する関数の決まらないエンドポイントも入口に入り、import による登録は入らないことを確かめる。
func TestUsageEntries(t *testing.T) {
	g := apiGraph()
	got := UsageEntries(g, UseCases(g, 5, i18n.Ja))
	want := []UsageEntry{
		{ID: graph.EndpointID(apiReg, "ANY", "/api/"), Title: "ANY /api/"},
		{ID: graph.EndpointID(apiReg, "GET", "/orders"), Title: "GET /orders", InUseCases: true},
		{ID: graph.EndpointID(apiReg, "GET", "/users"), Title: "GET /users"},
		{ID: graph.EndpointID(apiReg, "POST", "/orders"), Title: "POST /orders", InUseCases: true},
	}
	if !slices.Equal(got, want) {
		t.Errorf("entries = %+v, want %+v", got, want)
	}
}

func TestUsageFlowsPage(t *testing.T) {
	g := apiGraph()
	list, create, users := graph.EndpointID(apiReg, "GET", "/orders"), graph.EndpointID(apiReg, "POST", "/orders"), graph.EndpointID(apiReg, "GET", "/users")
	in := UsageFlowsInput{Graph: g, Links: nopLinks{}, Depth: 5,
		Flows: []UsageFlow{
			{Title: "注文を登録して確かめる", Purpose: "客が注文を登録する。", Clues: []string{"test:orders"}, Steps: []UsageStep{{Entry: create, Text: "注文を送り、\nID を受け取る。"}, {Entry: list, Text: "一覧に載ったことを見る。"}}},
			{Title: "利用者を調べる", Purpose: "担当者が利用者を調べる。", Steps: []UsageStep{{Entry: users, Text: "利用者を選ぶ。"}, {Entry: list, Text: "その利用者の注文を見る。"}}},
		},
		LLMBlock: func(from string, b llm.Block) block.Block {
			return block.Block{Kind: block.Paragraph, Text: b.Text, Basis: block.Judgment, Evidence: b.Evidence}
		}}
	p := UsageFlowsPage(in)
	md := block.Write(p.Blocks)
	for _, want := range []string{
		"# 利用の流れ\n\n利用者が一つの用を済ませるまでに",
		"静的解析で確かめてはいない。",
		"## 注文を登録して確かめる\n\n客が注文を登録する。\n\n| 順番 | 入口 | すること |",
		"| 1 | [POST /orders](design/usecases.md#post-orders)（[ソース](api/routes.go)） | 注文を送り、 ID を受け取る。 |",
		// ユースケースのページに節がない入口は、API 仕様のページへつなぐ
		"| 1 | [GET /users](design/api.md)（[ソース](",
		"担当者が利用者を調べる。\n\nこの順は、テストや文書ではなく、入口の説明から推測した。\n\n| 順番 |",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("the page must contain %q:\n%s", want, md)
		}
	}

	evidence := func(text string) block.Block {
		for _, b := range p.Blocks {
			if strings.Contains(b.Text+strings.Join(b.Cells, "|"), text) {
				return b
			}
		}
		t.Fatalf("no block with %q", text)
		return block.Block{}
	}
	for text, want := range map[string]block.Block{
		"客が注文を登録する":    {Basis: block.Judgment, Evidence: []string{"test:orders"}},
		"担当者が利用者を調べる":  {Basis: block.Judgment, Evidence: []string{users, list}},
		"この順は":         {Basis: block.Fact, Evidence: []string{users, list}},
		"ID を受け取る":     {Basis: block.Judgment, Evidence: []string{create}},
		"その利用者の注文を見る":  {Basis: block.Judgment, Evidence: []string{list}},
		"どの入口をどの順に使うか": {Basis: block.Fact, Evidence: []string{create, list, users, list}},
	} {
		if got := evidence(text); got.Basis != want.Basis || !slices.Equal(got.Evidence, want.Evidence) {
			t.Errorf("%s: basis %s, evidence %v; want %s, %v", text, got.Basis, got.Evidence, want.Basis, want.Evidence)
		}
	}

	in.Flows = nil
	if UsageFlowsPage(in) != nil {
		t.Error("without flows there must be no page")
	}
}
