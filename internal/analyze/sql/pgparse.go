package sql

import (
	"strings"
)

// PGParser は PostgreSQL の DDL を自前で読む DDLParser。
// テーブルの形に関わる文（CREATE TABLE、ALTER TABLE、CREATE INDEX、DROP、COMMENT ON）だけを解釈する。
// テーブルの形に関わらない文（BEGIN、SET、CREATE EXTENSION、INSERT など）は黙って読み飛ばし、
// 関数、トリガー、ビュー、DO ブロックなど、形に関わりうるが解釈しない文は Skipped に入れる。
type PGParser struct{}

var _ DDLParser = PGParser{}

type tokKind int

const (
	tIdent tokKind = iota
	tQIdent
	tString
	tNumber
	tPunct
)

type token struct {
	kind       tokKind
	text       string // tIdent は小文字にした名前、tQIdent と tString は中身
	start, end int
	line       int
}

// Parse は src を文に分けて読む。
func (PGParser) Parse(src []byte) ([]Stmt, []Skipped) {
	toks := tokenize(string(src))
	var stmts []Stmt
	var skipped []Skipped
	var cur []token
	flush := func() {
		if len(cur) == 0 {
			return
		}
		st := &stmt{src: string(src), toks: cur}
		s, ok := st.parse()
		switch {
		case s != nil:
			stmts = append(stmts, s)
			if st.partial {
				skipped = append(skipped, Skipped{Line: cur[0].line, Text: st.head()})
			}
		case !ok:
			skipped = append(skipped, Skipped{Line: cur[0].line, Text: st.head()})
		}
		cur = nil
	}
	for _, t := range toks {
		if t.kind == tPunct && t.text == ";" {
			flush()
			continue
		}
		cur = append(cur, t)
	}
	flush()
	return stmts, skipped
}

func tokenize(s string) []token {
	var out []token
	line := 1
	i := 0
	for i < len(s) {
		c := s[i]
		switch {
		case c == '\n':
			line++
			i++
		case c == ' ' || c == '\t' || c == '\r' || c == '\f':
			i++
		case c == '-' && i+1 < len(s) && s[i+1] == '-':
			for i < len(s) && s[i] != '\n' {
				i++
			}
		case c == '/' && i+1 < len(s) && s[i+1] == '*':
			depth := 0
			for i < len(s) {
				if strings.HasPrefix(s[i:], "/*") {
					depth++
					i += 2
					continue
				}
				if strings.HasPrefix(s[i:], "*/") {
					depth--
					i += 2
					if depth == 0 {
						break
					}
					continue
				}
				if s[i] == '\n' {
					line++
				}
				i++
			}
		case c == '\'' || ((c == 'E' || c == 'e') && i+1 < len(s) && s[i+1] == '\''):
			start, startLine := i, line
			if c != '\'' {
				i++
			}
			i++
			var sb strings.Builder
			for i < len(s) {
				if s[i] == '\'' {
					if i+1 < len(s) && s[i+1] == '\'' {
						sb.WriteByte('\'')
						i += 2
						continue
					}
					i++
					break
				}
				if s[i] == '\\' && c != '\'' && i+1 < len(s) {
					sb.WriteByte(s[i+1])
					i += 2
					continue
				}
				if s[i] == '\n' {
					line++
				}
				sb.WriteByte(s[i])
				i++
			}
			out = append(out, token{kind: tString, text: sb.String(), start: start, end: i, line: startLine})
		case c == '"':
			start, startLine := i, line
			i++
			var sb strings.Builder
			for i < len(s) {
				if s[i] == '"' {
					if i+1 < len(s) && s[i+1] == '"' {
						sb.WriteByte('"')
						i += 2
						continue
					}
					i++
					break
				}
				if s[i] == '\n' {
					line++
				}
				sb.WriteByte(s[i])
				i++
			}
			out = append(out, token{kind: tQIdent, text: sb.String(), start: start, end: i, line: startLine})
		case c == '$' && dollarTag(s[i:]) != "":
			tag := dollarTag(s[i:])
			start, startLine := i, line
			i += len(tag)
			end := strings.Index(s[i:], tag)
			body := ""
			if end < 0 {
				body = s[i:]
				i = len(s)
			} else {
				body = s[i : i+end]
				i += end + len(tag)
			}
			line += strings.Count(body, "\n")
			out = append(out, token{kind: tString, text: body, start: start, end: i, line: startLine})
		case isIdentStart(c):
			start := i
			for i < len(s) && isIdentPart(s[i]) {
				i++
			}
			out = append(out, token{kind: tIdent, text: strings.ToLower(s[start:i]), start: start, end: i, line: line})
		case c >= '0' && c <= '9':
			start := i
			for i < len(s) && (s[i] >= '0' && s[i] <= '9' || s[i] == '.' || s[i] == 'e' || s[i] == 'E') {
				i++
			}
			out = append(out, token{kind: tNumber, text: s[start:i], start: start, end: i, line: line})
		default:
			start := i
			if strings.HasPrefix(s[i:], "::") {
				i += 2
			} else {
				i++
			}
			out = append(out, token{kind: tPunct, text: s[start:i], start: start, end: i, line: line})
		}
	}
	return out
}

