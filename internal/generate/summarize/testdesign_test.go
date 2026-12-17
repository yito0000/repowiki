package summarize

import (
	"context"
	"path/filepath"
	"slices"
	"testing"

	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/cache"
)

func testDesignGraph() *graph.Graph {
	g := graph.New()
	add := func(pkg, name, src string) string {
		id := graph.DeclID(pkg, name)
		g.AddNode(graph.Node{ID: id, Kind: graph.KindFunction, Name: name, Data: &graph.DeclData{Package: pkg, Source: src}})
		return id
	}
	parse := add("m/calc", "Parse", "func Parse(s string) (int, error) {\n\tif len(s) == 0 {\n\t\treturn 0, errors.New(\"empty\")\n\t}\n\treturn len(s), nil\n}")
	add("m/other", "F", "func F() {}")
	test := func(pkg, name string, cases []string, target string) {
		id := graph.TestFuncID(pkg, name)
		g.AddNode(graph.Node{ID: id, Kind: graph.KindTestFunc, Name: name, Data: &graph.TestFuncData{Package: pkg, Kind: "Test", Table: true, Cases: len(cases), CaseLiterals: cases, Source: name}})
		g.AddEdge(graph.Edge{From: id, To: target, Kind: graph.EdgeTests})
	}
	test("m/calc", "TestParse", []string{`{"", 0}`, `{"a", 1}`}, parse)
	test("m/other", "TestF", []string{`{}`}, "m/other#F")
	return g
}

func TestJudgeTests(t *testing.T) {
	g := testDesignGraph()
	repo := t.TempDir()
	fake := &recorder{}
	opts := Options{Graph: g, Client: fake, Store: &cache.Store{Root: filepath.Join(repo, ".repowiki")}, Models: Models{Summary: "sonnet"}}
	res := JudgeTests(context.Background(), opts)
	if res.Calls != 2 || len(res.Failed) != 0 {
		t.Fatalf("result = %+v", res)
	}
	for _, c := range fake.calls {
		if slices.Contains(c.Targets, graph.TestFuncID("m/calc", "TestParse")) {
			checkPromptGolden(t, "testdesign", c.Prompt)
		}
	}
	t.Run("空の文字列のケースと len(s) == 0 の分岐で、判断の根拠が TestParse と Parse になる", func(t *testing.T) {
		var req = fake.calls[0]
		for _, c := range fake.calls {
			if slices.Contains(c.Targets, graph.TestFuncID("m/calc", "TestParse")) {
				req = c
			}
		}
		if !slices.Contains(req.Allowed, graph.TestFuncID("m/calc", "TestParse")) || !slices.Contains(req.Allowed, "m/calc#Parse") {
			t.Errorf("allowed = %v", req.Allowed)
		}
	})
	t.Run("本体の関数を変えるとそのパッケージの判断だけが作り直される", func(t *testing.T) {
		n, _ := g.Node("m/calc#Parse")
		n.Data.(*graph.DeclData).Source += "\n"
		before := len(fake.calls)
		res := JudgeTests(context.Background(), opts)
		if res.Calls != 1 || len(fake.calls) != before+1 || !slices.Contains(fake.calls[before].Targets, graph.TestFuncID("m/calc", "TestParse")) {
			t.Errorf("result = %+v", res)
		}
	})
}
