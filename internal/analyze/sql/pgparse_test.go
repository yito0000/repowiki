package sql

import (
	"reflect"
	"testing"
)

func parseOne(t *testing.T, src string) Stmt {
	t.Helper()
	stmts, skipped := PGParser{}.Parse([]byte(src))
	if len(stmts) != 1 || len(skipped) != 0 {
		t.Fatalf("stmts = %+v, skipped = %+v", stmts, skipped)
	}
	return stmts[0]
}

func TestPGParser_CreateTable(t *testing.T) {
	ct := parseOne(t, `CREATE TABLE IF NOT EXISTS shop.orders (
  id bigserial PRIMARY KEY,
  "Customer" bigint NOT NULL REFERENCES customers (id) ON DELETE CASCADE,
  status varchar(20) NOT NULL DEFAULT 'new',
  total numeric(10, 2) CHECK (total >= 0),
  created_at timestamp with time zone DEFAULT now() NOT NULL,
  code text UNIQUE,
  CONSTRAINT orders_code_status UNIQUE (code, status),
  FOREIGN KEY (status) REFERENCES statuses(name)
);`).(*CreateTable)
	if ct.Table != (QName{Schema: "shop", Name: "orders"}) || !ct.IfNotExists {
		t.Errorf("table = %+v", ct.Table)
	}
	want := []ColumnDef{
		{Name: "id", Type: "bigserial", NotNull: true, PrimaryKey: true},
		{Name: "Customer", Type: "bigint", NotNull: true, References: &Reference{Table: QName{Name: "customers"}, Columns: []string{"id"}, OnDelete: "CASCADE"}},
		{Name: "status", Type: "varchar(20)", NotNull: true, Default: "'new'", HasDefault: true},
		{Name: "total", Type: "numeric(10, 2)", Check: "total >= 0"},
		{Name: "created_at", Type: "timestamp with time zone", NotNull: true, Default: "now()", HasDefault: true},
		{Name: "code", Type: "text", Unique: true},
	}
	if !reflect.DeepEqual(ct.Columns, want) {
		t.Errorf("columns:\n%+v\nwant:\n%+v", ct.Columns, want)
	}
	wantC := []Constraint{
		{Kind: "unique", Name: "orders_code_status", Columns: []string{"code", "status"}},
		{Kind: "foreign-key", Columns: []string{"status"}, References: &Reference{Table: QName{Name: "statuses"}, Columns: []string{"name"}}},
	}
	if !reflect.DeepEqual(ct.Constraints, wantC) {
		t.Errorf("constraints = %+v", ct.Constraints)
	}
}

func TestPGParser_Statements(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want Stmt
	}{
		{"add column", "ALTER TABLE orders ADD COLUMN IF NOT EXISTS note text DEFAULT '';",
			&AlterTable{Line: 1, Table: QName{Name: "orders"}, Actions: []AlterAction{{Kind: AddColumn, Column: ColumnDef{Name: "note", Type: "text", Default: "''", HasDefault: true}}}}},
		{"drop column", "ALTER TABLE ONLY public.orders DROP COLUMN legacy CASCADE, ALTER COLUMN status SET NOT NULL;",
			&AlterTable{Line: 1, Table: QName{Schema: "public", Name: "orders"}, Actions: []AlterAction{{Kind: DropColumn, Name: "legacy"}, {Kind: SetNotNull, Name: "status"}}}},
		{"alter type", "ALTER TABLE orders ALTER COLUMN total TYPE NUMERIC(12,2) USING total::numeric;",
			&AlterTable{Line: 1, Table: QName{Name: "orders"}, Actions: []AlterAction{{Kind: SetType, Name: "total", Value: "numeric(12,2)"}}}},
		{"add constraint", "ALTER TABLE orders ADD CONSTRAINT orders_customer_fk FOREIGN KEY (customer_id) REFERENCES customers(id);",
			&AlterTable{Line: 1, Table: QName{Name: "orders"}, Actions: []AlterAction{{Kind: AddConstraint, Constraint: Constraint{Kind: "foreign-key", Name: "orders_customer_fk", Columns: []string{"customer_id"}, References: &Reference{Table: QName{Name: "customers"}, Columns: []string{"id"}}}}}}},
		{"rename", "ALTER TABLE orders RENAME COLUMN note TO memo;",
			&AlterTable{Line: 1, Table: QName{Name: "orders"}, Actions: []AlterAction{{Kind: RenameColumn, Name: "note", NewName: "memo"}}}},
		{"index", "CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS orders_code_idx ON orders USING btree (lower(code), status) WHERE deleted_at IS NULL;",
			&CreateIndex{Line: 1, Name: "orders_code_idx", Table: QName{Name: "orders"}, Columns: []string{"lower(code)", "status"}, Unique: true, Method: "btree", Where: "deleted_at IS NULL"}},
		{"comment on column", "COMMENT ON COLUMN orders.status IS '注文の状態';",
			&Comment{Line: 1, Table: QName{Name: "orders"}, Column: "status", Text: "注文の状態"}},
		{"comment on table", "COMMENT ON TABLE public.orders IS E'it''s an order';",
			&Comment{Line: 1, Table: QName{Schema: "public", Name: "orders"}, Text: "it's an order"}},
		{"drop table", "DROP TABLE IF EXISTS a, b CASCADE;", &DropTable{Line: 1, Tables: []QName{{Name: "a"}, {Name: "b"}}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := parseOne(t, tc.src); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got  %+v\nwant %+v", got, tc.want)
			}
		})
	}
}

func TestPGParser_Skipped(t *testing.T) {
	src := `BEGIN;
CREATE EXTENSION IF NOT EXISTS pgcrypto;
-- コメント; ここは文ではない
DO $$
BEGIN
  IF NOT EXISTS (SELECT 1) THEN RAISE NOTICE 'x;y'; END IF;
END $$;
CREATE TABLE a (id int);
CREATE FUNCTION f() RETURNS trigger AS $body$ BEGIN RETURN NEW; END; $body$ LANGUAGE plpgsql;
INSERT INTO a VALUES (1);
COMMIT;
`
	stmts, skipped := PGParser{}.Parse([]byte(src))
	if len(stmts) != 1 {
		t.Errorf("stmts = %+v", stmts)
	}
	if len(skipped) != 2 || skipped[0].Line != 4 || skipped[1].Line != 9 {
		t.Errorf("skipped = %+v", skipped)
	}
	if ct, ok := stmts[0].(*CreateTable); !ok || ct.Line != 8 {
		t.Errorf("line = %+v", stmts[0])
	}
}
