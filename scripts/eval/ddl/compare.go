package main

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/yito0000/repowiki/internal/graph"
)

// Table は比較に使う一つのテーブルの形。正解（PostgreSQL のカタログ）と repowiki のパーサの結果を同じ形にそろえる。
type Table struct {
	Name    string // <スキーマ>.<テーブル>
	Columns []Column
	// PrimaryKey は主キーの列。Unique、Foreign、Indexes は並びをそろえた署名の集合。Checks は CHECK 制約の数。
	PrimaryKey []string
	Unique     []string
	Foreign    []string
	Checks     int
	Indexes    []string
}

// Column は列の形。Type と Default は Normalize の後の値。
type Column struct {
	Name    string
	Type    string
	NotNull bool
	Default string
}

// Mismatch は一つのテーブルの食い違い。Reasons は食い違った観点（column-set、type、not-null、default、primary-key、unique、foreign-key、check、index）。
type Mismatch struct {
	Table   string   `json:"table"`
	Reasons []string `json:"reasons"`
	Details []string `json:"details"`
}

// Comparison は一つの出どころの比較の結果。
type Comparison struct {
	// Truth は正解のテーブルの数。Missing はパーサが組み立てなかったテーブル、Extra は正解にないテーブル。
	Truth      int        `json:"truth"`
	Missing    []string   `json:"missing,omitempty"`
	Extra      []string   `json:"extra,omitempty"`
	Mismatches []Mismatch `json:"mismatches,omitempty"`
}

// Wrong は形を誤ったテーブルの数（食い違いのあるテーブルと、組み立てなかったテーブル）。
func (c Comparison) Wrong() int { return len(c.Mismatches) + len(c.Missing) }

// Rate は形を誤ったテーブルの割合（百分率）。
func (c Comparison) Rate() float64 {
	if c.Truth == 0 {
		return 0
	}
	return float64(c.Wrong()) * 100 / float64(c.Truth)
}

// Compare は正解とパーサの結果をテーブルごとに比べる。
func Compare(truth, parsed map[string]Table) Comparison {
	res := Comparison{Truth: len(truth)}
	for _, name := range sortedKeys(truth) {
		want := truth[name]
		got, ok := parsed[name]
		if !ok {
			res.Missing = append(res.Missing, name)
			continue
		}
		if m := compareTable(want, got); len(m.Reasons) > 0 {
			res.Mismatches = append(res.Mismatches, m)
		}
	}
	for _, name := range sortedKeys(parsed) {
		if _, ok := truth[name]; !ok {
			res.Extra = append(res.Extra, name)
		}
	}
	return res
}

func compareTable(want, got Table) Mismatch {
	m := Mismatch{Table: want.Name}
	add := func(reason, detail string) {
		if !contains(m.Reasons, reason) {
			m.Reasons = append(m.Reasons, reason)
		}
		m.Details = append(m.Details, reason+": "+detail)
	}
	gotCols := map[string]Column{}
	for _, c := range got.Columns {
		gotCols[c.Name] = c
	}
	wantNames := map[string]bool{}
	for _, w := range want.Columns {
		wantNames[w.Name] = true
		g, ok := gotCols[w.Name]
		if !ok {
			add("column-set", "missing column "+w.Name)
			continue
		}
		if w.Type != g.Type {
			add("type", fmt.Sprintf("%s: want %q, got %q", w.Name, w.Type, g.Type))
		}
		if w.NotNull != g.NotNull {
			add("not-null", fmt.Sprintf("%s: want %v, got %v", w.Name, w.NotNull, g.NotNull))
		}
		if w.Default != g.Default {
			add("default", fmt.Sprintf("%s: want %q, got %q", w.Name, w.Default, g.Default))
		}
	}
	for _, g := range got.Columns {
		if !wantNames[g.Name] {
			add("column-set", "extra column "+g.Name)
		}
	}
	if strings.Join(want.PrimaryKey, ",") != strings.Join(got.PrimaryKey, ",") {
		add("primary-key", fmt.Sprintf("want %v, got %v", want.PrimaryKey, got.PrimaryKey))
	}
	for _, s := range []struct {
		reason    string
		want, got []string
	}{{"unique", want.Unique, got.Unique}, {"foreign-key", want.Foreign, got.Foreign}, {"index", want.Indexes, got.Indexes}} {
		if d := setDiff(s.want, s.got); d != "" {
			add(s.reason, d)
		}
	}
	if want.Checks != got.Checks {
		add("check", fmt.Sprintf("want %d, got %d", want.Checks, got.Checks))
	}
	return m
}

