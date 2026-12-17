package summarize

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	sqlanalyze "github.com/yito0000/repowiki/internal/analyze/sql"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/cache"
)

func schemaGraph(t *testing.T, repo string) (*graph.Graph, []string) {
	t.Helper()
	g := graph.New()
	res, err := sqlanalyze.Analyze(sqlanalyze.Options{RepoRoot: repo}, g)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, s := range res.Sources {
		ids = append(ids, s.ID)
	}
	return g, ids
}

func TestDescribeTables(t *testing.T) {
	repo := t.TempDir()
	mig := filepath.Join(repo, "db", "migrations", "000001_init.up.sql")
	writeFile(t, mig, "CREATE TABLE orders (id int PRIMARY KEY, status text);\nCOMMENT ON COLUMN orders.status IS '注文の状態';\n")
	writeFile(t, filepath.Join(repo, "other", "migrations", "000001_init.up.sql"), "CREATE TABLE logs (id int PRIMARY KEY);\n")
	fake := &recorder{}
	opts := Options{Client: fake, Store: &cache.Store{Root: filepath.Join(repo, ".repowiki")}, Models: Models{Page: "opus"}, Language: "ja"}

	g, sources := schemaGraph(t, repo)
	res := DescribeTables(context.Background(), opts, g, sources)
	if res.Calls != 2 || len(res.Failed) != 0 {
		t.Fatalf("result = %+v", res)
	}
	orders := "db:db/migrations#public.orders"
	for _, req := range fake.calls {
		if slices.Contains(req.Targets, orders) {
			checkPromptGolden(t, "database", req.Prompt)
		}
		if slices.Contains(req.Targets, orders+".status") || strings.Contains(req.Prompt, "注文の状態") {
			t.Errorf("a commented column must not be passed to the LLM:\n%s", req.Prompt)
		}
	}
	var targets []string
	for _, b := range res.Tables[orders] {
		targets = append(targets, b.Target)
	}
	if !slices.Equal(targets, []string{orders, orders + ".id"}) {
		t.Errorf("orders blocks = %v", targets)
	}

	// 列を一つ足すと、そのデータベースの説明だけを作り直す
	writeFile(t, mig, "CREATE TABLE orders (id int PRIMARY KEY, status text, total int);\nCOMMENT ON COLUMN orders.status IS '注文の状態';\n")
	fake.calls = nil
	g, sources = schemaGraph(t, repo)
	res = DescribeTables(context.Background(), opts, g, sources)
	if res.Calls != 1 || len(fake.calls) != 1 || !slices.Contains(fake.calls[0].Targets, orders+".total") {
		t.Errorf("after adding a column: calls = %d, requests = %+v", res.Calls, fake.calls)
	}
	if len(res.Tables["db:other/migrations#public.logs"]) == 0 {
		t.Error("the other database must be read from the cache")
	}
}
