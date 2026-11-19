package sql

import (
	"go/ast"
	"go/parser"
	gotoken "go/token"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/yito0000/repowiki/internal/graph"
)

func sortStrings(ss []string) { sort.Strings(ss) }

// model の種類。
const (
	viaGorm      = "gorm"
	viaDB        = "db"
	viaTableName = "TableName"
	viaSqlc      = "sqlc"
)

// ormModel は struct タグから読んだ ORM のモデル。
type ormModel struct {
	node graph.Node
	pkg  string
	typ  string
	via  string
	// table はテーブル名。explicit は TableName メソッドで決まったことを示す。
	table    string
	explicit bool
	cols     []ColumnDef
}

var tableNameReturn = regexp.MustCompile("return\\s+(\"[^\"]*\"|`[^`]*`)")

// ormModels は構造グラフの Go の型から、gorm か db のタグを持つ struct を読む。テストファイルの型は除く。
func ormModels(g *graph.Graph) []ormModel {
	var out []ormModel
	for _, n := range g.NodesOfKind(graph.KindType) {
		d, ok := graph.Data[*graph.DeclData](n)
		if !ok || d.Source == "" || isTestFile(g, n.Location.File) {
			continue
		}
		m, ok := parseModel(d.Source)
		if !ok {
			continue
		}
		m.node, m.pkg = n, d.Package
		if tm, ok := g.Node(graph.MethodID(d.Package, m.typ, "TableName")); ok {
			if md, _ := graph.Data[*graph.DeclData](tm); md != nil {
				if mm := tableNameReturn.FindStringSubmatch(md.Source); mm != nil {
					if v, err := strconv.Unquote(mm[1]); err == nil && v != "" {
						m.table, m.explicit = v, true
					}
				}
			}
		}
		if m.table == "" {
			m.table = plural(snake(m.typ))
		}
		out = append(out, m)
	}
	return out
}

func isTestFile(g *graph.Graph, file string) bool {
	if f, ok := g.Node(file); ok {
		if fd, _ := graph.Data[*graph.FileData](f); fd != nil {
			return fd.Test
		}
	}
	return strings.HasSuffix(file, "_test.go")
}

// parseModel は型の宣言のソースを読み、ORM のモデルなら列を返す。
func parseModel(src string) (ormModel, bool) {
	var m ormModel
	fset := gotoken.NewFileSet()
	f, err := parser.ParseFile(fset, "", "package p\n"+src, 0)
	if err != nil {
		return m, false
	}
	for _, decl := range f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, spec := range gd.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}
			st, ok := ts.Type.(*ast.StructType)
			if !ok {
				continue
			}
			m.typ = ts.Name.Name
			for _, fld := range st.Fields.List {
				tag := ""
				if fld.Tag != nil {
					tag, _ = strconv.Unquote(fld.Tag.Value)
				}
				st := reflect.StructTag(tag)
				gormTag, hasGorm := st.Lookup("gorm")
				dbTag, hasDB := st.Lookup("db")
				if len(fld.Names) == 0 {
					// 埋め込み：gorm.Model は id、created_at、updated_at、deleted_at を持つ
					if sel, ok := fld.Type.(*ast.SelectorExpr); ok && sel.Sel.Name == "Model" {
						if x, ok := sel.X.(*ast.Ident); ok && x.Name == "gorm" {
							m.via = viaGorm
							m.cols = append(m.cols,
								ColumnDef{Name: "id", Type: "uint", PrimaryKey: true, NotNull: true},
								ColumnDef{Name: "created_at", Type: "time.Time"},
								ColumnDef{Name: "updated_at", Type: "time.Time"},
								ColumnDef{Name: "deleted_at", Type: "gorm.DeletedAt"})
						}
					}
					continue
				}
				goType := exprString(fld.Type)
				for _, name := range fld.Names {
					if !name.IsExported() {
						continue
					}
					switch {
					case hasGorm:
						if m.via == "" || m.via == viaDB {
							m.via = viaGorm
						}
						if c, ok := gormColumn(name.Name, goType, gormTag); ok {
							m.cols = append(m.cols, c)
						}
					case hasDB:
						if m.via == "" {
							m.via = viaDB
						}
						col, _, _ := strings.Cut(dbTag, ",")
						if col == "" || col == "-" {
							continue
						}
						m.cols = append(m.cols, ColumnDef{Name: col, Type: goType, NotNull: !strings.HasPrefix(goType, "*") && !strings.HasPrefix(goType, "sql.Null")})
					case m.via == viaGorm || scalarType(fld.Type):
						// gorm はタグのないフィールドも列にする。モデルかどうかはほかのフィールドで決まるので、候補として持つ
						m.cols = append(m.cols, ColumnDef{Name: snake(name.Name), Type: goType, PrimaryKey: name.Name == "ID", NotNull: name.Name == "ID", Unique: false, HasDefault: false})
					}
				}
			}
		}
	}
	if m.via == "" {
		return m, false
	}
	if m.via == viaDB {
		// db のタグのモデルは、タグのある列だけにする
		return m, len(m.cols) > 0
	}
	return m, len(m.cols) > 0
}

