package sql

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

func parseMy(t *testing.T, src string) []Stmt {
	t.Helper()
	stmts, skipped := MySQLParser{}.Parse([]byte(src))
	if len(skipped) != 0 {
		t.Fatalf("%s: skipped = %+v", src, skipped)
	}
	return stmts
}

func myTable(t *testing.T, body string) *CreateTable {
	t.Helper()
	return parseMy(t, "CREATE TABLE t ("+body+")")[0].(*CreateTable)
}

func TestMySQLParser_CreateTable(t *testing.T) {
	src, err := os.ReadFile("testdata/mysql/schema.sql")
	if err != nil {
		t.Fatal(err)
	}
	stmts := parseMy(t, strings.ReplaceAll(string(src), "\r\n", "\n"))
	ct := stmts[len(stmts)-1].(*CreateTable)
	want := []ColumnDef{
		{Name: "id", Type: "bigint unsigned", NotNull: true, Default: "AUTO_INCREMENT", HasDefault: true},
		{Name: "customer_id", Type: "bigint unsigned", NotNull: true},
		{Name: "status", Type: "enum('pending', 'paid', 'shipped')", NotNull: true, Default: "'pending'", HasDefault: true},
		{Name: "note", Type: "text"},
		{Name: "created_at", Type: "datetime", NotNull: true, Default: "CURRENT_TIMESTAMP", HasDefault: true},
	}
	if !reflect.DeepEqual(ct.Columns, want) {
		t.Errorf("columns:\n%+v\nwant:\n%+v", ct.Columns, want)
	}
	if !reflect.DeepEqual(ct.Indexes, []IndexDef{{Name: "idx_orders_customer_id", Columns: []string{"customer_id"}}}) {
		t.Errorf("indexes = %+v", ct.Indexes)
	}
	wantC := []Constraint{
		{Kind: "primary-key", Columns: []string{"id"}},
		{Kind: "foreign-key", Name: "fk_orders_customer", Columns: []string{"customer_id"}, References: &Reference{Table: QName{Name: "customers"}, Columns: []string{"id"}}},
	}
	if !reflect.DeepEqual(ct.Constraints, wantC) || ct.Comment != "orders placed by customers" {
		t.Errorf("constraints = %+v, comment = %q", ct.Constraints, ct.Comment)
	}
}

func TestMySQLParser_Columns(t *testing.T) {
	for src, want := range map[string]ColumnDef{
		"s ENUM('Pending','b')": {Name: "s", Type: "enum('Pending','b')"},
		"a DATETIME(6) DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6)":     {Name: "a", Type: "datetime(6)", Default: "CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6)", HasDefault: true},
		"a VARCHAR(9) DEFAULT 'it''s' NOT NULL":                                         {Name: "a", Type: "varchar(9)", Default: "'it''s'", HasDefault: true, NotNull: true},
		"a VARCHAR(9) DEFAULT 'a\\'b' COMMENT 'x'":                                      {Name: "a", Type: "varchar(9)", Default: "'a\\'b'", HasDefault: true, Comment: "x"},
		"a INT DEFAULT -1 COMMENT 'a;b, (c) it''s'":                                     {Name: "a", Type: "int", Default: "-1", HasDefault: true, Comment: "a;b, (c) it's"},
		"a BIT(1) DEFAULT b'0' NULL":                                                    {Name: "a", Type: "bit(1)", Default: "b'0'", HasDefault: true},
		"a JSON DEFAULT (JSON_ARRAY()) COMMENT 'x'":                                     {Name: "a", Type: "json", Default: "(JSON_ARRAY())", HasDefault: true, Comment: "x"},
		"a VARCHAR(9) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL COMMENT \"d\"": {Name: "a", Type: "varchar(9)", NotNull: true, Comment: "d"},
		"a INT GENERATED ALWAYS AS (b + 1) STORED COMMENT 'x'":                          {Name: "a", Type: "int", Comment: "x"},
		"a INT INVISIBLE COMMENT 'x'":                                                   {Name: "a", Type: "int", Comment: "x"},
		"`key` DOUBLE PRECISION UNSIGNED UNIQUE KEY":                                    {Name: "key", Type: "double precision unsigned", Unique: true},
		"CamelCase INT PRIMARY KEY":                                                     {Name: "CamelCase", Type: "int", PrimaryKey: true, NotNull: true},
	} {
		ct := myTable(t, src)
		if len(ct.Columns) != 1 || !reflect.DeepEqual(ct.Columns[0], want) {
			t.Errorf("%s:\n got %+v\nwant %+v", src, ct.Columns, want)
		}
	}
}

