package reference

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/generate/block"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/graph/registry"
	"github.com/yito0000/repowiki/internal/platform/i18n"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

type testLinks struct{}

func (testLinks) Page(from, to string) string               { return to }
func (testLinks) Source(from, file string, line int) string { return "src/" + file }
func (testLinks) Lang() i18n.Lang                           { return i18n.Ja }

func llmBlock(from string, b llm.Block) block.Block {
	return block.Block{Kind: block.Paragraph, Text: b.Text, Basis: block.Judgment, Evidence: b.Evidence}
}

const portKey = "config:example.com/mod/internal/config#Config server.port"

func pageGraph(t *testing.T) (*graph.Graph, string) {
	g := graph.New()
	g.AddNode(graph.Node{ID: graph.ModuleID("example.com/mod"), Kind: graph.KindModule, Data: &graph.ModuleData{Path: "example.com/mod", Dir: "."}})
	g.AddNode(graph.Node{ID: "example.com/mod/export", Kind: graph.KindPackage, Data: &graph.PackageData{ImportPath: "example.com/mod/export", Name: "export", Module: "example.com/mod", Dir: "export"}})
	g.AddNode(graph.Node{ID: "export/export.go", Kind: graph.KindFile, Data: &graph.FileData{Path: "export/export.go"}})
	g.AddEdge(graph.Edge{From: "example.com/mod/export", To: "export/export.go", Kind: graph.EdgeContains})
	addDecl(g, graph.KindFunction, "example.com/mod/export", "export/export.go", "Export", true)
	addDecl(g, graph.KindType, "example.com/mod/export", "export/export.go", "Exporter", true)
	g.AddNode(graph.Node{ID: "export/export_test.go", Kind: graph.KindFile, Data: &graph.FileData{Path: "export/export_test.go", Test: true}})
	ex := addDecl(g, graph.KindFunction, "example.com/mod/export", "export/export_test.go", "ExampleExport", true)
	n, _ := g.Node(ex)
	n.Data.(*graph.DeclData).Source = "func ExampleExport() {\n\texport.Export()\n}"
	g.AddNode(graph.Node{ID: portKey, Kind: graph.KindConfigKey,
		Data: &graph.ConfigKeyData{Source: graph.ConfigStruct, Key: "server.port", Type: "int", Default: "8080"}})
	g.AddNode(graph.Node{ID: "README.md#使い方", Kind: graph.KindDocSection,
		Data: &graph.DocSectionData{File: "README.md", Headings: []string{"使い方"}, CodeBlocks: []graph.CodeBlock{{Lang: "go", Text: "export.Export()\n"}}}})
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "export", "testdata"), 0o755)
	os.WriteFile(filepath.Join(root, "export", "testdata", "config.yaml"), []byte("format: csv\n"), 0o644)
	return g, root
}

func write(p Page) string { return block.Write(p.Blocks) }

func find(pages []Page, path string) (Page, bool) {
	for _, p := range pages {
		if p.Path == path {
			return p, true
		}
	}
	return Page{}, false
}