// dollarTag は $tag$ の形のドル記号の引用の始まりなら、その区切りを返す。
func dollarTag(s string) string {
	if len(s) < 2 || s[0] != '$' {
		return ""
	}
	for i := 1; i < len(s); i++ {
		if s[i] == '$' {
			return s[:i+1]
		}
		if !isIdentPart(s[i]) || (i == 1 && s[i] >= '0' && s[i] <= '9') {
			return ""
		}
	}
	return ""
}

func isIdentStart(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c >= 0x80
}

func isIdentPart(c byte) bool { return isIdentStart(c) || (c >= '0' && c <= '9') || c == '$' }

// stmt は一つの文のトークンを読む。
type stmt struct {
	src  string
	toks []token
	p    int
	// partial は、文の一部の操作を解釈できなかったことを示す（ALTER TABLE の未知の操作など）。
	partial bool
	// keepCase は、引用のない識別子の大文字と小文字を保つことを示す（MySQL）。
	keepCase bool
}

func (s *stmt) head() string {
	text := strings.Join(strings.Fields(s.src[s.toks[0].start:s.toks[len(s.toks)-1].end]), " ")
	if r := []rune(text); len(r) > 60 {
		return string(r[:60]) + "…"
	}
	return text
}

func (s *stmt) done() bool { return s.p >= len(s.toks) }

func (s *stmt) peek(words ...string) bool {
	for k, w := range words {
		if s.p+k >= len(s.toks) {
			return false
		}
		t := s.toks[s.p+k]
		if (t.kind != tIdent && t.kind != tPunct) || t.text != w {
			return false
		}
	}
	return true
}

func (s *stmt) accept(words ...string) bool {
	if s.peek(words...) {
		s.p += len(words)
		return true
	}
	return false
}

// name は識別子を一つ読む。
func (s *stmt) name() (string, bool) {
	if s.done() {
		return "", false
	}
	t := s.toks[s.p]
	if t.kind != tIdent && t.kind != tQIdent {
		return "", false
	}
	s.p++
	if s.keepCase && t.kind == tIdent {
		return s.src[t.start:t.end], true
	}
	return t.text, true
}

// qname はスキーマで修飾してもよい名前を読む。
func (s *stmt) qname() (QName, bool) {
	a, ok := s.name()
	if !ok {
		return QName{}, false
	}
	if s.accept(".") {
		b, ok := s.name()
		if !ok {
			return QName{}, false
		}
		return QName{Schema: a, Name: b}, true
	}
	return QName{Name: a}, true
}

// group は今の位置の括弧の中を、深さ 0 のコンマで区切ったトークンの列として返す。
func (s *stmt) group() ([][]token, bool) {
	if !s.accept("(") {
		return nil, false
	}
	var out [][]token
	var cur []token
	depth := 0
	for !s.done() {
		t := s.toks[s.p]
		s.p++
		if t.kind == tPunct {
			switch t.text {
			case "(", "[":
				depth++
			case ")", "]":
				if depth == 0 && t.text == ")" {
					if len(cur) > 0 {
						out = append(out, cur)
					}
					return out, true
				}
				depth--
			case ",":
				if depth == 0 {
					out = append(out, cur)
					cur = nil
					continue
				}
			}
		}
		cur = append(cur, t)
	}
	return nil, false
}

