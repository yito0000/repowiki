package designdoc

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	sqlanalyze "github.com/yito0000/repowiki/internal/analyze/sql"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/output/render/block"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

// schemaRepo は、ディレクトリからファイルの内容への対応で一時的なリポジトリを作って解析する。
func schemaRepo(t *testing.T, files map[string]string) (*graph.Graph, sqlanalyze.Result) {
	t.Helper()
	root := t.TempDir()
	for rel, content := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(content), 0o644)
	}
	g := graph.New()
	res, err := sqlanalyze.Analyze(sqlanalyze.Options{RepoRoot: root}, g)
	if err != nil {
		t.Fatal(err)
	}
	return g, res
}

// manyTables は n のテーブルを作るマイグレーション。t00 が他のすべてから参照される。
func manyTables(n int) string {
	var sb strings.Builder
	sb.WriteString("CREATE TABLE t00 (id int PRIMARY KEY);\n")
	for i := 1; i < n; i++ {
		ref := ""
		if i <= 30 {
			ref = ", parent int REFERENCES t00 (id)"
		}
		fmt.Fprintf(&sb, "CREATE TABLE t%02d (id int PRIMARY KEY%s);\n", i, ref)
	}
	return sb.String()
}

func paths(pages []*Page) []string {
	var out []string
	for _, p := range pages {
		out = append(out, p.Path)
	}
	return out
}

func TestDatabase_MySQLNames(t *testing.T) {
	page := func(split []string) []*Page {
		g := graph.New()
		res := sqlanalyze.Result{Sources: []sqlanalyze.Source{{ID: "schema.sql", Origin: graph.SchemaFile}}}
		add := func(schema, name string, cons ...graph.Constraint) {
			id := graph.TableID("schema.sql", schema, name)
			g.AddNode(graph.Node{ID: id, Kind: graph.KindTable, Name: schema + "." + name, Data: &graph.TableData{Source: "schema.sql", Origin: graph.SchemaFile, Schema: schema, Name: name, Dialect: graph.DialectMySQL, Constraints: cons}})
			cid := graph.ColumnID("schema.sql", schema, name, "id")
			g.AddNode(graph.Node{ID: cid, Kind: graph.KindColumn, Name: "id", Data: &graph.ColumnData{Table: id, Name: "id", Type: "bigint unsigned", Default: "AUTO_INCREMENT", Comment: "番号", PrimaryKey: true, NotNull: true}})
			g.AddEdge(graph.Edge{From: id, To: cid, Kind: graph.EdgeContains})
		}
		add("public", "customers")
		add("public", "orders", graph.Constraint{Kind: "foreign-key", Columns: []string{"id"}, RefTable: "public.customers", RefColumns: []string{"id"}})
		add("shop", "items")
		g.AddEdge(graph.Edge{From: graph.ColumnID("schema.sql", "public", "orders", "id"), To: graph.ColumnID("schema.sql", "public", "customers", "id"), Kind: graph.EdgeForeignKey})
		pages, _ := Database(DatabaseInput{Graph: g, Links: nopLinks{}, Sources: res.Sources, Split: split})
		return pages
	}
	pages := page(nil)
	if len(pages) != 1 {
		t.Fatalf("pages = %d", len(pages))
	}
	text := block.Write(pages[0].Blocks)
	if strings.Contains(text, "public") {
		t.Errorf("public must not appear:\n%s", text)
	}
	for _, w := range []string{"### orders", "### shop.items", "FK → `customers.id`", "→ `customers`", "`AUTO_INCREMENT`", "番号"} {
		if !strings.Contains(text, w) {
			t.Errorf("missing %q:\n%s", w, text)
		}
	}
	found := false
	for _, p := range page([]string{"schema.sql"}) {
		if p.Path == "design/database/public.orders.md" {
			found = true
			if text := block.Write(p.Blocks); !strings.HasPrefix(text, "# orders\n") {
				t.Errorf("heading:\n%s", text)
			}
		}
	}
	if !found {
		t.Error("the split page must be design/database/public.orders.md")
	}
}