func setDiff(want, got []string) string {
	var missing, extra []string
	for _, w := range want {
		if !contains(got, w) {
			missing = append(missing, w)
		}
	}
	for _, g := range got {
		if !contains(want, g) {
			extra = append(extra, g)
		}
	}
	if len(missing) == 0 && len(extra) == 0 {
		return ""
	}
	return fmt.Sprintf("missing %v, extra %v", missing, extra)
}

func contains(ss []string, s string) bool {
	for _, x := range ss {
		if x == s {
			return true
		}
	}
	return false
}

func sortedKeys(m map[string]Table) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// typeAliases は、書き方の違う同じ型を PostgreSQL の format_type の名前にそろえる。
var typeAliases = map[string]string{
	"int": "integer", "int4": "integer", "serial": "integer", "serial4": "integer",
	"int8": "bigint", "bigserial": "bigint", "serial8": "bigint",
	"int2": "smallint", "smallserial": "smallint", "serial2": "smallint",
	"bool": "boolean", "varchar": "character varying", "char": "character", "bpchar": "character",
	"float8": "double precision", "float": "double precision", "float4": "real", "decimal": "numeric",
	"timestamptz": "timestamp with time zone", "timestamp": "timestamp without time zone",
	"time": "time without time zone", "timetz": "time with time zone",
}

var (
	typeArgsRe = regexp.MustCompile(`^([a-z][a-z0-9_ ]*?)\s*(\(\s*[0-9 ,]+\))?((?:\[\])*)$`)
	spaceRe    = regexp.MustCompile(`\s+`)
)

// NormalizeType は型の書き方をそろえる。小文字にし、引用符と public. の前置きを外し、別名を正式な名前に替える。
// timestamp(3) with time zone のような修飾の位置の違いは、PostgreSQL の format_type の形に合わせる。
func NormalizeType(t string) string {
	t = strings.ToLower(strings.TrimSpace(t))
	t = strings.ReplaceAll(t, `"`, "")
	t = strings.TrimPrefix(t, "public.")
	t = spaceRe.ReplaceAllString(t, " ")
	t = strings.ReplaceAll(t, ", ", ",")
	m := typeArgsRe.FindStringSubmatch(t)
	if m == nil {
		return t
	}
	base, args, arr := strings.TrimSpace(m[1]), strings.ReplaceAll(m[2], " ", ""), m[3]
	if a, ok := typeAliases[base]; ok {
		base = a
	}
	// timestamp(3) with time zone は format_type では timestamp(3) with time zone、timestamptz(3) は同じ形にする
	for _, tz := range []string{"timestamp", "time"} {
		for _, suffix := range []string{" with time zone", " without time zone"} {
			if base == tz+suffix && args != "" {
				return tz + args + suffix + arr
			}
		}
	}
	return base + args + arr
}

var (
	// castRe は型の変換。引用符で囲んだ型の名前（::"steprunstatus"）とスキーマの前置き（::public.status）も含める。
	castRe    = regexp.MustCompile(`::(?:[a-z_][a-z0-9_]*\.)?(?:"[^"]+"|[a-z_][a-z0-9_ ]*)(\([0-9, ]*\))?(\[\])*`)
	nextvalRe = regexp.MustCompile(`^nextval\(`)
	// orderRe はインデックスの列の照合順序、演算子クラス、並びの指定（COLLATE "C"、text_pattern_ops、ASC、DESC、NULLS FIRST、NULLS LAST）。
	// カタログの列の一覧には現れないので、列の名前だけを残す。
	orderRe = regexp.MustCompile(`(?i)(\s+collate\s+("[^"]*"|\S+))?(\s+[a-z_]+_ops)?(\s+(asc|desc))?(\s+nulls\s+(first|last))?$`)
)

