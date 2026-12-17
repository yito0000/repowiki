package designdoc

import (
	"path"
	"slices"
	"sort"
	"strconv"
	"strings"

	sqlanalyze "github.com/yito0000/repowiki/internal/analyze/sql"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/output/render/block"
	"github.com/yito0000/repowiki/internal/output/render/mermaid"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

// DatabasePath は設計書「DB 設計」のページのパス。
const DatabasePath = "design/database.md"

// SplitTables は、テーブル定義書をテーブルごとのページに分けるテーブルの数の閾値。これを超えたら分ける。
const SplitTables = 30

// DatabaseInput は DB 設計のページの入力。
type DatabaseInput struct {
	Graph *graph.Graph
	Links Links
	// Sources はスキーマの出どころ。テーブルのない出どころは無視する。
	Sources []sqlanalyze.Source
	// Split は前回テーブルごとのページに分けた出どころ。テーブルが減っても分けたまま出す。
	Split []string
	// Frozen なら、記録にない出どころは閾値を超えても分けない（--frozen）。
	Frozen bool
	// MaxNodes は ER 図のテーブルの数の上限。0 なら DefaultMaxNodes。
	MaxNodes int
	// InferForeignKeys は推定の外部キーを点線で描くことを示す。
	InferForeignKeys bool
	// Descriptions はテーブルのノード ID ごとの用途の説明。Target はテーブルか列のノード ID。nil なら（--no-llm）コメントだけを載せる。
	Descriptions map[string][]llm.Block
	LLMBlock     func(from string, b llm.Block) block.Block
}

// dbSource は一つのデータベース（スキーマの出どころ）のテーブル。
type dbSource struct {
	src    sqlanalyze.Source
	tables []graph.Node
	split  bool
	// page はこの出どころのページのパス。tableDir はテーブルごとのページを置くディレクトリ。
	page, tableDir string
}

// Database は DB 設計のページを組み立てる。テーブルが一つもなければ nil を返す。
// 二つめの戻り値は、テーブルごとのページに分けた出どころ（pages.yaml の split_databases に記録する）。
func Database(in DatabaseInput) ([]*Page, []string) {
	var srcs []*dbSource
	recorded := map[string]bool{}
	for _, s := range in.Split {
		recorded[s] = true
	}
	byTable := map[string][]graph.Node{}
	for _, t := range in.Graph.NodesOfKind(graph.KindTable) {
		td, _ := graph.Data[*graph.TableData](t)
		byTable[td.Source] = append(byTable[td.Source], t)
	}
	for _, s := range in.Sources {
		ts := byTable[s.ID]
		if len(ts) == 0 {
			continue
		}
		srcs = append(srcs, &dbSource{src: s, tables: ts, split: recorded[s.ID] || (!in.Frozen && len(ts) > SplitTables)})
	}
	if len(srcs) == 0 {
		return nil, nil
	}
	multi := len(srcs) > 1
	used := map[string]bool{}
	for _, s := range srcs {
		if multi {
			slug := uniqueSlug(sourceSlug(s.src.ID), used)
			s.tableDir = "design/database/" + slug
			s.page = s.tableDir + "/index.md"
		} else {
			s.tableDir = "design/database"
			s.page = DatabasePath
		}
	}

	var pages []*Page
	var split []string
	if multi {
		p := &Page{Path: DatabasePath}
		p.heading(1, "DB 設計")
		var all []string
		for _, s := range srcs {
			all = append(all, s.tables[0].ID)
		}
		p.para("リポジトリには "+strconv.Itoa(len(srcs))+" つのスキーマの出どころがあり、別々のデータベースとして出どころごとのページに分ける。", all...)
		p.header("出どころ", "種類", "テーブルの数")
		for _, s := range srcs {
			var ev []string
			for _, t := range s.tables {
				ev = append(ev, t.ID)
			}
			p.row([]string{mdLink(code(s.src.ID), in.Links.Page(p.Path, s.page)), originLabel(s.src.Origin), strconv.Itoa(len(s.tables))}, ev...)
		}
		pages = append(pages, p)
	}
	for _, s := range srcs {
		pages = append(pages, sourcePages(in, s, multi)...)
		if s.split {
			split = append(split, s.src.ID)
		}
	}
	sort.Strings(split)
	return pages, split
}

// DecideSplit は、テーブルごとのページに分ける出どころを返す。前回の記録にあって今もテーブルのある出どころと、
// frozen でなければ、テーブルが SplitTables を超える出どころ。二つめの戻り値は、frozen のために分けなかった出どころ。
func DecideSplit(g *graph.Graph, sources []sqlanalyze.Source, recorded []string, frozen bool) ([]string, []string) {
	count := map[string]int{}
	for _, t := range g.NodesOfKind(graph.KindTable) {
		td, _ := graph.Data[*graph.TableData](t)
		count[td.Source]++
	}
	var split, held []string
	for _, s := range sources {
		switch {
		case count[s.ID] == 0:
		case slices.Contains(recorded, s.ID):
			split = append(split, s.ID)
		case count[s.ID] > SplitTables && frozen:
			held = append(held, s.ID)
		case count[s.ID] > SplitTables:
			split = append(split, s.ID)
		}
	}
	sort.Strings(split)
	return split, held
}

func originLabel(origin string) string {
	switch origin {
	case graph.SchemaMigrate:
		return "golang-migrate のマイグレーション"
	case graph.SchemaGoose:
		return "goose のマイグレーション"
	case graph.SchemaFile:
		return "スキーマ定義"
	case graph.SchemaORM:
		return "ORM のモデル"
	}
	return origin
}

// sourceSlug は出どころの ID をディレクトリ名にする。
func sourceSlug(id string) string {
	var sb strings.Builder
	for _, r := range strings.ToLower(id) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			sb.WriteRune(r)
		} else {
			sb.WriteByte('-')
		}
	}
	s := strings.Trim(sb.String(), "-")
	for strings.Contains(s, "--") {
		s = strings.ReplaceAll(s, "--", "-")
	}
	if s == "" {
		return "root"
	}
	return s
}

