package designdoc

import (
	"sort"
	"strings"

	"github.com/yito0000/repowiki/internal/generate/block"
	"github.com/yito0000/repowiki/internal/generate/mermaid"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/graph/registry"
	"github.com/yito0000/repowiki/internal/platform/i18n"
	"github.com/yito0000/repowiki/internal/platform/llm"
	"github.com/yito0000/repowiki/internal/platform/workspace"
)

// DomainPath は設計書「ドメインモデル」のページのパス。
const DomainPath = "design/domain-model.md"

// DomainKey はドメインの型の一覧の YAML のキー。
const DomainKey = "domain"

// DomainHeader は domain.yaml の先頭に書くコメントを返す。
func DomainHeader(lang i18n.Lang) string {
	return lang.T("# repowiki が候補から選んだドメインの中心の型。書き換えると次の生成の入力になる。\n" +
		"# members には型のノードの ID だけを書ける。excluded に書いた型は候補として LLM に渡さない。\n")
}

// DomainCandidateLimit は LLM に渡す候補の数の上限。超えたら参照の多い順に渡す。
const DomainCandidateLimit = 200

// ioSuffixes は、ハンドラの入出力のための型によく付く名前の末尾。
var ioSuffixes = []string{"Request", "Response", "Req", "Resp", "Payload", "Input", "Output", "DTO", "Params", "Body"}

// DomainCandidates は、ドメインの型の候補を参照の多い順（同数なら ID の順）に返す。
// 候補は、リポジトリ内の型のうち、二つ以上のパッケージから参照されるか、メソッドを持つか、テーブルと対応づいたもの。
// 生成コードとテストファイルの型は外す。テーブルと対応せず、ハンドラと同じファイルにあって入出力の名前を持つ型も、
// ハンドラの入出力のための型として外す。
func DomainCandidates(g *graph.Graph) []string {
	handlerFiles := map[string]bool{}
	for _, ep := range g.NodesOfKind(graph.KindEndpoint) {
		for _, e := range g.Outgoing(ep.ID, graph.EdgeHandles) {
			if h, ok := g.Node(e.To); ok {
				handlerFiles[h.Location.File] = true
			} else if hd, ok := graph.EdgeAttr[graph.HandlesData](e); ok {
				if i, ok := g.Node(hd.Interface); ok {
					handlerFiles[i.Location.File] = true
				}
			}
		}
	}
	methods := map[string]bool{}
	for _, m := range g.NodesOfKind(graph.KindMethod) {
		if dd, ok := graph.Data[*graph.DeclData](m); ok {
			methods[graph.DeclID(dd.Package, dd.Receiver)] = true
		}
	}
	type cand struct {
		id   string
		refs int
	}
	var out []cand
	for _, n := range g.NodesOfKind(graph.KindType) {
		dd, ok := graph.Data[*graph.DeclData](n)
		if !ok || testOrGenerated(g, n.Location.File) {
			continue
		}
		pkgs := map[string]bool{dd.Package: true}
		refs := 0
		for _, e := range g.Incoming(n.ID, graph.EdgeReferences) {
			refs++
			if p := packageOfFile(g, e.From); p != "" {
				pkgs[p] = true
			}
		}
		for _, e := range g.Incoming(n.ID, graph.EdgeTypeRef) {
			refs++
			if from, ok := g.Node(e.From); ok {
				if fd, ok := graph.Data[*graph.DeclData](from); ok {
					pkgs[fd.Package] = true
				}
			}
		}
		table := len(g.Outgoing(n.ID, graph.EdgeMapsTo)) > 0
		if !table && handlerFiles[n.Location.File] && hasIOSuffix(n.Name) {
			continue
		}
		if len(pkgs) >= 2 || methods[n.ID] || table {
			out = append(out, cand{n.ID, refs})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].refs != out[j].refs {
			return out[i].refs > out[j].refs
		}
		return out[i].id < out[j].id
	})
	ids := make([]string, len(out))
	for i, c := range out {
		ids[i] = c.id
	}
	return ids
}

