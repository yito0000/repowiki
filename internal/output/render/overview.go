package render

import (
	"cmp"
	"path"
	"slices"
	"sort"
	"strings"

	"github.com/yito0000/repowiki/internal/generate/block"
	"github.com/yito0000/repowiki/internal/generate/designdoc"
	"github.com/yito0000/repowiki/internal/generate/mermaid"
	"github.com/yito0000/repowiki/internal/generate/reference"
	"github.com/yito0000/repowiki/internal/generate/testdesign"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/i18n"
)

// PageInfo は組み立てたページの、プロダクト概要の目次と LLM の入力に使う情報。
type PageInfo struct {
	// Path は出力先からのパス、Title はページの題（h1）、Lead は最初の段落。
	Path, Title, Lead string
	// Evidence は目次の項目の根拠にする、最初の根拠付きのブロックの根拠。
	Evidence []string
}

// overviewSectionTitles はプロダクト概要の LLM の節の見出しを返す。
func overviewSectionTitles(lang i18n.Lang) []sectionTitle {
	return []sectionTitle{{"purpose", lang.T("目的")}, {"entrypoints", lang.Plural("入口")}}
}

// overviewStage は「処理の流れの概要」の一つの段階。pages は、その段階を詳しく書いたページのパス。
type overviewStage struct {
	sectionTitle
	pages []string
}

// overviewStages は、一つのリクエストかコマンドに起きることの段階を、起きる順に返す。
func overviewStages(lang i18n.Lang) []overviewStage {
	return []overviewStage{
		{sectionTitle{"auth", lang.T("認証と認可")}, []string{designdoc.APIPath}},
		{sectionTitle{"operation", lang.T("本体の処理")}, []string{designdoc.UsageFlowsPath, designdoc.UseCasesPath, designdoc.BusinessLogicPath}},
		{sectionTitle{"records", lang.T("データの記録")}, []string{designdoc.DatabasePath}},
	}
}

