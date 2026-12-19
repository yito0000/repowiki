package render

import (
	"errors"
	"os"
	"path"
	"slices"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/yito0000/repowiki/internal/generate/block"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/i18n"
	"github.com/yito0000/repowiki/internal/platform/llm"
	"github.com/yito0000/repowiki/internal/platform/workspace"
)

// Summaries は LLM が書いた要約。ノード ID ごとのブロックを持つ。
type Summaries struct {
	Files    map[string][]llm.Block
	Packages map[string][]llm.Block
	Modules  map[string][]llm.Block
	// Missing は要約が欠けたノード ID。
	Missing map[string]bool
}

// sectionTitle は LLM の節の識別子と見出し。
type sectionTitle struct{ id, title string }

// 次の三つは、要約の節を並べる順に返す。

func packageSectionTitles(lang i18n.Lang) []sectionTitle {
	return []sectionTitle{{"overview", lang.T("概要")}, {"structure", lang.T("構成")}, {"usage", lang.T("使い方")}}
}

func moduleSectionTitles(lang i18n.Lang) []sectionTitle {
	return []sectionTitle{{"overview", lang.T("概要")}, {"packages", lang.T("パッケージの構成")}}
}

func fileSectionTitles(lang i18n.Lang) []sectionTitle {
	return []sectionTitle{{"overview", lang.T("概要")}, {"details", lang.T("詳細")}}
}

// llmBlocks は LLM のブロックを、決めた節の順に見出しを付けて書き出す。
// 根拠の種類が判断のブロックには「根拠：」、文書の記載のブロックには「出典：」としてリンクを付ける。
// level は節の見出しの深さ。
func (s *Site) llmBlocks(l linker, p *page, level int, sections []sectionTitle, blocks []llm.Block) {
	for _, sec := range sections {
		var in []llm.Block
		for _, b := range blocks {
			if b.Section == sec.id {
				in = append(in, b)
			}
		}
		if len(in) == 0 {
			continue
		}
		p.heading(level, sec.title)
		for _, b := range in {
			p.blocks = append(p.blocks, s.llmBlock(l, p.path, b))
		}
	}
}

func (s *Site) llmBlock(l linker, from string, b llm.Block) block.Block {
	var ev []string
	var links []string
	seen := map[string]bool{}
	for _, id := range b.Evidence {
		n, ok := s.Graph.Node(id)
		if !ok || seen[id] {
			continue // 実在しない根拠は捨てる。一つも残らなければ finalize がブロックごと捨てる
		}
		seen[id] = true
		ev = append(ev, id)
		if xd, ok := graph.Data[*graph.ExternalData](n); ok {
			// 外部の宣言は pkg.go.dev にリンクする
			links = append(links, mdLink(code(xd.Name), xd.PkgGoDevURL()))
			continue
		}
		links = append(links, mdLink(code(evidenceLabel(n)), l.source(from, n.Location.File, n.Location.StartLine)))
	}
	label, basis := l.lang.T("根拠："), block.Judgment
	if b.Basis == llm.Doc {
		label, basis = l.lang.T("出典："), block.Doc
	}
	text := block.Normalize(b.Text)
	if len(links) > 0 {
		text += " " + label + l.lang.Join(links)
	}
	kind := block.Paragraph
	if b.Kind == llm.Item {
		kind = block.Item
	}
	return block.Block{Kind: kind, Text: text, Basis: basis, Evidence: ev}
}

// evidenceLabel は根拠のリンクに書く名前。宣言はパッケージ名を付けず、ファイルはファイル名にする。
func evidenceLabel(n graph.Node) string {
	switch n.Kind {
	case graph.KindFile:
		return path.Base(n.ID)
	case graph.KindPackage, graph.KindModule:
		return strings.TrimPrefix(n.ID, "mod:")
	}
	if n.Name != "" {
		return n.Name
	}
	return n.ID
}

// FilePagePath は独立したファイルのページの、出力先からのパスを返す。
func FilePagePath(modulePath, importPath, fileName string) string {
	return path.Join(path.Dir(PackagePagePath(modulePath, importPath)), fileName+".md")
}

// filePage は独立したファイルのページ。
func (s *Site) filePage(l linker, m, pkg, f graph.Node) *page {
	md, _ := graph.Data[*graph.ModuleData](m)
	pd, _ := graph.Data[*graph.PackageData](pkg)
	p := &page{path: FilePagePath(md.Path, pd.ImportPath, f.Name)}
	lang := l.lang
	p.heading(1, f.ID)
	p.para(lang.F("パッケージ %s、ソース %s", mdLink(pd.ImportPath, l.page(p.path, PackagePagePath(md.Path, pd.ImportPath))), mdLink(f.Name, l.source(p.path, f.ID, 0))), f.ID, pkg.ID)
	if s.LLM != nil {
		if s.LLM.Summaries.Missing[f.ID] {
			p.heading(2, lang.T("解説"))
			p.item(lang.T("このファイルの要約は、LLM の呼び出しが失敗したため欠けている。"), f.ID)
		} else {
			s.llmBlocks(l, p, 2, fileSectionTitles(lang), s.LLM.Summaries.Files[f.ID])
		}
	}
	p.heading(2, lang.Plural("宣言"))
	p.header(lang.T("宣言"), lang.T("種類"), lang.T("概要"))
	for _, e := range s.Graph.Outgoing(f.ID, graph.EdgeContains) {
		n, ok := s.Graph.Node(e.To)
		dd, _ := graph.Data[*graph.DeclData](n)
		if !ok || dd == nil {
			continue
		}
		p.row([]string{mdLink(code(dd.Signature), l.source(p.path, n.Location.File, n.Location.StartLine)), declKindLabel(lang, n.Kind), dd.Synopsis}, n.ID)
	}
	return p
}

