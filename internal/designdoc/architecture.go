package designdoc

import (
	"sort"
	"strings"

	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/llm"
	"github.com/yito0000/repowiki/internal/registry"
	"github.com/yito0000/repowiki/internal/render/block"
	"github.com/yito0000/repowiki/internal/render/mermaid"
)

// ArchitecturePath は設計書「アーキテクチャ設計」のページのパス。
const ArchitecturePath = "design/architecture.md"

// DefaultMaxNodes は一つの図に載せるノードの数の上限の初期値。
const DefaultMaxNodes = 30

// ArchitectureInput はアーキテクチャ設計のページの入力。
type ArchitectureInput struct {
	Graph *graph.Graph
	Links Links
	// PackagePage はパッケージのページの、出力先からのパスを返す。
	PackagePage func(pkg graph.Node) string
	// Components はコンポーネントの一覧。nil なら（--no-llm）束ねを使わない。
	Components *registry.Registry
	// Descriptions はコンポーネントの slug ごとの説明。
	Descriptions map[string][]llm.Block
	// LLMBlock は LLM のブロックを、根拠のリンクを付けたページのブロックにする。
	LLMBlock func(from string, b llm.Block) block.Block
	// MaxNodes は図のノードの数の上限。0 なら DefaultMaxNodes。
	MaxNodes int
}

// unit は図の一つのノードにまとめるパッケージの集まり。
type unit struct {
	id, label string
	members   []string
}

// archPackages は図に載せるパッケージ（外部テストパッケージを除く）を ID の順に返す。
func archPackages(g *graph.Graph) []graph.Node {
	var out []graph.Node
	for _, n := range g.NodesOfKind(graph.KindPackage) {
		if pd, _ := graph.Data[*graph.PackageData](n); pd != nil && !pd.XTest {
			out = append(out, n)
		}
	}
	return out
}

// FoldByDirectory はパッケージをディレクトリの階層で畳む。
// 深い要素から一段ずつ落とし、ノードの数が limit 以下になった最初の段の単位を返す。
func FoldByDirectory(pkgs []graph.Node, limit int) []unit {
	dirs := map[string][]string{}
	maxDepth := 0
	for _, p := range pkgs {
		pd, _ := graph.Data[*graph.PackageData](p)
		d := strings.Trim(pd.Dir, "/")
		if d == "" {
			d = "."
		}
		dirs[p.ID] = strings.Split(d, "/")
		maxDepth = max(maxDepth, len(dirs[p.ID]))
	}
	group := func(depth int) []unit {
		byKey := map[string]*unit{}
		var keys []string
		for _, p := range pkgs {
			parts := dirs[p.ID]
			k := strings.Join(parts[:min(depth, len(parts))], "/")
			u := byKey[k]
			if u == nil {
				u = &unit{id: "dir:" + k, label: k}
				byKey[k] = u
				keys = append(keys, k)
			}
			if len(parts) > depth {
				u.label = k + "/…"
			}
			u.members = append(u.members, p.ID)
		}
		sort.Strings(keys)
		out := make([]unit, len(keys))
		for i, k := range keys {
			out[i] = *byKey[k]
		}
		return out
	}
	for depth := maxDepth; depth > 1; depth-- {
		if us := group(depth); len(us) <= limit {
			return us
		}
	}
	return group(1)
}

// dependencyDiagram は単位の間の依存の図を描く。A から B への矢印は、A のパッケージのどれかが B のパッケージを import しているときだけ描く。
func dependencyDiagram(g *graph.Graph, units []unit) (string, []string) {
	of := map[string]string{}
	var nodes []mermaid.Node
	var ev []string
	for _, u := range units {
		nodes = append(nodes, mermaid.Node{ID: u.id, Label: u.label})
		for _, m := range u.members {
			of[m] = u.id
			ev = append(ev, m)
		}
	}
	var edges []mermaid.Edge
	for _, u := range units {
		for _, m := range u.members {
			for _, e := range g.Outgoing(m, graph.EdgeImports) {
				if to, ok := of[e.To]; ok && to != u.id {
					edges = append(edges, mermaid.Edge{From: u.id, To: to})
				}
			}
		}
	}
	return mermaid.Flowchart("LR", nodes, edges), ev
}

