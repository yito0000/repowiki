package reference

import (
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/yito0000/repowiki/internal/generate/block"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/graph/registry"
	"github.com/yito0000/repowiki/internal/platform/i18n"
	"github.com/yito0000/repowiki/internal/platform/llm"
	"github.com/yito0000/repowiki/internal/platform/repofs"
	"github.com/yito0000/repowiki/internal/platform/workspace"
)

// Links はページからほかのページとソースへの相対リンクを作り、固定の文言の言語を渡す。render が実装を渡す。
type Links interface {
	Page(from, to string) string
	Source(from, file string, line int) string
	Lang() i18n.Lang
}

// Page は組み立てたページ。Path は出力先からのスラッシュ区切りのパス。
type Page struct {
	Path   string
	Blocks []block.Block
}

// Input は機能別リファレンスの入力。
type Input struct {
	Graph    *graph.Graph
	RepoRoot string
	Links    Links
	// Features はパッケージの ID を展開した機能の一覧。
	Features *registry.Registry
	// Descriptions は機能の slug ごとの LLM のブロック。
	Descriptions map[string][]llm.Block
	LLMBlock     func(from string, b llm.Block) block.Block
	// Unsorted は --frozen で一覧に足さなかった対象のノード ID。
	Unsorted []string
	Split    Split
	// PackagePage はパッケージのノードからそのページのパスを返す。公開 API の宣言のリンク先に使う。
	PackagePage func(n graph.Node) string
}

// Dir は機能別リファレンスのディレクトリ。
const Dir = "reference"

// IndexPath は機能の一覧のページのパス。
const IndexPath = Dir + "/index.md"

// UnsortedPath は --frozen で一覧にない対象を集めるページのパス。
const UnsortedPath = Dir + "/" + registry.Unsorted + ".md"

// FeaturePath は機能のページのパスを返す。module が空でなければモジュールごとのリファレンスの下に置く。
func FeaturePath(module, slug string) string {
	if module == "" {
		return path.Join(Dir, slug+".md")
	}
	return path.Join(Dir, module, slug+".md")
}

func moduleIndexPath(module string) string { return path.Join(Dir, module, "index.md") }

func (p *Page) heading(level int, text string) {
	p.Blocks = append(p.Blocks, block.Block{Kind: block.Heading, Level: level, Text: text})
}

func (p *Page) fact(b block.Block, evidence ...string) {
	b.Basis = block.Fact
	b.Evidence = evidence
	p.Blocks = append(p.Blocks, b)
}

func (p *Page) para(text string, evidence ...string) {
	p.fact(block.Block{Kind: block.Paragraph, Text: text}, evidence...)
}

func (p *Page) item(text string, evidence ...string) {
	p.fact(block.Block{Kind: block.Item, Text: text}, evidence...)
}

func (p *Page) llm(in Input, blocks []llm.Block, section string) {
	if in.LLMBlock == nil {
		return
	}
	for _, b := range blocks {
		if b.Section == section && strings.HasPrefix(b.Target, "feature:") {
			p.Blocks = append(p.Blocks, in.LLMBlock(p.Path, b))
		}
	}
}

func code(s string) string {
	if strings.Contains(s, "`") {
		return "`` " + s + " ``"
	}
	return "`" + s + "`"
}

func mdLink(text, target string) string { return "[" + text + "](" + target + ")" }

// FeatureModules は機能の slug ごとの、リファレンスを分けたときに置くモジュールのパスを返す。分けないなら空の文字列を返す。
func FeatureModules(g *graph.Graph, features *registry.Registry, split Split) map[string]string {
	out := map[string]string{}
	for _, u := range features.Units {
		if split.ByModule {
			out[u.Slug] = moduleOfUnit(g, u.Members)
		} else {
			out[u.Slug] = ""
		}
	}
	return out
}

// Pages は機能別リファレンスのページを組み立てる。機能が一つもなく、未分類の対象もなければ nil を返す。
func Pages(in Input) []Page {
	if in.Features == nil || (len(in.Features.Units) == 0 && len(in.Unsorted) == 0) {
		return nil
	}
	g := in.Graph
	mods := FeatureModules(g, in.Features, in.Split)
	var pages []Page
	for _, u := range in.Features.Units {
		pages = append(pages, featurePage(in, u, mods[u.Slug]))
	}
	pages = append(pages, indexPages(in, mods)...)
	if len(in.Unsorted) > 0 {
		pages = append(pages, unsortedPage(in))
	}
	return pages
}

