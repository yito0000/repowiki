package sql

import (
	"regexp"
	"strings"
)

// MySQLParser は MySQL と MariaDB の DDL を自前で読む DDLParser。
// 解釈する文の範囲と、読み飛ばす文の扱いは PGParser と同じ。
type MySQLParser struct{}

var _ DDLParser = MySQLParser{}

var (
	delimiterLine  = regexp.MustCompile(`(?i)^\s*delimiter\s+(\S+)\s*$`)
	statementBegin = regexp.MustCompile(`(?i)^\s*--\s*\+goose\s+statementbegin\b`)
	statementEnd   = regexp.MustCompile(`(?i)^\s*--\s*\+goose\s+statementend\b`)
)

// myChunk は文の区切り方の同じ部分。whole なら、中の ; で区切らずに一つの文として読む。
type myChunk struct {
	text  string
	line  int
	whole bool
}

// myChunks は src を、DELIMITER の行と goose の StatementBegin・StatementEnd で分ける。
func myChunks(src string) []myChunk {
	var out []myChunk
	var cur strings.Builder
	start, delim, whole := 1, ";", false
	flush := func(next int) {
		text := cur.String()
		cur.Reset()
		line := start
		start = next
		if delim == ";" {
			out = append(out, myChunk{text, line, whole})
			return
		}
		for _, part := range strings.Split(text, delim) {
			out = append(out, myChunk{part, line, true})
			line += strings.Count(part, "\n")
		}
	}
	for i, l := range strings.SplitAfter(src, "\n") {
		body := strings.TrimRight(l, "\r\n")
		switch m := delimiterLine.FindStringSubmatch(body); {
		case m != nil:
			flush(i + 2)
			delim = m[1]
		case statementBegin.MatchString(body):
			flush(i + 2)
			whole = true
		case statementEnd.MatchString(body):
			flush(i + 2)
			whole = false
		default:
			cur.WriteString(l)
		}
	}
	flush(0)
	return out
}

// Parse は src を文に分けて読む。
func (MySQLParser) Parse(src []byte) ([]Stmt, []Skipped) {
	var stmts []Stmt
	var skipped []Skipped
	for _, ch := range myChunks(string(src)) {
		var cur []token
		flush := func() {
			for len(cur) > 0 && cur[len(cur)-1].kind == tPunct && cur[len(cur)-1].text == ";" {
				cur = cur[:len(cur)-1]
			}
			if len(cur) == 0 {
				return
			}
			s := &stmt{src: ch.text, toks: cur, keepCase: true}
			got, ok := s.parseMySQL()
			stmts = append(stmts, got...)
			if !ok || s.partial {
				skipped = append(skipped, Skipped{Line: cur[0].line, Text: s.head()})
			}
			cur = nil
		}
		for _, t := range tokenizeMySQL(ch.text, ch.line) {
			if !ch.whole && t.kind == tPunct && t.text == ";" {
				flush()
				continue
			}
			cur = append(cur, t)
		}
		flush()
	}
	return stmts, skipped
}