func uniqueSlug(s string, used map[string]bool) string {
	out := s
	for i := 2; used[out]; i++ {
		out = s + "-" + strconv.Itoa(i)
	}
	used[out] = true
	return out
}

// tablePagePath はテーブルごとのページのパス。
func (s *dbSource) tablePagePath(t graph.Node) string {
	td, _ := graph.Data[*graph.TableData](t)
	return s.tableDir + "/" + td.QualifiedName() + ".md"
}

// sourcePages は一つの出どころのページ（分けた場合はテーブルごとのページも）を組み立てる。
func sourcePages(in DatabaseInput, s *dbSource, multi bool) []*Page {
	g, l := in.Graph, in.Links
	p := &Page{Path: s.page}
	title := "DB 設計"
	if multi {
		title = "DB 設計：" + s.src.ID
	}
	p.heading(1, title)
	var all []string
	for _, t := range s.tables {
		all = append(all, t.ID)
	}
	text := originLabel(s.src.Origin) + " " + code(s.src.ID) + " から組み立てた " + strconv.Itoa(len(s.tables)) + " のテーブルの ER 図とテーブル定義書を示す。"
	switch s.src.Origin {
	case graph.SchemaMigrate, graph.SchemaGoose:
		text += "マイグレーション " + strconv.Itoa(len(s.src.Files)) + " 本の up 側を番号の順に適用した結果である。"
	case graph.SchemaORM:
		text += "SQL がないので、ORM のモデルの struct タグから組み立てた。"
	}
	p.para(text, all...)
	if n := len(s.src.Skipped); n > 0 {
		var where []string
		for _, sk := range s.src.Skipped[:min(n, maxListed)] {
			where = append(where, mdLink(code(path.Base(sk.File)+":"+strconv.Itoa(sk.Line)), l.Source(p.Path, sk.File, sk.Line)))
		}
		msg := "解釈できずに飛ばした文が " + strconv.Itoa(n) + " ある（" + strings.Join(where, "、")
		if n > maxListed {
			msg += " ほか " + strconv.Itoa(n-maxListed) + " 件"
		}
		p.para(msg+"）。関数、トリガー、ビュー、DO ブロックなどで、テーブル定義書には反映していない。", all...)
	}

	p.heading(2, "ER 図")
	erDiagram(p, in, s.tables, func(t graph.Node) string {
		// テーブル定義書を分けた場合だけ、テーブルのノードにそのページを付ける
		if s.split {
			return s.tablePagePath(t)
		}
		return ""
	})

	if !s.split {
		p.heading(2, "テーブル定義")
		for _, t := range s.tables {
			tableSection(p, in, t, 3)
		}
		return []*Page{p}
	}
	pages := []*Page{p}
	p.heading(2, "テーブル")
	p.header("テーブル", "列の数", "コメント")
	for _, t := range s.tables {
		td, _ := graph.Data[*graph.TableData](t)
		tp := &Page{Path: s.tablePagePath(t)}
		tp.heading(1, td.DisplayName())
		tableSection(tp, in, t, 0)
		pages = append(pages, tp)
		p.row([]string{mdLink(code(td.DisplayName()), l.Page(p.Path, tp.Path)), strconv.Itoa(len(columnsOf(g, t.ID))), td.Comment}, t.ID)
	}
	return pages
}

