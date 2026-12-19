package designdoc

import (
	"sort"
	"strings"

	"github.com/yito0000/repowiki/internal/generate/block"
	"github.com/yito0000/repowiki/internal/generate/mermaid"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/i18n"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

// InfrastructurePath は設計書「インフラ構成」のページのパス。
const InfrastructurePath = "design/infrastructure.md"

// InfrastructureInput はインフラ構成のページの入力。
type InfrastructureInput struct {
	Graph *graph.Graph
	Links Links
	// MaxNodes は図のノードの数の上限。0 なら DefaultMaxNodes。
	MaxNodes int
	// Descriptions はリソースのノード ID ごとの説明。nil なら（--no-llm）説明の列を載せない。
	Descriptions map[string][]llm.Block
	LLMBlock     func(from string, b llm.Block) block.Block
}

// ネットワークの枠にするリソースの種類。subnetKinds は networkKinds の内側に入る。
var (
	networkKinds = map[string]bool{"aws_vpc": true, "google_compute_network": true, "azurerm_virtual_network": true}
	subnetKinds  = map[string]bool{"aws_subnet": true, "google_compute_subnetwork": true, "azurerm_subnet": true}
)

var systemTitles = []struct{ system, title string }{
	{graph.InfraTerraform, "Terraform"}, {graph.InfraKubernetes, "Kubernetes"}, {graph.InfraCompose, "Compose"}, {graph.InfraHelm, "Helm"},
}

// Infrastructure はインフラ構成のページを組み立てる。IaC のリソースが一つもなければ nil を返す。
func Infrastructure(in InfrastructureInput) *Page {
	g, l := in.Graph, in.Links
	resources := g.NodesOfKind(graph.KindInfraResource)
	calls := g.NodesOfKind(graph.KindInfraModuleCall)
	if len(resources) == 0 {
		return nil
	}
	p := &Page{Path: InfrastructurePath}
	lang := l.Lang()
	p.heading(1, lang.T("インフラ構成"))
	var all []string
	for _, n := range resources {
		all = append(all, n.ID)
	}
	p.para(lang.T("このページは、リポジトリにある IaC の定義（Terraform、Kubernetes のマニフェスト、Compose、Helm のチャート）から読み取った、意図している構成を示す。"+
		"実環境の状態（`terraform state`、クラウドの API、`kubectl` で見える状態）ではなく、定義の外で変えたリソースは載らない。"), all...)

	nodes := append(append([]graph.Node(nil), resources...), calls...)
	p.heading(2, lang.T("ネットワーク構成図"))
	envs, split := presenceEnvs(resources)
	if split {
		p.para(lang.T("環境によってリソースの有無が変わるので、環境ごとに図を分ける。"), presenceIDs(resources)...)
		for _, env := range envs {
			p.heading(3, env)
			var ns []graph.Node
			for _, n := range nodes {
				if presentIn(n, env) {
					ns = append(ns, n)
				}
			}
			infraDiagram(p, in, ns)
		}
	} else {
		infraDiagram(p, in, nodes)
	}

	envDifferences(lang, p, resources)
	gaps(p, g, l, resources, calls)
	resourceList(p, in, resources, calls)
	return p
}

// presenceEnvs は、環境ごとの有無を持つリソースの環境を返す。有無が環境によって変わるリソースがあれば split は true。
func presenceEnvs(resources []graph.Node) ([]string, bool) {
	set := map[string]bool{}
	split := false
	for _, n := range resources {
		d, _ := graph.Data[*graph.InfraResourceData](n)
		var seen []bool
		for _, pr := range d.Presence {
			set[pr.Env] = true
			seen = append(seen, pr.Present)
		}
		for _, v := range seen {
			if v != seen[0] {
				split = true
			}
		}
	}
	var envs []string
	for e := range set {
		envs = append(envs, e)
	}
	sort.Strings(envs)
	return envs, split
}

func presenceIDs(resources []graph.Node) []string {
	var out []string
	for _, n := range resources {
		if d, _ := graph.Data[*graph.InfraResourceData](n); len(d.Presence) > 0 {
			out = append(out, n.ID)
		}
	}
	return out
}

// presentIn はノードが環境 env にあるかを返す。有無の記録のないノードはどの環境にもある。
func presentIn(n graph.Node, env string) bool {
	d, ok := graph.Data[*graph.InfraResourceData](n)
	if !ok {
		return true
	}
	for _, pr := range d.Presence {
		if pr.Env == env {
			return pr.Present
		}
	}
	return true
}

// infraLabel は図と一覧に使うノードの表示名を返す。
func infraLabel(lang i18n.Lang, n graph.Node) string {
	if d, ok := graph.Data[*graph.InfraModuleCallData](n); ok {
		return lang.F("module.%s（外部）", d.Name)
	}
	d, _ := graph.Data[*graph.InfraResourceData](n)
	switch d.System {
	case graph.InfraHelm:
		return "chart " + d.Name
	case graph.InfraCompose:
		return "service " + d.Name
	}
	if d.Multiple {
		return lang.F("%s（複数）", n.Name)
	}
	return n.Name
}

// containerOf は Terraform のリソースを入れるネットワークの枠を返す。サブネットを参照していればサブネット、なければ VPC。
func containerOf(g *graph.Graph, n graph.Node, shown map[string]bool) string {
	var network string
	for _, e := range g.Outgoing(n.ID, graph.EdgeInfraRef) {
		t, ok := g.Node(e.To)
		if !ok || !shown[t.ID] {
			continue
		}
		td, _ := graph.Data[*graph.InfraResourceData](t)
		if td == nil {
			continue
		}
		if subnetKinds[td.Kind] {
			return t.ID
		}
		if networkKinds[td.Kind] && network == "" {
			network = t.ID
		}
	}
	return network
}

// infraDiagram はネットワーク構成図を描く。VPC とサブネット、Kubernetes の名前空間、Compose のファイルを枠にする。
// ノードが上限を超えたら、参照の多い順に上限まで載せ、残りを図の下に並べる。
func infraDiagram(p *Page, in InfrastructureInput, nodes []graph.Node) {
	g := in.Graph
	lang := in.Links.Lang()
	limit := in.MaxNodes
	if limit <= 0 {
		limit = DefaultMaxNodes
	}
	isContainer := func(n graph.Node) bool {
		d, ok := graph.Data[*graph.InfraResourceData](n)
		return ok && d.System == graph.InfraTerraform && (networkKinds[d.Kind] || subnetKinds[d.Kind])
	}
	degree := map[string]int{}
	for _, n := range nodes {
		for _, k := range []graph.EdgeKind{graph.EdgeInfraRef, graph.EdgeSelects} {
			degree[n.ID] += len(g.Outgoing(n.ID, k)) + len(g.Incoming(n.ID, k))
		}
	}
	sorted := append([]graph.Node(nil), nodes...)
	sort.SliceStable(sorted, func(i, j int) bool {
		if degree[sorted[i].ID] != degree[sorted[j].ID] {
			return degree[sorted[i].ID] > degree[sorted[j].ID]
		}
		return sorted[i].ID < sorted[j].ID
	})
	shownNodes := sorted[:min(limit, len(sorted))]
	rest := sorted[len(shownNodes):]
	shown := map[string]bool{}
	for _, n := range shownNodes {
		shown[n.ID] = true
	}

	var groups []mermaid.Group
	var gnodes []mermaid.GroupedNode
	var ev []string
	parent := map[string]string{}
	synthetic := map[string]bool{}
	for _, n := range shownNodes {
		ev = append(ev, n.ID)
		group := ""
		if d, ok := graph.Data[*graph.InfraResourceData](n); ok {
			switch d.System {
			case graph.InfraTerraform:
				group = containerOf(g, n, shown)
			case graph.InfraKubernetes:
				ns := d.Namespace
				if ns == "" {
					ns = "default"
				}
				group = "k8s-namespace:" + ns
				if !synthetic[group] {
					synthetic[group] = true
					groups = append(groups, mermaid.Group{ID: group, Label: "namespace " + ns})
				}
			case graph.InfraCompose:
				group = "compose:" + n.Location.File
				if !synthetic[group] {
					synthetic[group] = true
					groups = append(groups, mermaid.Group{ID: group, Label: n.Location.File})
				}
			}
		}
		parent[n.ID] = group
		if isContainer(n) {
			groups = append(groups, mermaid.Group{ID: n.ID, Label: infraLabel(lang, n), Parent: group})
			continue
		}
		gnodes = append(gnodes, mermaid.GroupedNode{Node: mermaid.Node{ID: n.ID, Label: infraLabel(lang, n)}, Group: group})
	}
	var edges []mermaid.Edge
	for _, n := range shownNodes {
		for _, k := range []graph.EdgeKind{graph.EdgeInfraRef, graph.EdgeSelects} {
			for _, e := range g.Outgoing(n.ID, k) {
				if !shown[e.To] || parent[n.ID] == e.To {
					continue // 枠に入れたことで表した参照は矢印にしない
				}
				edges = append(edges, mermaid.Edge{From: e.From, To: e.To})
			}
		}
	}
	p.diagram(mermaid.NestedFlowchartDiagram("TB", groups, gnodes, edges), ev...)
	if len(rest) > 0 {
		var names, rev []string
		for _, n := range rest {
			names = append(names, code(n.Name))
			rev = append(rev, n.ID)
		}
		p.para(lang.F("図に載せていないリソース（参照の少ない %d）：%s", len(rest), lang.Join(names)), rev...)
	}
}

// envDifferences は、環境ごとに値か有無が違うリソースを表にする。
func envDifferences(lang i18n.Lang, p *Page, resources []graph.Node) {
	envSet := map[string]bool{}
	for _, n := range resources {
		d, _ := graph.Data[*graph.InfraResourceData](n)
		for _, v := range d.EnvValues {
			envSet[v.Env] = true
		}
		for _, pr := range d.Presence {
			envSet[pr.Env] = true
		}
	}
	if len(envSet) == 0 {
		return
	}
	var envs []string
	for e := range envSet {
		envs = append(envs, e)
	}
	sort.Strings(envs)
	p.heading(2, lang.T("環境ごとの違い"))
	header := append([]string{lang.T("リソース"), lang.T("属性"), lang.T("既定")}, envs...)
	p.header(header...)
	for _, n := range resources {
		d, _ := graph.Data[*graph.InfraResourceData](n)
		byAttr := map[string]map[string]string{}
		var attrs []string
		for _, v := range d.EnvValues {
			if byAttr[v.Attr] == nil {
				byAttr[v.Attr] = map[string]string{}
				attrs = append(attrs, v.Attr)
			}
			byAttr[v.Attr][v.Env] = v.Value
		}
		sort.Strings(attrs)
		for _, a := range attrs {
			def := d.Attributes[a]
			cells := []string{code(n.Name), code(a), codeOrEmpty(def)}
			distinct := map[string]bool{}
			if def != "" {
				distinct[def] = true
			}
			for _, e := range envs {
				v, ok := byAttr[a][e]
				if ok {
					distinct[v] = true
				}
				cells = append(cells, codeOrEmpty(v))
			}
			if len(distinct) > 1 {
				p.row(cells, n.ID)
			}
		}
		if len(d.Presence) > 0 {
			cells := []string{code(n.Name), lang.T("有無"), ""}
			distinct := map[bool]bool{}
			for _, e := range envs {
				cell := ""
				for _, pr := range d.Presence {
					if pr.Env == e {
						distinct[pr.Present] = true
						cell = lang.T("なし")
						if pr.Present {
							cell = lang.T("あり")
						}
					}
				}
				cells = append(cells, cell)
			}
			if len(distinct) > 1 {
				p.row(cells, n.ID)
			}
		}
	}
}

func codeOrEmpty(s string) string {
	if s == "" {
		return ""
	}
	return code(s)
}

// gaps は、図に含まれないものを書く。展開しない外部のモジュール、描画しない Helm のチャート、静的に決められない count と for_each。
func gaps(p *Page, g *graph.Graph, l Links, resources, calls []graph.Node) {
	lang := l.Lang()
	p.heading(2, lang.T("図に含まれないもの"))
	for _, c := range calls {
		d, _ := graph.Data[*graph.InfraModuleCallData](c)
		src := code(d.Source)
		if d.Version != "" {
			src += " " + code(d.Version)
		}
		p.item(lang.F("外部のモジュール %s（%s）は展開しておらず、中のリソースは図に含まれない", mdLink(code(c.Name), l.Source(p.Path, c.Location.File, c.Location.StartLine)), src), c.ID)
	}
	for _, n := range resources {
		d, _ := graph.Data[*graph.InfraResourceData](n)
		switch {
		case d.NotRendered:
			var kinds []string
			seen := map[string]bool{}
			for _, t := range d.Templates {
				if !seen[t.Kind] {
					seen[t.Kind] = true
					kinds = append(kinds, t.Kind)
				}
			}
			chart := mdLink(code(d.Name), l.Source(p.Path, n.Location.File, 0))
			if len(kinds) > 0 {
				p.item(lang.F("Helm のチャート %s はテンプレートを描画しておらず、中のリソースは図に含まれない（テンプレートに書かれた種類：%s）", chart, codes(lang, kinds)), n.ID)
			} else {
				p.item(lang.F("Helm のチャート %s はテンプレートを描画しておらず、中のリソースは図に含まれない", chart), n.ID)
			}
		case d.Undetermined:
			p.item(lang.F("%s の `count` か `for_each` は静的に決められず、環境によって有無や数が変わる", code(n.Name)), n.ID)
		}
	}
}

// resourceList はリソースの一覧を IaC の種類ごとに書く。説明があれば説明の列に入れる。
func resourceList(p *Page, in InfrastructureInput, resources, calls []graph.Node) {
	g, l := in.Graph, in.Links
	_ = g
	lang := l.Lang()
	p.heading(2, lang.T("リソースの一覧"))
	bySystem := map[string][]graph.Node{}
	for _, n := range resources {
		d, _ := graph.Data[*graph.InfraResourceData](n)
		bySystem[d.System] = append(bySystem[d.System], n)
	}
	bySystem[graph.InfraTerraform] = append(bySystem[graph.InfraTerraform], calls...)
	for _, st := range systemTitles {
		ns := bySystem[st.system]
		if len(ns) == 0 {
			continue
		}
		sort.SliceStable(ns, func(i, j int) bool {
			ki, kj := resourceKind(ns[i]), resourceKind(ns[j])
			if ki != kj {
				return ki < kj
			}
			return ns[i].ID < ns[j].ID
		})
		p.heading(3, st.title)
		header := []string{lang.T("種類"), lang.T("名前"), lang.T("定義"), lang.T("主な属性")}
		if in.Descriptions != nil {
			header = append(header, lang.T("説明"))
		}
		p.header(header...)
		for _, n := range ns {
			cells := []string{resourceKind(n), code(n.Name), mdLink(n.Location.File, l.Source(p.Path, n.Location.File, n.Location.StartLine)), mainAttributes(lang, n)}
			if in.Descriptions == nil {
				p.row(cells, n.ID)
				continue
			}
			blocks := in.Descriptions[n.ID]
			if len(blocks) == 0 {
				p.row(append(cells, ""), n.ID)
				continue
			}
			// 説明のある行は LLM の判断のブロックにする。根拠はリソースと、説明の根拠
			var texts []string
			ev := []string{n.ID}
			for _, b := range blocks {
				texts = append(texts, strings.Join(strings.Fields(b.Text), " "))
				ev = append(ev, b.Evidence...)
			}
			p.Blocks = append(p.Blocks, block.Block{Kind: block.Row, Cells: append(cells, strings.Join(texts, " ")), Basis: block.Judgment, Evidence: ev})
		}
	}
}

func resourceKind(n graph.Node) string {
	if _, ok := graph.Data[*graph.InfraModuleCallData](n); ok {
		return "module"
	}
	d, _ := graph.Data[*graph.InfraResourceData](n)
	if d.Data {
		return "data." + d.Kind
	}
	return d.Kind
}

// mainAttributes は定数で書かれた属性を短く並べる。
func mainAttributes(lang i18n.Lang, n graph.Node) string {
	if d, ok := graph.Data[*graph.InfraModuleCallData](n); ok {
		s := code(d.Source)
		if d.Version != "" {
			s += " " + code(d.Version)
		}
		return s
	}
	d, _ := graph.Data[*graph.InfraResourceData](n)
	var keys []string
	for k := range d.Attributes {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var parts []string
	for _, k := range keys {
		v := d.Attributes[k]
		if len([]rune(v)) > 60 {
			continue
		}
		parts = append(parts, code(k+" = "+v))
		if len(parts) == 4 {
			break
		}
	}
	return lang.Join(parts)
}