// tokenizeMySQL は MySQL の字句を切り出す。バッククォートは識別子、" は文字列で、# もコメントを始める。
// バージョンを指定するコメント（/*!40101 ... */）は、ふつうのコメントと同じに捨てる。
func tokenizeMySQL(s string, line int) []token {
	var out []token
	i := 0
	skipLine := func() {
		for i < len(s) && s[i] != '\n' {
			i++
		}
	}
	for i < len(s) {
		c := s[i]
		start, startLine := i, line
		switch {
		case c == '\n':
			line++
			i++
		case c == ' ' || c == '\t' || c == '\r' || c == '\f':
			i++
		case c == '#':
			skipLine()
		case strings.HasPrefix(s[i:], "--") && (i+2 == len(s) || s[i+2] <= ' '):
			skipLine()
		case strings.HasPrefix(s[i:], "/*"):
			end := strings.Index(s[i+2:], "*/")
			if end < 0 {
				end = len(s)
			} else {
				end += i + 4
			}
			line += strings.Count(s[i:end], "\n")
			i = end
		case c == '\'' || c == '"' || c == '`':
			i++
			var sb strings.Builder
			for i < len(s) {
				if s[i] == c {
					if i+1 < len(s) && s[i+1] == c {
						sb.WriteByte(c)
						i += 2
						continue
					}
					i++
					break
				}
				if s[i] == '\\' && c != '`' && i+1 < len(s) {
					i++
					if s[i] == 'n' {
						sb.WriteByte('\n')
						i++
						continue
					}
				}
				if s[i] == '\n' {
					line++
				}
				sb.WriteByte(s[i])
				i++
			}
			kind := tString
			if c == '`' {
				kind = tQIdent
			}
			out = append(out, token{kind: kind, text: sb.String(), start: start, end: i, line: startLine})
		case isIdentStart(c):
			for i < len(s) && isIdentPart(s[i]) {
				i++
			}
			out = append(out, token{kind: tIdent, text: strings.ToLower(s[start:i]), start: start, end: i, line: line})
		case c >= '0' && c <= '9':
			for i < len(s) && (isIdentPart(s[i]) || s[i] == '.') {
				i++
			}
			out = append(out, token{kind: tNumber, text: s[start:i], start: start, end: i, line: line})
		default:
			i++
			out = append(out, token{kind: tPunct, text: s[start:i], start: start, end: i, line: line})
		}
	}
	return out
}

// myIgnoredHeads は、PostgreSQL と共通の ignoredHeads のほかに、数えずに読み飛ばす文の始まり。
var myIgnoredHeads = map[string]bool{
	"use": true, "unlock": true, "show": true, "flush": true, "replace": true, "optimize": true,
	"repair": true, "explain": true, "describe": true, "load": true,
}

// parseMySQL は文を読む。解釈しない文で Skipped に数えるべきものは ok を false にする。
func (s *stmt) parseMySQL() ([]Stmt, bool) {
	t := s.toks[0]
	if t.kind != tIdent {
		return nil, false
	}
	line := t.line
	if ignoredHeads[t.text] || myIgnoredHeads[t.text] {
		return nil, true
	}
	one := func(st Stmt, ok bool) ([]Stmt, bool) {
		if st == nil {
			return nil, ok
		}
		return []Stmt{st}, ok
	}
	ignored := func() bool {
		return s.peek("database") || (!s.done() && s.toks[s.p].kind == tIdent && ignoredObjects[s.toks[s.p].text])
	}
	s.p = 1
	switch t.text {
	case "create":
		s.accept("or", "replace")
		s.accept("temporary")
		if ignored() {
			return nil, true
		}
		if s.accept("table") {
			return one(s.myCreateTable(line))
		}
		unique := s.accept("unique")
		method := s.indexKind()
		if s.accept("index") {
			return one(s.myCreateIndex(line, unique, method))
		}
	case "alter":
		if ignored() {
			return nil, true
		}
		s.accept("ignore")
		if s.accept("table") {
			return one(s.myAlterTable(line))
		}
	case "drop":
		if ignored() {
			return nil, true
		}
		s.accept("temporary")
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
					return []Stmt{d}, true
				}
			}
		}
		if s.accept("index") {
			s.accept("if", "exists")
			n, ok := s.name()
			if !ok || !s.accept("on") {
				return nil, false
			}
			q, ok := s.qname()
			if !ok {
				return nil, false
			}
			return []Stmt{&AlterTable{Line: line, Table: q, Actions: []AlterAction{dropIndexAction(n)}}}, true
		}
	case "rename":
		if !s.accept("table") && !s.accept("tables") {
			return nil, s.peek("user")
		}
		var out []Stmt
		for {
			from, ok := s.qname()
			if !ok || !s.accept("to") {
				return out, false
			}
			to, ok := s.qname()
			if !ok {
				return out, false
			}
			out = append(out, &AlterTable{Line: line, Table: from, Actions: []AlterAction{{Kind: RenameTable, NewName: to.Name}}})
			if !s.accept(",") {
				return out, true
			}
		}
	}
	return nil, false
}

