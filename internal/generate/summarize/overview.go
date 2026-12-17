package summarize

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/yito0000/repowiki/internal/generate/reference"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/graph/registry"
	"github.com/yito0000/repowiki/internal/platform/cache"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

// OverviewSections はプロダクト概要の節。目的と入口。
var OverviewSections = []string{"purpose", "entrypoints"}

// overviewEntryLimit は、入口の種類ごとにプロンプトへ載せるノードの数の上限。超えた分は数だけを書く。
const overviewEntryLimit = 40

// OverviewPage はプロダクト概要の入力にする、作られたページ。
type OverviewPage struct {
	// Path は出力先からのパス、Title はページの題、Lead は最初の段落。
	Path, Title, Lead string
	// Key はページの LLM の呼び出しのキーをまとめたもの。LLM を使わないページは空にする。
	Key string
}

// OverviewInput はプロダクト概要の呼び出しの入力。
type OverviewInput struct {
	// Modules はモジュールのノード ID ごとの要約、ModuleKeys はその要約のキー。
	Modules    map[string][]llm.Block
	ModuleKeys map[string]string
	// Features は機能の一覧（slug と title を使う）。
	Features []registry.Unit
	// Pages はプロダクト概要を除く、この生成で作られるページ。
	Pages []OverviewPage
}

// OverviewResult はプロダクト概要の説明の結果。
type OverviewResult struct {
	Blocks []llm.Block
	Cost   float64
	// Calls は LLM を呼んだ回数。Left は利用上限で止まって呼ばなかった回数。
	Calls, Left int
	Failed      []string
}

// overviewEntries は入口のノードを種類ごとに ID の順で返す。
// CLI のコマンド、gRPC のサービス、HTTP のエンドポイント、main のパッケージ、公開 API を持つパッケージ。
func overviewEntries(g *graph.Graph) [][2]any {
	var mains, libs []graph.Node
	public := map[string]bool{}
	for _, n := range g.Nodes() {
		if reference.IsPublicAPI(g, n) {
			if dd, ok := graph.Data[*graph.DeclData](n); ok {
				public[dd.Package] = true
			}
		}
	}
	for _, p := range g.NodesOfKind(graph.KindPackage) {
		pd, _ := graph.Data[*graph.PackageData](p)
		if pd == nil || pd.XTest {
			continue
		}
		if pd.Name == "main" {
			mains = append(mains, p)
		} else if public[p.ID] {
			libs = append(libs, p)
		}
	}
	return [][2]any{
		{"Command", g.NodesOfKind(graph.KindCommand)},
		{"Service", g.NodesOfKind(graph.KindService)},
		{"Endpoint", g.NodesOfKind(graph.KindEndpoint)},
		{"Main package", mains},
		{"Library package with a public API", libs},
	}
}

// OverviewKey はプロダクト概要のキャッシュキー。
// 共通の部品、モジュール要約のキー、機能の一覧（slug と title）、作られるページ（パス、題、キー）から作る。
// 設計書の本文ではなくキーを使うので、内容の変わらない再生成では作り直さない。
func OverviewKey(opts Options, in OverviewInput) string {
	parts := []string{KindOverview, templateVersion(KindOverview), opts.Models.Page}
	parts = append(parts, opts.Common...)
	var mods []string
	for id := range in.Modules {
		mods = append(mods, id)
	}
	for id := range in.ModuleKeys {
		if _, ok := in.Modules[id]; !ok {
			mods = append(mods, id)
		}
	}
	sort.Strings(mods)
	for _, id := range mods {
		parts = append(parts, "module", id, in.ModuleKeys[id])
	}
	for _, u := range in.Features {
		parts = append(parts, "feature", u.Slug, u.Title)
	}
	for _, p := range in.Pages {
		parts = append(parts, "page", p.Path, p.Title, p.Key)
	}
	if opts.Graph != nil {
		for _, e := range overviewEntries(opts.Graph) {
			for _, n := range e[1].([]graph.Node) {
				parts = append(parts, "entry", n.ID)
			}
		}
	}
	return cache.Key(parts...)
}

