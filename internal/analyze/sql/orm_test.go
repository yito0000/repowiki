package sql

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/yito0000/repowiki/internal/graph"
)

func addType(g *graph.Graph, pkg, file, name, src string) string {
	id := graph.DeclID(pkg, name)
	g.AddNode(graph.Node{ID: id, Kind: graph.KindType, Name: name, Location: graph.Location{File: file, StartLine: 3}, Data: &graph.DeclData{Package: pkg, Source: src}})
	return id
}

func TestAnalyze_ORMOnly(t *testing.T) {
	g := graph.New()
	pkg := "example.com/app/model"
	g.AddNode(graph.Node{ID: "model/model.go", Kind: graph.KindFile, Data: &graph.FileData{Path: "model/model.go"}})
	order := addType(g, pkg, "model/model.go", "Order", "type Order struct {\n\tID uint `gorm:\"primaryKey\"`\n\tCustomerID uint `gorm:\"not null\"`\n\tStatus string `gorm:\"column:state;default:new\"`\n\tCustomer Customer `gorm:\"foreignKey:CustomerID\"`\n\tSecret string `gorm:\"-\"`\n}")
	addType(g, pkg, "model/model.go", "Customer", "type Customer struct {\n\tgorm.Model\n\tName string\n}")
	user := addType(g, pkg, "model/model.go", "User", "type User struct {\n\tID int64 `db:\"id\"`\n\tEmail *string `db:\"email\"`\n}")
	g.AddNode(graph.Node{ID: graph.MethodID(pkg, "User", "TableName"), Kind: graph.KindMethod, Data: &graph.DeclData{Package: pkg, Source: "func (User) TableName() string { return \"app_users\" }"}})
	addType(g, pkg, "model/model.go", "Plain", "type Plain struct {\n\tName string\n}")

	res, err := Analyze(Options{RepoRoot: filepath.Join("testdata", "none")}, g)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Sources) != 1 || res.Sources[0].Origin != graph.SchemaORM || res.Sources[0].Tables != 3 {
		t.Fatalf("sources = %+v", res.Sources)
	}
	orders := graph.TableID(pkg, "public", "orders")
	if got := columnsOf(g, orders); !reflect.DeepEqual(got, []string{"id", "customer_id", "state"}) {
		t.Errorf("orders columns = %v", got)
	}
	if got := columnsOf(g, graph.TableID(pkg, "public", "customers")); !reflect.DeepEqual(got, []string{"id", "created_at", "updated_at", "deleted_at", "name"}) {
		t.Errorf("customers columns = %v", got)
	}
	if e := g.Outgoing(order, graph.EdgeMapsTo); len(e) != 1 || e[0].To != orders {
		t.Errorf("maps-to = %+v", e)
	}
	if e := g.Outgoing(user, graph.EdgeMapsTo); len(e) != 1 || e[0].To != graph.TableID(pkg, "public", "app_users") {
		t.Errorf("TableName must decide the table: %+v", e)
	}
	n, _ := g.Node(graph.TableID(pkg, "public", "app_users") + ".email")
	if d, _ := graph.Data[*graph.ColumnData](n); d.NotNull {
		t.Errorf("a pointer field must be nullable: %+v", d)
	}
	if _, ok := g.Node(graph.TableID(pkg, "public", "plains")); ok {
		t.Error("a struct without ORM tags must not be a table")
	}
	// 制約のない customer_id から customers.id への推定の外部キー
	fk := g.Outgoing(orders+".customer_id", graph.EdgeForeignKey)
	if len(fk) != 1 || fk[0].To != graph.TableID(pkg, "public", "customers")+".id" {
		t.Errorf("inferred foreign key = %+v", fk)
	} else if d, _ := graph.EdgeAttr[graph.ForeignKeyData](fk[0]); !d.Inferred {
		t.Error("the edge must be inferred")
	}
}

func TestAnalyze_Sqlc(t *testing.T) {
	g := graph.New()
	pkg := "example.com/app/db"
	g.AddNode(graph.Node{ID: "db/models.go", Kind: graph.KindFile, Data: &graph.FileData{Path: "db/models.go", Generated: true, Generator: "sqlc"}})
	order := addType(g, pkg, "db/models.go", "Order", "type Order struct {\n\tID int64\n\tStatus string\n}")
	item := addType(g, pkg, "db/models.go", "OrderItem", "type OrderItem struct {\n\tID int64\n}")
	if _, err := Analyze(Options{RepoRoot: filepath.Join("testdata", "migrate")}, g); err != nil {
		t.Fatal(err)
	}
	if e := g.Outgoing(order, graph.EdgeMapsTo); len(e) != 1 || e[0].To != "db:db/migrations#public.orders" {
		t.Errorf("Order maps-to = %+v", e)
	} else if d, _ := graph.EdgeAttr[graph.MapsToData](e[0]); d.Via != "sqlc" {
		t.Errorf("via = %+v", d)
	}
	if e := g.Outgoing(item, graph.EdgeMapsTo); len(e) != 1 || e[0].To != "db:db/migrations#public.order_items" {
		t.Errorf("OrderItem maps-to = %+v", e)
	}
}

func TestSnakePlural(t *testing.T) {
	for in, want := range map[string]string{"CustomerID": "customer_id", "HTTPServer": "http_server", "OrderItem": "order_item", "ID": "id"} {
		if got := snake(in); got != want {
			t.Errorf("snake(%q) = %q, want %q", in, got, want)
		}
	}
	for in, want := range map[string]string{"category": "categories", "box": "boxes", "order": "orders", "key": "keys"} {
		if got := plural(in); got != want || singular(got) != in {
			t.Errorf("plural(%q) = %q, singular back = %q", in, got, singular(got))
		}
	}
}