func dropIndexAction(name string) AlterAction {
	if strings.EqualFold(name, "primary") {
		return AlterAction{Kind: DropPrimaryKey}
	}
	return AlterAction{Kind: DropTableIndex, Name: name}
}

// indexKind は FULLTEXT と SPATIAL を読む。
func (s *stmt) indexKind() string {
	for _, k := range []string{"fulltext", "spatial"} {
		if s.accept(k) {
			return k
		}
	}
	return ""
}

func (s *stmt) myCreateTable(line int) (Stmt, bool) {
	ct := &CreateTable{Line: line, IfNotExists: s.accept("if", "not", "exists")}
	q, ok := s.qname()
	if !ok {
		return nil, false
	}
	ct.Table = q
	elems, ok := s.group()
	if !ok {
		return nil, false // LIKE と AS SELECT は解釈しない
	}
	for _, e := range elems {
		es := s.sub(e)
		if es.atTableElement() {
			c, ix, ok := es.tableElement()
			switch {
			case !ok:
				s.partial = true
			case ix != nil:
				ct.Indexes = append(ct.Indexes, *ix)
			default:
				ct.Constraints = append(ct.Constraints, *c)
			}
			continue
		}
		col, ok := es.myColumnDef()
		if !ok {
			s.partial = true
			continue
		}
		ct.Columns = append(ct.Columns, col)
	}
	if len(ct.Columns) == 0 {
		return nil, false // (LIKE other) など
	}
	ct.Comment, _ = s.tableComment()
	return ct, true
}

// tableComment は、残りのテーブルオプションから COMMENT を読む。
func (s *stmt) tableComment() (string, bool) {
	depth := 0
	for ; !s.done(); s.p++ {
		switch t := s.toks[s.p]; {
		case t.kind == tPunct && t.text == "(":
			depth++
		case t.kind == tPunct && t.text == ")":
			depth--
		case depth == 0 && s.peek("partition"):
			return "", false
		case depth == 0 && s.peek("comment"):
			s.p++
			s.accept("=")
			if !s.done() && s.toks[s.p].kind == tString {
				return s.toks[s.p].text, true
			}
		}
	}
	return "", false
}

// atTableElement は、列ではなくキーか制約の定義の始まりかを返す。
func (s *stmt) atTableElement() bool {
	for _, w := range []string{"constraint", "primary", "unique", "foreign", "check", "key", "index", "fulltext", "spatial"} {
		if s.peek(w) {
			return true
		}
	}
	return false
}

// tableElement は、テーブル定義の中のキーか制約を読む。一意制約は MySQL ではインデックスなので、インデックスとして返す。
func (s *stmt) tableElement() (*Constraint, *IndexDef, bool) {
	name := ""
	if s.accept("constraint") && !s.atTableElement() {
		n, ok := s.name()
		if !ok {
			return nil, nil, false
		}
		name = n
	}
	switch {
	case s.accept("primary", "key"):
		_, _, cols, ok := s.indexBody()
		return &Constraint{Kind: "primary-key", Name: name, Columns: cols}, nil, ok
	case s.accept("foreign", "key"):
		s.accept("if", "not", "exists")
		n, _, cols, ok := s.indexBody()
		if !ok || !s.accept("references") {
			return nil, nil, false
		}
		r, ok := s.reference()
		if name == "" {
			name = n
		}
		return &Constraint{Kind: "foreign-key", Name: name, Columns: cols, References: r}, nil, ok
	case s.accept("check"):
		e, ok := s.parenText()
		return &Constraint{Kind: "check", Name: name, Expr: e}, nil, ok
	}
	unique := s.accept("unique")
	kind := s.indexKind()
	if !s.accept("key") {
		s.accept("index")
	}
	s.accept("if", "not", "exists")
	n, method, cols, ok := s.indexBody()
	if n == "" {
		n = name
	}
	if kind != "" {
		method = kind
	}
	return nil, &IndexDef{Name: n, Columns: cols, Unique: unique, Method: method}, ok
}