// pageInfos は書き出す形にしたページから、目次の材料を取り出す。パスの順に並べる。
func pageInfos(pages []*page) []PageInfo {
	var out []PageInfo
	for _, p := range pages {
		info := PageInfo{Path: p.path}
		for _, b := range p.blocks {
			if b.Kind == block.Heading && b.Level == 1 && info.Title == "" {
				info.Title = b.Text
			}
			if b.Kind == block.Paragraph && info.Lead == "" {
				info.Lead = b.Text
			}
			if len(b.Evidence) > 0 && info.Evidence == nil {
				info.Evidence = b.Evidence
			}
		}
		out = append(out, info)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

// isDesignPage は設計書の入口のページか（design/ の直下）を返す。テーブルごとのページは含めない。
func isDesignPage(p string) bool { return path.Dir(p) == "design" }

// designReadingOrder は、目次に設計書を並べる順。初めて読む人が上から読めるように、アプリケーションの全体が分かるものから細部へ並べる。
var designReadingOrder = []string{
	designdoc.UsageFlowsPath, designdoc.UseCasesPath, designdoc.APIPath, designdoc.ArchitecturePath, designdoc.DomainPath, designdoc.BusinessLogicPath,
	designdoc.DatabasePath, designdoc.InfrastructurePath, designdoc.BuildDeployPath, designdoc.ReleasePath, testdesign.PagePath,
}

// designPages は、pages のうち設計書の入口のページを読む順に返す。順を決めていないページは、後ろにパスの順で置く。
func designPages(pages []PageInfo) []PageInfo {
	var out []PageInfo
	for _, info := range pages {
		if isDesignPage(info.Path) {
			out = append(out, info)
		}
	}
	slices.SortFunc(out, func(a, b PageInfo) int { return ComparePages(a.Path, b.Path) })
	return out
}

// groupReadingOrder は、出力先の直下のディレクトリを目次に並べる順。コードの構造に沿うモジュールのページは最後に置く。
var groupReadingOrder = []string{reference.Dir, "design", "modules"}

// ComparePages は、出力先からのパスを読む順に比べる。プロダクト概要の目次と、閲覧用の HTML の一覧が同じ順になるように共有する。
// 順を決めていないものは、ディレクトリでは先頭に、設計書では末尾に置き、同じ順位の中はパスの順にする。
func ComparePages(a, b string) int {
	group := func(p string) int {
		dir, _, _ := strings.Cut(p, "/")
		return slices.Index(groupReadingOrder, dir)
	}
	design := func(p string) int {
		if i := slices.Index(designReadingOrder, p); i >= 0 {
			return i
		}
		return len(designReadingOrder)
	}
	return cmp.Or(cmp.Compare(group(a), group(b)), cmp.Compare(design(a), design(b)), strings.Compare(a, b))
}

// overviewPage はプロダクト概要のページを組み立てる。pages は、ほかのページを書き出す形にしたもの。
// 目次は、この生成で実際に作られたページだけで組み立て、機能別リファレンス、設計書の順に並べる。
// モジュールの表は、全体を知りたい人の目に先に入らないように、目次ではなくページの最後に置く。
func (s *Site) overviewPage(l linker, pages []PageInfo) *page {
	p := &page{path: IndexPagePath}
	lang := l.lang
	mods := s.Graph.NodesOfKind(graph.KindModule)
	var modIDs []string
	for _, m := range mods {
		modIDs = append(modIDs, m.ID)
	}
	p.heading(1, lang.T("プロダクト概要"))
	p.para(lang.T("このリポジトリの目的と入口、生成した文書への目次を示す。"), modIDs...)
	if s.LLM != nil {
		s.llmBlocks(l, p, 2, overviewSectionTitles(lang), s.LLM.Overview)
		titles := map[string]string{}
		for _, info := range pages {
			titles[info.Path] = info.Title
		}
		p.heading(2, lang.T("処理の流れの概要"))
		for _, st := range overviewStages(lang) {
			before := len(p.blocks)
			s.llmBlocks(l, p, 3, []sectionTitle{st.sectionTitle}, s.LLM.Overview)
			var links []string
			for _, to := range st.pages {
				if title, ok := titles[to]; ok {
					links = append(links, mdLink(title, l.page(p.path, to)))
				}
			}
			if len(p.blocks) > before && len(links) > 0 {
				p.item(lang.F("詳しくは %s を参照する。", lang.Join(links)), modIDs...)
			}
		}
	}

	p.heading(2, lang.T("目次"))
	// 機能別リファレンス
	p.heading(3, lang.T("機能別リファレンス"))
	if s.ReferenceSplit.Undetermined && len(mods) > 1 {
		p.para(lang.T("リポジトリに git のタグがないため、モジュールごとにリリースされるかを判定できず、リファレンスを一つにまとめている。"+
			"タグを取得して（`git fetch --tags`）生成し直すと、分け方を判定できる。"), modIDs...)
	}
	var refModules []PageInfo
	for _, info := range pages {
		if info.Path == reference.IndexPath {
			p.item(mdLink(info.Title, l.page(p.path, info.Path)), info.Evidence...)
		} else if strings.HasPrefix(info.Path, reference.Dir+"/") && path.Base(info.Path) == "index.md" {
			refModules = append(refModules, info)
		}
	}
	for _, info := range refModules {
		m := strings.TrimSuffix(strings.TrimPrefix(info.Path, reference.Dir+"/"), "/index.md")
		p.item(mdLink(lang.F("%s のリファレンス", m), l.page(p.path, info.Path)), info.Evidence...)
	}
	// 設計書
	p.heading(3, lang.T("設計書"))
	if designs := designPages(pages); len(designs) > 0 {
		p.para(lang.T("全体が分かる文書から細部の文書へ、読む順に並べている。"), modIDs...)
		for _, info := range designs {
			p.item(mdLink(info.Title, l.page(p.path, info.Path)), info.Evidence...)
		}
	}

	if d, ev := moduleDiagram(s.Graph, s.MaxNodes); len(d.Lines) > 0 {
		p.heading(2, lang.T("モジュール間の依存"))
		p.para(lang.T("各モジュールの `go.mod` の `require` と、リポジトリ内を指す `replace` から描いた。矢印は依存する側から依存される側へ向く。"), ev...)
		p.fact(block.Block{Kind: block.Code, Lang: "mermaid", Text: d.Source(), Diagram: &d}, ev...)
	}

	p.heading(2, lang.T("詳細"))
	p.para(lang.T("モジュールとパッケージのページは、コードを関数や型の単位で説明する。全体を知るために読む必要はない。コードを読むときや変えるときに使う。"), modIDs...)
	p.header(lang.T("モジュール"), lang.T("ディレクトリ"))
	for _, m := range mods {
		md, _ := graph.Data[*graph.ModuleData](m)
		if md == nil {
			continue
		}
		p.row([]string{mdLink(md.Path, l.page(p.path, ModulePagePath(md.Path))), code(md.Dir)}, m.ID)
	}
	return p
}

// moduleUnit は依存の図のノード。モジュールが多ければディレクトリの階層で畳んだ単位になる。
type moduleUnit struct {
	id, label string
	members   []string
}

// moduleDiagram はリポジトリ内のモジュール間の依存の図を描く。モジュールが一つ以下なら空の文字列を返す。
// A から B への矢印は、A の go.mod が B のモジュールパスを require しているか、replace で B のディレクトリを指しているときに描く。
func moduleDiagram(g *graph.Graph, maxNodes int) (mermaid.Diagram, []string) {
	mods := g.NodesOfKind(graph.KindModule)
	if len(mods) <= 1 {
		return mermaid.Diagram{}, nil
	}
	limit := maxNodes
	if limit <= 0 {
		limit = designdoc.DefaultMaxNodes
	}
	byDir := map[string]string{}
	dirs := map[string][]string{}
	maxDepth := 0
	for _, m := range mods {
		md, _ := graph.Data[*graph.ModuleData](m)
		d := moduleDir(md)
		byDir[d] = m.ID
		dirs[m.ID] = strings.Split(d, "/")
		maxDepth = max(maxDepth, len(dirs[m.ID]))
	}
	units := foldModules(mods, dirs, maxDepth, limit)
	of := map[string]string{}
	var nodes []mermaid.Node
	var ev []string
	for _, u := range units {
		n := mermaid.Node{ID: u.id, Label: u.label}
		if len(u.members) == 1 {
			n.Page = ModulePagePath(strings.TrimPrefix(u.members[0], "mod:"))
		}
		nodes = append(nodes, n)
		for _, m := range u.members {
			of[m] = u.id
			ev = append(ev, m)
		}
	}
	var edges []mermaid.Edge
	for _, m := range mods {
		md, _ := graph.Data[*graph.ModuleData](m)
		if md == nil {
			continue
		}
		var targets []string
		for _, r := range md.Requires {
			if _, ok := g.Node(graph.ModuleID(r.Path)); ok {
				targets = append(targets, graph.ModuleID(r.Path))
			}
		}
		for _, rp := range md.Replaces {
			if !isLocalPath(rp.NewPath) {
				continue
			}
			if id, ok := byDir[cleanDir(path.Join(moduleDir(md), strings.ReplaceAll(rp.NewPath, "\\", "/")))]; ok {
				targets = append(targets, id)
			}
		}
		for _, to := range targets {
			if from, ok1 := of[m.ID]; ok1 {
				if t, ok2 := of[to]; ok2 && t != from {
					edges = append(edges, mermaid.Edge{From: from, To: t})
				}
			}
		}
	}
	sort.Strings(ev)
	return mermaid.FlowchartDiagram("LR", nodes, edges), ev
}

// foldModules は、モジュールが limit を超えればディレクトリの階層で畳む（アーキテクチャ設計と同じ規則）。
func foldModules(mods []graph.Node, dirs map[string][]string, maxDepth, limit int) []moduleUnit {
	group := func(depth int) []moduleUnit {
		byKey := map[string]*moduleUnit{}
		var keys []string
		for _, m := range mods {
			parts := dirs[m.ID]
			k := strings.Join(parts[:min(depth, len(parts))], "/")
			u := byKey[k]
			if u == nil {
				u = &moduleUnit{id: "dir:" + k, label: k}
				byKey[k] = u
				keys = append(keys, k)
			}
			if len(parts) > depth {
				u.label = k + "/…"
			}
			u.members = append(u.members, m.ID)
		}
		sort.Strings(keys)
		out := make([]moduleUnit, len(keys))
		for i, k := range keys {
			out[i] = *byKey[k]
		}
		return out
	}
	if len(mods) <= limit {
		return group(maxDepth)
	}
	for depth := maxDepth - 1; depth > 1; depth-- {
		if us := group(depth); len(us) <= limit {
			return us
		}
	}
	return group(1)
}

func moduleDir(md *graph.ModuleData) string {
	if md == nil {
		return "."
	}
	return cleanDir(md.Dir)
}

func cleanDir(d string) string {
	d = strings.Trim(path.Clean(strings.ReplaceAll(d, "\\", "/")), "/")
	if d == "" {
		return "."
	}
	return d
}

// isLocalPath は replace の置き換え先がディレクトリのパスかを返す（go.mod の規則と同じく ./ か ../ で始まるもの）。
func isLocalPath(p string) bool {
	return p == "." || p == ".." || strings.HasPrefix(p, "./") || strings.HasPrefix(p, "../") || strings.HasPrefix(p, `.\`) || strings.HasPrefix(p, `..\`)
}