// rawText はトークンの列が占める元の文字列を、空白を一つにつめて返す。
func rawText(src string, toks []token) string {
	if len(toks) == 0 {
		return ""
	}
	return strings.Join(strings.Fields(src[toks[0].start:toks[len(toks)-1].end]), " ")
}

func (s *stmt) sub(toks []token) *stmt { return &stmt{src: s.src, toks: toks, keepCase: s.keepCase} }

// rest は今の位置から最後までのトークンを返す。
func (s *stmt) rest() []token { return s.toks[s.p:] }

// ignoredHeads は、テーブルの形に関わらないので数えずに読み飛ばす文の始まり。
var ignoredHeads = map[string]bool{
	"begin": true, "commit": true, "end": true, "start": true, "rollback": true, "set": true, "reset": true,
	"grant": true, "revoke": true, "insert": true, "update": true, "delete": true, "select": true, "with": true,
	"analyze": true, "vacuum": true, "lock": true, "truncate": true, "copy": true, "savepoint": true,
	"release": true, "notify": true, "values": true, "refresh": true, "reindex": true, "cluster": true,
}

// ignoredObjects は、CREATE、ALTER、DROP の対象のうち、テーブルの形に関わらないので数えずに読み飛ばすもの。
var ignoredObjects = map[string]bool{
	"extension": true, "schema": true, "sequence": true, "type": true, "domain": true, "role": true,
	"user": true, "collation": true, "publication": true, "subscription": true, "statistics": true,
}

// parse は文を読む。解釈しない文で Skipped に数えるべきものは ok を false にする。
func (s *stmt) parse() (Stmt, bool) {
	t := s.toks[0]
	if t.kind != tIdent {
		return nil, false
	}
	line := t.line
	if ignoredHeads[t.text] {
		return nil, true
	}
	s.p = 1
	switch t.text {
	case "create":
		s.accept("or", "replace")
		for s.accept("global") || s.accept("local") || s.accept("temporary") || s.accept("temp") || s.accept("unlogged") {
		}
		if !s.done() && ignoredObjects[s.toks[s.p].text] {
			return nil, true
		}
		if s.accept("table") {
			return s.createTable(line)
		}
		if s.accept("unique", "index") {
			return s.createIndex(line, true)
		}
		if s.accept("index") {
			return s.createIndex(line, false)
		}
		return nil, false
	case "alter":
		if !s.done() && ignoredObjects[s.toks[s.p].text] {
			return nil, true
		}
		if s.accept("table") {
			return s.alterTable(line)
		}
		return nil, false
	case "drop":
		if !s.done() && ignoredObjects[s.toks[s.p].text] {
			return nil, true
		}
		if s.accept("table") {
			s.accept("if", "exists")
			d := &DropTable{Line: line}
			for {
				q, ok := s.qname()
				if !ok {
					return nil, false
				}
				d.Tables = append(d.Tables, q)
				if !s.accept(",") {
					break
				}
			}
			return d, true
		}
		if s.accept("index") {
			s.accept("concurrently")
			s.accept("if", "exists")
			d := &DropIndex{Line: line}
			for {
				q, ok := s.qname()
				if !ok {
					return nil, false
				}
				d.Names = append(d.Names, q)
				if !s.accept(",") {
					break
				}
			}
			return d, true
		}
		return nil, false
	case "comment":
		return s.comment(line)
	}
	return nil, false
}

func (s *stmt) createTable(line int) (Stmt, bool) {
	ct := &CreateTable{Line: line}
	if s.accept("if", "not", "exists") {
		ct.IfNotExists = true
	}
	q, ok := s.qname()
	if !ok {
		return nil, false
	}
	ct.Table = q
	elems, ok := s.group()
	if !ok {
		return nil, false // AS SELECT、PARTITION OF、OF <型> は解釈しない
	}
	for _, e := range elems {
		if len(e) == 0 {
			continue
		}
		es := s.sub(e)
		switch {
		case es.peek("like"):
			s.partial = true
		case es.peek("constraint") || es.peek("primary") || es.peek("unique") || es.peek("foreign") || es.peek("check") || es.peek("exclude"):
			c, ok := es.tableConstraint()
			if !ok {
				s.partial = true
				continue
			}
			ct.Constraints = append(ct.Constraints, c)
		default:
			col, ok := es.columnDef()
			if !ok {
				s.partial = true
				continue
			}
			ct.Columns = append(ct.Columns, col)
		}
	}
	return ct, true
}

