package sql

import (
	"strconv"
	"strings"

	"github.com/yito0000/repowiki/internal/graph"
)

// DefaultSchema はスキーマ名を書いていないテーブルのスキーマ。
const DefaultSchema = "public"

// Source はスキーマの出どころと、そこから組み立てたテーブルの数、解釈できずに飛ばした文。
type Source struct {
	ID     string
	Origin string
	// Files は適用した順のファイル。ORM のモデルでは空。
	Files   []string
	Tables  int
	Skipped []SkippedAt
}

// SkippedAt はファイルと行の付いた、飛ばした文。
type SkippedAt struct {
	File string
	Line int
	Text string
}

// Result はスキーマの解析の結果。
type Result struct {
	Sources []Source
}

// Options はスキーマの解析の設定。
type Options struct {
	RepoRoot, OutDir string
	// Parser は DDL のパーサ。nil なら、出どころの SQL の書き方から PGParser か MySQLParser を選ぶ。
	Parser DDLParser
}

// Analyze はリポジトリのマイグレーションかスキーマ定義を読み、テーブル、列、インデックスのノードと外部キーの辺を g に足す。
// SQL がなければ、g にある Go の型の struct タグ（gorm、db）からテーブルを組み立てる。
// どちらの場合も、ORM のモデルと sqlc の生成型からテーブルへの maps-to の辺と、列名から推定した外部キーの辺を張る。
func Analyze(opts Options, g *graph.Graph) (Result, error) {
	specs, contents, err := findSources(opts.RepoRoot, opts.OutDir)
	if err != nil {
		return Result{}, err
	}
	var res Result
	for _, spec := range specs {
		m := newModel()
		parser := opts.Parser
		if parser == nil {
			parser = PGParser{}
			// 固有の書き方は一部のマイグレーションにしか現れないことがあるので、出どころのファイルを合わせて判定する
			for _, f := range spec.files {
				if isMySQL(contents[f]) {
					parser, m.mysql = MySQLParser{}, true
					break
				}
			}
		}
		src := Source{ID: spec.id, Origin: spec.origin, Files: spec.files}
		for _, f := range spec.files {
			stmts, skipped := parser.Parse(contents[f])
			for _, s := range skipped {
				src.Skipped = append(src.Skipped, SkippedAt{File: f, Line: s.Line, Text: s.Text})
			}
			for _, s := range stmts {
				m.apply(f, s)
			}
		}
		n, err := m.emit(g, spec.id, spec.origin)
		if err != nil {
			return res, err
		}
		src.Tables = n
		res.Sources = append(res.Sources, src)
	}
	if len(specs) == 0 {
		srcs, err := ormTables(g)
		if err != nil {
			return res, err
		}
		res.Sources = append(res.Sources, srcs...)
	}
	mapTypes(g)
	inferForeignKeys(g)
	return res, nil
}

type mcol struct {
	graph.ColumnData
	file string
	line int
}

type mtable struct {
	schema, name string
	comment      string
	cols         []*mcol
	pk           []string
	constraints  []graph.Constraint
	file         string
	line         int
	// mysql は MySQL のテーブルであることを示す。列名の大文字と小文字を区別しない。
	mysql bool
}

type mindex struct {
	graph.IndexData
	schema, table string
	file          string
	line          int
}

// model はマイグレーションを順に適用しているテーブルの状態。
type model struct {
	tables  map[string]*mtable
	order   []string
	indexes map[string]*mindex // <スキーマ>.<インデックス名>。MySQL では <スキーマ>.<テーブル>.<インデックス名>
	// mysql は MySQL の出どころであることを示す。
	mysql bool
}

func newModel() *model {
	return &model{tables: map[string]*mtable{}, indexes: map[string]*mindex{}}
}

func key(q QName) string {
	if q.Schema == "" {
		q.Schema = DefaultSchema
	}
	return q.Schema + "." + q.Name
}

func schemaOf(q QName) string {
	if q.Schema == "" {
		return DefaultSchema
	}
	return q.Schema
}

func (m *model) table(q QName) *mtable { return m.tables[key(q)] }