// OverviewPrompt はプロダクト概要のプロンプトと、根拠に使ってよいノード ID を返す。
func OverviewPrompt(opts Options, in OverviewInput) (string, []string) {
	r := &Runner{opts: opts}
	g := opts.Graph
	var sb strings.Builder
	sb.WriteString(r.header("Write the top page of the wiki: what the repository is for (section `purpose`), and which entry points it offers to its users "+
		"(section `entrypoints`): commands, servers, and the public API of its libraries. "+
		"Mention every kind of entry point listed below, and put the ids of the nodes of that kind in `evidence`. "+
		"Do not list the pages of the wiki; the table of contents is written separately.", OverviewSections))
	var allowed []string
	seen := map[string]bool{}
	allow := func(ids ...string) {
		for _, id := range ids {
			if !seen[id] {
				seen[id] = true
				allowed = append(allowed, id)
			}
		}
	}
	var mods []string
	for id := range in.Modules {
		mods = append(mods, id)
	}
	sort.Strings(mods)
	for _, id := range mods {
		allow(id)
		fmt.Fprintf(&sb, "\nModule id=%s\n", id)
		sb.WriteString(repoInputIfAny("summary=\""+id+"\"", summaryText(in.Modules[id])))
		allow(evidenceOf(in.Modules[id])...)
	}
	if g != nil {
		for _, m := range g.NodesOfKind(graph.KindModule) {
			allow(m.ID)
		}
		for _, e := range overviewEntries(g) {
			label, nodes := e[0].(string), e[1].([]graph.Node)
			if len(nodes) == 0 {
				continue
			}
			fmt.Fprintf(&sb, "\n%s (%d):\n", label, len(nodes))
			for i, n := range nodes {
				if i == overviewEntryLimit {
					fmt.Fprintf(&sb, "... and %d more\n", len(nodes)-i)
					break
				}
				allow(n.ID)
				fmt.Fprintf(&sb, "- id=%s name=%s\n", n.ID, n.Name)
			}
		}
	}
	if len(in.Features) > 0 {
		sb.WriteString("\nFeatures of the reference:\n")
		var titles []string
		for _, u := range in.Features {
			titles = append(titles, fmt.Sprintf("- %s (%s)", u.Title, u.Slug))
		}
		sb.WriteString(repoInput("features", strings.Join(titles, "\n")))
	}
	var design []string
	for _, p := range in.Pages {
		if strings.HasPrefix(p.Path, "design/") && !strings.Contains(strings.TrimPrefix(p.Path, "design/"), "/") {
			design = append(design, fmt.Sprintf("- %s: %s", p.Title, p.Lead))
		}
	}
	if len(design) > 0 {
		sb.WriteString("\nDesign documents (title: first paragraph):\n")
		sb.WriteString(repoInput("design", strings.Join(design, "\n")))
	}
	return sb.String(), allowed
}

// DescribeOverview は、ほかのすべての要約とページを決めた後に、一回の呼び出しでプロダクト概要の目的と入口を書かせる。結果はキャッシュする。
func DescribeOverview(ctx context.Context, opts Options, in OverviewInput) OverviewResult {
	var res OverviewResult
	key := OverviewKey(opts, in)
	if e, ok, err := opts.Store.Get(key); err == nil && ok {
		res.Blocks = e.Blocks
		return res
	}
	if opts.Monitor.Stopped() {
		res.Left++
		return res
	}
	prompt, allowed := OverviewPrompt(opts, in)
	req := llm.Request{Stage: llm.StagePage, Model: opts.Models.Page, Prompt: prompt, Sections: OverviewSections, Allowed: allowed, Budget: opts.Budget}
	resp, err := opts.Client.Complete(ctx, req)
	res.Calls++
	res.Cost += resp.Cost
	if err != nil {
		if opts.Monitor.Stopped() && (errors.Is(err, llm.ErrRateLimited) || errors.Is(err, llm.ErrCreditsRequired)) {
			res.Left++
			return res
		}
		res.Failed = append(res.Failed, fmt.Sprintf("product overview: %v", err))
		return res
	}
	if err := opts.Store.Put(key, cache.Entry{Blocks: resp.Blocks, Cost: resp.Cost}); err != nil {
		res.Failed = append(res.Failed, fmt.Sprintf("product overview: %v", err))
	}
	res.Blocks = resp.Blocks
	return res
}

// PageKey は、ページの LLM の呼び出しのキーを一つにまとめる。キーがなければ空の文字列を返す。
func PageKey(keys ...string) string {
	var ks []string
	for _, k := range keys {
		if k != "" {
			ks = append(ks, k)
		}
	}
	if len(ks) == 0 {
		return ""
	}
	sort.Strings(ks)
	b, _ := json.Marshal(ks)
	return cache.Key("page", string(b))
}
