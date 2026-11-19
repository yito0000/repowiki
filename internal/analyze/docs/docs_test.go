package docs

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/graph"
)

func analyze(t *testing.T) *graph.Graph {
	t.Helper()
	g := graph.New()
	repo := filepath.Join("testdata", "repo")
	if err := Analyze(repo, filepath.Join(repo, "out"), g); err != nil {
		t.Fatal(err)
	}
	return g
}

func TestAnalyze_IDs(t *testing.T) {
	g := analyze(t)
	var ids []string
	for _, n := range g.NodesOfKind(graph.KindDocSection) {
		ids = append(ids, n.ID)
	}
	want := []string{
		".github/CONTRIBUTING.md#貢献の手引き",
		"README.md#sample",
		"README.md#sample/使い方",
		"README.md#sample/注意点",
		"README.md#sample/注意点/例",
		"docs/testing.md#テスト方針",
		"docs/testing.md#テスト方針/例",
		"docs/testing.md#テスト方針/例~2",
		"docs/testing.md#テスト方針/境界値",
		"docs/testing.md#付録",
	}
	if !reflect.DeepEqual(ids, want) {
		t.Errorf("ids:\n%s\nwant:\n%s", strings.Join(ids, "\n"), strings.Join(want, "\n"))
	}
	n, _ := g.Node("docs/testing.md#テスト方針/例~2")
	if d, _ := graph.Data[*graph.DocSectionData](n); d.Body != "二つめの例。" || d.Level != 2 || n.Location.StartLine != 21 {
		t.Errorf("second 例 = %+v %+v", d, n.Location)
	}
}

func TestParse_ChildDoesNotChangeParent(t *testing.T) {
	src := "# テスト方針\n\n方針の本文。\n\n## 境界値\n\n上限を確かめる。\n"
	changed := strings.Replace(src, "上限を確かめる。", "下限も確かめる。", 1)
	a, b := Parse("docs/testing.md", []byte(src)), Parse("docs/testing.md", []byte(changed))
	if graph.ContentHash(a[0]) != graph.ContentHash(b[0]) {
		t.Error("changing the child section must not change the parent's hash")
	}
	if graph.ContentHash(a[1]) == graph.ContentHash(b[1]) {
		t.Error("changing the child section must change its own hash")
	}
}

func TestAnalyze_CodeBlocks(t *testing.T) {
	g := analyze(t)
	n, _ := g.Node("README.md#sample/使い方")
	d, _ := graph.Data[*graph.DocSectionData](n)
	want := []graph.CodeBlock{{Lang: "bash", Text: "sample run --out wiki"}, {Text: "plain block"}}
	if !reflect.DeepEqual(d.CodeBlocks, want) {
		t.Errorf("code blocks = %+v", d.CodeBlocks)
	}
	n, _ = g.Node("docs/testing.md#テスト方針/境界値")
	if d, _ := graph.Data[*graph.DocSectionData](n); len(d.CodeBlocks) != 1 || d.CodeBlocks[0].Lang != "go" {
		t.Errorf("a heading inside a code block must stay in the block: %+v", d)
	}
}

func TestAnalyze_Excluded(t *testing.T) {
	g := analyze(t)
	for _, n := range g.Nodes() {
		for _, dir := range []string{"vendor/", "testdata/", "node_modules/", "wiki/", "out/"} {
			if strings.HasPrefix(n.Location.File, dir) {
				t.Errorf("%s must not be read", n.ID)
			}
		}
	}
	if _, err := os.Stat(filepath.Join("testdata", "repo", "vendor", "github.com", "x", "y", "README.md")); err != nil {
		t.Fatal("fixture missing")
	}
}