// indexBody は [名前] [USING 方式] (列, ...) [USING 方式] を読む。
func (s *stmt) indexBody() (name, method string, cols []string, ok bool) {
	if !s.peek("(") && !s.peek("using") {
		if name, ok = s.name(); !ok {
			return
		}
	}
	method = s.using()
	if cols, ok = s.names(); !ok {
		return
	}
	if m := s.using(); m != "" {
		method = m
	}
	return name, method, cols, true
}

func (s *stmt) using() string {
	if s.accept("using") {
		n, _ := s.name()
		return strings.ToLower(n)
	}
	return ""
}

var myTypeModifiers = map[string]bool{"unsigned": true, "signed": true, "zerofill": true, "precision": true, "varying": true}

func (s *stmt) myColumnDef() (ColumnDef, bool) {
	var c ColumnDef
	name, ok := s.name()
	if !ok {
		return c, false
	}
	c.Name = name
	start := s.p
	if s.done() || s.toks[s.p].kind != tIdent {
		return c, false
	}
	s.p++
	if s.toks[start].text == "national" || s.toks[start].text == "long" {
		if s.peek("varchar") || s.peek("char") || s.peek("varbinary") {
			s.p++
		}
	}
	for !s.done() {
		if s.peek("(") {
			if _, ok := s.group(); !ok {
				return c, false
			}
		} else if t := s.toks[s.p]; t.kind == tIdent && myTypeModifiers[t.text] {
			s.p++
		} else {
			break
		}
	}
	c.Type = s.typeText(start)
	onUpdate, auto := "", false
	for !s.done() {
		switch {
		case s.accept("not", "null"):
			c.NotNull = true
		case s.accept("null"):
		case s.accept("default"):
			c.Default, c.HasDefault = s.value(), true
		case s.accept("on", "update"):
			onUpdate = s.value()
		case s.accept("auto_increment"):
			auto = true
		case s.accept("primary", "key"), s.accept("key"):
			c.PrimaryKey, c.NotNull = true, true
		case s.accept("unique"):
			s.accept("key")
			c.Unique = true
		case s.accept("comment"):
			if s.done() || s.toks[s.p].kind != tString {
				return c, false
			}
			c.Comment = s.toks[s.p].text
			s.p++
		case s.accept("character", "set"), s.accept("charset"), s.accept("collate"):
			s.accept("=")
			s.p++
		case s.accept("as"):
			if _, ok := s.group(); !ok {
				return c, false
			}
		case s.accept("references"):
			r, ok := s.reference()
			if !ok {
				return c, false
			}
			c.References = r
		case s.accept("constraint"):
			if !s.peek("check") {
				s.name()
			}
		case s.accept("check"):
			e, ok := s.parenText()
			if !ok {
				return c, false
			}
			c.Check = e
		case s.accept("first"):
			c.First = true
		case s.accept("after"):
			n, ok := s.name()
			if !ok {
				return c, false
			}
			c.After = n
		default:
			s.p++ // INVISIBLE、VIRTUAL、STORED、GENERATED ALWAYS など
		}
	}
	if auto {
		c.Default, c.HasDefault = "AUTO_INCREMENT", true
	}
	if onUpdate != "" {
		c.Default, c.HasDefault = strings.TrimSpace(c.Default+" ON UPDATE "+onUpdate), true
	}
	return c, true
}

// typeText は型の文字列を返す。型の名前は小文字にし、ENUM と SET の値は元のままにする。
func (s *stmt) typeText(start int) string {
	var sb strings.Builder
	end := s.toks[start].start
	for _, t := range s.toks[start:s.p] {
		if gap := s.src[end:t.start]; gap != "" {
			sb.WriteByte(' ')
		}
		text := s.src[t.start:t.end]
		if t.kind == tIdent {
			text = strings.ToLower(text)
		}
		sb.WriteString(text)
		end = t.end
	}
	return sb.String()
}