func TestDatabase_NoTables(t *testing.T) {
	g, res := schemaRepo(t, map[string]string{"README.md": "x"})
	if pages, _ := Database(DatabaseInput{Graph: g, Links: nopLinks{}, Sources: res.Sources}); pages != nil {
		t.Errorf("pages = %v", paths(pages))
	}
}

func TestDatabase_Golden(t *testing.T) {
	g := graph.New()
	res, err := sqlanalyze.Analyze(sqlanalyze.Options{RepoRoot: filepath.Join("..", "..", "analyze", "sql", "testdata", "migrate")}, g)
	if err != nil {
		t.Fatal(err)
	}
	pages, split := Database(DatabaseInput{Graph: g, Links: nopLinks{}, Sources: res.Sources})
	if len(pages) != 1 || pages[0].Path != DatabasePath || len(split) != 0 {
		t.Fatalf("pages = %v, split = %v", paths(pages), split)
	}
	got := block.Write(pages[0].Blocks)
	golden := filepath.Join("testdata", "database.md")
	if *update {
		os.WriteFile(golden, []byte(got), 0o644)
	}
	want, _ := os.ReadFile(golden)
	if got != string(bytes.ReplaceAll(want, []byte("\r\n"), []byte("\n"))) {
		t.Errorf("differs from golden (run go test -update):\n%s", got)
	}
	// --no-llm：用途は DDL のコメントだけ
	if !strings.Contains(got, "| `status` | `text` | 不可 | `'new'` |  | 注文の状態 |") || strings.Contains(got, "列の用途") {
		t.Errorf("the comment column must come only from the DDL:\n%s", got)
	}
	if !strings.Contains(got, "解釈できずに飛ばした文が 1 ある") {
		t.Errorf("the number of skipped statements must be shown:\n%s", got)
	}
}

func TestDatabase_InferredForeignKeys(t *testing.T) {
	g, res := schemaRepo(t, map[string]string{"db/migrations/000001_init.up.sql": "CREATE TABLE customers (id int PRIMARY KEY);\nCREATE TABLE orders (id int PRIMARY KEY, customer_id int);\n"})
	text := func(infer bool) string {
		pages, _ := Database(DatabaseInput{Graph: g, Links: nopLinks{}, Sources: res.Sources, InferForeignKeys: infer})
		return block.Write(pages[0].Blocks)
	}
	if off := text(false); strings.Contains(off, "}o..") || strings.Contains(off, "推定") {
		t.Errorf("inferred keys must not be drawn by default:\n%s", off)
	}
	on := text(true)
	if !strings.Contains(on, `e1 }o..o| e0 : "customer_id"`) || !strings.Contains(on, "FK → `public.customers.id`（推定）") {
		t.Errorf("inferred keys must be dotted when enabled:\n%s", on)
	}
}

func TestDatabase_DiagramLimit(t *testing.T) {
	g, res := schemaRepo(t, map[string]string{"db/migrations/000001_init.up.sql": manyTables(40)})
	pages, _ := Database(DatabaseInput{Graph: g, Links: nopLinks{}, Sources: res.Sources, MaxNodes: 30})
	text := block.Write(pages[0].Blocks)
	if n := strings.Count(text, `["public.t`); n != 30 {
		t.Errorf("entities in the diagram = %d", n)
	}
	if !strings.Contains(text, "図に載せていないテーブル（外部キーの参照の少ない 10）：`public.t30`、`public.t31`") || strings.Contains(text, `["public.t35"]`) {
		t.Errorf("the rest must be listed below the diagram:\n%s", text)
	}
	if !strings.Contains(text, `["public.t00"]`) {
		t.Error("the most referenced table must be in the diagram")
	}
}

