package reference

import (
	"slices"
	"testing"

	"github.com/yito0000/repowiki/internal/graph"
)

// addPkg はパッケージと一つのファイルを足し、ファイルの ID を返す。
func addPkg(g *graph.Graph, importPath, name, file string, test bool) string {
	g.AddNode(graph.Node{ID: importPath, Kind: graph.KindPackage, Data: &graph.PackageData{ImportPath: importPath, Name: name, Module: "example.com/mod"}})
	g.AddNode(graph.Node{ID: file, Kind: graph.KindFile, Data: &graph.FileData{Path: file, Test: test}})
	g.AddEdge(graph.Edge{From: importPath, To: file, Kind: graph.EdgeContains})
	return file
}

func addDecl(g *graph.Graph, kind graph.NodeKind, pkg, file, name string, exported bool) string {
	id := graph.DeclID(pkg, name)
	g.AddNode(graph.Node{ID: id, Kind: kind, Name: name, Location: graph.Location{File: file, StartLine: 1},
		Data: &graph.DeclData{Package: pkg, Exported: exported, Signature: "func " + name + "()", Source: "func " + name + "() {}"}})
	g.AddEdge(graph.Edge{From: file, To: id, Kind: graph.EdgeContains})
	return id
}

func TestTargets(t *testing.T) {
	g := graph.New()
	lib := addPkg(g, "example.com/mod/export", "export", "export/export.go", false)
	addDecl(g, graph.KindFunction, "example.com/mod/export", lib, "Export", true)
	addDecl(g, graph.KindType, "example.com/mod/export", lib, "Exporter", true)
	addDecl(g, graph.KindFunction, "example.com/mod/export", lib, "helper", false)
	core := addPkg(g, "example.com/mod/internal/core", "core", "internal/core/core.go", false)
	addDecl(g, graph.KindFunction, "example.com/mod/internal/core", core, "Run", true)
	cmd := addPkg(g, "example.com/mod/cmd/tool", "main", "cmd/tool/main.go", false)
	addDecl(g, graph.KindFunction, "example.com/mod/cmd/tool", cmd, "Main", true)
	tf := "export/export_test.go"
	g.AddNode(graph.Node{ID: tf, Kind: graph.KindFile, Data: &graph.FileData{Path: tf, Test: true}})
	addDecl(g, graph.KindFunction, "example.com/mod/export", tf, "ExampleExport", true)

	got := Targets(g)
	t.Run("入口も設定のキーも持たないライブラリでは公開された関数と型だけが対象になる", func(t *testing.T) {
		want := []string{"example.com/mod/export#Export", "example.com/mod/export#Exporter"}
		if !slices.Equal(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})
	t.Run("internal/core の公開された関数 Run は対象に含まれない", func(t *testing.T) {
		if slices.Contains(got, "example.com/mod/internal/core#Run") {
			t.Error("Run is a target")
		}
	})
	t.Run("main のパッケージの関数は対象に含まれない", func(t *testing.T) {
		if slices.Contains(got, "example.com/mod/cmd/tool#Main") {
			t.Error("Main is a target")
		}
	})
	t.Run("入口と設定のキーは対象に含まれる", func(t *testing.T) {
		g.AddNode(graph.Node{ID: "cli:tool", Kind: graph.KindCommand})
		g.AddNode(graph.Node{ID: "config:env:PORT", Kind: graph.KindConfigKey})
		got := Targets(g)
		if !slices.Contains(got, "cli:tool") || !slices.Contains(got, "config:env:PORT") {
			t.Errorf("got %v", got)
		}
	})
}
