package registry

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/workspace"
)

func write(t *testing.T, body string) string {
	t.Helper()
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, ".repowiki"), 0o755)
	os.WriteFile(filepath.Join(root, ".repowiki", "components.yaml"), []byte(body), 0o644)
	return root
}

const components = workspace.Components

func TestLoadSave_RoundTrip(t *testing.T) {
	root := write(t, "components:\n  - slug: storage\n    title: 保存\n    members: [m/store]\nexcluded: [m/tools]\n")
	r, err := Load(root, components, "components", graph.KindPackage)
	if err != nil || !r.Exists || r.Units[0].Title != "保存" || r.Excluded[0] != "m/tools" {
		t.Fatalf("r = %+v, err = %v", r, err)
	}
	r.Units[0].Title = "ストレージ"
	if err := r.Save(root, components, "# header\n"); err != nil {
		t.Fatal(err)
	}
	r2, _ := Load(root, components, "components")
	if r2.Units[0].Title != "ストレージ" || r2.Units[0].Slug != "storage" {
		t.Errorf("r2 = %+v", r2)
	}
	data, _ := os.ReadFile(filepath.Join(root, ".repowiki", "components.yaml"))
	if !strings.HasPrefix(string(data), "# header\ncomponents:\n") {
		t.Errorf("file = %s", data)
	}
}

func TestLoad_Reserved(t *testing.T) {
	for _, slug := range []string{"index", "unsorted", "Bad Slug", "日本語"} {
		root := write(t, "components:\n  - slug: "+slug+"\n    title: x\n    members: []\n")
		if _, err := Load(root, components, "components"); err == nil || !strings.Contains(err.Error(), "components.yaml") {
			t.Errorf("%s: err = %v", slug, err)
		}
	}
}

func TestMissing_NotRemoved(t *testing.T) {
	root := write(t, "components:\n  - slug: core\n    title: Core\n    members: [m/old, m/core]\n")
	r, _ := Load(root, components, "components", graph.KindPackage)
	g := graph.New()
	g.AddNode(graph.Node{ID: "m/core", Kind: graph.KindPackage})
	g.AddNode(graph.Node{ID: "m/core#F", Kind: graph.KindFunction})
	if got := r.Missing(g); !slices.Equal(got, []string{"m/old"}) {
		t.Errorf("missing = %v", got)
	}
	r.Save(root, components, "")
	r2, _ := Load(root, components, "components")
	if !slices.Contains(r2.Units[0].Members, "m/old") {
		t.Error("missing IDs must stay in the file")
	}
	r2.Units[0].Members = append(r2.Units[0].Members, "m/core#F")
	r2.Kinds = []graph.NodeKind{graph.KindPackage}
	if got := r2.WrongKind(g); !slices.Equal(got, []string{"m/core#F"}) {
		t.Errorf("wrong kind = %v", got)
	}
}

func TestAssign_KeepsExisting(t *testing.T) {
	r := &Registry{Key: "components", Units: []Unit{{Slug: "core", Title: "Core", Members: []string{"m/core"}}}}
	if got := r.Unassigned([]string{"m/core", "m/new", "m/cli"}); !slices.Equal(got, []string{"m/new", "m/cli"}) {
		t.Errorf("unassigned = %v", got)
	}
	err := r.Assign([]Unit{{Slug: "core", Title: "Renamed", Members: []string{"m/new", "m/core"}}, {Slug: "cli", Title: "CLI", Members: []string{"m/cli"}}})
	if err != nil {
		t.Fatal(err)
	}
	if r.Units[0].Title != "Core" || !slices.Equal(r.Units[0].Members, []string{"m/core", "m/new"}) || r.UnitOf("m/cli") != "cli" {
		t.Errorf("units = %+v", r.Units)
	}
	if err := r.Assign([]Unit{{Slug: "index"}}); err == nil {
		t.Error("reserved slug must be rejected")
	}
}

func expandGraph() *graph.Graph {
	g := graph.New()
	g.AddNode(graph.Node{ID: "m/export", Kind: graph.KindPackage})
	g.AddNode(graph.Node{ID: "export/a.go", Kind: graph.KindFile})
	g.AddEdge(graph.Edge{From: "m/export", To: "export/a.go", Kind: graph.EdgeContains})
	for _, id := range []string{"m/export#Export", "m/export#Exporter", "m/export#helper"} {
		g.AddNode(graph.Node{ID: id, Kind: graph.KindFunction})
		g.AddEdge(graph.Edge{From: "export/a.go", To: id, Kind: graph.EdgeContains})
	}
	return g
}

func TestExpandPackages(t *testing.T) {
	g := expandGraph()
	public := func(n graph.Node) bool { return !strings.HasSuffix(n.ID, "helper") }
	t.Run("パッケージの ID を公開された宣言に展開する", func(t *testing.T) {
		got := ExpandPackages(g, []string{"m/export", "cli:x"}, public)
		want := []string{"m/export#Export", "m/export#Exporter", "cli:x"}
		if !slices.Equal(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})
	t.Run("パッケージの ID と個別の ID の両方で書いても一度だけ数える", func(t *testing.T) {
		got := ExpandPackages(g, []string{"m/export#Export", "m/export"}, public)
		want := []string{"m/export#Export", "m/export#Exporter"}
		if !slices.Equal(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})
}
