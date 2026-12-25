// Package testdesign は、パッケージのページのテスト設計の節と、設計書「テスト設計」（design/testing.md）を組み立てる。
// テストの構造は事実として書き、ケースと分岐の照合だけを LLM の判断にする。方針と開発手法は文書の記載がある場合だけ、その節を出典にして書く。
package testdesign

import (
	"path"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/yito0000/repowiki/internal/generate/block"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/i18n"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

// Links はページからソースとほかのページへの相対リンクを作り、固定の文言の言語を渡す。render が実装を渡す。
type Links interface {
	Page(from, to string) string
	Source(from, file string, line int) string
	Lang() i18n.Lang
}

// Coverage は一つのパッケージの文単位のカバレッジ。
type Coverage struct {
	Statements, Covered int
}

// Percent は百分率を返す。
func (c Coverage) Percent() float64 {
	if c.Statements == 0 {
		return 0
	}
	return float64(c.Covered) * 100 / float64(c.Statements)
}

// SectionInput はパッケージのテスト設計の節の入力。
type SectionInput struct {
	Graph *graph.Graph
	Links Links
	// Page は節を置くページのパス。Level は節の見出しの深さ。
	Page  string
	Level int
	// Package は本体のパッケージのノード。外部テストパッケージ（_test）のテスト関数もこのパッケージのものとして扱う。
	Package graph.Node
	// Judgments はテスト関数のノード ID ごとのケースと分岐の判断。nil なら（--no-llm）載せない。
	Judgments map[string][]llm.Block
	LLMBlock  func(from string, b llm.Block) block.Block
	// Coverage は --with-coverage で測ったカバレッジ。nil なら載せない。
	Coverage *Coverage
}

// TestFuncs はパッケージ（と外部テストパッケージ）のテスト関数を ID の順に返す。
func TestFuncs(g *graph.Graph, pkg string) []graph.Node {
	var out []graph.Node
	for _, n := range g.NodesOfKind(graph.KindTestFunc) {
		d, ok := graph.Data[*graph.TestFuncData](n)
		if ok && strings.TrimSuffix(d.Package, "_test") == pkg {
			out = append(out, n)
		}
	}
	return out
}

// Fakes はパッケージ（と外部テストパッケージ）の代替実装の型を ID の順に返す。
func Fakes(g *graph.Graph, pkg string) []graph.Node {
	var out []graph.Node
	for _, n := range g.NodesOfKind(graph.KindType) {
		d, ok := graph.Data[*graph.DeclData](n)
		if ok && d.TestDouble && strings.TrimSuffix(d.Package, "_test") == pkg {
			out = append(out, n)
		}
	}
	return out
}

var kindOrder = []string{graph.TestKindTest, graph.TestKindBenchmark, graph.TestKindFuzz, graph.TestKindExample}

func code(s string) string {
	if strings.Contains(s, "`") {
		return "`` " + s + " ``"
	}
	return "`" + s + "`"
}

func mdLink(text, target string) string { return "[" + text + "](" + target + ")" }

func fact(b block.Block, evidence ...string) block.Block {
	b.Basis = block.Fact
	b.Evidence = evidence
	return b
}

// kindCounts はテスト関数の種類ごとの数を「Test 3、Example 1」の形で返す。
func kindCounts(lang i18n.Lang, funcs []graph.Node) string {
	count := map[string]int{}
	for _, n := range funcs {
		d, _ := graph.Data[*graph.TestFuncData](n)
		count[d.Kind]++
	}
	var parts []string
	for _, k := range kindOrder {
		if count[k] > 0 {
			parts = append(parts, k+" "+strconv.Itoa(count[k]))
		}
	}
	return lang.Join(parts)
}

func ids(ns []graph.Node) []string {
	out := make([]string, len(ns))
	for i, n := range ns {
		out[i] = n.ID
	}
	return out
}

// Section はパッケージのテスト設計の節のブロックを返す。テスト関数がなければ nil を返す。
func Section(in SectionInput) []block.Block {
	g := in.Graph
	funcs := TestFuncs(g, in.Package.ID)
	if len(funcs) == 0 {
		return nil
	}
	level := in.Level
	if level == 0 {
		level = 2
	}
	lang := in.Links.Lang()
	var out []block.Block
	out = append(out, block.Block{Kind: block.Heading, Level: level, Text: lang.T("テスト設計")})
	out = append(out, fact(block.Block{Kind: block.Paragraph, Text: lang.F("テスト関数は %s。", kindCounts(lang, funcs))}, ids(funcs)...))
	if in.Coverage != nil {
		out = append(out, fact(block.Block{Kind: block.Paragraph, Text: lang.F("文単位のカバレッジは %.1f%%（%d 文のうち %d 文）。--with-coverage で go test -coverprofile を実行して測った。",
			in.Coverage.Percent(), in.Coverage.Statements, in.Coverage.Covered)}, in.Package.ID))
	}
	out = append(out, block.Block{Kind: block.Row, Header: true, Cells: []string{lang.T("テスト関数"), lang.T("種類"), lang.T("呼ぶ本体の関数"), lang.Plural("ケース"), lang.T("並列"), "testdata"}})
	for _, n := range funcs {
		d, _ := graph.Data[*graph.TestFuncData](n)
		ev := []string{n.ID}
		var targets []string
		for _, e := range g.Outgoing(n.ID, graph.EdgeTests) {
			t, ok := g.Node(e.To)
			if !ok {
				continue
			}
			targets = append(targets, mdLink(code(t.Name), in.Links.Source(in.Page, t.Location.File, t.Location.StartLine)))
			ev = append(ev, t.ID)
		}
		cases := ""
		if d.Table {
			cases = strconv.Itoa(d.Cases)
		}
		parallel := ""
		if d.Parallel {
			parallel = "t.Parallel"
		}
		out = append(out, fact(block.Block{Kind: block.Row, Cells: []string{
			mdLink(code(n.Name), in.Links.Source(in.Page, n.Location.File, n.Location.StartLine)), d.Kind, lang.Join(targets), cases, parallel, codes(lang, d.Testdata),
		}}, ev...))
	}
	if fakes := Fakes(g, in.Package.ID); len(fakes) > 0 {
		out = append(out, block.Block{Kind: block.Heading, Level: level + 1, Text: lang.T("テスト用の代替実装")})
		for _, f := range fakes {
			out = append(out, fakeItem(g, in.Links, in.Page, f))
		}
	}
	if in.Judgments != nil && in.LLMBlock != nil {
		var judged []block.Block
		for _, n := range funcs {
			for _, b := range in.Judgments[n.ID] {
				judged = append(judged, in.LLMBlock(in.Page, b))
			}
		}
		if len(judged) > 0 {
			out = append(out, block.Block{Kind: block.Heading, Level: level + 1, Text: lang.T("ケースと分岐")})
			out = append(out, judged...)
		}
	}
	return out
}

func codes(lang i18n.Lang, ss []string) string {
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = code(s)
	}
	return lang.Join(out)
}