type filePagesDoc struct {
	Files []string `yaml:"files"`
	// SplitDatabases はテーブル定義書をテーブルごとのページに分けたスキーマの出どころ。
	SplitDatabases []string `yaml:"split_databases,omitempty"`
	// SplitReference は機能別リファレンスをモジュールごとに分けたこと。
	SplitReference bool `yaml:"split_reference,omitempty"`
	// exists は読んだときにファイルがあったこと。
	exists bool
}

func loadPagesDoc(repoRoot string) (filePagesDoc, error) {
	var doc filePagesDoc
	data, err := workspace.Read(repoRoot, workspace.Pages)
	if errors.Is(err, os.ErrNotExist) {
		return doc, nil
	}
	if err != nil {
		return doc, err
	}
	doc.exists = true
	err = yaml.Unmarshal(data, &doc)
	return doc, err
}

func savePagesDoc(repoRoot string, doc filePagesDoc, lang i18n.Lang) error {
	old, _ := loadPagesDoc(repoRoot)
	if slices.Equal(old.Files, doc.Files) && slices.Equal(old.SplitDatabases, doc.SplitDatabases) && old.SplitReference == doc.SplitReference {
		if old.exists || (len(doc.Files) == 0 && len(doc.SplitDatabases) == 0 && !doc.SplitReference) {
			return nil
		}
	}
	data, err := yaml.Marshal(doc)
	if err != nil {
		return err
	}
	header := lang.T("# repowiki が分けたページの記録。閾値を下回っても分けたまま出し、ファイルやデータベースが消えたら外す。\n" +
		"# files は独立したページにしたファイル、split_databases はテーブル定義書をテーブルごとのページに分けたスキーマの出どころ。\n")
	return workspace.Write(repoRoot, workspace.Pages, append([]byte(header), data...))
}

// LoadFilePages は前回までに独立したページにしたファイルの記録を読む。
func LoadFilePages(repoRoot string) ([]string, error) {
	doc, err := loadPagesDoc(repoRoot)
	return doc.Files, err
}

// SaveFilePages は独立したページにしたファイルの記録を書く。ほかの記録は保つ。内容が同じなら書き直さない。
// lang は、SaveSplitDatabases と SaveSplitReference でも、ファイルの先頭のコメントの言語。
func SaveFilePages(repoRoot string, files []string, lang i18n.Lang) error {
	doc, _ := loadPagesDoc(repoRoot)
	doc.Files = files
	return savePagesDoc(repoRoot, doc, lang)
}

// LoadSplitDatabases は前回までにテーブルごとのページに分けたスキーマの出どころを読む。
func LoadSplitDatabases(repoRoot string) ([]string, error) {
	doc, err := loadPagesDoc(repoRoot)
	return doc.SplitDatabases, err
}

// SaveSplitDatabases はテーブルごとのページに分けたスキーマの出どころを書く。ほかの記録は保つ。
func SaveSplitDatabases(repoRoot string, sources []string, lang i18n.Lang) error {
	doc, _ := loadPagesDoc(repoRoot)
	doc.SplitDatabases = sources
	return savePagesDoc(repoRoot, doc, lang)
}

// LoadSplitReference は前回、機能別リファレンスをモジュールごとに分けたかを読む。
func LoadSplitReference(repoRoot string) (bool, error) {
	doc, err := loadPagesDoc(repoRoot)
	return doc.SplitReference, err
}

// SaveSplitReference は機能別リファレンスをモジュールごとに分けたかを書く。ほかの記録は保つ。
func SaveSplitReference(repoRoot string, split bool, lang i18n.Lang) error {
	doc, _ := loadPagesDoc(repoRoot)
	doc.SplitReference = split
	return savePagesDoc(repoRoot, doc, lang)
}

// DecideFilePages は独立したページにするファイルを決める。
// テストと生成コードを除くファイルのうち、lines 行を超えるか宣言が decls を超えるものと、前回の記録にあって今もあるものを返す。
func DecideFilePages(g *graph.Graph, recorded []string, lines, decls int) []string {
	set := map[string]bool{}
	for _, id := range recorded {
		set[id] = true
	}
	var out []string
	for _, f := range g.NodesOfKind(graph.KindFile) {
		fd, _ := graph.Data[*graph.FileData](f)
		if fd == nil || fd.Test || fd.Generated || fd.Excluded != "" {
			continue
		}
		if set[f.ID] || f.Location.EndLine > lines || len(g.Outgoing(f.ID, graph.EdgeContains)) > decls {
			out = append(out, f.ID)
		}
	}
	sort.Strings(out)
	return out
}