func (t *mtable) col(name string) *mcol {
	for _, c := range t.cols {
		if c.Name == name || t.mysql && strings.EqualFold(c.Name, name) {
			return c
		}
	}
	return nil
}

// canon は列名を、テーブルの列の定義のとおりの綴りにする（MySQL）。
func (t *mtable) canon(name string) string {
	if t.mysql {
		if c := t.col(name); c != nil {
			return c.Name
		}
	}
	return name
}

func (t *mtable) canonAll(names []string) []string {
	if !t.mysql {
		return names
	}
	var out []string
	for _, n := range names {
		out = append(out, t.canon(n))
	}
	return out
}

func (t *mtable) addColumn(def ColumnDef, file string, line int) {
	if t.col(def.Name) != nil {
		return
	}
	c := &mcol{ColumnData: graph.ColumnData{Name: def.Name, Type: def.Type, NotNull: def.NotNull, Default: def.Default, Comment: def.Comment}, file: file, line: line}
	t.cols = append(t.cols, c)
	t.place(c, def)
	t.columnConstraints(def)
}

// place は、FIRST と AFTER の指定に従って列の位置を変える。指定がなければ変えない。
func (t *mtable) place(c *mcol, def ColumnDef) {
	if !def.First && def.After == "" {
		return
	}
	after := t.col(def.After)
	if !def.First && (after == nil || after == c) {
		return
	}
	var cols []*mcol
	if def.First {
		cols = append(cols, c)
	}
	for _, o := range t.cols {
		if o != c {
			cols = append(cols, o)
		}
		if !def.First && o == after {
			cols = append(cols, c)
		}
	}
	t.cols = cols
}

// columnConstraints は列の定義に書かれた制約をテーブルに足す。
func (t *mtable) columnConstraints(def ColumnDef) {
	if def.PrimaryKey {
		t.pk = []string{def.Name}
	}
	if def.Unique {
		t.constraints = append(t.constraints, graph.Constraint{Kind: "unique", Columns: []string{def.Name}})
	}
	if def.References != nil {
		t.constraints = append(t.constraints, fkConstraint("", []string{def.Name}, t.ref(def.References)))
	}
	if def.Check != "" {
		t.constraints = append(t.constraints, graph.Constraint{Kind: "check", Expr: def.Check})
	}
}

// ref は外部キーの参照先を返す。MySQL では、スキーマを書いていない参照先は同じスキーマのテーブルを指す。
func (t *mtable) ref(r *Reference) *Reference {
	if !t.mysql || r.Table.Schema != "" {
		return r
	}
	out := *r
	out.Table.Schema = t.schema
	return &out
}

func fkConstraint(name string, cols []string, r *Reference) graph.Constraint {
	return graph.Constraint{Kind: "foreign-key", Name: name, Columns: cols, RefTable: key(r.Table), RefColumns: r.Columns, OnDelete: r.OnDelete}
}

func (t *mtable) addConstraint(c Constraint) {
	c.Columns = t.canonAll(c.Columns)
	switch c.Kind {
	case "primary-key":
		t.pk = c.Columns
	case "foreign-key":
		t.constraints = append(t.constraints, fkConstraint(c.Name, c.Columns, t.ref(c.References)))
	default:
		t.constraints = append(t.constraints, graph.Constraint{Kind: c.Kind, Name: c.Name, Columns: c.Columns, Expr: c.Expr})
	}
}