// gormColumn は gorm のタグから列を作る。"-" のフィールドとリレーションは列にしない。
func gormColumn(field, goType, tag string) (ColumnDef, bool) {
	c := ColumnDef{Name: snake(field), Type: goType, PrimaryKey: field == "ID"}
	for _, part := range strings.Split(tag, ";") {
		k, v, _ := strings.Cut(strings.TrimSpace(part), ":")
		switch strings.ToLower(strings.ReplaceAll(k, "_", "")) {
		case "-":
			return c, false
		case "column":
			c.Name = v
		case "type":
			c.Type = v
		case "primarykey":
			c.PrimaryKey = true
		case "notnull":
			c.NotNull = true
		case "default":
			c.Default, c.HasDefault = v, true
		case "unique", "uniqueindex":
			c.Unique = true
		case "foreignkey", "references", "many2many", "polymorphic":
			return c, false
		}
	}
	if c.PrimaryKey {
		c.NotNull = true
	}
	return c, true
}

func scalarType(e ast.Expr) bool {
	switch t := e.(type) {
	case *ast.Ident:
		return unicode.IsLower(rune(t.Name[0]))
	case *ast.SelectorExpr:
		return true
	case *ast.StarExpr:
		return scalarType(t.X)
	case *ast.ArrayType:
		if id, ok := t.Elt.(*ast.Ident); ok && id.Name == "byte" && t.Len == nil {
			return true
		}
	}
	return false
}

func exprString(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.SelectorExpr:
		return exprString(t.X) + "." + t.Sel.Name
	case *ast.StarExpr:
		return "*" + exprString(t.X)
	case *ast.ArrayType:
		return "[]" + exprString(t.Elt)
	case *ast.MapType:
		return "map[" + exprString(t.Key) + "]" + exprString(t.Value)
	}
	return "?"
}

// ormTables は SQL がないときに、ORM のモデルからテーブルを組み立てる。出どころはモデルのパッケージ。
func ormTables(g *graph.Graph) ([]Source, error) {
	byPkg := map[string][]ormModel{}
	var pkgs []string
	for _, m := range ormModels(g) {
		if _, ok := byPkg[m.pkg]; !ok {
			pkgs = append(pkgs, m.pkg)
		}
		byPkg[m.pkg] = append(byPkg[m.pkg], m)
	}
	sort.Strings(pkgs)
	var out []Source
	for _, pkg := range pkgs {
		md := newModel()
		for _, m := range byPkg[pkg] {
			k := DefaultSchema + "." + m.table
			if _, dup := md.tables[k]; dup {
				continue
			}
			t := &mtable{schema: DefaultSchema, name: m.table, file: m.node.Location.File, line: m.node.Location.StartLine}
			for _, c := range m.cols {
				t.addColumn(c, m.node.Location.File, m.node.Location.StartLine)
			}
			md.tables[k] = t
			md.order = append(md.order, k)
		}
		n, err := md.emit(g, pkg, graph.SchemaORM)
		if err != nil {
			return out, err
		}
		for _, m := range byPkg[pkg] {
			via := m.via
			if m.explicit {
				via = viaTableName
			}
			g.AddEdge(graph.Edge{From: m.node.ID, To: graph.TableID(pkg, DefaultSchema, m.table), Kind: graph.EdgeMapsTo, Data: graph.MapsToData{Via: via}})
		}
		out = append(out, Source{ID: pkg, Origin: graph.SchemaORM, Tables: n})
	}
	return out, nil
}

// mapTypes は、SQL から組み立てたテーブルと、ORM のモデルと sqlc の生成型を結ぶ。
func mapTypes(g *graph.Graph) {
	byName := map[string][]graph.Node{}
	for _, t := range g.NodesOfKind(graph.KindTable) {
		td, _ := graph.Data[*graph.TableData](t)
		if td == nil || td.Origin == graph.SchemaORM {
			continue
		}
		byName[td.Name] = append(byName[td.Name], t)
	}
	if len(byName) == 0 {
		return
	}
	for _, m := range ormModels(g) {
		via := m.via
		if m.explicit {
			via = viaTableName
		}
		for _, t := range byName[m.table] {
			g.AddEdge(graph.Edge{From: m.node.ID, To: t.ID, Kind: graph.EdgeMapsTo, Data: graph.MapsToData{Via: via}})
		}
	}
	// sqlc の生成型：テーブル名を単数にしてキャメルケースにした名前の struct
	for _, n := range g.NodesOfKind(graph.KindType) {
		f, ok := g.Node(n.Location.File)
		if !ok {
			continue
		}
		fd, _ := graph.Data[*graph.FileData](f)
		if fd == nil || fd.Generator != "sqlc" {
			continue
		}
		d, _ := graph.Data[*graph.DeclData](n)
		if d == nil || !strings.Contains(d.Source, "struct") {
			continue
		}
		for name, tables := range byName {
			if camel(singular(name)) == n.Name || camel(name) == n.Name {
				for _, t := range tables {
					g.AddEdge(graph.Edge{From: n.ID, To: t.ID, Kind: graph.EdgeMapsTo, Data: graph.MapsToData{Via: viaSqlc}})
				}
			}
		}
	}
}

