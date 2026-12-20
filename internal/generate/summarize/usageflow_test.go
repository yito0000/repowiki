package summarize

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/generate/designdoc"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/cache"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

// flowFake は決めた応答を返し、受け取った呼び出しを覚える偽の LLM。
type flowFake struct {
	raw   string
	err   error
	calls []llm.Request
}

func (f *flowFake) Complete(_ context.Context, req llm.Request) (llm.Response, error) {
	f.calls = append(f.calls, req)
	return llm.Response{Raw: json.RawMessage(f.raw), Cost: 0.01}, f.err
}

const oneFlow = `{"flows":[{"title":"Order","purpose":"A customer orders.","clues":["test:flow"],"steps":[{"entry":"POST /orders","text":"Create it."},{"entry":"GET /orders/{id}","text":"Open it."}]}]}`

func flowOptions(t *testing.T, g *graph.Graph, client llm.Client) Options {
	t.Helper()
	return Options{Graph: g, Client: client, Store: &cache.Store{Repo: t.TempDir()}, Models: Models{Page: "opus"}, Language: "en"}
}

func orderDescriptions() map[string][]llm.Block {
	return map[string][]llm.Block{"POST /orders": {{Section: "flow", Text: "It validates the order\nand stores it.", Evidence: []string{"example.com/r/api#create"}}}}
}

// TestUsageFlowPrompt は、三種類の入口の説明、手掛かり、流れの説明を持つプロンプトを固定する。
func TestUsageFlowPrompt(t *testing.T) {
	g, entries := clueGraph(t)
	add := func(n graph.Node) {
		if err := g.AddNode(n); err != nil {
			t.Fatal(err)
		}
	}
	add(graph.Node{ID: "op", Kind: graph.KindAPIOperation, Data: &graph.APIOperationData{Summary: "Create an order", Description: "unused"}})
	g.AddEdge(graph.Edge{From: "op", To: "POST /orders", Kind: graph.EdgeSpecifies})
	add(graph.Node{ID: "cli:shop export", Kind: graph.KindCommand, Data: &graph.CommandData{Path: "shop export", Short: "Export the orders"}})
	add(graph.Node{ID: "svc", Kind: graph.KindService, Data: &graph.ServiceData{Name: "Stock"}})
	add(graph.Node{ID: "r/rpc#server.Reserve", Kind: graph.KindMethod, Name: "server.Reserve", Data: &graph.DeclData{Package: "r/rpc", Receiver: "server"}})
	add(graph.Node{ID: "rpc", Kind: graph.KindRPCMethod, Data: &graph.RPCMethodData{Service: "Stock", Method: "Reserve", Comment: "Reserve takes\nitems out of the stock."}})
	g.AddEdge(graph.Edge{From: "svc", To: "r/rpc#server", Kind: graph.EdgeServes})
	g.AddEdge(graph.Edge{From: "rpc", To: "svc", Kind: graph.EdgeSpecifies})
	entries = append(entries, designdoc.UsageEntry{ID: "cli:shop export", Title: "shop export"}, designdoc.UsageEntry{ID: "r/rpc#server.Reserve", Title: "Stock.Reserve"})
	prompt, clues := usageFlowPrompt(Options{Graph: g, Language: "en"}, Glossary{}, entries, orderDescriptions())
	checkPromptGolden(t, KindUsageFlow, prompt)
	if want := []string{"test:flow", "doc:README.md#list"}; !slices.Equal(clues, want) {
		t.Errorf("clues = %v, want %v", clues, want)
	}
}

// TestUsageFlowPrompt_Budget は、上限を超えるときも入口をすべて残し、手掛かりを流れの説明より先に入れることを確かめる。
func TestUsageFlowPrompt_Budget(t *testing.T) {
	defer func(b int) { usageFlowBudget = b }(usageFlowBudget)
	g, entries := clueGraph(t)
	opts := Options{Graph: g, Language: "en"}
	full, _ := usageFlowPrompt(opts, Glossary{}, entries, orderDescriptions())
	if strings.Contains(full, "omitted") {
		t.Fatalf("nothing must be omitted within the budget:\n%s", full)
	}

	usageFlowBudget = estimateTokens(full) - 1
	prompt, clues := usageFlowPrompt(opts, Glossary{}, entries, orderDescriptions())
	if len(clues) != 2 || !strings.Contains(prompt, "(1 more descriptions of entry points were omitted") || strings.Contains(prompt, "validates the order") {
		t.Errorf("the descriptions must be omitted first: clues = %v\n%s", clues, prompt)
	}

	usageFlowBudget = 1
	prompt, clues = usageFlowPrompt(opts, Glossary{}, entries, orderDescriptions())
	if len(clues) != 0 || !strings.Contains(prompt, "(2 more tests and documents were omitted") {
		t.Errorf("clues = %v\n%s", clues, prompt)
	}
	for _, e := range entries {
		if !strings.Contains(prompt, "id="+e.ID+" title=") {
			t.Errorf("%s must stay in the prompt:\n%s", e.ID, prompt)
		}
	}
}