func (m *model) apply(file string, s Stmt) {
	switch s := s.(type) {
	case *CreateTable:
		k := key(s.Table)
		if _, exists := m.tables[k]; exists {
			if s.IfNotExists {
				return
			}
		} else {
			m.order = append(m.order, k)
		}
		t := &mtable{schema: schemaOf(s.Table), name: s.Table.Name, comment: s.Comment, file: file, line: s.Line, mysql: m.mysql}
		for _, c := range s.Columns {
			t.addColumn(c, file, s.Line)
		}
		for _, c := range s.Constraints {
			t.addConstraint(c)
		}
		m.tables[k] = t
		for _, ix := range s.Indexes {
			m.addIndex(t, ix, file, s.Line)
		}
	case *AlterTable:
		t := m.table(s.Table)
		if t == nil {
			return
		}
		for _, a := range s.Actions {
			m.alter(t, a, file, s.Line)
		}
	case *CreateIndex:
		t := m.table(s.Table)
		if t == nil {
			return
		}
		if m.mysql {
			m.addIndex(t, IndexDef{Name: s.Name, Columns: s.Columns, Unique: s.Unique, Method: s.Method}, file, s.Line)
			return
		}
		name := s.Name
		if name == "" {
			name = t.name + "_" + strings.Join(identParts(s.Columns), "_") + "_idx"
		}
		m.indexes[t.schema+"."+name] = &mindex{IndexData: graph.IndexData{Name: name, Columns: s.Columns, Unique: s.Unique, Method: s.Method, Where: s.Where}, schema: t.schema, table: t.name, file: file, line: s.Line}
	case *DropTable:
		for _, q := range s.Tables {
			k := key(q)
			delete(m.tables, k)
			for ik, ix := range m.indexes {
				if ix.schema+"."+ix.table == k {
					delete(m.indexes, ik)
				}
			}
		}
	case *DropIndex:
		for _, q := range s.Names {
			delete(m.indexes, key(q))
		}
	case *Comment:
		t := m.table(s.Table)
		if t == nil {
			return
		}
		if s.Column == "" {
			t.comment = s.Text
		} else if c := t.col(s.Column); c != nil {
			c.Comment = s.Text
		}
	}
}

// addIndex は MySQL のインデックスを足す。名前がなければ先頭の列の名前にし、重なれば _2 から番号を付ける。
func (m *model) addIndex(t *mtable, def IndexDef, file string, line int) {
	var cols []string
	for _, c := range def.Columns {
		n := indexColumn(c)
		cols = append(cols, t.canon(n)+c[len(n):])
	}
	name := def.Name
	if name == "" && len(cols) > 0 {
		base := indexColumn(cols[0])
		if base == "" {
			base = "functional_index" // 先頭が式のインデックス
		}
		name = base
		for i := 2; m.indexes[m.indexKey(t, name)] != nil; i++ {
			name = base + "_" + strconv.Itoa(i)
		}
	}
	m.indexes[m.indexKey(t, name)] = &mindex{IndexData: graph.IndexData{Name: name, Columns: cols, Unique: def.Unique, Method: def.Method}, schema: t.schema, table: t.name, file: file, line: line}
}

// indexKey は MySQL のインデックスの鍵。インデックス名はテーブルの中で一意で、大文字と小文字を区別しない。
func (m *model) indexKey(t *mtable, name string) string {
	return t.schema + "." + t.name + "." + strings.ToLower(name)
}

// indexColumn は、インデックスの列の指定（name(20) DESC）から列名を返す。式なら空。
func indexColumn(spec string) string {
	if i := strings.IndexAny(spec, "( "); i >= 0 {
		return spec[:i]
	}
	return spec
}

// eachIndex は、MySQL のテーブル t のインデックスを渡す。
func (m *model) eachIndex(t *mtable, fn func(key string, ix *mindex)) {
	if !m.mysql {
		return
	}
	for k, ix := range m.indexes {
		if ix.schema == t.schema && ix.table == t.name {
			fn(k, ix)
		}
	}
}

// renameColumn は、列の名前と、主キー、制約、インデックスの中のその列の名前を変える。
func (m *model) renameColumn(t *mtable, old, name string) {
	if c := t.col(old); c != nil {
		c.Name = name
	}
	for i, p := range t.pk {
		if p == old {
			t.pk[i] = name
		}
	}
	for i := range t.constraints {
		for j, col := range t.constraints[i].Columns {
			if col == old {
				t.constraints[i].Columns[j] = name
			}
		}
	}
	m.eachIndex(t, func(_ string, ix *mindex) {
		for i, c := range ix.Columns {
			if indexColumn(c) == old {
				ix.Columns[i] = name + c[len(old):]
			}
		}
	})
	if !m.mysql {
		return
	}
	for _, o := range m.tables {
		for i := range o.constraints {
			c := &o.constraints[i]
			for j, rc := range c.RefColumns {
				if c.RefTable == t.schema+"."+t.name && strings.EqualFold(rc, old) {
					c.RefColumns[j] = name
				}
			}
		}
	}
}

