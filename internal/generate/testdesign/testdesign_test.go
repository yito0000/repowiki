package testdesign

import (
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/generate/block"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/i18n"
)

type nopLinks struct{}

func (nopLinks) Page(from, to string) string               { return to }
func (nopLinks) Source(from, file string, line int) string { return file }
func (nopLinks) Lang() i18n.Lang                           { return i18n.Ja }

const pkg = "m/calc"

func designGraph() *graph.Graph {
	g := graph.New()
	g.AddNode(graph.Node{ID: pkg, Kind: graph.KindPackage, Data: &graph.PackageData{ImportPath: pkg}})
	g.AddNode(graph.Node{ID: "m/empty", Kind: graph.KindPackage, Data: &graph.PackageData{ImportPath: "m/empty"}})
	g.AddNode(graph.Node{ID: pkg + "#Parse", Kind: graph.KindFunction, Name: "Parse", Location: graph.Location{File: "calc/calc.go", StartLine: 3}, Data: &graph.DeclData{Package: pkg}})
	g.AddNode(graph.Node{ID: pkg + "#Store", Kind: graph.KindInterface, Name: "Store", Data: &graph.DeclData{Package: pkg}})
	g.AddNode(graph.Node{ID: "calc/service_test.go", Kind: graph.KindFile, Data: &graph.FileData{Path: "calc/service_test.go", Test: true}})
	g.AddNode(graph.Node{ID: pkg + "#fakeStore", Kind: graph.KindType, Name: "fakeStore", Location: graph.Location{File: "calc/service_test.go", StartLine: 5}, Data: &graph.DeclData{Package: pkg, TestDouble: true}})
	g.AddEdge(graph.Edge{From: pkg + "#fakeStore", To: pkg + "#Store", Kind: graph.EdgeImplements})
	add := func(p, name string, d graph.TestFuncData) {
		d.Package, d.Source = p, name
		id := graph.TestFuncID(p, name)
		g.AddNode(graph.Node{ID: id, Kind: graph.KindTestFunc, Name: name, Location: graph.Location{File: "calc/calc_test.go", StartLine: 1}, Data: &d})
		g.AddEdge(graph.Edge{From: id, To: pkg + "#Parse", Kind: graph.EdgeTests})
	}
	add(pkg, "TestParse", graph.TestFuncData{Kind: "Test", Table: true, Cases: 4, Testdata: []string{"testdata/golden.txt"}})
	add(pkg, "BenchmarkParse", graph.TestFuncData{Kind: "Benchmark"})
	add(pkg+"_test", "ExampleParse", graph.TestFuncData{Kind: "Example"})
	return g
}

func TestSection(t *testing.T) {
	g := designGraph()
	t.Run("_test.go のないパッケージでは節が出ない", func(t *testing.T) {
		empty, _ := g.Node("m/empty")
		if got := Section(SectionInput{Graph: g, Links: nopLinks{}, Package: empty}); got != nil {
			t.Errorf("section = %+v", got)
		}
	})
	t.Run("テスト関数の種類ごとの数、ケースの数、代替実装、testdata の使い方が載る", func(t *testing.T) {
		p, _ := g.Node(pkg)
		md := block.Write(Section(SectionInput{Graph: g, Links: nopLinks{}, Page: "x.md", Package: p}))
		for _, want := range []string{"Test 1、Benchmark 1、Example 1", "| [`TestParse`](calc/calc_test.go) | Test | [`Parse`](calc/calc.go) | 4 |  | `testdata/golden.txt` |", "`fakeStore`", "`calc.Store` を実装する"} {
			if !strings.Contains(md, want) {
				t.Errorf("%q is missing:\n%s", want, md)
			}
		}
		if strings.Contains(md, "カバレッジ") {
			t.Error("coverage must not appear without --with-coverage")
		}
	})
}