// value は、既定値などの一つの値（リテラル、括弧で囲んだ式、CURRENT_TIMESTAMP(6) の形の呼び出し）を返す。
func (s *stmt) value() string {
	start := s.p
	if !s.accept("-") {
		s.accept("+")
	}
	if s.peek("(") {
		s.group()
		return rawText(s.src, s.toks[start:s.p])
	}
	if s.done() {
		return rawText(s.src, s.toks[start:s.p])
	}
	first := s.toks[s.p]
	s.p++
	switch {
	case first.kind == tIdent && s.peek("("):
		s.group()
	case first.kind == tIdent && !s.done() && s.toks[s.p].kind == tString:
		s.p++ // b'0' や _utf8mb4'x'
	}
	return rawText(s.src, s.toks[start:s.p])
}

func (s *stmt) myCreateIndex(line int, unique bool, kind string) (Stmt, bool) {
	s.accept("if", "not", "exists")
	n, ok := s.name()
	if !ok {
		return nil, false
	}
	method := s.using()
	if !s.accept("on") {
		return nil, false
	}
	q, ok := s.qname()
	if !ok {
		return nil, false
	}
	cols, ok := s.names()
	if !ok {
		return nil, false
	}
	if m := s.using(); m != "" {
		method = m
	}
	if kind != "" {
		method = kind
	}
	return &CreateIndex{Line: line, Name: n, Table: q, Columns: cols, Unique: unique, Method: method}, true
}

func (s *stmt) myAlterTable(line int) (Stmt, bool) {
	s.accept("if", "exists")
	q, ok := s.qname()
	if !ok {
		return nil, false
	}
	at := &AlterTable{Line: line, Table: q}
	for _, a := range splitTop(s.rest()) {
		if len(a) == 0 {
			s.partial = true
			continue
		}
		acts, known := s.sub(a).myAlterAction()
		at.Actions = append(at.Actions, acts...)
		if !known {
			s.partial = true
		}
	}
	if len(at.Actions) == 0 && s.partial {
		s.partial = false
		return nil, false
	}
	return at, true
}