// columnKeywords は列の定義の中で型の終わりを示す制約の言葉。
var columnKeywords = map[string]bool{
	"constraint": true, "not": true, "null": true, "default": true, "primary": true, "unique": true,
	"references": true, "check": true, "generated": true, "collate": true,
}

func (s *stmt) columnDef() (ColumnDef, bool) {
	var c ColumnDef
	name, ok := s.name()
	if !ok {
		return c, false
	}
	c.Name = name
	start := s.p
	depth := 0
	for !s.done() {
		t := s.toks[s.p]
		if t.kind == tPunct && (t.text == "(" || t.text == "[") {
			depth++
		}
		if t.kind == tPunct && (t.text == ")" || t.text == "]") {
			depth--
		}
		if depth == 0 && t.kind == tIdent && columnKeywords[t.text] {
			break
		}
		s.p++
	}
	if s.p == start {
		return c, false
	}
	c.Type = strings.ToLower(rawText(s.src, s.toks[start:s.p]))
	for !s.done() {
		switch {
		case s.accept("constraint"):
			s.name()
		case s.accept("not", "null"):
			c.NotNull = true
		case s.accept("null"):
		case s.accept("default"):
			c.Default, c.HasDefault = s.exprUntil(columnKeywords), true
		case s.accept("primary", "key"):
			c.PrimaryKey, c.NotNull = true, true
		case s.accept("unique"):
			c.Unique = true
		case s.accept("references"):
			r, ok := s.reference()
			if !ok {
				return c, false
			}
			c.References = r
		case s.accept("check"):
			g, ok := s.parenText()
			if !ok {
				return c, false
			}
			c.Check = g
		case s.accept("generated"):
			s.exprUntil(columnKeywords)
		case s.accept("collate"):
			s.name()
		default:
			s.p++
		}
	}
	return c, true
}

// exprUntil は深さ 0 で stop の言葉が出るまでの式を返す。
func (s *stmt) exprUntil(stop map[string]bool) string {
	start := s.p
	depth := 0
	for !s.done() {
		t := s.toks[s.p]
		if t.kind == tPunct && t.text == "(" {
			depth++
		}
		if t.kind == tPunct && t.text == ")" {
			depth--
		}
		if depth == 0 && t.kind == tIdent && stop[t.text] {
			break
		}
		s.p++
	}
	return rawText(s.src, s.toks[start:s.p])
}

// parenText は括弧の中の文字列を返す。
func (s *stmt) parenText() (string, bool) {
	start := s.p
	if _, ok := s.group(); !ok {
		return "", false
	}
	inner := s.toks[start+1 : s.p-1]
	return rawText(s.src, inner), true
}

// names は括弧の中の名前の列を読む。
func (s *stmt) names() ([]string, bool) {
	g, ok := s.group()
	if !ok {
		return nil, false
	}
	var out []string
	for _, e := range g {
		if len(e) == 0 {
			return nil, false
		}
		if s.keepCase {
			out = append(out, s.myIndexColumn(e))
		} else if len(e) == 1 && (e[0].kind == tIdent || e[0].kind == tQIdent) {
			out = append(out, e[0].text)
		} else {
			out = append(out, rawText(s.src, e))
		}
	}
	return out, true
}

func (s *stmt) reference() (*Reference, bool) {
	q, ok := s.qname()
	if !ok {
		return nil, false
	}
	r := &Reference{Table: q}
	if s.peek("(") {
		cols, ok := s.names()
		if !ok {
			return nil, false
		}
		r.Columns = cols
	}
	for !s.done() {
		switch {
		case s.accept("on", "delete"):
			r.OnDelete = s.refAction()
		case s.accept("on", "update"):
			s.refAction()
		case s.accept("match"):
			s.name()
		case s.peek("deferrable") || s.peek("not", "deferrable") || s.peek("initially"):
			s.accept("not")
			s.p++
			if s.accept("deferred") || s.accept("immediate") {
			}
		default:
			return r, true
		}
	}
	return r, true
}