// TestDescribeUsageFlows_Filter は、渡していない入口と手掛かり、流れにならないものを捨てることを確かめる。
func TestDescribeUsageFlows_Filter(t *testing.T) {
	g, entries := clueGraph(t)
	fake := &flowFake{raw: `{"flows":[
		{"title":"Order","purpose":"p","clues":["test:flow","test:one","nowhere"],"steps":[{"entry":"POST /orders","text":"a"},{"entry":"DELETE /orders","text":"b"},{"entry":"GET /orders","text":"c"}]},
		{"title":"One step left","purpose":"p","clues":[],"steps":[{"entry":"POST /orders","text":"a"},{"entry":"nowhere","text":"b"}]},
		{"title":" ","purpose":"p","clues":[],"steps":[{"entry":"POST /orders","text":"a"},{"entry":"GET /orders","text":"b"}]},
		{"title":"No purpose","purpose":"","clues":[],"steps":[{"entry":"POST /orders","text":"a"},{"entry":"GET /orders","text":"b"}]}
	]}`}
	res := DescribeUsageFlows(context.Background(), flowOptions(t, g, fake), Glossary{}, entries, nil)
	if res.Calls != 1 || len(res.Failed) != 0 || len(res.Flows) != 1 {
		t.Fatalf("result = %+v", res)
	}
	f := res.Flows[0]
	if f.Title != "Order" || !slices.Equal(f.Clues, []string{"test:flow"}) || !slices.Equal(f.Steps, []designdoc.UsageStep{{Entry: "POST /orders", Text: "a"}, {Entry: "GET /orders", Text: "c"}}) {
		t.Errorf("flow = %+v", f)
	}
	// 応答の形は、渡した入口と手掛かりだけを許す
	schema := string(fake.calls[0].Schema)
	if !strings.Contains(schema, `"enum":["GET /orders","GET /orders/{id}","POST /orders"]`) || !strings.Contains(schema, `"enum":["test:flow","doc:README.md#list"]`) {
		t.Errorf("schema = %s", schema)
	}
}

func TestDescribeUsageFlows_Cache(t *testing.T) {
	g, entries := clueGraph(t)
	fake := &flowFake{raw: oneFlow}
	opts := flowOptions(t, g, fake)
	describe := func(desc map[string][]llm.Block) UsageFlowResult {
		return DescribeUsageFlows(context.Background(), opts, Glossary{}, entries, desc)
	}
	first := describe(orderDescriptions())
	again := describe(orderDescriptions())
	if first.Calls != 1 || again.Calls != 0 || len(again.Flows) != 1 || again.Flows[0].Title != "Order" || !slices.Equal(first.Keys, again.Keys) {
		t.Fatalf("the second run must reuse the cache: %+v, %+v", first, again)
	}
	// ユースケースの説明が変わると作り直し、プロダクト概要のキーの材料も変わる
	changed := orderDescriptions()
	changed["POST /orders"][0].Text = "It only stores the order."
	if res := describe(changed); res.Calls != 1 || slices.Equal(res.Keys, first.Keys) {
		t.Errorf("a new description must regenerate the flows: %+v", res)
	}

	// 流れがないという答えも、次から聞き直さない
	fake.raw = `{"flows":[]}`
	for i, calls := range []int{1, 0} {
		if res := describe(nil); res.Calls != calls || len(res.Flows) != 0 || len(res.Failed) != 0 {
			t.Errorf("run %d without flows = %+v", i, res)
		}
	}
}

func TestDescribeUsageFlows_FewEntries(t *testing.T) {
	g, entries := clueGraph(t)
	fake := &flowFake{raw: oneFlow}
	if res := DescribeUsageFlows(context.Background(), flowOptions(t, g, fake), Glossary{}, entries[:1], nil); len(fake.calls) != 0 || len(res.Flows) != 0 || len(res.Keys) != 0 {
		t.Errorf("one entry point has no order: %+v", res)
	}
}