func indexPages(in Input, mods map[string]string) []Page {
	g := in.Graph
	lang := in.Links.Lang()
	idx := Page{Path: IndexPath}
	idx.heading(1, lang.T("機能別リファレンス"))
	if in.Split.Undetermined {
		var ids []string
		for _, m := range g.NodesOfKind(graph.KindModule) {
			ids = append(ids, m.ID)
		}
		idx.para(lang.T("リポジトリに git のタグがないため、モジュールごとにリリースされるかを判定できなかった。リファレンスは一つにまとめている。"), ids...)
	}
	if !in.Split.ByModule {
		idx.heading(2, lang.Plural("機能"))
		for _, u := range in.Features.Units {
			idx.item(mdLink(u.Title, in.Links.Page(idx.Path, FeaturePath("", u.Slug))), u.Members...)
		}
		if len(in.Unsorted) > 0 {
			idx.item(mdLink(lang.T("未分類"), in.Links.Page(idx.Path, UnsortedPath)), in.Unsorted...)
		}
		return []Page{idx}
	}
	// モジュールごとのリファレンス
	byMod := map[string][]registry.Unit{}
	for _, u := range in.Features.Units {
		byMod[mods[u.Slug]] = append(byMod[mods[u.Slug]], u)
	}
	var modPaths []string
	for m := range byMod {
		modPaths = append(modPaths, m)
	}
	sort.Strings(modPaths)
	idx.heading(2, lang.Plural("モジュール"))
	idx.para(lang.T("モジュールごとに独立したバージョンでリリースされているため、リファレンスをモジュールごとに分けている。"))
	pages := []Page{}
	for _, m := range modPaths {
		mp := Page{Path: moduleIndexPath(m)}
		mp.heading(1, lang.F("機能別リファレンス：%s", m))
		mp.heading(2, lang.Plural("機能"))
		var all []string
		for _, u := range byMod[m] {
			mp.item(mdLink(u.Title, in.Links.Page(mp.Path, FeaturePath(m, u.Slug))), u.Members...)
			all = append(all, u.Members...)
		}
		if mn, ok := g.Node(graph.ModuleID(m)); ok {
			all = append(all, mn.ID)
			if md, ok := graph.Data[*graph.ModuleData](mn); ok {
				mp.heading(2, lang.T("連携"))
				for _, r := range md.Requires {
					dep, ok := g.Node(graph.ModuleID(r.Path))
					if !ok {
						continue
					}
					target := moduleIndexPath(r.Path)
					if _, has := byMod[r.Path]; !has {
						target = IndexPath
					}
					mp.item(lang.F("%s に依存する。%s", code(r.Path), mdLink(lang.F("%s のリファレンス", r.Path), in.Links.Page(mp.Path, target))), mn.ID, dep.ID)
				}
			}
		}
		idx.item(mdLink(m, in.Links.Page(idx.Path, mp.Path)), all...)
		pages = append(pages, mp)
	}
	if len(in.Unsorted) > 0 {
		idx.item(mdLink(lang.T("未分類"), in.Links.Page(idx.Path, UnsortedPath)), in.Unsorted...)
	}
	return append([]Page{idx}, pages...)
}