func TestDatabase_Split(t *testing.T) {
	g, res := schemaRepo(t, map[string]string{"db/migrations/000001_init.up.sql": manyTables(40)})
	pages, split := Database(DatabaseInput{Graph: g, Links: nopLinks{}, Sources: res.Sources})
	if len(pages) != 41 || pages[0].Path != DatabasePath || pages[1].Path != "design/database/public.t00.md" {
		t.Fatalf("pages = %v", paths(pages))
	}
	index := block.Write(pages[0].Blocks)
	if !strings.Contains(index, "erDiagram") || !strings.Contains(index, "## テーブル\n") || strings.Contains(index, "## テーブル定義") {
		t.Errorf("database.md must be the diagram and the table of contents:\n%s", index)
	}
	if len(split) != 1 || split[0] != "db/migrations" {
		t.Errorf("split = %v", split)
	}

	// 前回分けたデータベースは、12 に減っても分けたまま出す
	g, res = schemaRepo(t, map[string]string{"db/migrations/000001_init.up.sql": manyTables(12)})
	pages, split = Database(DatabaseInput{Graph: g, Links: nopLinks{}, Sources: res.Sources, Split: []string{"db/migrations"}})
	if len(pages) != 13 || len(split) != 1 {
		t.Errorf("pages = %v, split = %v", paths(pages), split)
	}
	pages, _ = Database(DatabaseInput{Graph: g, Links: nopLinks{}, Sources: res.Sources})
	if len(pages) != 1 {
		t.Errorf("12 tables without the record must stay in one page: %v", paths(pages))
	}
}

func TestDatabase_MultipleSources(t *testing.T) {
	g, res := schemaRepo(t, map[string]string{
		"services/a/migrations/000001_users.up.sql": "CREATE TABLE users (id int PRIMARY KEY);",
		"services/b/migrations/000001_users.up.sql": "CREATE TABLE users (id int PRIMARY KEY);",
	})
	pages, _ := Database(DatabaseInput{Graph: g, Links: nopLinks{}, Sources: res.Sources})
	want := []string{DatabasePath, "design/database/services-a-migrations/index.md", "design/database/services-b-migrations/index.md"}
	if got := paths(pages); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("pages = %v", got)
	}
}

func TestDatabase_Descriptions(t *testing.T) {
	g := graph.New()
	res, _ := sqlanalyze.Analyze(sqlanalyze.Options{RepoRoot: filepath.Join("..", "..", "analyze", "sql", "testdata", "migrate")}, g)
	orders := "db:db/migrations#public.orders"
	desc := map[string][]llm.Block{orders: {
		{Kind: llm.Paragraph, Target: orders, Text: "注文を持つ。", Basis: llm.Judgment, Evidence: []string{orders}},
		{Kind: llm.Paragraph, Target: orders + ".customer_id", Text: "注文した顧客。", Basis: llm.Judgment, Evidence: []string{orders + ".customer_id"}},
	}}
	toBlock := func(from string, b llm.Block) block.Block {
		return block.Block{Kind: block.Paragraph, Text: b.Text, Basis: block.Judgment, Evidence: b.Evidence}
	}
	pages, _ := Database(DatabaseInput{Graph: g, Links: nopLinks{}, Sources: res.Sources, Descriptions: desc, LLMBlock: toBlock})
	text := block.Write(pages[0].Blocks)
	if !strings.Contains(text, "注文を持つ。") || !strings.Contains(text, "#### 列の用途\n\n- `customer_id`：注文した顧客。") {
		t.Errorf("descriptions:\n%s", text)
	}
}

func TestDecideSplit_Frozen(t *testing.T) {
	g, res := schemaRepo(t, map[string]string{"db/migrations/000001_init.up.sql": manyTables(40)})
	if split, held := DecideSplit(g, res.Sources, nil, false); len(split) != 1 || len(held) != 0 {
		t.Errorf("split = %v, held = %v", split, held)
	}
	// --frozen：記録にない出どころは分けず、記録も増やさない
	split, held := DecideSplit(g, res.Sources, nil, true)
	if len(split) != 0 || len(held) != 1 || held[0] != "db/migrations" {
		t.Errorf("frozen split = %v, held = %v", split, held)
	}
	pages, _ := Database(DatabaseInput{Graph: g, Links: nopLinks{}, Sources: res.Sources, Split: split, Frozen: true})
	if len(pages) != 1 {
		t.Errorf("frozen pages = %v", paths(pages))
	}
}