// columnsOf はテーブルの列を定義の順に返す。
func columnsOf(g *graph.Graph, table string) []graph.Node {
	var out []graph.Node
	for _, e := range g.Outgoing(table, graph.EdgeContains) {
		if n, ok := g.Node(e.To); ok && n.Kind == graph.KindColumn {
			out = append(out, n)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, _ := graph.Data[*graph.ColumnData](out[i])
		b, _ := graph.Data[*graph.ColumnData](out[j])
		return a.Position < b.Position
	})
	return out
}

func indexesOf(g *graph.Graph, table string) []graph.Node {
	var out []graph.Node
	for _, e := range g.Outgoing(table, graph.EdgeContains) {
		if n, ok := g.Node(e.To); ok && n.Kind == graph.KindIndex {
			out = append(out, n)
		}
	}
	return out
}

// foreignKeys は描いてよい外部キーの辺を返す。推定の辺は infer のときだけ含める。
func foreignKeys(g *graph.Graph, column string, infer bool) []graph.Edge {
	var out []graph.Edge
	for _, e := range g.Outgoing(column, graph.EdgeForeignKey) {
		if d, _ := graph.EdgeAttr[graph.ForeignKeyData](e); d.Inferred && !infer {
			continue
		}
		out = append(out, e)
	}
	return out
}

