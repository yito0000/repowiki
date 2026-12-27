package summarize

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"

	"github.com/yito0000/repowiki/internal/generate/reference"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/graph/registry"
	"github.com/yito0000/repowiki/internal/platform/cache"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

// OverviewSections はプロダクト概要の節。目的、入口と、一つのリクエストかコマンドに起きることの三つの段階（認証と認可、本体の処理、データの記録）。
var OverviewSections = []string{"purpose", "entrypoints", "auth", "operation", "records"}

// overviewEntryLimit は、入口の種類ごとにプロンプトへ載せるノードの数の上限。超えた分は数だけを書く。
const overviewEntryLimit = 40

// overviewMaterialBudget は overviewMaterial の上限（トークン）。モジュール要約などの入力の分を空けて、UseCaseInputBudget より小さくする。テストで小さくする。
var overviewMaterialBudget = 100000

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
	// Packages はパッケージの要約、Tables はテーブルの用途、UseCases はユースケースの流れの説明。どれもノード ID ごとに持ち、overviewMaterial が使う。
	Packages, Tables, UseCases map[string][]llm.Block
	// Pages はプロダクト概要を除く、この生成で作られるページ。
	Pages []OverviewPage
}

// OverviewResult はプロダクト概要の説明の結果。
type OverviewResult struct {
	Blocks []llm.Block
	Cost   float64
	// Calls は claude を起動した回数（失敗した起動も数える）。Left は利用上限で止まって呼ばなかった回数。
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

// overviewMaterial は、一つのリクエストかコマンドに起きることを書くための入力と、根拠に使ってよいノード ID を返す。
// 入口を登録する関数とその呼び出し元のソース、それらのパッケージと直接 import するパッケージの概要、テーブル、ユースケースの流れの順に、上限に収まるだけ載せる。
// 認証などのミドルウェアは登録する関数か、auth(routes()) のようにその呼び出し元で掛けることが多く、ハンドラから辿った流れには現れない。流れは数が多く、先に置くとソースが入らなくなるので最後に置く。
func overviewMaterial(g *graph.Graph, in OverviewInput) (string, []string) {
	var sb strings.Builder
	var allowed []string
	omitted := 0
	add := func(title, id, text string, evidence ...string) {
		part := fmt.Sprintf("\n%s id=%s\n%s", title, id, repoInput("id=\""+id+"\"", text))
		if estimateTokens(sb.String())+estimateTokens(part) > overviewMaterialBudget {
			omitted++
			return
		}
		sb.WriteString(part)
		allowed = append(append(allowed, id), evidence...)
	}

	registrars, pkgs := map[string]bool{}, map[string]bool{}
	for _, n := range g.NodesOfKind(graph.KindEndpoint) {
		if d, ok := graph.Data[*graph.EndpointData](n); ok && !d.ViaImport {
			registrars[d.Registrar] = true
		}
	}
	for _, n := range g.NodesOfKind(graph.KindService) {
		if d, ok := graph.Data[*graph.ServiceData](n); ok {
			for _, e := range g.Incoming(d.Register, graph.EdgeCalls) {
				registrars[e.From] = true
			}
		}
	}
	// 呼び出し元は、登録する関数に近いものから順に後ろへ足す
	funcs := slices.Sorted(maps.Keys(registrars))
	seen := maps.Clone(registrars)
	for i := 0; i < len(funcs); i++ {
		var callers []string
		for _, e := range g.Incoming(funcs[i], graph.EdgeCalls) {
			if !seen[e.From] {
				seen[e.From] = true
				callers = append(callers, e.From)
			}
		}
		slices.Sort(callers)
		funcs = append(funcs, callers...)
	}
	for _, id := range funcs {
		n, _ := g.Node(id)
		d, ok := graph.Data[*graph.DeclData](n)
		if !ok {
			continue
		}
		title := "Function that registers entry points and applies the middleware, if any"
		if !registrars[id] {
			title = "Function that leads to the registration of entry points and may apply middleware to them"
		}
		add(title, id, d.Source)
		pkgs[d.Package] = true
		for _, e := range g.Outgoing(d.Package, graph.EdgeImports) {
			pkgs[e.To] = true
		}
	}
	for _, id := range slices.Sorted(maps.Keys(pkgs)) {
		blocks := slices.DeleteFunc(slices.Clone(in.Packages[id]), func(b llm.Block) bool { return b.Section != "overview" })
		if len(blocks) > 0 {
			add("Package", id, summaryText(blocks), evidenceOf(blocks)...)
		}
	}
	for _, t := range g.NodesOfKind(graph.KindTable) {
		d, ok := graph.Data[*graph.TableData](t)
		if !ok {
			continue
		}
		text := d.DisplayName() + ": " + d.Comment
		for _, b := range in.Tables[t.ID] {
			if b.Target == t.ID { // 列の説明は載せない
				text += b.Text
			}
		}
		add("Table", t.ID, text)
	}
	for _, id := range sortedBlockKeys(in.UseCases) {
		add("What happens inside the entry point", id, summaryText(in.UseCases[id]), evidenceOf(in.UseCases[id])...)
	}
	if omitted > 0 {
		fmt.Fprintf(&sb, "\n(%d more items like these were omitted to fit the input limit)\n", omitted)
	}
	return sb.String(), allowed
}

// OverviewKey はプロダクト概要のキャッシュキー。
// 共通の部品、モジュール要約のキー、機能の一覧（slug と title）、作られるページ（パス、題、キー）、入口、overviewMaterial の文から作る。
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
		material, _ := overviewMaterial(opts.Graph, in)
		parts = append(parts, "material", material)
	}
	return cache.Key(parts...)
}

// OverviewPrompt はプロダクト概要のプロンプトと、根拠に使ってよいノード ID を返す。
func OverviewPrompt(opts Options, in OverviewInput) (string, []string) {
	r := &Runner{opts: opts}
	g := opts.Graph
	var sb strings.Builder
	sb.WriteString(r.header("Write the top page of the wiki: what the repository is for (section `purpose`), which entry points it offers to its users "+
		"(section `entrypoints`): commands, servers, and the public API of its libraries, and what roughly happens to one request or one command "+
		"(sections `auth`, `operation`, and `records`). "+
		"Mention every kind of entry point listed below, and put the ids of the nodes of that kind in `evidence`. "+
		"`auth` is how a caller is identified and what the caller is then permitted to do. "+
		"`operation` is the main work, such as storing, updating, deleting, or reading, and what it is done to. "+
		"`records` is what is recorded and what the records are for, such as metadata for showing lists, a history, or aggregation. "+
		"Write two or three sentences for each of these three sections, about the application as a whole and not about one function or one entry point at a time, for a reader who has never seen the code. "+
		"Leave a section out when the input shows nothing for it, and never claim that the application does not have something. "+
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
	if g != nil {
		material, ids := overviewMaterial(g, in)
		sb.WriteString(material)
		allow(ids...)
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

// DescribeOverview は、ほかのすべての要約とページを決めた後に、一回の呼び出しでプロダクト概要の目的、入口、処理の流れの概要を書かせる。結果はキャッシュする。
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
	res.Calls += 1 + resp.Retries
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