func fakeItem(g *graph.Graph, l Links, page string, f graph.Node) block.Block {
	lang := l.Lang()
	ev := []string{f.ID}
	var ifaces []string
	for _, e := range g.Outgoing(f.ID, graph.EdgeImplements) {
		if i, ok := g.Node(e.To); ok {
			name := i.Name
			if dd, ok := graph.Data[*graph.DeclData](i); ok {
				name = graph.ShortPackage(g, dd.Package) + "." + i.Name
			}
			ifaces = append(ifaces, code(name))
			ev = append(ev, i.ID)
		}
	}
	sort.Strings(ifaces)
	ifaces = slices.Compact(ifaces)
	text := mdLink(code(f.Name), l.Source(page, f.Location.File, f.Location.StartLine))
	if fn, ok := g.Node(graph.FileID(f.Location.File)); ok {
		if fd, _ := graph.Data[*graph.FileData](fn); fd != nil && fd.Generated {
			text = lang.F("%s（%s の生成コード）", text, fd.Generator)
		} else {
			text = lang.F("%s（%s で定義）", text, path.Base(f.Location.File))
		}
	}
	if len(ifaces) > 0 {
		text = lang.F("%s：%s を実装する", text, lang.Join(ifaces))
	}
	return fact(block.Block{Kind: block.Item, Text: text}, ev...)
}
