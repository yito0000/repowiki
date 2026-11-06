package designdoc

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/llm"
	"github.com/yito0000/repowiki/internal/registry"
	"github.com/yito0000/repowiki/internal/render/block"
)

var update = flag.Bool("update", false, "update golden files")

func pkgGraph(dirs ...string) *graph.Graph {
	g := graph.New()
	for _, d := range dirs {
		id := "m/" + d
		g.AddNode(graph.Node{ID: id, Kind: graph.KindPackage, Name: filepath.Base(d), Data: &graph.PackageData{ImportPath: id, Module: "m", Dir: d}})
	}
	return g
}

func input(g *graph.Graph) ArchitectureInput {
	return ArchitectureInput{
		Graph: g, Links: nopLinks{},
		PackagePage: func(n graph.Node) string { return "modules/" + n.ID + "/index.md" },
		LLMBlock: func(from string, b llm.Block) block.Block {
			return block.Block{Kind: block.Paragraph, Text: b.Text, Basis: block.Judgment, Evidence: b.Evidence}
		},
	}
}

func diagrams(p *Page) []string {
	var out []string
	for _, b := range p.Blocks {
		if b.Kind == block.Code && b.Lang == "mermaid" {
			out = append(out, b.Text)
		}
	}
	return out
}

func TestFoldByDirectory_Limit(t *testing.T) {
	var dirs []string
	for i := range 80 {
		dirs = append(dirs, fmt.Sprintf("internal/area%d/pkg%d", i%10, i))
	}
	g := pkgGraph(dirs...)
	units := FoldByDirectory(archPackages(g), 30)
	if len(units) != 10 || units[0].label != "internal/area0/…" || len(units[0].members) != 8 {
		t.Errorf("units = %d, first = %+v", len(units), units[0])
	}
	p := Architecture(input(g))
	ds := diagrams(p)
	if len(ds) != 1 || strings.Count(ds[0], `["`) != 10 {
		t.Errorf("diagram:\n%s", ds)
	}
}

func TestArchitecture_ComponentDiagram(t *testing.T) {
	var dirs []string
	for i := range 80 {
		dirs = append(dirs, fmt.Sprintf("p%d", i))
	}
	g := pkgGraph(dirs...)
	reg := &registry.Registry{Key: "components"}
	for c := range 8 {
		u := registry.Unit{Slug: fmt.Sprintf("c%d", c), Title: fmt.Sprintf("C%d", c)}
		for i := c * 10; i < c*10+10; i++ {
			u.Members = append(u.Members, fmt.Sprintf("m/p%d", i))
		}
		reg.Units = append(reg.Units, u)
	}
	g.AddEdge(graph.Edge{From: "m/p0", To: "m/p15", Kind: graph.EdgeImports})
	in := input(g)
	in.Components = reg
	ds := diagrams(Architecture(in))
	if len(ds) != 1 || strings.Count(ds[0], `["`) != 8 || strings.Count(ds[0], "-->") != 1 {
		t.Errorf("diagrams:\n%s", ds)
	}
}

func TestArchitecture_Golden(t *testing.T) {
	g := pkgGraph("cmd/app", "internal/store", "internal/core", "internal/new")
	g.AddEdge(graph.Edge{From: "m/cmd/app", To: "m/internal/core", Kind: graph.EdgeImports})
	g.AddEdge(graph.Edge{From: "m/internal/core", To: "m/internal/store", Kind: graph.EdgeImports})
	reg := &registry.Registry{Key: "components", Units: []registry.Unit{
		{Slug: "cli", Title: "CLI", Members: []string{"m/cmd/app"}},
		{Slug: "storage", Title: "保存", Members: []string{"m/internal/store"}},
		{Slug: "domain", Title: "ドメイン", Members: []string{"m/internal/core"}},
	}}
	in := input(g)
	in.Components = reg
	in.Descriptions = map[string][]llm.Block{"storage": {{Kind: llm.Paragraph, Section: "role", Text: "Stores data.", Basis: llm.Judgment, Evidence: []string{"m/internal/store"}}}}
	p := Architecture(in)
	got := block.Write(p.Blocks)
	golden := filepath.Join("testdata", "architecture.md")
	if *update {
		os.MkdirAll("testdata", 0o755)
		os.WriteFile(golden, []byte(got), 0o644)
	}
	want, _ := os.ReadFile(golden)
	if got != strings.ReplaceAll(string(want), "\r\n", "\n") {
		t.Errorf("differs from golden (run go test -update):\n%s", got)
	}
	// cli は storage を import していないので、cli から storage への矢印はない
	d := diagrams(p)[0]
	if !strings.Contains(got, "### 未分類") || strings.Count(d, "-->") != 2 {
		t.Errorf("diagram:\n%s", d)
	}
}
