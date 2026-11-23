package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	sqlanalyze "github.com/yito0000/repowiki/internal/analyze/sql"
	"github.com/yito0000/repowiki/internal/graph"
)

func TestNormalizeType(t *testing.T) {
	for in, want := range map[string]string{
		"INT":                         "integer",
		"serial":                      "integer",
		"varchar(255)":                "character varying(255)",
		"character varying(255)":      "character varying(255)",
		"numeric(10, 2)":              "numeric(10,2)",
		"timestamptz":                 "timestamp with time zone",
		"timestamptz(3)":              "timestamp(3) with time zone",
		"timestamp(3) with time zone": "timestamp(3) with time zone",
		"text[]":                      "text[]",
		`public."status"`:             "status",
		"bool":                        "boolean",
	} {
		if got := NormalizeType(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

func TestNormalizeDefault(t *testing.T) {
	for in, want := range map[string]string{
		"'x'::character varying":        "'x'",
		"'x'":                           "'x'",
		"nextval('a_id_seq'::regclass)": "nextval",
		"now()":                         "now()",
		"CURRENT_TIMESTAMP":             "now()",
		"('{}'::jsonb)":                 "'{}'",
		"NULL":                          "",
		"NULL::inet":                    "",
		"false":                         "false",
		`'pending'::"steprunstatus"`:    "'pending'",
		"'a'::public.status":            "'a'",
	} {
		if got := NormalizeDefault(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

// catalogJSON は、次の DDL を PostgreSQL 17 に適用したときにカタログの問い合わせが返す形を手で書いたもの。
//
//	CREATE TABLE c (id int primary key);
//	CREATE TABLE a (id serial PRIMARY KEY, n varchar(20) NOT NULL DEFAULT 'x', b int REFERENCES c(id), u text UNIQUE, CHECK (b > 0));
//	CREATE INDEX a_n ON a (n DESC);
const catalogJSON = `{"columns":[
 {"table":"public.a","name":"id","type":"integer","notnull":true,"default":"nextval('a_id_seq'::regclass)","generated":false},
 {"table":"public.a","name":"n","type":"character varying(20)","notnull":true,"default":"'x'::character varying","generated":false},
 {"table":"public.a","name":"b","type":"integer","notnull":false,"default":"","generated":false},
 {"table":"public.a","name":"u","type":"text","notnull":false,"default":"","generated":false},
 {"table":"public.c","name":"id","type":"integer","notnull":true,"default":"","generated":false}],
"constraints":[
 {"table":"public.a","kind":"p","columns":["id"],"ref":null},
 {"table":"public.a","kind":"f","columns":["b"],"ref":"public.c"},
 {"table":"public.a","kind":"u","columns":["u"],"ref":null},
 {"table":"public.a","kind":"c","columns":["b"],"ref":null},
 {"table":"public.c","kind":"p","columns":["id"],"ref":null}],
"indexes":[{"table":"public.a","unique":false,"columns":["n"]}]}`

const ddl = `CREATE TABLE c (id int primary key);
CREATE TABLE a (id serial PRIMARY KEY, n varchar(20) NOT NULL DEFAULT 'x', b int REFERENCES c(id), u text UNIQUE, CHECK (b > 0));
CREATE INDEX a_n ON a (n DESC);
`

func parsedFrom(t *testing.T, sql string) map[string]Table {
	t.Helper()
	root := t.TempDir()
	writeFile(t, root, "schema.sql", sql)
	g := graph.New()
	res, err := sqlanalyze.Analyze(sqlanalyze.Options{RepoRoot: root}, g)
	if err != nil || len(res.Sources) != 1 {
		t.Fatalf("sources = %+v, err = %v", res.Sources, err)
	}
	return ParsedTables(g, res.Sources[0].ID)
}

func TestCompare(t *testing.T) {
	truth, err := parseCatalog([]byte(catalogJSON))
	if err != nil {
		t.Fatal(err)
	}
	t.Run("正解と同じ形を組み立てると食い違いがない", func(t *testing.T) {
		c := Compare(truth, parsedFrom(t, ddl))
		if c.Truth != 2 || c.Wrong() != 0 || len(c.Extra) != 0 {
			t.Errorf("comparison = %+v", c)
		}
	})
	t.Run("ALTER TABLE を読み落とすと、そのテーブルが形を誤ったものとして数えられる", func(t *testing.T) {
		// 正解の側だけに列を足す（パーサが ALTER TABLE を読み落とした場合と同じ）
		truth2, _ := parseCatalog([]byte(strings.Replace(catalogJSON, `{"table":"public.c","name":"id"`,
			`{"table":"public.c","name":"extra","type":"text","notnull":false,"default":"","generated":false},{"table":"public.c","name":"id"`, 1)))
		c := Compare(truth2, parsedFrom(t, ddl))
		if c.Wrong() != 1 || c.Mismatches[0].Table != "public.c" || c.Mismatches[0].Reasons[0] != "column-set" || c.Rate() != 50 {
			t.Errorf("comparison = %+v", c)
		}
	})
	t.Run("パーサが組み立てなかったテーブルも形を誤ったものとして数えられる", func(t *testing.T) {
		c := Compare(truth, parsedFrom(t, "CREATE TABLE c (id int primary key);\n"))
		if c.Wrong() != 1 || len(c.Missing) != 1 || c.Missing[0] != "public.a" {
			t.Errorf("comparison = %+v", c)
		}
	})
}

func TestIndexSig(t *testing.T) {
	for in, want := range map[string]string{
		`object_id collate "C"`: "object_id",
		"name text_pattern_ops": "name",
		"created_at DESC":       "created_at",
		"lower(email)":          "(expr)",
	} {
		if got := indexSig([]string{in}, false); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

func TestGooseUp(t *testing.T) {
	got := string(gooseUp([]byte("-- +goose Up\nCREATE TABLE a (id int);\n-- +goose Down\nDROP TABLE a;\n")))
	if strings.TrimSpace(got) != "CREATE TABLE a (id int);" {
		t.Errorf("got %q", got)
	}
}

func writeFile(t *testing.T, root, rel, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, rel), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