// splitTop はトークンの列を深さ 0 のコンマで区切る。
func splitTop(toks []token) [][]token {
	var out [][]token
	var cur []token
	depth := 0
	for _, t := range toks {
		if t.kind == tPunct {
			switch t.text {
			case "(":
				depth++
			case ")":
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
	return append(out, cur)
}

// myAlterIgnored は ALTER TABLE の操作のうち、テーブルの形に関わらないもの。
var myAlterIgnored = map[string]bool{
	"partition": true, "remove": true, "reorganize": true, "truncate": true, "coalesce": true, "exchange": true,
	"analyze": true, "optimize": true, "rebuild": true, "repair": true, "discard": true, "import": true,
	"enable": true, "disable": true, "force": true, "order": true, "convert": true, "default": true,
	"engine": true, "auto_increment": true, "charset": true, "character": true, "collate": true, "row_format": true,
	"algorithm": true, "lock": true, "with": true, "without": true, "nowait": true, "wait": true,
}

// myAlterAction は ALTER TABLE の一つの操作を読む。形に関わらない操作なら空と true を返す。
func (s *stmt) myAlterAction() ([]AlterAction, bool) {
	one := func(a AlterAction, ok bool) ([]AlterAction, bool) {
		if !ok {
			return nil, false
		}
		return []AlterAction{a}, true
	}
	switch {
	case s.accept("add"):
		if s.peek("partition") {
			return nil, true
		}
		if s.atTableElement() {
			c, ix, ok := s.tableElement()
			if !ok {
				return nil, false
			}
			if ix != nil {
				return one(AlterAction{Kind: AddTableIndex, Index: *ix}, true)
			}
			return one(AlterAction{Kind: AddConstraint, Constraint: *c}, true)
		}
		s.accept("column")
		s.accept("if", "not", "exists")
		if !s.peek("(") {
			col, ok := s.myColumnDef()
			return one(AlterAction{Kind: AddColumn, Column: col}, ok)
		}
		elems, ok := s.group()
		var out []AlterAction
		for _, e := range elems {
			col, colOK := s.sub(e).myColumnDef()
			if !colOK {
				ok = false
				continue
			}
			out = append(out, AlterAction{Kind: AddColumn, Column: col})
		}
		return out, ok
	case s.accept("modify"):
		s.accept("column")
		s.accept("if", "exists")
		col, ok := s.myColumnDef()
		return one(AlterAction{Kind: ModifyColumn, Name: col.Name, Column: col}, ok)
	case s.accept("change"):
		s.accept("column")
		s.accept("if", "exists")
		old, ok := s.name()
		if !ok {
			return nil, false
		}
		col, ok := s.myColumnDef()
		return one(AlterAction{Kind: ModifyColumn, Name: old, Column: col}, ok)
	case s.accept("drop"):
		switch {
		case s.peek("partition"):
			return nil, true
		case s.accept("primary", "key"):
			return one(AlterAction{Kind: DropPrimaryKey}, true)
		case s.accept("foreign", "key"), s.accept("check"):
			s.accept("if", "exists")
			n, ok := s.name()
			return one(AlterAction{Kind: DropConstraint, Name: n}, ok)
		case s.accept("constraint"):
			s.accept("if", "exists")
			n, ok := s.name()
			if !ok {
				return nil, false
			}
			// 一意制約はインデックスとして持っているので、どちらも消す
			return []AlterAction{{Kind: DropConstraint, Name: n}, dropIndexAction(n)}, true
		case s.accept("key"), s.accept("index"):
			s.accept("if", "exists")
			n, ok := s.name()
			return one(dropIndexAction(n), ok)
		}
		s.accept("column")
		s.accept("if", "exists")
		n, ok := s.name()
		return one(AlterAction{Kind: DropColumn, Name: n}, ok)
	case s.accept("alter"):
		if s.peek("index") || s.peek("check") || s.peek("constraint") {
			return nil, true // 可視性や ENFORCED の変更
		}
		s.accept("column")
		n, ok := s.name()
		switch {
		case !ok:
			return nil, false
		case s.accept("set", "default"):
			return one(AlterAction{Kind: SetDefault, Name: n, Value: s.value()}, true)
		case s.accept("drop", "default"):
			return one(AlterAction{Kind: DropDefault, Name: n}, true)
		}
		return nil, s.peek("set")
	case s.accept("rename"):
		if kind, ok := map[bool]AlterKind{true: RenameColumn, false: RenameTableIndex}[s.peek("column")]; ok && (s.accept("column") || s.accept("index") || s.accept("key")) {
			s.accept("if", "exists")
			a, ok := s.name()
			if !ok || !s.accept("to") {
				return nil, false
			}
			b, ok := s.name()
			return one(AlterAction{Kind: kind, Name: a, NewName: b}, ok)
		}
		if !s.accept("to") {
			s.accept("as")
		}
		q, ok := s.qname()
		return one(AlterAction{Kind: RenameTable, NewName: q.Name}, ok)
	}
	if s.done() || s.toks[0].kind != tIdent {
		return nil, false
	}
	isOption := len(s.toks) > 1 && s.toks[1].kind == tPunct && s.toks[1].text == "="
	if !s.peek("comment") && !isOption && !myAlterIgnored[s.toks[0].text] {
		return nil, false
	}
	if text, ok := s.tableComment(); ok {
		return one(AlterAction{Kind: SetTableComment, Value: text}, true)
	}
	return nil, true
}

// myIndexColumn は、キーの列の指定（`name`(20) DESC）を、引用を外した文字列にする。式はそのまま返す。
func (s *stmt) myIndexColumn(e []token) string {
	if e[0].kind != tIdent && e[0].kind != tQIdent {
		return rawText(s.src, e)
	}
	name := e[0].text
	if e[0].kind == tIdent {
		name = s.src[e[0].start:e[0].end]
	}
	rest := e[1:]
	for len(rest) > 0 && rest[len(rest)-1].kind == tIdent && rest[len(rest)-1].text == "asc" {
		rest = rest[:len(rest)-1]
	}
	if len(rest) == 0 {
		return name
	}
	sep := " "
	if rest[0].kind == tPunct {
		sep = ""
	}
	return name + sep + rawText(s.src, rest)
}