// erDiagram は ER 図を描く。テーブルが上限を超えたら、外部キーの参照の多い順に上限まで載せ、残りを図の下に並べる。
func erDiagram(p *Page, in DatabaseInput, tables []graph.Node, pageOf func(graph.Node) string) {
	g := in.Graph
	limit := in.MaxNodes
	if limit <= 0 {
		limit = DefaultMaxNodes
	}
	refs := map[string]int{}
	type rel struct {
		from, to graph.Node // テーブル
		col      graph.Node
		edge     graph.Edge
	}
	var rels []rel
	for _, t := range tables {
		for _, c := range columnsOf(g, t.ID) {
			for _, e := range foreignKeys(g, c.ID, in.InferForeignKeys) {
				to, ok := g.Node(e.To)
				if !ok {
					continue
				}
				cd, _ := graph.Data[*graph.ColumnData](to)
				rt, ok := g.Node(cd.Table)
				if !ok {
					continue
				}
				rels = append(rels, rel{from: t, to: rt, col: c, edge: e})
				refs[t.ID]++
				if rt.ID != t.ID {
					refs[rt.ID]++
				}
			}
		}
	}
	sorted := append([]graph.Node(nil), tables...)
	sort.SliceStable(sorted, func(i, j int) bool {
		if refs[sorted[i].ID] != refs[sorted[j].ID] {
			return refs[sorted[i].ID] > refs[sorted[j].ID]
		}
		return sorted[i].ID < sorted[j].ID
	})
	shown := sorted[:min(limit, len(sorted))]
	rest := sorted[len(shown):]
	inShown := map[string]bool{}
	var entities []mermaid.Entity
	var ev []string
	for _, t := range shown {
		inShown[t.ID] = true
		td, _ := graph.Data[*graph.TableData](t)
		e := mermaid.Entity{ID: t.ID, Label: td.DisplayName(), Page: pageOf(t)}
		for _, c := range columnsOf(g, t.ID) {
			cd, _ := graph.Data[*graph.ColumnData](c)
			key := ""
			if cd.PrimaryKey {
				key = "PK"
			}
			if len(foreignKeys(g, c.ID, in.InferForeignKeys)) > 0 {
				if key != "" {
					key += ", "
				}
				key += "FK"
			}
			if key != "" {
				e.Attributes = append(e.Attributes, mermaid.Attribute{Type: cd.Type, Name: cd.Name, Key: key})
			}
		}
		entities = append(entities, e)
		ev = append(ev, t.ID)
	}
	var relations []mermaid.Relation
	for _, r := range rels {
		if !inShown[r.from.ID] || !inShown[r.to.ID] {
			continue
		}
		d, _ := graph.EdgeAttr[graph.ForeignKeyData](r.edge)
		cd, _ := graph.Data[*graph.ColumnData](r.col)
		relations = append(relations, mermaid.Relation{From: r.from.ID, To: r.to.ID, Label: cd.Name, Optional: !cd.NotNull, Dotted: d.Inferred})
		ev = append(ev, r.col.ID, r.edge.To)
	}
	p.diagram(mermaid.ERDiagramOf(entities, relations), ev...)
	if in.InferForeignKeys {
		p.para("点線の関係は、外部キー制約ではなく列名（"+code("<テーブル名の単数形>_id")+"）から推定したものである。", ev...)
	}
	if len(rest) > 0 {
		var names, rev []string
		for _, t := range rest {
			td, _ := graph.Data[*graph.TableData](t)
			names = append(names, code(td.DisplayName()))
			rev = append(rev, t.ID)
		}
		p.para("図に載せていないテーブル（外部キーの参照の少ない "+strconv.Itoa(len(rest))+"）："+strings.Join(names, "、"), rev...)
	}
}