func featurePage(in Input, u registry.Unit, module string) Page {
	g := in.Graph
	lang := in.Links.Lang()
	p := Page{Path: FeaturePath(module, u.Slug)}
	desc := in.Descriptions[u.Slug]
	p.heading(1, u.Title)

	p.heading(2, lang.T("目的"))
	p.llm(in, desc, "purpose")

	p.heading(2, lang.T("使い方"))
	p.llm(in, desc, "usage")
	var entries, api []graph.Node
	var configs []graph.Node
	for _, id := range u.Members {
		n, ok := g.Node(id)
		if !ok {
			continue
		}
		switch n.Kind {
		case graph.KindCommand, graph.KindFlag, graph.KindEndpoint, graph.KindService:
			entries = append(entries, n)
		case graph.KindConfigKey:
			configs = append(configs, n)
		default:
			if IsPublicAPI(g, n) {
				api = append(api, n)
			}
		}
	}
	if len(entries) > 0 {
		p.heading(3, lang.Plural("入口"))
		for _, n := range entries {
			p.item(entryText(lang, n), n.ID)
		}
	}
	if len(api) > 0 {
		p.heading(3, lang.T("公開 API"))
		byPkg := map[string][]graph.Node{}
		var pkgs []string
		for _, n := range api {
			dd, _ := graph.Data[*graph.DeclData](n)
			if _, ok := byPkg[dd.Package]; !ok {
				pkgs = append(pkgs, dd.Package)
			}
			byPkg[dd.Package] = append(byPkg[dd.Package], n)
		}
		sort.Strings(pkgs)
		for _, pid := range pkgs {
			pn, _ := g.Node(pid)
			var links []string
			var ev []string
			for _, n := range byPkg[pid] {
				target := in.Links.Source(p.Path, n.Location.File, n.Location.StartLine)
				if in.PackagePage != nil {
					target = in.Links.Page(p.Path, in.PackagePage(pn))
				}
				links = append(links, mdLink(code(n.Name), target))
				ev = append(ev, n.ID)
			}
			p.item(lang.F("%s：%s", code(pid), lang.Join(links)), ev...)
		}
	}

	if len(configs) > 0 {
		p.heading(2, lang.T("設定項目"))
		meaning := map[string][]llm.Block{}
		for _, b := range desc {
			if b.Section == "config" {
				meaning[b.Target] = append(meaning[b.Target], b)
			}
		}
		header := []string{lang.T("キー"), lang.T("型"), lang.T("既定値")}
		if in.Descriptions != nil {
			header = append(header, lang.T("意味（LLM の判断）"))
		}
		p.Blocks = append(p.Blocks, block.Block{Kind: block.Row, Header: true, Cells: header})
		for _, n := range configs {
			cd, _ := graph.Data[*graph.ConfigKeyData](n)
			cells := []string{code(cd.Key), cd.Type, ""}
			if cd.Default != "" {
				cells[2] = code(cd.Default)
			}
			if in.Descriptions == nil {
				p.fact(block.Block{Kind: block.Row, Cells: cells}, n.ID)
				continue
			}
			bs := meaning[n.ID]
			if len(bs) == 0 {
				p.fact(block.Block{Kind: block.Row, Cells: append(cells, "")}, n.ID)
				continue
			}
			var texts []string
			ev := []string{n.ID}
			for _, b := range bs {
				texts = append(texts, strings.Join(strings.Fields(b.Text), " "))
				ev = append(ev, b.Evidence...)
			}
			p.Blocks = append(p.Blocks, block.Block{Kind: block.Row, Cells: append(cells, strings.Join(texts, " ")), Basis: block.Judgment, Evidence: ev})
		}
	}

	exs := Examples(lang, g, in.RepoRoot, u.Members)
	p.heading(2, lang.T("例"))
	for _, ex := range exs {
		label := ex.Label
		if ex.File != "" {
			label = lang.F("%s（%s）", label, mdLink(path.Base(ex.File), in.Links.Source(p.Path, ex.File, ex.Line)))
		}
		p.para(label, ex.Evidence)
		p.fact(block.Block{Kind: block.Code, Lang: ex.Lang, Text: ex.Code}, ex.Evidence)
	}
	p.llm(in, desc, "examples")

	p.heading(2, lang.T("注意点"))
	p.llm(in, desc, "caveats")
	return p
}

func entryText(lang i18n.Lang, n graph.Node) string {
	switch d := n.Data.(type) {
	case *graph.CommandData:
		s := lang.F("コマンド %s", code(d.Path))
		if d.Short != "" {
			s = lang.F("%s：%s", s, d.Short)
		}
		return s
	case *graph.FlagData:
		cmd := strings.TrimPrefix(d.Command, "cli:")
		s := lang.F("フラグ %s", code(cmd+" --"+d.Name))
		var attrs []string
		if d.Type != "" {
			attrs = append(attrs, d.Type)
		}
		if d.Default != "" {
			attrs = append(attrs, lang.F("既定値 %s", code(d.Default)))
		}
		if len(attrs) > 0 {
			s = lang.F("%s（%s）", s, lang.Join(attrs))
		}
		if d.Usage != "" {
			s = lang.F("%s：%s", s, d.Usage)
		}
		return s
	case *graph.EndpointData:
		s := "HTTP " + code(d.Method+" "+d.Path)
		if d.PrefixUnknown {
			s = lang.F("%s（パスの前置きを特定できない）", s)
		}
		return s
	case *graph.ServiceData:
		return lang.F("gRPC のサービス %s", code(d.Name))
	}
	return code(n.ID)
}

func unsortedPage(in Input) Page {
	lang := in.Links.Lang()
	p := Page{Path: UnsortedPath}
	p.heading(1, lang.T("未分類"))
	p.para(lang.F("%s のどの機能にも属していない入口、設定のキー、公開 API。--frozen を付けた生成では一覧に足さず、ここに載せる。", code(string(workspace.Features))), in.Unsorted...)
	for _, id := range in.Unsorted {
		n, ok := in.Graph.Node(id)
		if !ok {
			continue
		}
		text := entryText(lang, n)
		if cd, ok := graph.Data[*graph.ConfigKeyData](n); ok {
			text = lang.F("設定のキー %s", code(cd.Key))
		} else if n.Kind != graph.KindCommand && n.Kind != graph.KindFlag && n.Kind != graph.KindEndpoint && n.Kind != graph.KindService {
			text = lang.F("公開 API %s", code(n.ID))
		}
		p.item(text, id)
	}
	return p
}