func hasIOSuffix(name string) bool {
	for _, s := range ioSuffixes {
		if strings.HasSuffix(name, s) && len(name) > len(s) {
			return true
		}
	}
	return false
}

func testOrGenerated(g *graph.Graph, file string) bool {
	f, ok := g.Node(graph.FileID(file))
	if !ok {
		return strings.HasSuffix(file, "_test.go")
	}
	fd, _ := graph.Data[*graph.FileData](f)
	return fd != nil && (fd.Test || fd.Generated)
}

func packageOfFile(g *graph.Graph, file string) string {
	for _, e := range g.Incoming(file, graph.EdgeContains) {
		if n, ok := g.Node(e.From); ok && n.Kind == graph.KindPackage {
			return n.ID
		}
	}
	return ""
}

// DomainInput はドメインモデルのページの入力。
type DomainInput struct {
	Graph *graph.Graph
	Links Links
	// Domain はドメインの型の一覧。nil なら（--no-llm）ページを作らない。
	Domain *registry.Registry
	// Descriptions は型のノード ID ごとの説明。
	Descriptions map[string][]llm.Block
	LLMBlock     func(from string, b llm.Block) block.Block
	// TablePage はテーブルのノード ID から、そのテーブルを載せた DB 設計のページのパスを返す。空ならリンクを置かない。
	TablePage func(tableID string) string
	// PackagePage はパッケージのノード ID から、そのパッケージのページのパスを返す。nil なら図の型にページを付けない。
	PackagePage func(pkgID string) string
	MaxNodes    int
	// Depth はユースケースを辿る深さの上限。
	Depth int
}