// tableSection はテーブル定義書の一つのテーブルを書く。level が 0 なら見出しを置かない（テーブルごとのページ）。
func tableSection(p *Page, in DatabaseInput, t graph.Node, level int) {
	g, l := in.Graph, in.Links
	td, _ := graph.Data[*graph.TableData](t)
	sub := level + 1
	if level == 0 {
		sub = 2
	} else {
		p.heading(level, td.DisplayName())
	}
	p.para("定義："+mdLink(code(t.Location.File), l.Source(p.Path, t.Location.File, t.Location.StartLine)), t.ID)
	if td.Comment != "" {
		p.para("コメント："+td.Comment, t.ID)
	}
	var columnBlocks []llm.Block
	for _, b := range in.Descriptions[t.ID] {
		if b.Target == t.ID && in.LLMBlock != nil {
			p.Blocks = append(p.Blocks, in.LLMBlock(p.Path, b))
		} else if b.Target != t.ID {
			columnBlocks = append(columnBlocks, b)
		}
	}
	var types, tev []string
	for _, e := range g.Incoming(t.ID, graph.EdgeMapsTo) {
		if n, ok := g.Node(e.From); ok {
			md, _ := graph.EdgeAttr[graph.MapsToData](e)
			label := mdLink(code(typeLabel(n)), l.Source(p.Path, n.Location.File, n.Location.StartLine))
			if md.Via != "" {
				label += "（" + md.Via + "）"
			}
			types = append(types, label)
			tev = append(tev, n.ID)
		}
	}
	if len(types) > 0 {
		p.para("対応する型："+strings.Join(types, "、"), append(tev, t.ID)...)
	}

	p.heading(sub, "列")
	p.header("列", "型", "NULL", "既定値", "キー", "コメント")
	for _, c := range columnsOf(g, t.ID) {
		cd, _ := graph.Data[*graph.ColumnData](c)
		null := "可"
		if cd.NotNull {
			null = "不可"
		}
		var keys []string
		ev := []string{c.ID}
		if cd.PrimaryKey {
			keys = append(keys, "PK")
		}
		for _, con := range td.Constraints {
			if con.Kind == "unique" && len(con.Columns) == 1 && con.Columns[0] == cd.Name {
				keys = append(keys, "UNIQUE")
			}
		}
		for _, e := range foreignKeys(g, c.ID, in.InferForeignKeys) {
			to, ok := g.Node(e.To)
			if !ok {
				continue
			}
			rd, _ := graph.Data[*graph.ColumnData](to)
			rt, _ := g.Node(rd.Table)
			rtd, _ := graph.Data[*graph.TableData](rt)
			label := "FK → " + code(rtd.DisplayName()+"."+rd.Name)
			if d, _ := graph.EdgeAttr[graph.ForeignKeyData](e); d.Inferred {
				label += "（推定）"
			}
			keys = append(keys, label)
			ev = append(ev, to.ID)
		}
		def := ""
		if cd.Default != "" {
			def = code(cd.Default)
		}
		p.row([]string{code(cd.Name), code(cd.Type), null, def, strings.Join(keys, "、"), cd.Comment}, ev...)
	}
	if len(columnBlocks) > 0 && in.LLMBlock != nil {
		p.heading(sub, "列の用途")
		for _, b := range columnBlocks {
			name := strings.TrimPrefix(b.Target, t.ID+".")
			lb := in.LLMBlock(p.Path, b)
			lb.Kind = block.Item
			lb.Text = code(name) + "：" + lb.Text
			p.Blocks = append(p.Blocks, lb)
		}
	}

	p.heading(sub, "インデックスと制約")
	p.header("名前", "種類", "列", "定義")
	if len(td.PrimaryKey) > 0 {
		p.row([]string{"", "主キー", codes(td.PrimaryKey), ""}, t.ID)
	}
	for _, con := range td.Constraints {
		kind, def := "", ""
		switch con.Kind {
		case "unique":
			kind = "一意制約"
		case "check":
			kind, def = "チェック制約", code(con.Expr)
		case "foreign-key":
			kind = "外部キー"
			def = "→ " + code(td.DisplayRef(con.RefTable))
			if len(con.RefColumns) > 0 {
				def += " (" + codes(con.RefColumns) + ")"
			}
			if con.OnDelete != "" {
				def += " ON DELETE " + con.OnDelete
			}
		}
		name := ""
		if con.Name != "" {
			name = code(con.Name)
		}
		p.row([]string{name, kind, codes(con.Columns), def}, t.ID)
	}
	for _, ix := range indexesOf(g, t.ID) {
		d, _ := graph.Data[*graph.IndexData](ix)
		kind := "インデックス"
		if d.Unique {
			kind = "一意インデックス"
		}
		var def []string
		if d.Method != "" {
			def = append(def, "USING "+d.Method)
		}
		if d.Where != "" {
			def = append(def, "WHERE "+code(d.Where))
		}
		p.row([]string{mdLink(code(d.Name), l.Source(p.Path, ix.Location.File, ix.Location.StartLine)), kind, codes(d.Columns), strings.Join(def, " ")}, ix.ID)
	}
}

// typeLabel は Go の型の表示名（パッケージ名.型名）を返す。
func typeLabel(n graph.Node) string {
	if d, ok := graph.Data[*graph.DeclData](n); ok {
		return path.Base(d.Package) + "." + n.Name
	}
	return n.Name
}