func (s *stmt) refAction() string {
	for _, a := range [][]string{{"no", "action"}, {"set", "null"}, {"set", "default"}, {"cascade"}, {"restrict"}} {
		if s.accept(a...) {
			return strings.ToUpper(strings.Join(a, " "))
		}
	}
	return ""
}

func (s *stmt) tableConstraint() (Constraint, bool) {
	var c Constraint
	if s.accept("constraint") {
		n, ok := s.name()
		if !ok {
			return c, false
		}
		c.Name = n
	}
	switch {
	case s.accept("primary", "key"):
		c.Kind = "primary-key"
		cols, ok := s.names()
		if !ok {
			return c, false
		}
		c.Columns = cols
	case s.accept("unique"):
		c.Kind = "unique"
		s.accept("nulls", "not", "distinct")
		s.accept("nulls", "distinct")
		cols, ok := s.names()
		if !ok {
			return c, false
		}
		c.Columns = cols
	case s.accept("foreign", "key"):
		c.Kind = "foreign-key"
		cols, ok := s.names()
		if !ok || !s.accept("references") {
			return c, false
		}
		r, ok := s.reference()
		if !ok {
			return c, false
		}
		c.Columns, c.References = cols, r
	case s.accept("check"):
		c.Kind = "check"
		e, ok := s.parenText()
		if !ok {
			return c, false
		}
		c.Expr = e
	default:
		return c, false
	}
	return c, true
}

func (s *stmt) createIndex(line int, unique bool) (Stmt, bool) {
	ci := &CreateIndex{Line: line, Unique: unique}
	s.accept("concurrently")
	s.accept("if", "not", "exists")
	if !s.peek("on") {
		n, ok := s.name()
		if !ok {
			return nil, false
		}
		ci.Name = n
	}
	if !s.accept("on") {
		return nil, false
	}
	s.accept("only")
	q, ok := s.qname()
	if !ok {
		return nil, false
	}
	ci.Table = q
	if s.accept("using") {
		m, _ := s.name()
		ci.Method = m
	}
	cols, ok := s.names()
	if !ok {
		return nil, false
	}
	ci.Columns = cols
	for !s.done() {
		switch {
		case s.accept("include"):
			s.group()
		case s.accept("where"):
			ci.Where = rawText(s.src, s.rest())
			s.p = len(s.toks)
		default:
			s.p++
		}
	}
	return ci, true
}

// alterIgnored は ALTER TABLE の操作のうち、テーブルの形に関わらないもの。
var alterIgnored = map[string]bool{
	"owner": true, "enable": true, "disable": true, "force": true, "no": true, "cluster": true,
	"replica": true, "validate": true, "set": true, "reset": true, "inherit": true,
}

func (s *stmt) alterTable(line int) (Stmt, bool) {
	at := &AlterTable{Line: line}
	s.accept("if", "exists")
	s.accept("only")
	q, ok := s.qname()
	if !ok {
		return nil, false
	}
	at.Table = q
	// 操作を深さ 0 のコンマで区切る
	var actions [][]token
	var cur []token
	depth := 0
	for _, t := range s.rest() {
		if t.kind == tPunct && t.text == "(" {
			depth++
		}
		if t.kind == tPunct && t.text == ")" {
			depth--
		}
		if depth == 0 && t.kind == tPunct && t.text == "," {
			actions = append(actions, cur)
			cur = nil
			continue
		}
		cur = append(cur, t)
	}
	actions = append(actions, cur)
	for _, a := range actions {
		if len(a) == 0 {
			s.partial = true
			continue
		}
		as := s.sub(a)
		act, known := as.alterAction()
		switch {
		case act != nil:
			at.Actions = append(at.Actions, *act)
		case !known:
			s.partial = true
		}
	}
	if len(at.Actions) == 0 && s.partial {
		s.partial = false
		return nil, false
	}
	return at, true
}

