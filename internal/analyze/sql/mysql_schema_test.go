package sql

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/yito0000/repowiki/internal/graph"
)

func analyzeMySQL(t *testing.T, dir string) (*graph.Graph, Result) {
	t.Helper()
	g := graph.New()
	res, err := Analyze(Options{RepoRoot: filepath.Join("testdata", dir)}, g)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range res.Sources {
		if len(s.Skipped) != 0 {
			t.Errorf("skipped = %+v", s.Skipped)
		}
	}
	return g, res
}

func tableOf(t *testing.T, g *graph.Graph, id string) *graph.TableData {
	t.Helper()
	n, ok := g.Node(id)
	if !ok {
		t.Fatalf("no table %s", id)
	}
	d, _ := graph.Data[*graph.TableData](n)
	return d
}

func indexColumns(t *testing.T, g *graph.Graph, id string) []string {
	t.Helper()
	n, ok := g.Node(id)
	if !ok {
		var ids []string
		for _, n := range g.NodesOfKind(graph.KindIndex) {
			ids = append(ids, n.ID)
		}
		t.Fatalf("no index %s; have %v", id, ids)
	}
	d, _ := graph.Data[*graph.IndexData](n)
	return d.Columns
}

func TestAnalyze_MySQLSchema(t *testing.T) {
	g, _ := analyzeMySQL(t, "mysql")
	orders := graph.TableID("schema.sql", "public", "orders")
	td := tableOf(t, g, orders)
	// 根拠のリンクにはノードの名前が出るので、表示名と同じく public を付けない
	if n, _ := g.Node(orders); n.Name != "orders" {
		t.Errorf("node name = %q", n.Name)
	}
	if td.Dialect != graph.DialectMySQL || td.DisplayName() != "orders" || td.Comment != "orders placed by customers" || !reflect.DeepEqual(td.PrimaryKey, []string{"id"}) {
		t.Errorf("table = %+v", td)
	}
	if got := columnsOf(g, orders); !reflect.DeepEqual(got, []string{"id", "customer_id", "status", "note", "created_at"}) {
		t.Errorf("columns = %v", got)
	}
	n, _ := g.Node(orders + ".id")
	if c, _ := graph.Data[*graph.ColumnData](n); c == nil || c.Type != "bigint unsigned" || c.Default != "AUTO_INCREMENT" || !c.PrimaryKey {
		t.Errorf("id = %+v", c)
	}
	if got := indexColumns(t, g, graph.IndexID("schema.sql", "public", "orders.idx_orders_customer_id")); !reflect.DeepEqual(got, []string{"customer_id"}) {
		t.Errorf("index = %v", got)
	}
	fk := g.Outgoing(orders+".customer_id", graph.EdgeForeignKey)
	if len(fk) != 1 || fk[0].To != graph.TableID("schema.sql", "public", "customers")+".id" {
		t.Errorf("foreign key = %+v", fk)
	}
}

func TestAnalyze_MySQLMigrations(t *testing.T) {
	g, _ := analyzeMySQL(t, "mysqlmigrate")
	const src = "migrations"
	tid := graph.TableID(src, "public", "purchases")
	td := tableOf(t, g, tid)
	if td.Comment != "注文" || !reflect.DeepEqual(td.PrimaryKey, []string{"order_id"}) {
		t.Errorf("table = %+v", td)
	}
	if got := columnsOf(g, tid); !reflect.DeepEqual(got, []string{"order_id", "status", "memo", "Code", "customer_id"}) {
		t.Errorf("columns = %v", got)
	}
	n, _ := g.Node(tid + ".memo")
	if c, _ := graph.Data[*graph.ColumnData](n); c == nil || c.Type != "varchar(255)" || !c.NotNull || c.Comment != "メモ" {
		t.Errorf("memo = %+v", c)
	}
	for name, want := range map[string][]string{
		"purchases.idx_note":      {"memo(20) DESC", "order_id"},
		"purchases.customer_id":   {"customer_id"},
		"purchases.customer_id_2": {"customer_id"},
		"lines.idx_note":          {"order_ref"}, // 別のテーブルの同じ名前のインデックス
	} {
		if got := indexColumns(t, g, graph.IndexID(src, "public", name)); !reflect.DeepEqual(got, want) {
			t.Errorf("%s = %v", name, got)
		}
	}
	// 参照先のテーブルと列の名前が変わっても、外部キーは残る
	if fk := g.Outgoing(graph.TableID(src, "public", "lines")+".order_ref", graph.EdgeForeignKey); len(fk) != 1 || fk[0].To != tid+".order_id" {
		t.Errorf("foreign key = %+v", fk)
	}
	fk := g.Outgoing(tid+".customer_id", graph.EdgeForeignKey)
	if len(fk) != 1 {
		t.Fatalf("inferred foreign key = %+v", fk)
	}
	if d, _ := graph.EdgeAttr[graph.ForeignKeyData](fk[0]); !d.Inferred {
		t.Errorf("foreign key must be inferred: %+v", fk[0])
	}
}

func TestAnalyze_MixedDialects(t *testing.T) {
	g, _ := analyzeMySQL(t, "mixed")
	for id, want := range map[string]string{
		graph.TableID("services/a/migrations", "public", "plain"): graph.DialectMySQL,
		graph.TableID("services/a/migrations", "public", "t"):     graph.DialectMySQL,
		graph.TableID("services/b/migrations", "public", "t"):     "",
	} {
		if td := tableOf(t, g, id); td.Dialect != want {
			t.Errorf("%s: dialect = %q", id, td.Dialect)
		}
	}
	if got := columnsOf(g, graph.TableID("services/a/migrations", "public", "t")); !reflect.DeepEqual(got, []string{"id"}) {
		t.Errorf("KEY must not be a column: %v", got)
	}
}
