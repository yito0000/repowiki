package summarize

import (
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

// budgetFixture は、パッケージ a〜g と、a から b への参照 10 件と呼び出し 1 件、c〜g から b への呼び出し 1 件ずつを持つモジュールと、
// 概要と構成の節を持つパッケージ要約を用意する。
func budgetFixture(t *testing.T) (*Runner, *task) {
	t.Helper()
	g := graph.New()
	g.AddNode(graph.Node{ID: "mod:m", Kind: graph.KindModule, Name: "m", Data: &graph.ModuleData{Path: "m"}})
	pkgs := map[string]graph.Node{}
	names := []string{"a", "b", "c", "d", "e", "f", "g"}
	for _, name := range names {
		pkg := "m/" + name
		file := name + "/x.go"
		pkgs[name] = graph.Node{ID: pkg, Kind: graph.KindPackage, Name: name, Data: &graph.PackageData{ImportPath: pkg, Module: "m"}}
		g.AddNode(pkgs[name])
		g.AddNode(graph.Node{ID: file, Kind: graph.KindFile, Data: &graph.FileData{Path: file}})
		g.AddEdge(graph.Edge{From: "mod:m", To: pkg, Kind: graph.EdgeContains})
		g.AddEdge(graph.Edge{From: pkg, To: file, Kind: graph.EdgeContains})
	}
	decl := func(pkg, name, file string) string {
		id := pkg + "#" + name
		g.AddNode(graph.Node{ID: id, Kind: graph.KindFunction, Name: name, Data: &graph.DeclData{Package: pkg}})
		g.AddEdge(graph.Edge{From: file, To: id, Kind: graph.EdgeContains})
		return id
	}
	run := decl("m/a", "Run", "a/x.go")
	main := decl("m/c", "Main", "c/x.go")
	var bDecls []string
	for _, n := range []string{"B0", "B1", "B2", "B3", "B4", "B5", "B6", "B7", "B8", "B9"} {
		id := decl("m/b", n, "b/x.go")
		bDecls = append(bDecls, id)
		g.AddEdge(graph.Edge{From: "a/x.go", To: id, Kind: graph.EdgeReferences})
	}
	g.AddEdge(graph.Edge{From: run, To: bDecls[0], Kind: graph.EdgeCalls, Data: graph.CallsData{}})
	g.AddEdge(graph.Edge{From: main, To: bDecls[1], Kind: graph.EdgeCalls, Data: graph.CallsData{}})
	for _, name := range names[3:] {
		caller := decl("m/"+name, "Call", name+"/x.go")
		g.AddEdge(graph.Edge{From: caller, To: bDecls[2], Kind: graph.EdgeCalls, Data: graph.CallsData{}})
	}

	r := &Runner{opts: Options{Graph: g, Language: "en"}, res: &Result{Packages: map[string][]llm.Block{}}}
	mt := &task{id: "module:mod:m", kind: moduleTask, mod: g.NodesOfKind(graph.KindModule)[0]}
	for _, name := range names {
		p := pkgs[name]
		r.res.Packages[p.ID] = []llm.Block{
			{Kind: llm.Paragraph, Section: "overview", Text: "Package " + name + " overview.", Basis: llm.Judgment, Evidence: []string{p.ID}},
			{Kind: llm.Paragraph, Section: "structure", Text: strings.Repeat("Long structure text of "+name+". ", 40), Basis: llm.Judgment, Evidence: []string{p.ID}},
		}
		mt.deps = append(mt.deps, &task{id: "package:" + p.ID, kind: packageTask, pkg: p})
	}
	return r, mt
}

func withBudget(t *testing.T, tokens int) {
	t.Helper()
	old := moduleBudget
	moduleBudget = tokens
	t.Cleanup(func() { moduleBudget = old })
}

func TestModulePrompt_Budget(t *testing.T) {
	r, mt := budgetFixture(t)
	g := r.opts.Graph
	refs, calls := moduleRefs(g, mt.mod), moduleCalls(g, mt.mod)
	if len(refs) != 10 || len(calls) != 6 {
		t.Fatalf("fixture: refs=%d calls=%d", len(refs), len(calls))
	}
	size := func(level int) int {
		withBudget(t, 1<<30)
		p, _ := r.modulePromptAt(mt, refs, calls, level)
		return estimateTokens(p)
	}
	full, pairs, overview := size(moduleFull), size(modulePairs), size(moduleOverview)
	if !(full > pairs && pairs > overview) {
		t.Fatalf("each level must be smaller: full=%d pairs=%d overview=%d", full, pairs, overview)
	}

	t.Run("上限に収まるときは一件ずつ並び、まとめた旨は書かれない", func(t *testing.T) {
		withBudget(t, full)
		p, _ := r.modulePrompt(mt)
		if !strings.Contains(p, "a/x.go (package m/a) uses m/b#B9") || !strings.Contains(p, "m/c#Main calls m/b#B1") || strings.Contains(p, "too large") {
			t.Errorf("full input expected:\n%s", p)
		}
	})
	t.Run("参照と呼び出しが上限を超えると、組ごとの件数と三つまでの例にまとまる", func(t *testing.T) {
		withBudget(t, full-1)
		p, allowed := r.modulePrompt(mt)
		if !strings.Contains(p, "aggregated per package pair") || !strings.Contains(p, "- m/a -> m/b: 10 uses, 1 calls; e.g. m/b#B0, m/b#B1, m/b#B2\n") ||
			!strings.Contains(p, "- m/c -> m/b: 0 uses, 1 calls; e.g. m/b#B1\n") || strings.Contains(p, "uses m/b#B9") {
			t.Errorf("pair input expected:\n%s", p)
		}
		if !strings.Contains(p, "Long structure text") {
			t.Error("package summaries must be kept at the pair level")
		}
		for _, id := range allowed {
			if id == "m/b#B9" {
				t.Error("an ID not shown in the input must not be allowed")
			}
		}
	})
	t.Run("それでも超えると、パッケージ要約が概要の節だけになる", func(t *testing.T) {
		withBudget(t, pairs-1)
		var logs []string
		r.opts.Log = func(s string) { logs = append(logs, s) }
		defer func() { r.opts.Log = nil }()
		p, _ := r.modulePrompt(mt)
		if len(logs) != 1 || !strings.Contains(logs[0], "package summaries cut to the overview") {
			t.Errorf("the reduction must be logged: %q", logs)
		}
		if !strings.Contains(p, "only the overview of each package summary") || strings.Contains(p, "Long structure text") ||
			!strings.Contains(p, "Package a overview.") || !strings.Contains(p, "e.g. m/b#B0") {
			t.Errorf("overview input expected:\n%s", p)
		}
	})
	t.Run("それでも超えると、例が外れ、件数の多い組から残り、省いた組の数が書かれる", func(t *testing.T) {
		withBudget(t, 1<<30)
		all, _ := r.modulePromptAt(mt, refs, calls, moduleTopPairs)
		first := "- m/a -> m/b: 10 uses, 1 calls\n"
		i := strings.Index(all, first)
		if i < 0 {
			t.Fatalf("pairs must be listed most first:\n%s", all)
		}
		// 一つめの組だけが入る上限にする（省いた組の数の注記の分を残す）
		withBudget(t, (i+len(first)+omittedNoteBytes)/3+1)
		p, _ := r.modulePrompt(mt)
		if !strings.Contains(p, first) || strings.Contains(p, "m/c -> m/b") || strings.Contains(p, "e.g.") ||
			!strings.Contains(p, "(5 other package pairs with fewer uses and calls are omitted.)") {
			t.Errorf("top pairs input expected:\n%s", p)
		}
	})
}

// TestModuleKey_Budget は、上限の値がモジュール要約のキャッシュキーに入ることを確かめる。
func TestModuleKey_Budget(t *testing.T) {
	repo := copyRepo(t)
	g := analyze(t, repo)
	key := func() string {
		r, err := New(options(repo, g, &recorder{}))
		if err != nil {
			t.Fatal(err)
		}
		for _, tk := range r.tasks {
			if tk.kind == moduleTask {
				return tk.baseKey
			}
		}
		return ""
	}
	before := key()
	withBudget(t, 1000)
	if key() == before {
		t.Error("module key must change with the input budget")
	}
}
