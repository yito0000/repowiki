package summarize

import (
	"context"
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/graph/registry"
	"github.com/yito0000/repowiki/internal/platform/cache"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

// domainFake は選択の呼び出しで、渡された候補の先頭と、候補の外の ID を選ぶ。
type domainFake struct{ prompts []string }

func (f *domainFake) Complete(_ context.Context, req llm.Request) (llm.Response, error) {
	f.prompts = append(f.prompts, req.Prompt)
	var first string
	for _, line := range strings.Split(req.Prompt, "\n") {
		if rest, ok := strings.CutPrefix(line, "type id="); ok {
			first, _, _ = strings.Cut(rest, " ")
			break
		}
	}
	raw, _ := json.Marshal(map[string]any{"domain": []map[string]any{{"slug": "order", "title": "注文", "members": []string{first, "m/x#Outside"}}}})
	return llm.Response{Raw: raw}, nil
}

func domainTestGraph() *graph.Graph {
	g := graph.New()
	for _, name := range []string{"Order", "Customer", "Cache"} {
		g.AddNode(graph.Node{ID: "m/shop#" + name, Kind: graph.KindType, Name: name, Data: &graph.DeclData{Package: "m/shop", Source: "type " + name + " struct{}"}})
	}
	g.AddEdge(graph.Edge{From: "m/shop#Order", To: "m/shop#Customer", Kind: graph.EdgeTypeRef, Data: graph.TypeRefData{Via: graph.TypeRefField, Name: "Customer"}})
	return g
}

func TestSelectDomain(t *testing.T) {
	g := domainTestGraph()
	var logs []string
	fake := &domainFake{}
	opts := Options{Graph: g, Client: fake, Log: func(s string) { logs = append(logs, s) }}
	reg := &registry.Registry{}
	if err := SelectDomain(context.Background(), opts, reg, []string{"m/shop#Order", "m/shop#Cache"}, 200); err != nil {
		t.Fatal(err)
	}
	t.Run("候補の外の型が返ると捨てられ、ログに出る", func(t *testing.T) {
		if !slices.Equal(reg.Units[0].Members, []string{"m/shop#Order"}) || len(logs) != 1 || !strings.Contains(logs[0], "m/x#Outside") {
			t.Errorf("units = %+v, logs = %v", reg.Units, logs)
		}
	})
	t.Run("選ばれなかった候補は excluded に入る", func(t *testing.T) {
		if !slices.Equal(reg.Excluded, []string{"m/shop#Cache"}) {
			t.Errorf("excluded = %v", reg.Excluded)
		}
	})
	t.Run("二回目は domain.yaml にない候補だけが渡される", func(t *testing.T) {
		unassigned := reg.Unassigned([]string{"m/shop#Order", "m/shop#Cache", "m/shop#Customer"})
		if err := SelectDomain(context.Background(), opts, reg, unassigned, 200); err != nil {
			t.Fatal(err)
		}
		p := fake.prompts[1]
		cands := p[strings.Index(p, "Candidate types:"):]
		if strings.Contains(cands, "id=m/shop#Order ") || strings.Contains(cands, "id=m/shop#Cache ") || !strings.Contains(cands, "id=m/shop#Customer ") {
			t.Errorf("candidates:\n%s", cands)
		}
	})
}

func TestDescribeDomain_Key(t *testing.T) {
	g := domainTestGraph()
	repo := t.TempDir()
	fake := &recorder{}
	opts := Options{Graph: g, Client: fake, Store: &cache.Store{Root: filepath.Join(repo, ".repowiki")}, Models: Models{Page: "opus"}}
	types := []string{"m/shop#Order", "m/shop#Customer"}
	if res := DescribeDomain(context.Background(), opts, Glossary{}, types); res.Calls != 1 || len(res.Types["m/shop#Order"]) != 1 {
		t.Fatalf("first = %+v", res)
	}
	checkPromptGolden(t, "domain", fake.calls[0].Prompt)
	if res := DescribeDomain(context.Background(), opts, Glossary{}, types); res.Calls != 0 {
		t.Errorf("second = %+v", res)
	}
	t.Run("ドメインの型のフィールドを変えると説明が作り直される", func(t *testing.T) {
		n, _ := g.Node("m/shop#Customer")
		n.Data.(*graph.DeclData).Source = "type Customer struct{ Name string }"
		if res := DescribeDomain(context.Background(), opts, Glossary{}, types); res.Calls != 1 {
			t.Errorf("after change = %+v", res)
		}
	})
}