// alterAction は ALTER TABLE の一つの操作を読む。形に関わらない操作なら nil と true を返す。
func (s *stmt) alterAction() (*AlterAction, bool) {
	switch {
	case s.accept("add"):
		if s.peek("constraint") || s.peek("primary") || s.peek("unique") || s.peek("foreign") || s.peek("check") || s.peek("exclude") {
			c, ok := s.tableConstraint()
			if !ok {
				return nil, false
			}
			return &AlterAction{Kind: AddConstraint, Constraint: c}, true
		}
		s.accept("column")
		s.accept("if", "not", "exists")
		col, ok := s.columnDef()
		if !ok {
			return nil, false
		}
		return &AlterAction{Kind: AddColumn, Column: col}, true
	case s.accept("drop"):
		if s.accept("constraint") {
			s.accept("if", "exists")
			n, ok := s.name()
			if !ok {
				return nil, false
			}
			return &AlterAction{Kind: DropConstraint, Name: n}, true
		}
		s.accept("column")
		s.accept("if", "exists")
		n, ok := s.name()
		if !ok {
			return nil, false
		}
		return &AlterAction{Kind: DropColumn, Name: n}, true
	case s.accept("alter"):
		s.accept("column")
		n, ok := s.name()
		if !ok {
			return nil, false
		}
		switch {
		case s.accept("set", "not", "null"):
			return &AlterAction{Kind: SetNotNull, Name: n}, true
		case s.accept("drop", "not", "null"):
			return &AlterAction{Kind: DropNotNull, Name: n}, true
		case s.accept("set", "default"):
			return &AlterAction{Kind: SetDefault, Name: n, Value: rawText(s.src, s.rest())}, true
		case s.accept("drop", "default"):
			return &AlterAction{Kind: DropDefault, Name: n}, true
		case s.accept("set", "data", "type") || s.accept("type"):
			t := s.exprUntil(map[string]bool{"using": true, "collate": true})
			return &AlterAction{Kind: SetType, Name: n, Value: strings.ToLower(t)}, true
		case s.accept("set") || s.accept("reset"):
			return nil, true // SET STATISTICS、SET STORAGE など
		}
		return nil, false
	case s.accept("rename"):
		if s.accept("to") {
			n, ok := s.name()
			if !ok {
				return nil, false
			}
			return &AlterAction{Kind: RenameTable, NewName: n}, true
		}
		if s.accept("constraint") {
			return nil, true
		}
		s.accept("column")
		a, ok := s.name()
		if !ok || !s.accept("to") {
			return nil, false
		}
		b, ok := s.name()
		if !ok {
			return nil, false
		}
		return &AlterAction{Kind: RenameColumn, Name: a, NewName: b}, true
	}
	if !s.done() && alterIgnored[s.toks[s.p].text] {
		if s.peek("set", "schema") {
			return nil, false
		}
		return nil, true
	}
	return nil, false
}

func (s *stmt) comment(line int) (Stmt, bool) {
	if !s.accept("on") {
		return nil, false
	}
	var c *Comment
	switch {
	case s.accept("table"):
		q, ok := s.qname()
		if !ok {
			return nil, false
		}
		c = &Comment{Line: line, Table: q}
	case s.accept("column"):
		var parts []string
		for {
			n, ok := s.name()
			if !ok {
				return nil, false
			}
			parts = append(parts, n)
			if !s.accept(".") {
				break
			}
		}
		switch len(parts) {
		case 2:
			c = &Comment{Line: line, Table: QName{Name: parts[0]}, Column: parts[1]}
		case 3:
			c = &Comment{Line: line, Table: QName{Schema: parts[0], Name: parts[1]}, Column: parts[2]}
		default:
			return nil, false
		}
	default:
		return nil, true // ほかのオブジェクトのコメントはテーブルの形に関わらない
	}
	if !s.accept("is") {
		return nil, false
	}
	if s.accept("null") {
		return c, true
	}
	if s.done() || s.toks[s.p].kind != tString {
		return nil, false
	}
	c.Text = s.toks[s.p].text
	return c, true
}
