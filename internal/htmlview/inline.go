package htmlview

import (
	"html"
	"strings"
)

// Inline は、render が書く範囲のインラインの構文（リンク、コードスパン、強調、バックスラッシュのエスケープ）を HTML にする。
// 範囲外の構文（画像など）と、HTML として意味を持つ文字は、文字としてエスケープして出す。
// link はリンクの宛先を書き換える関数。nil ならそのまま使う（安全でないスキームは除く）。
// link が空の文字列を返した宛先はリンクにせず、文字として出す。
func Inline(s string, link func(string) string) string {
	var sb strings.Builder
	inline(&sb, s, link)
	return sb.String()
}

func inline(sb *strings.Builder, s string, link func(string) string) {
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == '\\' && i+1 < len(s) && isPunct(s[i+1]):
			sb.WriteString(html.EscapeString(string(s[i+1])))
			i += 2
		case c == '`':
			n := runLen(s, i, '`')
			if end := findRun(s, i+n, '`', n); end >= 0 {
				body := s[i+n : end]
				if len(body) >= 2 && body[0] == ' ' && body[len(body)-1] == ' ' && strings.Trim(body, " ") != "" {
					body = body[1 : len(body)-1]
				}
				sb.WriteString("<code>" + html.EscapeString(body) + "</code>")
				i = end + n
				continue
			}
			sb.WriteString(strings.Repeat("`", n))
			i += n
		case c == '!' && i+1 < len(s) && s[i+1] == '[':
			// 画像は範囲外なので、角括弧ごと文字として出す
			if text, target, end, ok := parseLink(s, i+1); ok {
				sb.WriteString(html.EscapeString("![" + text + "](" + target + ")"))
				i = end
				continue
			}
			sb.WriteString("!")
			i++
		case c == '[':
			if text, target, end, ok := parseLink(s, i); ok {
				href := target
				if link != nil {
					href = link(target)
				} else if unsafeScheme(target) {
					href = ""
				}
				if href == "" && target != "" {
					// 安全でないスキームなどでリンクにできない宛先は、元の書き方のまま文字として出す
					sb.WriteString(html.EscapeString("[" + text + "](" + target + ")"))
					i = end
					continue
				}
				sb.WriteString(`<a href="` + html.EscapeString(href) + `">`)
				inline(sb, text, link)
				sb.WriteString("</a>")
				i = end
				continue
			}
			sb.WriteString("[")
			i++
		case c == '*' && strings.HasPrefix(s[i:], "**"):
			if end := strings.Index(s[i+2:], "**"); end > 0 {
				sb.WriteString("<strong>")
				inline(sb, s[i+2:i+2+end], link)
				sb.WriteString("</strong>")
				i += 2 + end + 2
				continue
			}
			sb.WriteString("**")
			i += 2
		default:
			// 構文の記号でない文字は、次の記号までまとめてエスケープする（UTF-8 の文字を切らない）
			j := i + 1
			for j < len(s) && strings.IndexByte("\\`![*", s[j]) < 0 {
				j++
			}
			sb.WriteString(html.EscapeString(s[i:j]))
			i = j
		}
	}
}

// parseLink は s[i] の '[' から始まる [text](target) を読む。角括弧は入れ子を数え、コードスパンの中の角括弧は数えない。
func parseLink(s string, i int) (text, target string, end int, ok bool) {
	depth := 0
	for j := i; j < len(s); j++ {
		switch s[j] {
		case '\\':
			j++
		case '`':
			n := runLen(s, j, '`')
			if e := findRun(s, j+n, '`', n); e >= 0 {
				j = e + n - 1
			} else {
				j += n - 1
			}
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 {
				if j+1 >= len(s) || s[j+1] != '(' {
					return "", "", 0, false
				}
				close := strings.IndexByte(s[j+2:], ')')
				if close < 0 {
					return "", "", 0, false
				}
				target = s[j+2 : j+2+close]
				if strings.ContainsAny(target, " \t") {
					return "", "", 0, false
				}
				return s[i+1 : j], target, j + 2 + close + 1, true
			}
		}
	}
	return "", "", 0, false
}

func runLen(s string, i int, c byte) int {
	n := 0
	for i+n < len(s) && s[i+n] == c {
		n++
	}
	return n
}

// findRun は from 以降で、ちょうど n 個続く c の始まりを返す。なければ -1。
func findRun(s string, from int, c byte, n int) int {
	for j := from; j < len(s); {
		if s[j] != c {
			j++
			continue
		}
		k := runLen(s, j, c)
		if k == n {
			return j
		}
		j += k
	}
	return -1
}

func isPunct(c byte) bool {
	return strings.IndexByte("!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~", c) >= 0
}