func TestFeaturePage(t *testing.T) {
	g, root := pageGraph(t)
	reg := &registry.Registry{Units: []registry.Unit{
		{Slug: "export", Title: "書き出し", Members: []string{"example.com/mod/export#Export", "example.com/mod/export#Exporter"}},
		{Slug: "server", Title: "サーバの設定", Members: []string{portKey}},
	}}
	in := Input{Graph: g, RepoRoot: root, Links: testLinks{}, Features: reg, LLMBlock: llmBlock,
		Descriptions: map[string][]llm.Block{
			"server": {{Section: "config", Target: portKey, Text: "待ち受けるポート", Evidence: []string{portKey}}},
		},
		PackagePage: func(n graph.Node) string { return "modules/" + n.ID + "/index.md" }}
	pages := Pages(in)
	exp, _ := find(pages, "reference/export.md")
	srv, _ := find(pages, "reference/server.md")
	t.Run("設定のキーが一つも属さない機能では設定項目の節が現れない", func(t *testing.T) {
		if strings.Contains(write(exp), "設定項目") {
			t.Error(write(exp))
		}
	})
	t.Run("struct タグの設定の行でキー、型、既定値が事実になり、意味の列が判断になる", func(t *testing.T) {
		var row *block.Block
		for i, b := range srv.Blocks {
			if b.Kind == block.Row && !b.Header {
				row = &srv.Blocks[i]
			}
		}
		if row == nil || row.Cells[0] != "`server.port`" || row.Cells[1] != "int" || row.Cells[2] != "`8080`" || row.Cells[3] != "待ち受けるポート" || row.Basis != block.Judgment {
			t.Errorf("row = %+v", row)
		}
		if !strings.Contains(write(srv), "意味（LLM の判断）") {
			t.Error(write(srv))
		}
	})
	t.Run("Example 関数があると例の節の先頭にそのソースとリンクが載る", func(t *testing.T) {
		md := write(exp)
		i := strings.Index(md, "## 例")
		if i < 0 || !strings.Contains(md[i:], "`ExampleExport`（[export_test.go](src/export/export_test.go)）\n\n```go\nfunc ExampleExport()") {
			t.Error(md)
		}
	})
	t.Run("testdata の設定ファイルと文書のコードブロックが Example 関数の後に載る", func(t *testing.T) {
		md := write(exp)
		a, b, c := strings.Index(md, "ExampleExport"), strings.Index(md, "format: csv"), strings.Index(md, "「使い方」")
		if a < 0 || b < a || c < b {
			t.Errorf("order %d %d %d\n%s", a, b, c, md)
		}
	})
	t.Run("公開された型はフィールドやメソッドの一覧を載せずリンクだけを置く", func(t *testing.T) {
		if !strings.Contains(write(exp), "[`Exporter`](modules/example.com/mod/export/index.md)") {
			t.Error(write(exp))
		}
	})
	t.Run("--frozen で一覧にないノードは reference/unsorted.md に載る", func(t *testing.T) {
		in2 := in
		in2.Unsorted = []string{"example.com/mod/export#Exporter"}
		p, ok := find(Pages(in2), UnsortedPath)
		if !ok || !strings.Contains(write(p), "example.com/mod/export#Exporter") {
			t.Errorf("unsorted = %+v", p)
		}
	})
}

func TestModuleReferences(t *testing.T) {
	g := modGraph(map[string]string{"example.com/mod": "."}, map[string]string{"v1.4.0": "a", "sub/v0.3.0": "b"})
	g.AddNode(graph.Node{ID: graph.ModuleID("example.com/mod/sub"), Kind: graph.KindModule,
		Data: &graph.ModuleData{Path: "example.com/mod/sub", Dir: "sub", Requires: []graph.Require{{Path: "example.com/mod", Version: "v1.4.0"}}}})
	g.AddNode(graph.Node{ID: "cli:tool", Kind: graph.KindCommand, Location: graph.Location{File: "cmd/tool/main.go"}, Data: &graph.CommandData{Path: "tool"}})
	g.AddNode(graph.Node{ID: "cli:subtool", Kind: graph.KindCommand, Location: graph.Location{File: "sub/cmd/main.go"}, Data: &graph.CommandData{Path: "subtool"}})
	reg := &registry.Registry{Units: []registry.Unit{
		{Slug: "tool", Title: "ツール", Members: []string{"cli:tool"}},
		{Slug: "subtool", Title: "サブツール", Members: []string{"cli:subtool"}},
	}}
	t.Run("sub がルートを require していると sub のリファレンスに連携の節とルートへのリンクがある", func(t *testing.T) {
		pages := Pages(Input{Graph: g, Links: testLinks{}, Features: reg, Split: DecideSplit(g, false)})
		p, ok := find(pages, "reference/example.com/mod/sub/index.md")
		if !ok || !strings.Contains(write(p), "## 連携") || !strings.Contains(write(p), "(reference/example.com/mod/index.md)") {
			t.Errorf("page = %s", write(p))
		}
		if _, ok := find(pages, "reference/example.com/mod/sub/subtool.md"); !ok {
			t.Error("subtool page is not under the sub module")
		}
	})
	t.Run("前回分けたリファレンスは条件を満たさなくなっても分けたまま出る", func(t *testing.T) {
		g2 := modGraph(map[string]string{"example.com/mod": ".", "example.com/mod/sub": "sub"}, nil)
		g2.AddNode(graph.Node{ID: "cli:tool", Kind: graph.KindCommand, Data: &graph.CommandData{Path: "tool"}})
		pages := Pages(Input{Graph: g2, Links: testLinks{}, Features: &registry.Registry{Units: reg.Units[:1]}, Split: DecideSplit(g2, true)})
		if _, ok := find(pages, "reference/example.com/mod/tool.md"); !ok {
			t.Errorf("pages = %v", pages)
		}
	})
}
