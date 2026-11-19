package sql

import (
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
	// Parser は DDL のパーサ。nil なら PGParser。
	Parser DDLParser
}

// Analyze はリポジトリのマイグレーションかスキーマ定義を読み、テーブル、列、インデックスのノードと外部キーの辺を g に足す。
// SQL がなければ、g にある Go の型の struct タグ（gorm、db）からテーブルを組み立てる。
// どちらの場合も、ORM のモデルと sqlc の生成型からテーブルへの maps-to の辺と、列名から推定した外部キーの辺を張る。
func Analyze(opts Options, g *graph.Graph) (Result, error) {
	parser := opts.Parser
	if parser == nil {
		parser = PGParser{}
	}
	specs, contents, err := findSources(opts.RepoRoot, opts.OutDir)
	if err != nil {
		return Result{}, err
	}
	var res Result
	for _, spec := range specs {
		m := newModel()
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
	indexes map[string]*mindex // <スキーマ>.<インデックス名>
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
		if c.Name == name {
			return c
		}
	}
	return nil
}

func (t *mtable) addColumn(def ColumnDef, file string, line int) {
	if t.col(def.Name) != nil {
		return
	}
	c := &mcol{ColumnData: graph.ColumnData{Name: def.Name, Type: def.Type, NotNull: def.NotNull, Default: def.Default}, file: file, line: line}
	t.cols = append(t.cols, c)
	if def.PrimaryKey {
		t.pk = []string{def.Name}
	}
	if def.Unique {
		t.constraints = append(t.constraints, graph.Constraint{Kind: "unique", Columns: []string{def.Name}})
	}
	if def.References != nil {
		t.constraints = append(t.constraints, fkConstraint("", []string{def.Name}, def.References))
	}
	if def.Check != "" {
		t.constraints = append(t.constraints, graph.Constraint{Kind: "check", Expr: def.Check})
	}
}

func fkConstraint(name string, cols []string, r *Reference) graph.Constraint {
	return graph.Constraint{Kind: "foreign-key", Name: name, Columns: cols, RefTable: key(r.Table), RefColumns: r.Columns, OnDelete: r.OnDelete}
}

func (t *mtable) addConstraint(c Constraint) {
	switch c.Kind {
	case "primary-key":
		t.pk = c.Columns
	case "foreign-key":
		t.constraints = append(t.constraints, fkConstraint(c.Name, c.Columns, c.References))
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
		t := &mtable{schema: schemaOf(s.Table), name: s.Table.Name, file: file, line: s.Line}
		for _, c := range s.Columns {
			t.addColumn(c, file, s.Line)
		}
		for _, c := range s.Constraints {
			t.addConstraint(c)
		}
		m.tables[k] = t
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

func (m *model) alter(t *mtable, a AlterAction, file string, line int) {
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
		if c := t.col(a.Name); c != nil {
			c.Name = a.NewName
		}
		for i, p := range t.pk {
			if p == a.Name {
				t.pk[i] = a.NewName
			}
		}
		for i := range t.constraints {
			for j, col := range t.constraints[i].Columns {
				if col == a.Name {
					t.constraints[i].Columns[j] = a.NewName
				}
			}
		}
	case RenameTable:
		old := t.schema + "." + t.name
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
				to := graph.ColumnID(source, ref.schema, ref.name, refCols[i])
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
