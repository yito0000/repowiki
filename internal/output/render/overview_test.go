package render

import (
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/generate/block"
	"github.com/yito0000/repowiki/internal/generate/reference"
	"github.com/yito0000/repowiki/internal/graph"
)

// moduleGraph はモジュールだけのグラフを作る。mods はモジュールパスからディレクトリへの対応。
func moduleGraph(t *testing.T, mods ...*graph.ModuleData) *graph.Graph {
	t.Helper()
	g := graph.New()
	for _, md := range mods {
		if err := g.AddNode(graph.Node{ID: graph.ModuleID(md.Path), Kind: graph.KindModule, Name: md.Path,
			Location: graph.Location{File: strings.TrimPrefix(md.Dir+"/go.mod", "./"), StartLine: 1}, Data: md}); err != nil {
			t.Fatal(err)
		}
	}
	return g
}

func overviewText(t *testing.T, s *Site, pages []PageInfo) string {
	t.Helper()
	if s.RepoRoot == "" {
		s.RepoRoot, s.OutDir = "/repo", "/repo/wiki"
	}
	l := linker{repoRoot: s.RepoRoot, outDir: s.OutDir}
	p := s.overviewPage(l, pages)
	blocks := s.finalize(p.blocks)
	block.AssignSections(blocks)
	return block.Write(blocks)
}

func TestOverview_NoDatabaseLink(t *testing.T) {
	g := moduleGraph(t, &graph.ModuleData{Path: "example.com/r", Dir: "."})
	files, err := (&Site{Facts: Facts{Graph: g, RepoRoot: "/repo"}, Options: Options{OutDir: "/repo/wiki"}}).Build()
	if err != nil {
		t.Fatal(err)
	}
	idx := string(files[IndexPagePath])
	if idx == "" {
		t.Fatal("index.md must be written")
	}
	if strings.Contains(idx, "design/database.md") || strings.Contains(idx, "DB 設計") {
		t.Errorf("a repository without tables must not link the database design:\n%s", idx)
	}
}

func TestOverview_SingleModuleHasNoDiagram(t *testing.T) {
	g := moduleGraph(t, &graph.ModuleData{Path: "example.com/r", Dir: "."})
	got := overviewText(t, &Site{Facts: Facts{Graph: g}}, nil)
	if strings.Contains(got, "```mermaid") || strings.Contains(got, "モジュール間の依存") {
		t.Errorf("one module must not have a dependency diagram:\n%s", got)
	}
}

func TestOverview_ReplaceArrow(t *testing.T) {
	g := moduleGraph(t,
		&graph.ModuleData{Path: "example.com/r", Dir: "."},
		&graph.ModuleData{Path: "example.com/r/tools", Dir: "tools",
			Requires: []graph.Require{{Path: "example.com/r", Version: "v0.0.0"}},
			Replaces: []graph.Replace{{OldPath: "example.com/r", NewPath: "../"}}},
	)
	got := overviewText(t, &Site{Facts: Facts{Graph: g}}, nil)
	// 図の中の名前は ID の順に振るので、ルート（dir:.）が n0、tools が n1
	if !strings.Contains(got, "n0[\".\"]") || !strings.Contains(got, "n1[\"tools\"]") || !strings.Contains(got, "n1 --> n0") {
		t.Errorf("an arrow from tools to the root module must be drawn:\n%s", got)
	}
	if strings.Contains(got, "n0 --> n1") {
		t.Errorf("the root does not depend on tools:\n%s", got)
	}

	// require のパスがリポジトリのモジュールでなくても、replace がリポジトリ内のディレクトリを指せば矢印を描く
	g2 := moduleGraph(t,
		&graph.ModuleData{Path: "example.com/r", Dir: "."},
		&graph.ModuleData{Path: "example.com/r/tools", Dir: "tools",
			Requires: []graph.Require{{Path: "example.com/old", Version: "v0.0.0"}},
			Replaces: []graph.Replace{{OldPath: "example.com/old", NewPath: ".."}}},
	)
	if got := overviewText(t, &Site{Facts: Facts{Graph: g2}}, nil); !strings.Contains(got, "n1 --> n0") {
		t.Errorf("a replace into the repository must be drawn:\n%s", got)
	}
}

func TestOverview_SplitReference(t *testing.T) {
	g := moduleGraph(t, &graph.ModuleData{Path: "example.com/a", Dir: "a"}, &graph.ModuleData{Path: "example.com/b", Dir: "b"})
	pages := []PageInfo{
		{Path: reference.IndexPath, Title: "機能別リファレンス", Evidence: []string{"mod:example.com/a"}},
		{Path: "reference/example.com/a/index.md", Title: "機能別リファレンス：example.com/a", Evidence: []string{"mod:example.com/a"}},
		{Path: "reference/example.com/a/run.md", Title: "Run", Evidence: []string{"mod:example.com/a"}},
		{Path: "reference/example.com/b/index.md", Title: "機能別リファレンス：example.com/b", Evidence: []string{"mod:example.com/b"}},
	}
	got := overviewText(t, &Site{Facts: Facts{Graph: g}, Options: Options{ReferenceSplit: reference.Split{ByModule: true}}}, pages)
	for _, want := range []string{
		"[example.com/a のリファレンス](reference/example.com/a/index.md)",
		"[example.com/b のリファレンス](reference/example.com/b/index.md)",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "run.md") {
		t.Errorf("feature pages are reached from the reference, not from the overview:\n%s", got)
	}
}

func TestOverview_UndeterminedSplit(t *testing.T) {
	g := moduleGraph(t, &graph.ModuleData{Path: "example.com/a", Dir: "a"}, &graph.ModuleData{Path: "example.com/b", Dir: "b"})
	got := overviewText(t, &Site{Facts: Facts{Graph: g}, Options: Options{ReferenceSplit: reference.Split{Undetermined: true}}}, nil)
	if !strings.Contains(got, "git のタグがないため") || !strings.Contains(got, "git fetch --tags") {
		t.Errorf("the overview must say that the split could not be decided without tags:\n%s", got)
	}
}

func TestOverview_TableOfContentsOrder(t *testing.T) {
	g := moduleGraph(t, &graph.ModuleData{Path: "example.com/r", Dir: "."})
	ev := []string{"mod:example.com/r"}
	pages := []PageInfo{
		{Path: "design/architecture.md", Title: "アーキテクチャ設計", Evidence: ev},
		{Path: "design/database.md", Title: "DB 設計", Evidence: ev},
		{Path: "design/database/users.md", Title: "users", Evidence: ev},
		{Path: reference.IndexPath, Title: "機能別リファレンス", Evidence: ev},
	}
	got := overviewText(t, &Site{Facts: Facts{Graph: g}}, pages)
	ref := strings.Index(got, "](reference/index.md)")
	arch := strings.Index(got, "](design/architecture.md)")
	db := strings.Index(got, "](design/database.md)")
	mod := strings.Index(got, "](modules/example.com/r/index.md)")
	if ref < 0 || arch < 0 || db < 0 || mod < 0 || !(ref < arch && arch < db && db < mod) {
		t.Errorf("the table of contents must list the reference, the design documents, and the modules in this order:\n%s", got)
	}
	if strings.Contains(got, "design/database/users.md") {
		t.Errorf("table pages must not be in the table of contents:\n%s", got)
	}
}