// NormalizeDefault は既定値の式の書き方をそろえる。型の変換（::text など）と外側の括弧を外し、
// 連番（nextval）と現在時刻（now()、CURRENT_TIMESTAMP）を一つの書き方にする。
func NormalizeDefault(d string) string {
	d = strings.ToLower(strings.TrimSpace(d))
	if d == "" || d == "null" {
		return ""
	}
	for {
		next := castRe.ReplaceAllString(d, "")
		if strings.HasPrefix(next, "(") && strings.HasSuffix(next, ")") && balanced(next[1:len(next)-1]) {
			next = next[1 : len(next)-1]
		}
		next = strings.TrimSpace(next)
		if next == d {
			break
		}
		d = next
	}
	switch {
	case d == "null":
		return ""
	case nextvalRe.MatchString(d):
		return "nextval"
	case d == "now()" || d == "current_timestamp" || d == "transaction_timestamp()":
		return "now()"
	}
	return d
}

func balanced(s string) bool {
	depth := 0
	for _, r := range s {
		switch r {
		case '(':
			depth++
		case ')':
			depth--
			if depth < 0 {
				return false
			}
		}
	}
	return depth == 0
}

// isSerial は、型が連番（serial など）で、既定値が nextval になることを示す。
func isSerial(t string) bool {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case "serial", "serial4", "bigserial", "serial8", "smallserial", "serial2":
		return true
	}
	return false
}

// ParsedTables は repowiki のパーサが組み立てた構造グラフから、一つの出どころのテーブルを比較の形にする。
func ParsedTables(g *graph.Graph, source string) map[string]Table {
	out := map[string]Table{}
	for _, n := range g.NodesOfKind(graph.KindTable) {
		td, ok := graph.Data[*graph.TableData](n)
		if !ok || td.Source != source {
			continue
		}
		t := Table{Name: td.QualifiedName(), PrimaryKey: td.PrimaryKey}
		var cols []graph.ColumnData
		for _, e := range g.Outgoing(n.ID, graph.EdgeContains) {
			c, ok := g.Node(e.To)
			if !ok {
				continue
			}
			switch d := c.Data.(type) {
			case *graph.ColumnData:
				cols = append(cols, *d)
			case *graph.IndexData:
				t.Indexes = append(t.Indexes, indexSig(d.Columns, d.Unique))
			}
		}
		sort.Slice(cols, func(i, j int) bool { return cols[i].Position < cols[j].Position })
		for _, c := range cols {
			def := NormalizeDefault(c.Default)
			if isSerial(c.Type) {
				def = "nextval"
			}
			t.Columns = append(t.Columns, Column{Name: c.Name, Type: NormalizeType(c.Type), NotNull: c.NotNull || isSerial(c.Type), Default: def})
		}
		for _, c := range td.Constraints {
			switch c.Kind {
			case "unique":
				t.Unique = append(t.Unique, strings.Join(c.Columns, ","))
			case "foreign-key":
				t.Foreign = append(t.Foreign, strings.Join(c.Columns, ",")+"->"+c.RefTable)
			case "check":
				t.Checks++
			}
		}
		sort.Strings(t.Unique)
		sort.Strings(t.Foreign)
		sort.Strings(t.Indexes)
		out[t.Name] = t
	}
	return out
}

// indexSig はインデックスの署名。式のインデックスの列は (expr) にそろえる。
func indexSig(cols []string, unique bool) string {
	var cs []string
	for _, c := range cols {
		c = orderRe.ReplaceAllString(strings.TrimSpace(c), "")
		c = strings.Trim(c, `"`)
		if strings.ContainsAny(c, "() ") {
			c = "(expr)"
		}
		cs = append(cs, c)
	}
	s := strings.Join(cs, ",")
	if unique {
		s += " unique"
	}
	return s
}
