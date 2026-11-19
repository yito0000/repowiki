package ci

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/yito0000/repowiki/internal/graph"
)

func readMakefile(t *testing.T) *makefile {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "make", "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	return parseMakefile("Makefile", data)
}

func makeData(t *testing.T, mf *makefile, target string) *graph.MakeTargetData {
	t.Helper()
	for _, n := range mf.targets {
		if n.Name == target {
			d, _ := graph.Data[*graph.MakeTargetData](n)
			return d
		}
	}
	t.Fatalf("no target %q", target)
	return nil
}

func TestParseMakefile_Targets(t *testing.T) {
	mf := readMakefile(t)
	var names []string
	for _, n := range mf.targets {
		names = append(names, n.Name)
	}
	// .PHONY、変数で組み立てた名前、パターンの規則はターゲットにならない
	if want := []string{"all", "build", "generate", "test", "dist", "bin"}; !reflect.DeepEqual(names, want) {
		t.Errorf("targets = %v, want %v", names, want)
	}
	if d := makeData(t, mf, "all"); !d.Default || !d.Phony {
		t.Errorf("all = %+v", d)
	}
	if d := makeData(t, mf, "build"); !reflect.DeepEqual(d.Recipe, []string{"go build $(GOFLAGS) -o bin/$(BINARY) ./cmd/repowiki"}) || d.Default {
		t.Errorf("build = %+v", d)
	}
	if d := makeData(t, mf, "test"); !reflect.DeepEqual(d.Recipe, []string{"go test ./..."}) {
		t.Errorf("inline recipe = %+v", d)
	}
	if d := makeData(t, mf, "dist"); len(d.Recipe) != 1 || d.Recipe[0] != "tar czf dist.tgz \\\n  bin/" || !reflect.DeepEqual(d.Prerequisites, []string{"build", "bin"}) {
		t.Errorf("dist = %q %q", d.Recipe, d.Prerequisites)
	}
}

func TestParseMakefile_Edges(t *testing.T) {
	mf := readMakefile(t)
	has := func(from, to string) bool {
		for _, e := range mf.edges {
			if e.From == graph.MakeTargetID("Makefile", from) && e.To == graph.MakeTargetID("Makefile", to) && e.Kind == graph.EdgeNeeds {
				return true
			}
		}
		return false
	}
	if !has("build", "generate") {
		t.Error("build must depend on generate")
	}
	if !has("all", "build") || !has("all", "test") || !has("dist", "bin") {
		t.Errorf("edges = %+v", mf.edges)
	}
	for _, e := range mf.edges {
		if e.To == graph.MakeTargetID("Makefile", ".PHONY") || e.From == graph.MakeTargetID("Makefile", "$(BINARY)-linux") {
			t.Errorf("unexpected edge %+v", e)
		}
	}
}
