package render

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/i18n"
)

func fileGraph(files map[string]int) *graph.Graph {
	g := graph.New()
	for id, lines := range files {
		g.AddNode(graph.Node{ID: id, Kind: graph.KindFile, Name: filepath.Base(id), Location: graph.Location{File: id, EndLine: lines}, Data: &graph.FileData{Path: id}})
	}
	return g
}

func TestDecideFilePages(t *testing.T) {
	g := fileGraph(map[string]int{"p/server.go": 500, "p/util.go": 50})
	got := DecideFilePages(g, nil, 400, 20)
	if !slices.Equal(got, []string{"p/server.go"}) {
		t.Errorf("pages = %v", got)
	}

	// 閾値を下回っても、記録にあれば独立したページのまま
	repo := t.TempDir()
	if err := SaveFilePages(repo, got, i18n.Ja); err != nil {
		t.Fatal(err)
	}
	rec, _ := LoadFilePages(repo)
	g = fileGraph(map[string]int{"p/server.go": 300, "p/util.go": 50})
	if got := DecideFilePages(g, rec, 400, 20); !slices.Equal(got, []string{"p/server.go"}) {
		t.Errorf("shrunk file must stay a page: %v", got)
	}

	// ファイルが消えたら記録から外れる
	g = fileGraph(map[string]int{"p/util.go": 50})
	got = DecideFilePages(g, rec, 400, 20)
	if len(got) != 0 {
		t.Errorf("deleted file must leave the record: %v", got)
	}
	SaveFilePages(repo, got, i18n.Ja)
	if rec, _ := LoadFilePages(repo); len(rec) != 0 {
		t.Errorf("record = %v", rec)
	}
	if _, err := os.Stat(filepath.Join(repo, ".repowiki", "pages.yaml")); err != nil {
		t.Error(err)
	}
}

func TestDecideFilePages_Decls(t *testing.T) {
	g := fileGraph(map[string]int{"p/many.go": 100, "p/gen.go": 900})
	for i := range 21 {
		id := "p#F" + string(rune('a'+i))
		g.AddNode(graph.Node{ID: id, Kind: graph.KindFunction})
		g.AddEdge(graph.Edge{From: "p/many.go", To: id, Kind: graph.EdgeContains})
	}
	n, _ := g.Node("p/gen.go")
	n.Data.(*graph.FileData).Generated = true
	if got := DecideFilePages(g, nil, 400, 20); !slices.Equal(got, []string{"p/many.go"}) {
		t.Errorf("pages = %v", got)
	}
}

func TestSplitDatabases_KeepsFiles(t *testing.T) {
	repo := t.TempDir()
	if err := SaveFilePages(repo, []string{"p/big.go"}, i18n.Ja); err != nil {
		t.Fatal(err)
	}
	if err := SaveSplitDatabases(repo, []string{"db/migrations"}, i18n.Ja); err != nil {
		t.Fatal(err)
	}
	files, _ := LoadFilePages(repo)
	dbs, _ := LoadSplitDatabases(repo)
	if !slices.Equal(files, []string{"p/big.go"}) || !slices.Equal(dbs, []string{"db/migrations"}) {
		t.Errorf("files = %v, split = %v", files, dbs)
	}
	// ファイルの記録を書き直しても、分けたデータベースの記録は残る
	SaveFilePages(repo, nil, i18n.Ja)
	if dbs, _ := LoadSplitDatabases(repo); !slices.Equal(dbs, []string{"db/migrations"}) {
		t.Errorf("split = %v", dbs)
	}
}