// TestDescribeUsageFlows_Failure は、失敗と読めない応答を報告し、キャッシュに残さないことを確かめる。
func TestDescribeUsageFlows_Failure(t *testing.T) {
	g, entries := clueGraph(t)
	for name, fake := range map[string]*flowFake{"error": {err: errors.New("Prompt is too long")}, "not JSON": {raw: "sorry"}} {
		t.Run(name, func(t *testing.T) {
			opts := flowOptions(t, g, fake)
			for range 2 {
				res := DescribeUsageFlows(context.Background(), opts, Glossary{}, entries, nil)
				if res.Calls != 1 || res.Left != 0 || len(res.Flows) != 0 || len(res.Failed) != 1 || !strings.HasPrefix(res.Failed[0], "usage flows: ") {
					t.Errorf("result = %+v", res)
				}
			}
		})
	}
}

// TestDescribeUsageFlows_Text は、長すぎる文を含む応答を再試行してから失敗にし、文のない段は捨てることを確かめる。
func TestDescribeUsageFlows_Text(t *testing.T) {
	g, entries := clueGraph(t)
	long := strings.Repeat("あ", llm.MaxTextLen+1)
	for name, raw := range map[string]string{
		"title":   strings.Replace(oneFlow, "Order", long, 1),
		"purpose": strings.Replace(oneFlow, "A customer orders.", long, 1),
		"step":    strings.Replace(oneFlow, "Open it.", long, 1),
	} {
		t.Run("長すぎる "+name, func(t *testing.T) {
			fake := &flowFake{raw: raw}
			opts := flowOptions(t, g, &llm.Retrying{Client: fake, Retries: 2})
			res := DescribeUsageFlows(context.Background(), opts, Glossary{}, entries, nil)
			if len(fake.calls) != 3 || len(res.Flows) != 0 || len(res.Failed) != 1 {
				t.Errorf("calls = %d, flows = %d, failed = %d", len(fake.calls), len(res.Flows), len(res.Failed))
			}
		})
	}

	// 上限は文字の数で、ちょうどなら通る
	fake := &flowFake{raw: strings.Replace(oneFlow, "Open it.", strings.Repeat("あ", llm.MaxTextLen), 1)}
	if res := DescribeUsageFlows(context.Background(), flowOptions(t, g, fake), Glossary{}, entries, nil); len(res.Flows) != 1 || len(res.Failed) != 0 {
		t.Errorf("a text at the limit must be kept: failed = %v", res.Failed)
	}

	fake = &flowFake{raw: `{"flows":[
		{"title":"Order","purpose":"p","clues":[],"steps":[{"entry":"POST /orders","text":"a"},{"entry":"GET /orders","text":" \n"},{"entry":"GET /orders/{id}","text":"b"}]},
		{"title":"One step left","purpose":"p","clues":[],"steps":[{"entry":"POST /orders","text":"a"},{"entry":"GET /orders","text":""}]}
	]}`}
	res := DescribeUsageFlows(context.Background(), flowOptions(t, g, fake), Glossary{}, entries, nil)
	if len(res.Flows) != 1 || !slices.Equal(res.Flows[0].Steps, []designdoc.UsageStep{{Entry: "POST /orders", Text: "a"}, {Entry: "GET /orders/{id}", Text: "b"}}) {
		t.Errorf("a step without a text must be dropped: %+v", res.Flows)
	}
}

// TestDescribeUsageFlows_Stopped は、利用上限で止まったときに失敗ではなく残りとして数えることを確かめる。
func TestDescribeUsageFlows_Stopped(t *testing.T) {
	g, entries := clueGraph(t)
	mon := &llm.UsageMonitor{Limit: 0.8}
	mon.Observe(llm.RateLimit{Type: "five_hour", HasUtilization: true, Utilization: 0.9})
	fake := &flowFake{err: llm.ErrRateLimited}
	opts := flowOptions(t, g, fake)
	opts.Monitor = mon
	if res := DescribeUsageFlows(context.Background(), opts, Glossary{}, entries, nil); res.Left != 1 || res.Calls != 0 || len(res.Failed) != 0 {
		t.Errorf("a stopped run must not call: %+v", res)
	}

	// 呼び出しの間に上限に達した
	opts.Monitor = &llm.UsageMonitor{Limit: 0.8}
	opts.Client = stopDuring{fake, opts.Monitor}
	if res := DescribeUsageFlows(context.Background(), opts, Glossary{}, entries, nil); res.Left != 1 || res.Calls != 1 || len(res.Failed) != 0 {
		t.Errorf("a call cut off by the limit must be left, not failed: %+v", res)
	}
}

// stopDuring は、呼び出しの間に利用上限に達したことにする偽の LLM。
type stopDuring struct {
	llm.Client
	mon *llm.UsageMonitor
}

func (s stopDuring) Complete(ctx context.Context, req llm.Request) (llm.Response, error) {
	s.mon.StopForCredits()
	return s.Client.Complete(ctx, req)
}