func (m *model) alter(t *mtable, a AlterAction, file string, line int) {
	a.Name = t.canon(a.Name)
	switch a.Kind {
	case AddColumn:
		t.addColumn(a.Column, file, line)
	case DropColumn:
		var cols []*mcol
		for _, c := range t.cols {
			if c.Name != a.Name {
				cols = append(cols, c)
			}
		}
		t.cols = cols
		var cons []graph.Constraint
		for _, c := range t.constraints {
			if !contains(c.Columns, a.Name) {
				cons = append(cons, c)
			}
		}
		t.constraints = cons
		if contains(t.pk, a.Name) {
			t.pk = nil
		}
		// MySQL では、消した列はインデックスからも外れ、列がなくなったインデックスは消える
		m.eachIndex(t, func(k string, ix *mindex) {
			var cols []string
			for _, c := range ix.Columns {
				if indexColumn(c) != a.Name {
					cols = append(cols, c)
				}
			}
			if ix.Columns = cols; len(cols) == 0 {
				delete(m.indexes, k)
			}
		})
	case ModifyColumn:
		c := t.col(a.Name)
		if c == nil {
			return
		}
		if a.Column.Name != a.Name {
			m.renameColumn(t, a.Name, a.Column.Name)
		}
		c.Type, c.NotNull, c.Default, c.Comment = a.Column.Type, a.Column.NotNull, a.Column.Default, a.Column.Comment
		t.place(c, a.Column)
		t.columnConstraints(a.Column)
	case AddTableIndex:
		m.addIndex(t, a.Index, file, line)
	case DropTableIndex:
		k := m.indexKey(t, a.Name)
		if m.indexes[k] == nil {
			// 列の定義の UNIQUE は制約として持っており、MySQL での名前は列の名前になる
			var cons []graph.Constraint
			for _, c := range t.constraints {
				if c.Kind != "unique" || len(c.Columns) != 1 || !strings.EqualFold(c.Columns[0], a.Name) {
					cons = append(cons, c)
				}
			}
			t.constraints = cons
		}
		delete(m.indexes, k)
	case RenameTableIndex:
		k := m.indexKey(t, a.Name)
		if ix := m.indexes[k]; ix != nil {
			delete(m.indexes, k)
			ix.Name = a.NewName
			m.indexes[m.indexKey(t, a.NewName)] = ix
		}
	case DropPrimaryKey:
		t.pk = nil
	case SetTableComment:
		t.comment = a.Value
	case SetNotNull, DropNotNull, SetDefault, DropDefault, SetType:
		c := t.col(a.Name)
		if c == nil {
			return
		}
		switch a.Kind {
		case SetNotNull:
			c.NotNull = true
		case DropNotNull:
			c.NotNull = false
		case SetDefault:
			c.Default = a.Value
		case DropDefault:
			c.Default = ""
		case SetType:
			c.Type = a.Value
		}
	case AddConstraint:
		t.addConstraint(a.Constraint)
	case DropConstraint:
		var cons []graph.Constraint
		for _, c := range t.constraints {
			if c.Name != a.Name {
				cons = append(cons, c)
			}
		}
		t.constraints = cons
		if a.Name == t.name+"_pkey" {
			t.pk = nil
		}
	case RenameColumn:
		m.renameColumn(t, a.Name, a.NewName)
	case RenameTable:
		old := t.schema + "." + t.name
		var moved []*mindex
		m.eachIndex(t, func(k string, ix *mindex) {
			delete(m.indexes, k)
			moved = append(moved, ix)
		})
		t.name = a.NewName
		k := t.schema + "." + t.name
		delete(m.tables, old)
		m.tables[k] = t
		for i, o := range m.order {
			if o == old {
				m.order[i] = k
			}
		}
		for _, ix := range m.indexes {
			if ix.schema+"."+ix.table == old {
				ix.table = t.name
			}
		}
		for _, ix := range moved {
			ix.table = t.name
			m.indexes[m.indexKey(t, ix.Name)] = ix
		}
		if m.mysql {
			// MySQL は、名前を変えたテーブルを参照する外部キーも新しい名前に変える
			for _, o := range m.tables {
				for i := range o.constraints {
					if o.constraints[i].RefTable == old {
						o.constraints[i].RefTable = k
					}
				}
			}
		}
	}
}

