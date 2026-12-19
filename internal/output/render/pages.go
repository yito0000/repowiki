package render

import (
	"go/doc"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/yito0000/repowiki/internal/generate/block"
	"github.com/yito0000/repowiki/internal/generate/testdesign"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/i18n"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

func (s *Site) modulePage(l linker, m graph.Node) *page {
	md, _ := graph.Data[*graph.ModuleData](m)
	p := &page{path: ModulePagePath(md.Path)}
	lang := l.lang
	p.heading(1, md.Path)
	goMod := mdLink("go.mod", l.source(p.path, m.Location.File, m.Location.StartLine))
	if md.GoVersion != "" {
		p.para(lang.F("モジュールの定義：%s（`go %s`）", goMod, md.GoVersion), m.ID)
	} else {
		p.para(lang.F("モジュールの定義：%s", goMod), m.ID)
	}
	if s.LLM != nil {
		if s.LLM.Summaries.Missing[m.ID] {
			p.heading(2, lang.T("概要"))
			p.item(lang.T("モジュールの要約は、LLM の呼び出しが失敗したため欠けている。"), m.ID)
		} else {
			s.llmBlocks(l, p, 2, moduleSectionTitles(lang), s.LLM.Summaries.Modules[m.ID])
		}
	}

	replaceOf := func(r graph.Require) string {
		for _, rp := range md.Replaces {
			if rp.OldPath == r.Path && (rp.OldVersion == "" || rp.OldVersion == r.Version) {
				if rp.NewVersion != "" {
					return code(rp.NewPath + " " + rp.NewVersion)
				}
				return code(rp.NewPath)
			}
		}
		return ""
	}

	p.heading(2, lang.T("リポジトリ内のモジュールへの依存"))
	p.header(lang.T("モジュール"), lang.T("バージョン"), lang.T("置き換え先"))
	for _, r := range md.Requires {
		target := graph.ModuleID(r.Path)
		if _, ok := s.Graph.Node(target); !ok {
			continue
		}
		p.row([]string{mdLink(r.Path, l.page(p.path, ModulePagePath(r.Path))), code(r.Version), replaceOf(r)}, m.ID, target)
	}

	p.heading(2, lang.T("外部のモジュールへの依存"))
	p.header(lang.T("モジュール"), lang.T("バージョン"), lang.T("間接"), lang.T("置き換え先"))
	for _, r := range md.Requires {
		if _, ok := s.Graph.Node(graph.ModuleID(r.Path)); ok {
			continue
		}
		indirect := ""
		if r.Indirect {
			indirect = "indirect"
		}
		p.row([]string{code(r.Path), code(r.Version), indirect, replaceOf(r)}, m.ID)
	}

	p.heading(2, lang.Plural("パッケージ"))
	p.header(lang.T("パッケージ"), lang.T("概要"))
	for _, e := range s.Graph.Outgoing(m.ID, graph.EdgeContains) {
		n, ok := s.Graph.Node(e.To)
		pd, _ := graph.Data[*graph.PackageData](n)
		if !ok || pd == nil || pd.XTest {
			continue
		}
		p.row([]string{mdLink(pd.ImportPath, l.page(p.path, PackagePagePath(md.Path, pd.ImportPath))), packageSynopsis(pd.Doc)}, n.ID)
	}
	return p
}

func packageSynopsis(text string) string {
	return new(doc.Package).Synopsis(text)
}

// packageFiles はパッケージのファイルのノードを ID の順に返す。外部テストパッケージのファイルも含める。
func (s *Site) packageFiles(pkg graph.Node) []graph.Node {
	var out []graph.Node
	ids := []string{pkg.ID}
	if _, ok := s.Graph.Node(pkg.ID + "_test"); ok {
		ids = append(ids, pkg.ID+"_test")
	}
	for _, id := range ids {
		for _, e := range s.Graph.Outgoing(id, graph.EdgeContains) {
			if n, ok := s.Graph.Node(e.To); ok && n.Kind == graph.KindFile {
				out = append(out, n)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// declKindLabel は宣言の種類の名前を返す。
func declKindLabel(lang i18n.Lang, kind graph.NodeKind) string {
	switch kind {
	case graph.KindType:
		return lang.T("型")
	case graph.KindInterface:
		return lang.T("インターフェース")
	case graph.KindFunction:
		return lang.T("関数")
	case graph.KindMethod:
		return lang.T("メソッド")
	}
	return ""
}

// importRegistrationCaveats は、このパッケージの import で DefaultServeMux に登録されるが、公開されないと判定したエンドポイントを
// 注意点の節に書く。importers は import するパッケージのパスから、import するファイルの ID への対応。
func (s *Site) importRegistrationCaveats(lang i18n.Lang, p *page, pkg graph.Node, importers map[string][]string) {
	bySource := map[string][]graph.Node{}
	var sources []string
	for _, n := range s.Graph.NodesOfKind(graph.KindEndpoint) {
		d, ok := graph.Data[*graph.EndpointData](n)
		if !ok || !d.ViaImport || d.Exposure != graph.NotExposed {
			continue
		}
		mine := len(d.ImportChain) > 0 && d.ImportChain[0] == pkg.ID
		if len(d.ImportChain) == 0 {
			_, mine = importers[d.Source]
		}
		if !mine {
			continue
		}
		if _, seen := bySource[d.Source]; !seen {
			sources = append(sources, d.Source)
		}
		bySource[d.Source] = append(bySource[d.Source], n)
	}
	if len(sources) == 0 {
		return
	}
	sort.Strings(sources)
	p.heading(2, lang.T("注意点"))
	for _, src := range sources {
		var paths []string
		ev := []string{pkg.ID}
		for _, n := range bySource[src] {
			d, _ := graph.Data[*graph.EndpointData](n)
			paths = append(paths, code(d.Path))
			ev = append(ev, n.ID)
		}
		p.item(lang.F("%s を import しているため、%s が http.DefaultServeMux に登録される。"+
			"このパッケージのサーバは http.DefaultServeMux を公開していないので、これらは外から届かない。", code(src), lang.Join(paths)), ev...)
	}
}

func (s *Site) packagePage(l linker, m, pkg graph.Node) *page {
	md, _ := graph.Data[*graph.ModuleData](m)
	pd, _ := graph.Data[*graph.PackageData](pkg)
	p := &page{path: PackagePagePath(md.Path, pd.ImportPath)}
	lang := l.lang
	p.heading(1, pd.ImportPath)
	p.para(lang.F("モジュール %s、ディレクトリ %s", mdLink(md.Path, l.page(p.path, ModulePagePath(md.Path))), mdLink(pd.Dir, l.source(p.path, pd.Dir, 0))), pkg.ID)
	for _, para := range strings.Split(pd.Doc, "\n\n") {
		if strings.TrimSpace(para) == "" {
			continue
		}
		p.para(para, pkg.ID)
		p.blocks[len(p.blocks)-1].Basis = block.Doc
	}

	files := s.packageFiles(pkg)
	if s.LLM != nil {
		s.packageSummary(l, p, md.Path, pd.ImportPath, pkg, files)
	}
	var built []graph.Node // ビルドに含まれたファイル
	for _, f := range files {
		if fd, _ := graph.Data[*graph.FileData](f); fd != nil && fd.Excluded == "" {
			built = append(built, f)
		}
	}

	// API リファレンス：pkg.go.dev にリンクするか、公開 API の一覧を書く
	if u := pkgsiteURL(s.Pkgsite, md.Path, md.Dir, pd.ImportPath, s.VCS); u != "" {
		p.heading(2, lang.T("API リファレンス"))
		p.para(lang.F("公開 API は %s を参照する。", mdLink(strings.TrimPrefix(strings.TrimPrefix(u, "https://"), "http://"), u)), pkg.ID)
	} else {
		p.heading(2, lang.T("公開 API"))
		p.header(lang.T("宣言"), lang.T("種類"), lang.T("概要"))
		var decls []graph.Node
		for _, f := range built {
			if fd, _ := graph.Data[*graph.FileData](f); fd.Test {
				continue
			}
			for _, e := range s.Graph.Outgoing(f.ID, graph.EdgeContains) {
				n, ok := s.Graph.Node(e.To)
				if dd, _ := graph.Data[*graph.DeclData](n); ok && dd != nil && dd.Exported && dd.Package == pd.ImportPath {
					decls = append(decls, n)
				}
			}
		}
		sort.Slice(decls, func(i, j int) bool { return decls[i].ID < decls[j].ID })
		for _, n := range decls {
			dd, _ := graph.Data[*graph.DeclData](n)
			p.row([]string{mdLink(code(dd.Signature), l.source(p.path, n.Location.File, n.Location.StartLine)), declKindLabel(lang, n.Kind), dd.Synopsis}, n.ID)
		}
	}

	// 依存先のパッケージ（テストを除くファイルの import）
	p.heading(2, lang.T("依存先のパッケージ"))
	p.header(lang.T("パッケージ"), lang.T("種別"))
	importers := map[string][]string{}
	for _, f := range built {
		fd, _ := graph.Data[*graph.FileData](f)
		if fd.Test {
			continue
		}
		for _, imp := range fd.Imports {
			importers[imp] = append(importers[imp], f.ID)
		}
	}
	imports := make([]string, 0, len(importers))
	for imp := range importers {
		imports = append(imports, imp)
	}
	sort.Strings(imports)
	for _, imp := range imports {
		ev := importers[imp]
		if target, ok := s.Graph.Node(imp); ok && target.Kind == graph.KindPackage {
			tpd, _ := graph.Data[*graph.PackageData](target)
			p.row([]string{mdLink(imp, l.page(p.path, PackagePagePath(tpd.Module, imp))), lang.T("リポジトリ内")}, append([]string{target.ID}, ev...)...)
			continue
		}
		kind := lang.T("外部")
		if first, _, _ := strings.Cut(imp, "/"); !strings.Contains(first, ".") {
			kind = lang.T("標準ライブラリ")
		}
		p.row([]string{code(imp), kind}, ev...)
	}

	s.importRegistrationCaveats(lang, p, pkg, importers)

	// テスト設計：テスト関数を持つパッケージだけ
	var cov *testdesign.Coverage
	if c, ok := s.Coverage[pkg.ID]; ok {
		cov = &c
	}
	p.blocks = append(p.blocks, testdesign.Section(testdesign.SectionInput{
		Graph: s.Graph, Links: l, Page: p.path, Level: 2, Package: pkg, Judgments: s.llmOutput().TestJudgments, Coverage: cov,
		LLMBlock: func(from string, b llm.Block) block.Block { return s.llmBlock(l, from, b) },
	})...)

	// ファイル
	p.heading(2, lang.Plural("ファイル"))
	p.header(lang.T("ファイル"), lang.T("行数"), lang.Plural("宣言"), lang.T("備考"))
	for _, f := range built {
		fd, _ := graph.Data[*graph.FileData](f)
		var notes []string
		if fd.Test {
			notes = append(notes, lang.T("テスト"))
		}
		if fd.Generated {
			notes = append(notes, lang.T("生成コード"))
		}
		if fd.BuildConstraint != "" {
			notes = append(notes, code("//go:build "+fd.BuildConstraint))
		}
		decls := len(s.Graph.Outgoing(f.ID, graph.EdgeContains))
		p.row([]string{mdLink(f.Name, l.source(p.path, f.ID, f.Location.StartLine)), strconv.Itoa(f.Location.EndLine), strconv.Itoa(decls), lang.Join(notes)}, f.ID)
	}

	// 生成コード
	p.heading(2, lang.T("生成コード"))
	p.header(lang.T("ファイル"), lang.T("ツール"), lang.T("生成の入力"), lang.T("再生成"))
	for _, f := range built {
		fd, _ := graph.Data[*graph.FileData](f)
		if !fd.Generated {
			continue
		}
		var inputs []string
		for _, in := range fd.GeneratedFrom {
			if rel, ok := s.findInput(pd.Dir, in); ok {
				inputs = append(inputs, mdLink(in, l.source(p.path, rel, 0)))
			} else {
				inputs = append(inputs, code(in))
			}
		}
		var regen []string
		ev := []string{f.ID}
		for _, d := range s.generateDirectives(m, pkg, f, fd) {
			regen = append(regen, mdLink(code("//go:generate "+d.cmd), l.source(p.path, d.file, d.line)))
			ev = append(ev, d.file)
		}
		p.row([]string{mdLink(f.Name, l.source(p.path, f.ID, f.Location.StartLine)), code(fd.Generator), lang.Join(inputs), lang.Join(regen)}, ev...)
	}

	// 除外されたファイル
	p.heading(2, lang.F("このビルド構成（%s/%s）で除外されたファイル", s.GOOS, s.GOARCH))
	for _, f := range files {
		fd, _ := graph.Data[*graph.FileData](f)
		if fd == nil || fd.Excluded == "" {
			continue
		}
		reason := "cgo"
		if fd.Excluded == graph.ExcludedBuildConstraints {
			if fd.BuildConstraint != "" {
				reason = lang.F("ビルド制約（%s）", code("//go:build "+fd.BuildConstraint))
			} else {
				reason = lang.T("ビルド制約（ファイル名）")
			}
		}
		p.item(lang.F("%s：%s", mdLink(f.Name, l.source(p.path, f.ID, 0)), reason), f.ID)
	}
	return p
}

// findInput は生成の入力ファイルを、パッケージのディレクトリ、リポジトリのルートの順に探す。
func (s *Site) findInput(pkgDir, in string) (string, bool) {
	for _, base := range []string{pkgDir, "."} {
		rel := path.Clean(path.Join(base, filepath.ToSlash(in)))
		if strings.HasPrefix(rel, "../") {
			continue
		}
		if st, err := os.Stat(filepath.Join(s.RepoRoot, filepath.FromSlash(rel))); err == nil && !st.IsDir() {
			return rel, true
		}
	}
	return "", false
}

type directive struct {
	cmd  string
	file string
	line int
}

// generateDirectives は生成コードのファイルを出力する //go:generate 指示を探す。
// 指示がファイル名を含むか、指示のツールが生成コードの先頭行のツールと一致するものを選び、
// 同じパッケージに見つからなければ同じモジュールから探す。
func (s *Site) generateDirectives(m, pkg graph.Node, gen graph.Node, gd *graph.FileData) []directive {
	match := func(files []graph.Node) []directive {
		var out []directive
		for _, f := range files {
			fd, _ := graph.Data[*graph.FileData](f)
			if fd == nil {
				continue
			}
			for _, g := range fd.GoGenerate {
				if strings.Contains(g.Command, gen.Name) || (gd.Generator != "" && directiveTool(g.Command) == gd.Generator) {
					out = append(out, directive{cmd: g.Command, file: f.ID, line: g.Line})
				}
			}
		}
		return out
	}
	if d := match(s.packageFiles(pkg)); len(d) > 0 {
		return d
	}
	var all []graph.Node
	for _, e := range s.Graph.Outgoing(m.ID, graph.EdgeContains) {
		if n, ok := s.Graph.Node(e.To); ok && n.ID != pkg.ID {
			all = append(all, s.packageFiles(n)...)
		}
	}
	return match(all)
}

// directiveTool は //go:generate の指示が呼ぶツールの名前を返す。"go run <path>@<version>" は path の最後の要素にする。
func directiveTool(cmd string) string {
	f := strings.Fields(cmd)
	if len(f) == 0 {
		return ""
	}
	tool := f[0]
	if tool == "go" && len(f) >= 3 && f[1] == "run" {
		tool = f[2]
		for i := 2; i < len(f) && strings.HasPrefix(tool, "-"); i++ {
			tool = f[i]
		}
		tool, _, _ = strings.Cut(tool, "@")
	}
	tool = path.Base(filepath.ToSlash(tool))
	return strings.TrimSuffix(tool, ".exe")
}

// packageSummary はパッケージ要約と、独立したページにしないファイルの要約を書く。欠けた要約はそのことを書く。
func (s *Site) packageSummary(l linker, p *page, modPath, importPath string, pkg graph.Node, files []graph.Node) {
	lang := l.lang
	if s.LLM.Summaries.Missing[pkg.ID] {
		p.heading(2, lang.T("概要"))
		p.item(lang.T("パッケージの要約は、LLM の呼び出しが失敗したため欠けている。"), pkg.ID)
	} else {
		s.llmBlocks(l, p, 2, packageSectionTitles(lang), s.LLM.Summaries.Packages[pkg.ID])
	}

	p.heading(2, lang.T("ファイルの解説"))
	var missing []graph.Node
	for _, f := range files {
		if s.LLM.Summaries.Missing[f.ID] {
			missing = append(missing, f)
			continue
		}
		if s.isFilePage(f.ID) {
			p.heading(3, f.Name)
			p.para(lang.F("解説は %s にある。", mdLink(lang.F("%s のページ", f.Name), l.page(p.path, FilePagePath(modPath, importPath, f.Name)))), f.ID)
			continue
		}
		blocks := s.LLM.Summaries.Files[f.ID]
		if len(blocks) == 0 {
			continue
		}
		p.heading(3, f.Name)
		s.llmBlocks(l, p, 4, fileSectionTitles(lang), blocks)
	}
	if len(missing) > 0 {
		p.heading(3, lang.T("欠けた要約"))
		for _, f := range missing {
			p.item(lang.F("%s の要約は、LLM の呼び出しが失敗したため欠けている。", mdLink(f.Name, l.source(p.path, f.ID, 0))), f.ID)
		}
	}
}