// Architecture はアーキテクチャ設計のページを組み立てる。パッケージがなければ nil を返す。
func Architecture(in ArchitectureInput) *Page {
	g := in.Graph
	pkgs := archPackages(g)
	if len(pkgs) == 0 {
		return nil
	}
	limit := in.MaxNodes
	if limit <= 0 {
		limit = DefaultMaxNodes
	}
	p := &Page{Path: ArchitecturePath}
	var all []string
	for _, n := range pkgs {
		all = append(all, n.ID)
	}
	p.heading(1, "アーキテクチャ設計")
	p.para("パッケージの import の関係から、リポジトリの構成と依存の向きを示す。", all...)

	pkgLink := func(n graph.Node) string {
		pd, _ := graph.Data[*graph.PackageData](n)
		return mdLink(pd.ImportPath, in.Links.Page(p.Path, in.PackagePage(n)))
	}
	byID := map[string]graph.Node{}
	for _, n := range pkgs {
		byID[n.ID] = n
	}

	var comps []unit
	if in.Components != nil {
		for _, u := range in.Components.Units {
			cu := unit{id: "component:" + u.Slug, label: u.Title}
			for _, m := range u.Members {
				if _, ok := byID[m]; ok {
					cu.members = append(cu.members, m)
				}
			}
			if len(cu.members) > 0 {
				comps = append(comps, cu)
			}
		}
		var unsorted unit
		for _, n := range pkgs {
			if in.Components.UnitOf(n.ID) == "" && !in.Components.IsExcluded(n.ID) {
				unsorted.members = append(unsorted.members, n.ID)
			}
		}
		if len(unsorted.members) > 0 {
			unsorted.id, unsorted.label = "component:"+registry.Unsorted, "未分類"
			comps = append(comps, unsorted)
		}
		sort.SliceStable(comps, func(i, j int) bool { return comps[i].id < comps[j].id })
	}

	if len(comps) > 0 {
		p.heading(2, "コンポーネント間の依存")
		src, ev := dependencyDiagram(g, comps)
		p.diagram(src, ev...)
	}

	p.heading(2, "パッケージ間の依存")
	switch {
	case len(pkgs) <= limit:
		var units []unit
		for _, n := range pkgs {
			pd, _ := graph.Data[*graph.PackageData](n)
			units = append(units, unit{id: n.ID, label: pd.ImportPath, members: []string{n.ID}})
		}
		src, ev := dependencyDiagram(g, units)
		p.diagram(src, ev...)
	case len(comps) > 0:
		p.para("パッケージの数が図の上限を超えるので、コンポーネントの単位の図だけを載せる。", all...)
	default:
		units := FoldByDirectory(pkgs, limit)
		p.para("パッケージの数が図の上限を超えるので、ディレクトリの階層で畳んで描く。", all...)
		src, ev := dependencyDiagram(g, units)
		p.diagram(src, ev...)
	}

	if len(comps) > 0 {
		p.heading(2, "コンポーネント")
		for _, c := range comps {
			p.heading(3, c.label)
			var links []string
			for _, m := range c.members {
				links = append(links, pkgLink(byID[m]))
			}
			p.para("パッケージ："+strings.Join(links, "、"), c.members...)
			slug := strings.TrimPrefix(c.id, "component:")
			for _, b := range in.Descriptions[slug] {
				if in.LLMBlock != nil {
					p.Blocks = append(p.Blocks, in.LLMBlock(p.Path, b))
				}
			}
		}
	}

	p.heading(2, "import の一覧")
	p.header("パッケージ", "import するリポジトリ内のパッケージ")
	for _, n := range pkgs {
		var deps []string
		ev := []string{n.ID}
		for _, e := range g.Outgoing(n.ID, graph.EdgeImports) {
			if d, ok := byID[e.To]; ok {
				deps = append(deps, pkgLink(d))
				ev = append(ev, d.ID)
			}
		}
		p.row([]string{pkgLink(n), strings.Join(deps, "、")}, ev...)
	}
	return p
}