// emit はテーブルを構造グラフに入れ、組み立てたテーブルの数を返す。
func (m *model) emit(g *graph.Graph, source, origin string) (int, error) {
	n := 0
	seen := map[string]bool{}
	for _, k := range m.order {
		t, ok := m.tables[k]
		if !ok || seen[k] {
			continue
		}
		seen[k] = true
		tid := graph.TableID(source, t.schema, t.name)
		td := &graph.TableData{Source: source, Origin: origin, Schema: t.schema, Name: t.name, Comment: t.comment, PrimaryKey: t.pk, Constraints: t.constraints}
		if t.mysql {
			td.Dialect = graph.DialectMySQL
		}
		if err := g.AddNode(graph.Node{ID: tid, Kind: graph.KindTable, Name: t.schema + "." + t.name, Location: graph.Location{File: t.file, StartLine: t.line}, Data: td}); err != nil {
			return n, err
		}
		n++
		for i, c := range t.cols {
			cd := c.ColumnData
			cd.Table, cd.Position = tid, i
			if contains(t.pk, cd.Name) {
				cd.PrimaryKey, cd.NotNull = true, true
			}
			cid := graph.ColumnID(source, t.schema, t.name, cd.Name)
			if err := g.AddNode(graph.Node{ID: cid, Kind: graph.KindColumn, Name: cd.Name, Location: graph.Location{File: c.file, StartLine: c.line}, Data: &cd}); err != nil {
				return n, err
			}
			g.AddEdge(graph.Edge{From: tid, To: cid, Kind: graph.EdgeContains})
		}
	}
	for _, ix := range sortedIndexes(m.indexes) {
		t, ok := m.tables[ix.schema+"."+ix.table]
		if !ok {
			continue
		}
		tid := graph.TableID(source, t.schema, t.name)
		d := ix.IndexData
		d.Table = tid
		id := graph.IndexID(source, ix.schema, ix.Name)
		if t.mysql {
			id = graph.IndexID(source, ix.schema, t.name+"."+ix.Name)
		}
		if err := g.AddNode(graph.Node{ID: id, Kind: graph.KindIndex, Name: ix.Name, Location: graph.Location{File: ix.file, StartLine: ix.line}, Data: &d}); err != nil {
			return n, err
		}
		g.AddEdge(graph.Edge{From: tid, To: id, Kind: graph.EdgeContains})
	}
	// 外部キー制約の辺
	for _, k := range m.order {
		t, ok := m.tables[k]
		if !ok {
			continue
		}
		for _, c := range t.constraints {
			if c.Kind != "foreign-key" {
				continue
			}
			ref, ok := m.tables[c.RefTable]
			if !ok {
				continue
			}
			refCols := c.RefColumns
			if len(refCols) == 0 {
				refCols = ref.pk
			}
			for i, col := range c.Columns {
				if i >= len(refCols) {
					break
				}
				from := graph.ColumnID(source, t.schema, t.name, col)
				to := graph.ColumnID(source, ref.schema, ref.name, ref.canon(refCols[i]))
				if _, ok := g.Node(from); !ok {
					continue
				}
				if _, ok := g.Node(to); !ok {
					continue
				}
				g.AddEdge(graph.Edge{From: from, To: to, Kind: graph.EdgeForeignKey, Data: graph.ForeignKeyData{Constraint: c.Name}})
			}
		}
	}
	return n, nil
}

func sortedIndexes(m map[string]*mindex) []*mindex {
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	sortStrings(keys)
	var out []*mindex
	for _, k := range keys {
		out = append(out, m[k])
	}
	return out
}

// identParts はインデックスの列の式から、既定の名前に使う識別子を取り出す。
func identParts(cols []string) []string {
	var out []string
	for _, c := range cols {
		f := strings.FieldsFunc(c, func(r rune) bool {
			return !(r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9')
		})
		if len(f) > 0 {
			out = append(out, f[len(f)-1])
		}
	}
	return out
}

func contains(ss []string, s string) bool {
	for _, x := range ss {
		if x == s {
			return true
		}
	}
	return false
}
