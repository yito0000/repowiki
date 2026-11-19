package sql

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/graph"
)

func analyzeDir(t *testing.T, dir string) (*graph.Graph, Result) {
	t.Helper()
	g := graph.New()
	res, err := Analyze(Options{RepoRoot: filepath.Join("testdata", dir)}, g)
	if err != nil {
		t.Fatal(err)
	}
	return g, res
}

func columnsOf(g *graph.Graph, table string) []string {
	var cols []*graph.ColumnData
	for _, e := range g.Outgoing(table, graph.EdgeContains) {
		if n, ok := g.Node(e.To); ok && n.Kind == graph.KindColumn {
			d, _ := graph.Data[*graph.ColumnData](n)
			cols = append(cols, d)
		}
	}
	out := make([]string, len(cols))
	for _, c := range cols {
		out[c.Position] = c.Name
	}
	return out
}

func TestAnalyze_Migrate(t *testing.T) {
	g, res := analyzeDir(t, "migrate")
	orders := "db:db/migrations#public.orders"
	if got := columnsOf(g, orders); !reflect.DeepEqual(got, []string{"id", "customer_id", "status"}) {
		t.Errorf("orders columns = %v", got)
	}
	n, _ := g.Node(orders + ".status")
	if d, _ := graph.Data[*graph.ColumnData](n); d.Comment != "注文の状態" || !d.NotNull || d.Default != "'new'" {
		t.Errorf("status = %+v", d)
	}
	if len(res.Sources) != 1 || res.Sources[0].Origin != graph.SchemaMigrate || res.Sources[0].Tables != 3 {
		t.Fatalf("sources = %+v", res.Sources)
	}
	// 000010 は 000002 の後に適用される
	if f := res.Sources[0].Files; !reflect.DeepEqual(f, []string{"db/migrations/000001_create_orders.up.sql", "db/migrations/000002_add_status.up.sql", "db/migrations/000010_add_items.up.sql"}) {
		t.Errorf("files = %v", f)
	}
	if sk := res.Sources[0].Skipped; len(sk) != 1 || sk[0].Line != 5 || !strings.HasPrefix(sk[0].Text, "DO $$") {
		t.Errorf("skipped = %+v", sk)
	}
	fk := g.Outgoing("db:db/migrations#public.order_items.order_id", graph.EdgeForeignKey)
	if len(fk) != 1 || fk[0].To != orders+".id" {
		t.Errorf("foreign key = %+v", fk)
	}
	if d, _ := graph.EdgeAttr[graph.ForeignKeyData](fk[0]); d.Inferred {
		t.Error("a constraint must not be marked as inferred")
	}
	if _, ok := g.Node("db:db/migrations#index:public.orders_status_idx"); !ok {
		t.Error("index node missing")
	}
}

func TestAnalyze_Goose(t *testing.T) {
	g, res := analyzeDir(t, "goose")
	if got := columnsOf(g, "db:migrations#public.users"); !reflect.DeepEqual(got, []string{"id", "email", "name"}) {
		t.Errorf("users columns = %v (the Down section must not be applied)", got)
	}
	if res.Sources[0].Origin != graph.SchemaGoose || len(res.Sources[0].Skipped) != 1 {
		t.Errorf("source = %+v", res.Sources[0])
	}
}

func TestAnalyze_SchemaFile(t *testing.T) {
	g, res := analyzeDir(t, "schema")
	n, ok := g.Node("db:db/schema.sql#public.accounts")
	if !ok || len(res.Sources) != 1 || res.Sources[0].Origin != graph.SchemaFile {
		t.Fatalf("sources = %+v", res.Sources)
	}
	if d, _ := graph.Data[*graph.TableData](n); d.Comment != "口座" || !reflect.DeepEqual(d.PrimaryKey, []string{"id"}) {
		t.Errorf("accounts = %+v", d)
	}
}

func TestAnalyze_Services(t *testing.T) {
	g, res := analyzeDir(t, "services")
	for _, id := range []string{"db:services/a/migrations#public.users", "db:services/b/migrations#public.users"} {
		if _, ok := g.Node(id); !ok {
			t.Errorf("%s missing", id)
		}
	}
	if len(res.Sources) != 2 {
		t.Errorf("sources = %+v", res.Sources)
	}
}

func TestAnalyze_InferredForeignKey(t *testing.T) {
	g, _ := analyzeDir(t, "migrate")
	fk := g.Outgoing("db:db/migrations#public.orders.customer_id", graph.EdgeForeignKey)
	if len(fk) != 1 || fk[0].To != "db:db/migrations#public.customers.id" {
		t.Fatalf("inferred foreign key = %+v", fk)
	}
	if d, _ := graph.EdgeAttr[graph.ForeignKeyData](fk[0]); !d.Inferred {
		t.Error("the edge must be marked as inferred")
	}
}