func TestMySQLParser_Indexes(t *testing.T) {
	for src, want := range map[string]IndexDef{
		"KEY k (a)":                            {Name: "k", Columns: []string{"a"}},
		"INDEX k USING BTREE (a)":              {Name: "k", Columns: []string{"a"}, Method: "btree"},
		"KEY (a)":                              {Columns: []string{"a"}},
		"UNIQUE KEY `k` (`a`(20) DESC, b ASC)": {Name: "k", Columns: []string{"a(20) DESC", "b"}, Unique: true},
		"CONSTRAINT u UNIQUE (a)":              {Name: "u", Columns: []string{"a"}, Unique: true},
		"FULLTEXT KEY k (a) COMMENT 'x'":       {Name: "k", Columns: []string{"a"}, Method: "fulltext"},
		"SPATIAL INDEX k (a)":                  {Name: "k", Columns: []string{"a"}, Method: "spatial"},
	} {
		ct := myTable(t, "a INT, "+src)
		if len(ct.Columns) != 1 || len(ct.Indexes) != 1 || !reflect.DeepEqual(ct.Indexes[0], want) {
			t.Errorf("%s: %+v", src, ct)
		}
	}
	for _, src := range []string{"PRIMARY KEY (id) USING BTREE", "PRIMARY KEY USING BTREE (id)", "CONSTRAINT PRIMARY KEY (id)"} {
		ct := myTable(t, "id INT, "+src)
		if !reflect.DeepEqual(ct.Constraints, []Constraint{{Kind: "primary-key", Columns: []string{"id"}}}) {
			t.Errorf("%s: %+v", src, ct.Constraints)
		}
	}
}

func TestMySQLParser_Alter(t *testing.T) {
	intCol := func(n string) ColumnDef { return ColumnDef{Name: n, Type: "int"} }
	after, first := intCol("a"), intCol("a")
	after.After, first.First = "b", true
	for src, want := range map[string][]AlterAction{
		"ADD COLUMN a INT AFTER b":     {{Kind: AddColumn, Column: after}},
		"ADD a INT FIRST":              {{Kind: AddColumn, Column: first}},
		"ADD COLUMN (a INT, b INT)":    {{Kind: AddColumn, Column: intCol("a")}, {Kind: AddColumn, Column: intCol("b")}},
		"MODIFY COLUMN a INT":          {{Kind: ModifyColumn, Name: "a", Column: intCol("a")}},
		"CHANGE `a` `b` INT":           {{Kind: ModifyColumn, Name: "a", Column: intCol("b")}},
		"RENAME COLUMN a TO b":         {{Kind: RenameColumn, Name: "a", NewName: "b"}},
		"RENAME INDEX a TO b":          {{Kind: RenameTableIndex, Name: "a", NewName: "b"}},
		"RENAME TO b":                  {{Kind: RenameTable, NewName: "b"}},
		"RENAME b":                     {{Kind: RenameTable, NewName: "b"}},
		"ADD KEY k (a)":                {{Kind: AddTableIndex, Index: IndexDef{Name: "k", Columns: []string{"a"}}}},
		"ADD UNIQUE (a)":               {{Kind: AddTableIndex, Index: IndexDef{Columns: []string{"a"}, Unique: true}}},
		"DROP KEY k, DROP PRIMARY KEY": {{Kind: DropTableIndex, Name: "k"}, {Kind: DropPrimaryKey}},
		"DROP FOREIGN KEY f":           {{Kind: DropConstraint, Name: "f"}},
		"DROP c":                       {{Kind: DropColumn, Name: "c"}},
		"ALTER COLUMN a SET DEFAULT 1": {{Kind: SetDefault, Name: "a", Value: "1"}},
		"COMMENT='x'":                  {{Kind: SetTableComment, Value: "x"}},
		"ENGINE=InnoDB COMMENT 'x'":    {{Kind: SetTableComment, Value: "x"}},
		"ENGINE=InnoDB":                nil,
		"AUTO_INCREMENT = 5, ALGORITHM=INPLACE, LOCK=NONE":                        nil,
		"CONVERT TO CHARACTER SET utf8mb4 COLLATE utf8mb4_bin":                    nil,
		"ADD PARTITION (PARTITION p1 VALUES LESS THAN (2000)), DROP PARTITION p0": nil,
	} {
		at := parseMy(t, "ALTER TABLE t "+src)[0].(*AlterTable)
		if at.Table.Name != "t" || !reflect.DeepEqual(at.Actions, want) {
			t.Errorf("%s:\n got %+v\nwant %+v", src, at.Actions, want)
		}
	}
}

