package pipeline

import (
	"slices"
	"testing"

	"github.com/yito0000/repowiki/internal/generate/reference"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/graph/registry"
)

func TestReferenceMoves(t *testing.T) {
	g := graph.New()
	g.AddNode(graph.Node{ID: graph.ModuleID("example.com/mod"), Kind: graph.KindModule, Data: &graph.ModuleData{Path: "example.com/mod", Dir: "."}})
	g.AddNode(graph.Node{ID: graph.ModuleID("example.com/mod/sub"), Kind: graph.KindModule, Data: &graph.ModuleData{Path: "example.com/mod/sub", Dir: "sub"}})
	g.AddNode(graph.Node{ID: "cli:sub", Kind: graph.KindCommand, Location: graph.Location{File: "sub/main.go"}})
	feats := &registry.Registry{Units: []registry.Unit{{Slug: "sub", Title: "Sub", Members: []string{"cli:sub"}}}}
	got := referenceMoves(g, feats, reference.Split{ByModule: true})
	if !slices.Equal(got, []string{"reference/sub.md -> reference/example.com/mod/sub/sub.md"}) {
		t.Errorf("moves = %v", got)
	}
	if got := referenceMoves(g, feats, reference.Split{}); got != nil {
		t.Errorf("not split: moves = %v", got)
	}
}

func TestGoMinorVersion(t *testing.T) {
	for in, want := range map[string]string{
		"go1.27.3":            "go1.27",
		"go1.27":              "go1.27",
		"go1.28rc1":           "go1.28",
		"go1.27.3 X:jsonv2":   "go1.27",
		"devel go1.28-abcdef": "devel go1.28-abcdef",
		"":                    "",
	} {
		if got := goMinorVersion(in); got != want {
			t.Errorf("goMinorVersion(%q) = %q, want %q", in, got, want)
		}
	}
}