func TestPage(t *testing.T) {
	t.Run("ビルドタグ integration で分けたテストファイルがあるとそのことが事実として載る", func(t *testing.T) {
		g := designGraph()
		g.AddNode(graph.Node{ID: "calc/store_integration_test.go", Kind: graph.KindFile, Data: &graph.FileData{Path: "calc/store_integration_test.go", Test: true, BuildConstraint: "integration", Excluded: graph.ExcludedBuildConstraints}})
		md := block.Write(Page(PageInput{Graph: g, Links: nopLinks{}}))
		if !strings.Contains(md, "ビルドタグ `integration` で分けたテストファイル：[`store_integration_test.go`]") {
			t.Error(md)
		}
	})
	t.Run("方針の記載がなければ方針や開発手法の記述が現れない", func(t *testing.T) {
		g := designGraph()
		g.AddNode(graph.Node{ID: "README.md#使い方", Kind: graph.KindDocSection, Data: &graph.DocSectionData{File: "README.md", Headings: []string{"使い方"}, Body: "go run する。"}})
		md := block.Write(Page(PageInput{Graph: g, Links: nopLinks{}}))
		if strings.Contains(md, "方針") && strings.Contains(md, "## 文書に書かれた方針") || strings.Contains(md, "TDD") {
			t.Error(md)
		}
	})
	t.Run("方針の記載があればその節を出典にして載る", func(t *testing.T) {
		g := designGraph()
		g.AddNode(graph.Node{ID: "CONTRIBUTING.md#テスト方針", Kind: graph.KindDocSection, Location: graph.Location{File: "CONTRIBUTING.md", StartLine: 10},
			Data: &graph.DocSectionData{File: "CONTRIBUTING.md", Headings: []string{"テスト方針"}, Body: "変更には必ずテーブル駆動テストを足す。境界値を含める。"}})
		blocks := Page(PageInput{Graph: g, Links: nopLinks{}})
		var doc *block.Block
		for i, b := range blocks {
			if b.Basis == block.Doc {
				doc = &blocks[i]
			}
		}
		if doc == nil || !strings.Contains(doc.Text, "変更には必ずテーブル駆動テストを足す。") || !strings.Contains(doc.Text, "出典：[CONTRIBUTING.md の「テスト方針」]") {
			t.Errorf("doc block = %+v", doc)
		}
	})
	t.Run("見出しの一部に test を含むだけの節は方針として拾わない", func(t *testing.T) {
		for _, h := range []string{"encoding/csv（test-design 5.1、5.2）", "go test の実行", "テスト設計"} {
			if policyHeading.MatchString(h) {
				t.Errorf("%q must not be a test policy heading", h)
			}
		}
		for _, h := range []string{"テスト方針", "Testing", "Test strategy", "カバレッジ", "Tests"} {
			if !policyHeading.MatchString(h) {
				t.Errorf("%q must be a test policy heading", h)
			}
		}
	})
	t.Run("テスト関数がなければページが作られない", func(t *testing.T) {
		if Page(PageInput{Graph: graph.New(), Links: nopLinks{}}) != nil {
			t.Error("page is built")
		}
	})
}

// TestFakeItem_PackageName は、代替実装が実装するインターフェースの名前に、設計書のほかのページと同じ規則でパッケージ名を付けることを確かめる。
func TestFakeItem_PackageName(t *testing.T) {
	for p, want := range map[string]string{"example.com/shop/v3": "`shop.Store`", "example.com/shop/v3/api/v2": "`v2.Store`"} {
		g := graph.New()
		g.AddNode(graph.Node{ID: p, Kind: graph.KindPackage, Data: &graph.PackageData{ImportPath: p, Module: "example.com/shop/v3"}})
		g.AddNode(graph.Node{ID: p + "#Store", Kind: graph.KindInterface, Name: "Store", Data: &graph.DeclData{Package: p}})
		fake := graph.Node{ID: p + "#fakeStore", Kind: graph.KindType, Name: "fakeStore", Location: graph.Location{File: "store_test.go", StartLine: 5}, Data: &graph.DeclData{Package: p, TestDouble: true}}
		g.AddNode(fake)
		g.AddEdge(graph.Edge{From: fake.ID, To: p + "#Store", Kind: graph.EdgeImplements})
		if got := fakeItem(g, nopLinks{}, "x.md", fake).Text; !strings.Contains(got, want) {
			t.Errorf("%s: %q does not contain %s", p, got, want)
		}
	}
}