func TestMySQLParser_Statements(t *testing.T) {
	for src, want := range map[string][]Stmt{
		"CREATE UNIQUE INDEX i ON t (a(3)) USING HASH": {&CreateIndex{Line: 1, Name: "i", Table: QName{Name: "t"}, Columns: []string{"a(3)"}, Unique: true, Method: "hash"}},
		"DROP INDEX i ON t":                            {&AlterTable{Line: 1, Table: QName{Name: "t"}, Actions: []AlterAction{{Kind: DropTableIndex, Name: "i"}}}},
		"DROP TABLE IF EXISTS `a`, b":                  {&DropTable{Line: 1, Tables: []QName{{Name: "a"}, {Name: "b"}}}},
		"RENAME TABLE a TO b, c TO d": {
			&AlterTable{Line: 1, Table: QName{Name: "a"}, Actions: []AlterAction{{Kind: RenameTable, NewName: "b"}}},
			&AlterTable{Line: 1, Table: QName{Name: "c"}, Actions: []AlterAction{{Kind: RenameTable, NewName: "d"}}}},
		"# it's; a comment\n/*!40101 SET NAMES utf8 */;\nLOCK TABLES `t` WRITE;\nUNLOCK TABLES;\nUSE shop;\nCREATE DATABASE shop;": nil,
	} {
		if got := parseMy(t, src); !reflect.DeepEqual(got, want) {
			t.Errorf("%s:\n got %+v\nwant %+v", src, got, want)
		}
	}
}

func TestMySQLParser_Delimiter(t *testing.T) {
	trigger := "CREATE TRIGGER trg BEFORE INSERT ON t FOR EACH ROW\nBEGIN\n  SET NEW.a = 1;\n  SET NEW.b = 2;\nEND"
	for _, src := range []string{
		"DELIMITER $$\n" + trigger + "$$\nDELIMITER ;\nCREATE TABLE t (id INT);\n",
		"-- +goose StatementBegin\n" + trigger + ";\n-- +goose StatementEnd\nCREATE TABLE t (id INT);\n",
	} {
		stmts, skipped := MySQLParser{}.Parse([]byte(src))
		if len(skipped) != 1 || skipped[0].Line != 2 || !strings.HasPrefix(skipped[0].Text, "CREATE TRIGGER") {
			t.Errorf("skipped = %+v", skipped)
		}
		if len(stmts) != 1 || stmts[0].StmtLine() != 8 {
			t.Errorf("stmts = %+v", stmts)
		}
	}
}