// inferForeignKeys は、外部キー制約のない <名前>_id の列から、同じ出どころの <名前> の複数形のテーブルの主キー id への辺を、推定として張る。
func inferForeignKeys(g *graph.Graph) {
	type tableKey struct{ source, schema, name string }
	tables := map[tableKey]graph.Node{}
	for _, t := range g.NodesOfKind(graph.KindTable) {
		td, _ := graph.Data[*graph.TableData](t)
		tables[tableKey{td.Source, td.Schema, td.Name}] = t
	}
	for _, c := range g.NodesOfKind(graph.KindColumn) {
		cd, _ := graph.Data[*graph.ColumnData](c)
		base, ok := strings.CutSuffix(cd.Name, "_id")
		if !ok || base == "" || len(g.Outgoing(c.ID, graph.EdgeForeignKey)) > 0 {
			continue
		}
		t, ok := g.Node(cd.Table)
		if !ok {
			continue
		}
		td, _ := graph.Data[*graph.TableData](t)
		for _, name := range []string{plural(base), base} {
			ref, ok := tables[tableKey{td.Source, td.Schema, name}]
			if !ok {
				continue
			}
			rd, _ := graph.Data[*graph.TableData](ref)
			if len(rd.PrimaryKey) != 1 || rd.PrimaryKey[0] != "id" {
				continue
			}
			g.AddEdge(graph.Edge{From: c.ID, To: graph.ColumnID(rd.Source, rd.Schema, rd.Name, "id"), Kind: graph.EdgeForeignKey, Data: graph.ForeignKeyData{Inferred: true}})
			break
		}
	}
}

// snake は Go の名前をスネークケースにする（CustomerID → customer_id、HTTPServer → http_server）。
func snake(s string) string {
	rs := []rune(s)
	var sb strings.Builder
	for i, r := range rs {
		if unicode.IsUpper(r) {
			prevLower := i > 0 && (unicode.IsLower(rs[i-1]) || unicode.IsDigit(rs[i-1]))
			nextLower := i+1 < len(rs) && unicode.IsLower(rs[i+1])
			if i > 0 && (prevLower || (nextLower && unicode.IsUpper(rs[i-1]))) {
				sb.WriteByte('_')
			}
			sb.WriteRune(unicode.ToLower(r))
			continue
		}
		sb.WriteRune(r)
	}
	return sb.String()
}

// camel はスネークケースをキャメルケースにする（order_items → OrderItems、id → ID）。
func camel(s string) string {
	var sb strings.Builder
	for _, part := range strings.Split(s, "_") {
		if part == "" {
			continue
		}
		if part == "id" || part == "url" || part == "uuid" || part == "api" || part == "http" || part == "json" {
			sb.WriteString(strings.ToUpper(part))
			continue
		}
		sb.WriteString(strings.ToUpper(part[:1]) + part[1:])
	}
	return sb.String()
}

func isVowel(b byte) bool { return strings.IndexByte("aeiou", b) >= 0 }

// plural は英語の名詞の複数形の規則の一部で、テーブル名の慣習に使う。
func plural(s string) string {
	switch {
	case s == "":
		return s
	case strings.HasSuffix(s, "y") && len(s) > 1 && !isVowel(s[len(s)-2]):
		return s[:len(s)-1] + "ies"
	case strings.HasSuffix(s, "s") || strings.HasSuffix(s, "x") || strings.HasSuffix(s, "ch") || strings.HasSuffix(s, "sh"):
		return s + "es"
	}
	return s + "s"
}

// singular は plural の逆で、テーブル名から型の名前を作るのに使う。
func singular(s string) string {
	switch {
	case strings.HasSuffix(s, "ies") && len(s) > 3:
		return s[:len(s)-3] + "y"
	case strings.HasSuffix(s, "sses") || strings.HasSuffix(s, "xes") || strings.HasSuffix(s, "ches") || strings.HasSuffix(s, "shes"):
		return s[:len(s)-2]
	case strings.HasSuffix(s, "s") && !strings.HasSuffix(s, "ss"):
		return s[:len(s)-1]
	}
	return s
}
