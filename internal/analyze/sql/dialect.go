package sql

import "strings"

// numericTypes は、MySQL で UNSIGNED を付けられる型。
var numericTypes = map[string]bool{
	"tinyint": true, "smallint": true, "mediumint": true, "int": true, "integer": true, "bigint": true,
	"decimal": true, "numeric": true, "float": true, "double": true, "real": true,
}

// isMySQL は、SQL に MySQL に固有の書き方があるかを返す。
// PostgreSQL の字句として読むので、PostgreSQL のコメント、文字列、ドル記号の引用の中は見ない。
func isMySQL(src []byte) bool {
	toks := tokenize(string(src))
	at := func(i int) token {
		if i < 0 || i >= len(toks) {
			return token{kind: tPunct}
		}
		return toks[i]
	}
	punct := func(i int, p string) bool { return at(i).kind == tPunct && at(i).text == p }
	ident := func(i int, w string) bool { return at(i).kind == tIdent && at(i).text == w }
	for i, t := range toks {
		if t.kind == tPunct && t.text == "`" {
			return true
		}
		if t.kind != tIdent {
			continue
		}
		switch t.text {
		case "auto_increment":
			return true
		case "engine":
			if punct(i+1, "=") && at(i+2).kind == tIdent {
				return true
			}
		case "unsigned":
			j := i - 1
			if punct(j, ")") { // BIGINT(20) UNSIGNED、DECIMAL(10, 2) UNSIGNED
				for j--; j >= 0 && !punct(j, "("); j-- {
				}
				j--
			}
			if at(j).kind == tIdent && numericTypes[at(j).text] {
				return true
			}
		case "enum":
			prev := at(i - 1)
			if punct(i+1, "(") && at(i+2).kind == tString && !ident(i-1, "as") && (prev.kind == tIdent || prev.kind == tQIdent) {
				return true
			}
		case "comment":
			j := i + 1
			if punct(j, "=") {
				j++
			}
			if at(j).kind == tString && !strings.HasPrefix(string(src[at(j).start:at(j).end]), "$") {
				return true
			}
		}
	}
	return false
}