// Example は例の節に事実として載せる一つのコード。
type Example struct {
	// Label はコードの見出しの文（`ExampleExport` など）。
	Label string
	Lang  string
	Code  string
	// Evidence はコードの根拠のノード ID。File と Line はソースへのリンク。
	Evidence string
	File     string
	Line     int
}

const (
	maxConfigFiles  = 2
	maxConfigLines  = 40
	maxDocExamples  = 3
	minNeedleLength = 3
)

// Examples は機能の members から例のコードを集める。Example 関数、testdata の設定ファイル、文書の節のコードブロックの順に並べる。
// Example 関数は実行しない。l は Label の言語。文書の節のコードブロックの Label だけが変わる。
func Examples(l i18n.Lang, g *graph.Graph, repoRoot string, members []string) []Example {
	var out []Example
	var pkgs []string
	pkgSeen := map[string]bool{}
	names := map[string]bool{}
	var needles []string
	for _, id := range members {
		n, ok := g.Node(id)
		if !ok {
			continue
		}
		switch d := n.Data.(type) {
		case *graph.DeclData:
			names[d.Package+"\x00"+n.Name] = true
			if !pkgSeen[d.Package] {
				pkgSeen[d.Package] = true
				pkgs = append(pkgs, d.Package)
			}
			if pn, ok := g.Node(d.Package); ok {
				if pd, ok := graph.Data[*graph.PackageData](pn); ok {
					needles = append(needles, pd.Name+"."+n.Name)
				}
			}
		case *graph.CommandData:
			needles = append(needles, d.Path)
		case *graph.FlagData:
			needles = append(needles, strings.TrimPrefix(d.Command, "cli:")+" ")
		case *graph.ConfigKeyData:
			needles = append(needles, d.Key)
		}
	}
	sort.Strings(pkgs)

	// Example 関数：メンバーの宣言と同じパッケージか外部テストパッケージにある ExampleName、ExampleName_suffix
	for _, n := range g.NodesOfKind(graph.KindFunction) {
		dd, ok := graph.Data[*graph.DeclData](n)
		if !ok || !strings.HasPrefix(n.Name, "Example") {
			continue
		}
		pkg := strings.TrimSuffix(dd.Package, "_test")
		target := strings.TrimPrefix(n.Name, "Example")
		if i := strings.Index(target, "_"); i >= 0 {
			target = target[:i]
		}
		if !names[pkg+"\x00"+target] {
			continue
		}
		out = append(out, Example{Label: code(n.Name), Lang: "go", Code: dd.Source, Evidence: n.ID, File: n.Location.File, Line: n.Location.StartLine})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Evidence < out[j].Evidence })

	// testdata の設定ファイル
	files := 0
	for _, pid := range pkgs {
		pn, ok := g.Node(pid)
		pd, _ := graph.Data[*graph.PackageData](pn)
		if !ok || pd == nil || repoRoot == "" {
			continue
		}
		dir := path.Join(pd.Dir, "testdata")
		entries, err := os.ReadDir(filepath.Join(repoRoot, filepath.FromSlash(dir)))
		if err != nil {
			continue
		}
		for _, e := range entries {
			if files >= maxConfigFiles {
				break
			}
			lang := configLang(e.Name())
			if e.IsDir() || lang == "" {
				continue
			}
			rel := path.Join(dir, e.Name())
			data, err := repofs.ReadFile(repoRoot, rel)
			if err != nil || strings.Count(string(data), "\n") > maxConfigLines {
				continue
			}
			out = append(out, Example{Label: code(rel), Lang: lang, Code: strings.TrimRight(string(data), "\n"), Evidence: pid, File: rel})
			files++
		}
	}

	// 文書の節のコードブロック
	docs := 0
	for _, n := range g.NodesOfKind(graph.KindDocSection) {
		if docs >= maxDocExamples {
			break
		}
		d, ok := graph.Data[*graph.DocSectionData](n)
		if !ok {
			continue
		}
		for _, cb := range d.CodeBlocks {
			if docs >= maxDocExamples || !containsAny(cb.Text, needles) {
				continue
			}
			out = append(out, Example{Label: l.F("%s の「%s」", code(d.File), d.Heading()), Lang: cb.Lang, Code: strings.TrimRight(cb.Text, "\n"), Evidence: n.ID, File: d.File, Line: n.Location.StartLine})
			docs++
		}
	}
	return out
}

func containsAny(text string, needles []string) bool {
	for _, s := range needles {
		if len(strings.TrimSpace(s)) >= minNeedleLength && strings.Contains(text, s) {
			return true
		}
	}
	return false
}

func configLang(name string) string {
	switch strings.ToLower(path.Ext(name)) {
	case ".yaml", ".yml":
		return "yaml"
	case ".json":
		return "json"
	case ".toml":
		return "toml"
	}
	return ""
}
