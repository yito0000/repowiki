package summarize

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/cache"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

// TestDesignSections はケースと分岐の判断の節。
var TestDesignSections = []string{"cases"}

// tableTestsByPackage は、テーブル駆動テストを持つパッケージ（外部テストパッケージは本体のパッケージにまとめる）ごとのテスト関数を返す。
func tableTestsByPackage(g *graph.Graph) map[string][]graph.Node {
	out := map[string][]graph.Node{}
	for _, n := range g.NodesOfKind(graph.KindTestFunc) {
		d, ok := graph.Data[*graph.TestFuncData](n)
		if !ok || !d.Table {
			continue
		}
		p := strings.TrimSuffix(d.Package, "_test")
		out[p] = append(out[p], n)
	}
	return out
}

// TestDesignCalls は JudgeTests が呼びうる回数を返す。
func TestDesignCalls(g *graph.Graph) int { return len(tableTestsByPackage(g)) }

// TestDesignPrompt は一つのパッケージのケースと分岐の判断のプロンプトと、Target と根拠に使ってよい ID、キャッシュキーの部品を返す。
func TestDesignPrompt(opts Options, pkg string, funcs []graph.Node) (string, []string, []string, []string) {
	g := opts.Graph
	r := &Runner{opts: opts}
	var sb strings.Builder
	sb.WriteString(r.header("For each table-driven test below, compare its cases with the conditional branches of the functions it calls, and judge: "+
		"whether some cases aim at boundary values, whether error paths and abnormal inputs are tested, and which branches look unreached by any case. "+
		"Base the judgment only on the case literals and the function sources given below. Write one or two short blocks for each test with `target` set to its id, "+
		"and list both the test and the functions in `evidence`. Do not suggest new tests.", TestDesignSections))
	keyParts := []string{KindTestDesign, templateVersion(KindTestDesign), opts.Models.Summary}
	keyParts = append(keyParts, opts.Common...)
	var targets, allowed []string
	fmt.Fprintf(&sb, "\nPackage: %s\n", pkg)
	for _, n := range funcs {
		d, _ := graph.Data[*graph.TestFuncData](n)
		targets = append(targets, n.ID)
		allowed = append(allowed, n.ID)
		keyParts = append(keyParts, n.ID, graph.ContentHash(n))
		fmt.Fprintf(&sb, "\nTest id=%s (%d cases)\n", n.ID, d.Cases)
		sb.WriteString(repoInput("cases=\""+n.ID+"\"", strings.Join(d.CaseLiterals, "\n")))
		for _, e := range g.Outgoing(n.ID, graph.EdgeTests) {
			t, ok := g.Node(e.To)
			dd, _ := graph.Data[*graph.DeclData](t)
			if !ok || dd == nil {
				continue
			}
			if !slices.Contains(allowed, t.ID) {
				allowed = append(allowed, t.ID)
			}
			keyParts = append(keyParts, t.ID, graph.ContentHash(t))
			fmt.Fprintf(&sb, "Called function id=%s\n", t.ID)
			sb.WriteString(repoInput("function=\""+t.ID+"\"", dd.Source))
		}
	}
	return sb.String(), targets, allowed, keyParts
}

// JudgeTests は、テーブル駆動テストを持つパッケージごとに一回、ケースと分岐を照合した判断を書かせる。結果はキャッシュする。
// キャッシュキーは、共通の部品に、テスト関数と呼ばれる本体の関数の内容ハッシュを加えて作る。カバレッジの数値は入れない。
func JudgeTests(ctx context.Context, opts Options) DescribeResult {
	res := DescribeResult{Blocks: map[string][]llm.Block{}}
	byPkg := tableTestsByPackage(opts.Graph)
	pkgs := make([]string, 0, len(byPkg))
	for p := range byPkg {
		pkgs = append(pkgs, p)
	}
	sort.Strings(pkgs)
	for _, p := range pkgs {
		prompt, targets, allowed, keyParts := TestDesignPrompt(opts, p, byPkg[p])
		describeCached(ctx, opts, &res, cache.Key(keyParts...), llm.Request{Stage: llm.StageSummary, Model: opts.Models.Summary, Prompt: prompt, Sections: TestDesignSections, Targets: targets, Allowed: allowed, Budget: opts.Budget},
			"test design of "+p, targets)
	}
	return res
}
