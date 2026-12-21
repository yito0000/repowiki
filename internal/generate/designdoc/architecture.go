package designdoc

import (
	"sort"
	"strings"

	"github.com/yito0000/repowiki/internal/generate/block"
	"github.com/yito0000/repowiki/internal/generate/mermaid"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/graph/registry"
	"github.com/yito0000/repowiki/internal/platform/llm"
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

// packageDirLabel はパッケージのリポジトリのルートからの相対ディレクトリを返す。ルートは "."。
func packageDirLabel(n graph.Node) string {
	pd, _ := graph.Data[*graph.PackageData](n)
	if d := strings.Trim(pd.Dir, "/"); d != "" {
		return d
	}
	return "."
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
				u.label = k + foldMark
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

// foldMark は、ディレクトリの階層で畳んだ単位の名前の末尾に付ける印。
const foldMark = "/…"

// shortenPathLabels は、パスの形の名前を、ほかの単位と区別できる最短の末尾（"/" で区切った要素の単位）にする。
// GitHub の描画は Mermaid のノードの名前を 17 文字前後で切るので、先頭がそろう長いパスは見分けられなくなる。
// 畳んだ印は除いて縮め、付け直す。ルートの "." は変えない。
func shortenPathLabels(units []unit) []unit {
	parts := make([][]string, len(units))
	for i, u := range units {
		parts[i] = strings.Split(strings.TrimSuffix(u.label, foldMark), "/")
	}
	suffix := func(i, k int) string {
		p := parts[i]
		return strings.Join(p[max(0, len(p)-k):], "/")
	}
	out := make([]unit, len(units))
	for i, u := range units {
		out[i] = u
		if u.label == "." {
			continue
		}
		k := 1
		for ; k < len(parts[i]); k++ {
			unique := true
			for j := range units {
				if j != i && suffix(j, k) == suffix(i, k) {
					unique = false
					break
				}
			}
			if unique {
				break
			}
		}
		out[i].label = suffix(i, k)
		if strings.HasSuffix(u.label, foldMark) {
			out[i].label += foldMark
		}
	}
	return out
}

// dependencyDiagram は単位の間の依存の図を描く。A から B への矢印は、A のパッケージのどれかが B のパッケージを import しているときだけ描く。
func dependencyDiagram(g *graph.Graph, units []unit, pageOf func(id string) string) (mermaid.Diagram, []string) {
	of := map[string]string{}
	var nodes []mermaid.Node
	var ev []string
	for _, u := range units {
		n := mermaid.Node{ID: u.id, Label: u.label}
		if pageOf != nil {
			n.Page = pageOf(u.id)
		}
		nodes = append(nodes, n)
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
	return mermaid.FlowchartDiagram("LR", nodes, edges), ev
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
	lang := in.Links.Lang()
	var all []string
	for _, n := range pkgs {
		all = append(all, n.ID)
	}
	p.heading(1, lang.T("アーキテクチャ設計"))

	pkgLink := func(n graph.Node) string {
		pd, _ := graph.Data[*graph.PackageData](n)
		return mdLink(pd.ImportPath, in.Links.Page(p.Path, in.PackagePage(n)))
	}
	byID := map[string]graph.Node{}
	for _, n := range pkgs {
		byID[n.ID] = n
	}

	// 冒頭の段落は、システムの外側の節を書いたかで変える
	outside := &Page{Path: p.Path}
	text := lang.T("パッケージの import の関係から、リポジトリの構成と依存の向きを示す。")
	if outside.contextSection(g, in.Links, func(id string) string {
		if n, ok := byID[id]; ok {
			return pkgLink(n)
		}
		return code(id)
	}) {
		text = lang.T("このリポジトリに入ってくる相手と、このリポジトリが呼び出す相手を示し、パッケージの import の関係から、リポジトリの構成と依存の向きを示す。")
	}
	p.para(text, all...)
	p.Blocks = append(p.Blocks, outside.Blocks...)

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
			unsorted.id, unsorted.label = "component:"+registry.Unsorted, lang.T("未分類")
			comps = append(comps, unsorted)
		}
		sort.SliceStable(comps, func(i, j int) bool { return comps[i].id < comps[j].id })
	}

	if len(comps) > 0 {
		p.heading(2, lang.T("コンポーネント間の依存"))
		src, ev := dependencyDiagram(g, comps, nil)
		p.diagram(src, ev...)
	}

	p.heading(2, lang.T("パッケージ間の依存"))
	switch {
	case len(pkgs) <= limit:
		var units []unit
		for _, n := range pkgs {
			// 完全な import パスは先頭がそろい、GitHub の描画で末尾が切れて見分けられないので、畳んだ図と同じ相対ディレクトリにする
			units = append(units, unit{id: n.ID, label: packageDirLabel(n), members: []string{n.ID}})
		}
		// パッケージのノードには、パッケージのページを説明のページとして付ける
		src, ev := dependencyDiagram(g, shortenPathLabels(units), func(id string) string {
			if n, ok := byID[id]; ok && in.PackagePage != nil {
				return in.PackagePage(n)
			}
			return ""
		})
		p.diagram(src, ev...)
	case len(comps) > 0:
		p.para(lang.T("パッケージの数が図の上限を超えるので、コンポーネントの単位の図だけを載せる。"), all...)
	default:
		units := shortenPathLabels(FoldByDirectory(pkgs, limit))
		p.para(lang.T("パッケージの数が図の上限を超えるので、ディレクトリの階層で畳んで描く。"), all...)
		src, ev := dependencyDiagram(g, units, nil)
		p.diagram(src, ev...)
	}

	if len(comps) > 0 {
		p.heading(2, lang.Plural("コンポーネント"))
		for _, c := range comps {
			p.heading(3, c.label)
			var links []string
			for _, m := range c.members {
				links = append(links, pkgLink(byID[m]))
			}
			p.para(lang.F("パッケージ：%s", lang.Join(links)), c.members...)
			slug := strings.TrimPrefix(c.id, "component:")
			for _, b := range in.Descriptions[slug] {
				if in.LLMBlock != nil {
					p.Blocks = append(p.Blocks, in.LLMBlock(p.Path, b))
				}
			}
		}
	}

	p.heading(2, lang.T("import の一覧"))
	p.header(lang.T("パッケージ"), lang.T("import するリポジトリ内のパッケージ"))
	for _, n := range pkgs {
		var deps []string
		ev := []string{n.ID}
		for _, e := range g.Outgoing(n.ID, graph.EdgeImports) {
			if d, ok := byID[e.To]; ok {
				deps = append(deps, pkgLink(d))
				ev = append(ev, d.ID)
			}
		}
		p.row([]string{pkgLink(n), lang.Join(deps)}, ev...)
	}
	return p
}