// DomainTypes は domain.yaml の members のうち、グラフに実在する型のノード ID を、重複を除いて返す。
func DomainTypes(g *graph.Graph, r *registry.Registry) []string {
	if r == nil {
		return nil
	}
	var out []string
	seen := map[string]bool{}
	for _, u := range r.Units {
		for _, id := range u.Members {
			n, ok := g.Node(id)
			if !ok || (n.Kind != graph.KindType && n.Kind != graph.KindInterface) || seen[id] {
				continue
			}
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

// Domain はドメインモデルのページを組み立てる。ドメインの型が一つもなければ nil を返す。
func Domain(in DomainInput) *Page {
	g := in.Graph
	types := DomainTypes(g, in.Domain)
	if len(types) == 0 {
		return nil
	}
	isDomain := map[string]bool{}
	for _, id := range types {
		isDomain[id] = true
	}
	// 図に載せる順：ドメインの型どうしの参照の多い順
	degree := map[string]int{}
	var rels []graph.Edge
	for _, id := range types {
		for _, e := range g.Outgoing(id, graph.EdgeTypeRef) {
			if isDomain[e.To] {
				degree[e.From]++
				degree[e.To]++
				rels = append(rels, e)
			}
		}
	}
	ordered := append([]string(nil), types...)
	sort.SliceStable(ordered, func(i, j int) bool {
		if degree[ordered[i]] != degree[ordered[j]] {
			return degree[ordered[i]] > degree[ordered[j]]
		}
		return ordered[i] < ordered[j]
	})
	limit := in.MaxNodes
	if limit <= 0 {
		limit = 30
	}
	drawn, rest := ordered, []string(nil)
	if len(ordered) > limit {
		drawn, rest = ordered[:limit], ordered[limit:]
	}

	p := &Page{Path: DomainPath}
	lang := in.Links.Lang()
	p.heading(1, lang.T("ドメインモデル"))
	p.para(lang.F("ドメインの中心となる型と、型のあいだの参照の関係。型は、静的に絞った候補から LLM が選び、%s に固定している。", code(string(workspace.Domain))), types...)

	p.heading(2, lang.T("クラス図"))
	var classes []mermaid.Class
	var crs []mermaid.ClassRelation
	inDrawn := map[string]bool{}
	for _, id := range drawn {
		n, _ := g.Node(id)
		inDrawn[id] = true
		c := mermaid.Class{ID: id, Label: n.Name}
		if dd, ok := graph.Data[*graph.DeclData](n); ok && in.PackagePage != nil {
			c.Page = in.PackagePage(dd.Package)
		}
		classes = append(classes, c)
	}
	ev := append([]string(nil), drawn...)
	for _, e := range rels {
		if !inDrawn[e.From] || !inDrawn[e.To] {
			continue
		}
		d, _ := graph.EdgeAttr[graph.TypeRefData](e)
		crs = append(crs, mermaid.ClassRelation{From: e.From, To: e.To, Kind: d.Via, Label: d.Name})
	}
	p.diagram(mermaid.ClassDiagramOf(classes, crs), ev...)
	p.para(lang.T("実線の矢印はフィールド、ひし形は埋め込み、点線の矢印はメソッドの引数か戻り値での参照を表す。"), ev...)
	if len(rest) > 0 {
		p.para(lang.F("型が %d あり、図の上限（%d）を超えたため、次の型は図に載せていない。", len(ordered), limit), rest...)
		for _, id := range rest {
			n, _ := g.Node(id)
			p.item(code(n.Name), id)
		}
	}

	p.heading(2, lang.Plural("型"))
	sorted := append([]string(nil), types...)
	sort.Strings(sorted)
	usedBy := map[string][]conceptLink{} // 型の ID ごとの、登場するユースケース（題の順）
	for _, u := range UseCases(g, in.Depth, lang) {
		link := mdLink(u.Title, in.Links.Page(p.Path, UseCasesPath)+"#"+u.Anchor)
		for _, t := range UseCaseTypes(g, u, types) {
			usedBy[t.ID] = append(usedBy[t.ID], conceptLink{ID: u.ID, Link: link, ViaCandidate: t.ViaCandidate})
		}
	}
	for _, id := range sorted {
		n, _ := g.Node(id)
		dd, _ := graph.Data[*graph.DeclData](n)
		p.heading(3, n.Name)
		def := mdLink(n.Location.File, in.Links.Source(p.Path, n.Location.File, n.Location.StartLine))
		if dd != nil {
			p.para(lang.F("パッケージ %s、定義 %s", code(dd.Package), def), id)
		} else {
			p.para(lang.F("定義 %s", def), id)
		}
		if in.LLMBlock != nil {
			for _, b := range in.Descriptions[id] {
				p.Blocks = append(p.Blocks, in.LLMBlock(p.Path, b))
			}
		}
		var refs []string
		for _, e := range g.Outgoing(id, graph.EdgeTypeRef) {
			if to, ok := g.Node(e.To); ok && isDomain[e.To] {
				refs = append(refs, code(to.Name))
			}
		}
		if len(refs) > 0 {
			p.item(lang.F("参照する型：%s", lang.Join(dedupStrings(refs))), id)
		}
		p.conceptItems(lang, id, usedBy[id], typeUseCaseLimit, func(links string, via bool) string {
			if via {
				return lang.F("候補の呼び出しの先にだけ登場するユースケース：%s", links)
			}
			return lang.F("登場するユースケース：%s", links)
		})
		if in.TablePage != nil {
			for _, e := range g.Outgoing(id, graph.EdgeMapsTo) {
				t, ok := g.Node(e.To)
				td, _ := graph.Data[*graph.TableData](t)
				page := in.TablePage(e.To)
				if !ok || td == nil || page == "" {
					continue
				}
				p.item(lang.F("対応するテーブル：%s", mdLink(code(td.DisplayName()), in.Links.Page(p.Path, page))), id, e.To)
			}
		}
	}
	return p
}

func dedupStrings(ss []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, s := range ss {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
