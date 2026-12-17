// Package block はページをブロック（見出し、段落、表の行、箇条書きの項目、コードブロック）の列として扱う。
// render が書き出すときと check が読み直すときに同じ規則を使えるよう、
// 書く側の構文を限定し、その構文だけを読む小さな分割器を持つ。
package block

import (
	"github.com/yito0000/repowiki/internal/output/render/mermaid"

	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strings"
)

type Kind string

const (
	Heading   Kind = "heading"
	Paragraph Kind = "paragraph"
	Row       Kind = "row"
	Item      Kind = "item"
	Code      Kind = "code"
)

// Basis は記述の根拠の種類。
type Basis string

const (
	Fact     Basis = "fact"     // コードや設定ファイルから機械的に取り出した事実
	Judgment Basis = "judgment" // LLM の判断
	Doc      Basis = "doc"      // 文書やコメントの記載
)

type Block struct {
	Kind Kind
	// Level は見出しの深さ（1〜6）。
	Level int
	// Text は見出し、段落、項目の本文。コードブロックでは中身（改行を含む）。
	Text string
	// Cells は表の行のセル。
	Cells []string
	// Header は表の見出しの行であることを示す。
	Header bool
	// Lang はコードブロックの言語。
	Lang string
	// Section は祖先の見出しを "/" でつないだもの。AssignSections で埋める。
	Section string
	Basis   Basis
	// Evidence は根拠のノード ID。
	Evidence []string
	// Diagram は図のコードブロックの補助データ（.diagrams.json に書き出す）。Markdown とハッシュには入らない。
	Diagram *mermaid.Diagram
}

// Normalize は本文を一つのブロックに収まる形にする。改行は空白に置き換える。
func Normalize(s string) string {
	s = strings.NewReplacer("\r\n", " ", "\r", " ", "\n", " ").Replace(s)
	return strings.TrimSpace(s)
}

var leadingSyntax = regexp.MustCompile("^([#>+*=|-]|```|~~~|\\d+[.)](\\s|$))")

// escapeLeading は行頭で Markdown の構文になる記号をエスケープする。
func escapeLeading(s string) string {
	if leadingSyntax.MatchString(s) {
		return `\` + s
	}
	return s
}

func unescapeLeading(s string) string {
	if strings.HasPrefix(s, `\`) && leadingSyntax.MatchString(s[1:]) {
		return s[1:]
	}
	return s
}

func escapeCell(s string) string {
	return strings.ReplaceAll(Normalize(s), "|", `\|`)
}

func unescapeCell(s string) string {
	return strings.ReplaceAll(s, `\|`, "|")
}

// Markdown はブロックを Markdown として返す。コードブロック以外は一行になる。
func (b Block) Markdown() string {
	switch b.Kind {
	case Heading:
		return strings.Repeat("#", b.Level) + " " + escapeLeading(Normalize(b.Text))
	case Item:
		return "- " + escapeLeading(Normalize(b.Text))
	case Row:
		cells := make([]string, len(b.Cells))
		for i, c := range b.Cells {
			cells[i] = escapeCell(c)
		}
		return "| " + strings.Join(cells, " | ") + " |"
	case Code:
		return "```" + b.Lang + "\n" + strings.TrimRight(b.Text, "\n") + "\n```"
	default:
		return escapeLeading(Normalize(b.Text))
	}
}

// Hash はブロックの本文のハッシュを返す。正規化後の Markdown を対象にする。
func (b Block) Hash() string {
	sum := sha256.Sum256([]byte(b.Markdown()))
	return "sha256:" + hex.EncodeToString(sum[:])
}

// AssignSections は各ブロックの Section を祖先の見出しから埋める。
func AssignSections(blocks []Block) {
	var stack []string
	for i := range blocks {
		b := &blocks[i]
		if b.Kind == Heading {
			if b.Level-1 < len(stack) {
				stack = stack[:b.Level-1]
			}
			b.Section = strings.Join(stack, "/")
			for len(stack) < b.Level-1 {
				stack = append(stack, "")
			}
			stack = append(stack, Normalize(b.Text))
			continue
		}
		b.Section = strings.Join(stack, "/")
	}
}

// Write はブロックの列を Markdown に書き出す。
// 表の行は続けて書き、見出しの行の後に区切りの行を入れる。それ以外のブロックは空行で区切る。
func Write(blocks []Block) string {
	var sb strings.Builder
	for i, b := range blocks {
		if i > 0 {
			prev := blocks[i-1]
			if !(b.Kind == Row && prev.Kind == Row && !b.Header) {
				sb.WriteString("\n")
			}
		}
		sb.WriteString(b.Markdown())
		sb.WriteString("\n")
		if b.Kind == Row && b.Header {
			sb.WriteString("|")
			for range b.Cells {
				sb.WriteString(" --- |")
			}
			sb.WriteString("\n")
		}
	}
	return sb.String()
}

var (
	headingRe   = regexp.MustCompile(`^(#{1,6}) (.*)$`)
	separatorRe = regexp.MustCompile(`^\|( *:?-+:? *\|)+$`)
)

// Parse は Write と同じ規則で Markdown をブロックに分ける。
func Parse(md string) []Block {
	lines := strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n")
	var out []Block
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		switch {
		case strings.TrimSpace(line) == "":
			continue
		case strings.HasPrefix(line, "```"):
			lang := strings.TrimPrefix(line, "```")
			var body []string
			for i++; i < len(lines) && !strings.HasPrefix(lines[i], "```"); i++ {
				body = append(body, lines[i])
			}
			out = append(out, Block{Kind: Code, Lang: lang, Text: strings.Join(body, "\n")})
		case headingRe.MatchString(line):
			m := headingRe.FindStringSubmatch(line)
			out = append(out, Block{Kind: Heading, Level: len(m[1]), Text: unescapeLeading(m[2])})
		case strings.HasPrefix(line, "- "):
			out = append(out, Block{Kind: Item, Text: unescapeLeading(line[2:])})
		case strings.HasPrefix(line, "|"):
			if separatorRe.MatchString(strings.TrimSpace(line)) {
				continue
			}
			header := i+1 < len(lines) && separatorRe.MatchString(strings.TrimSpace(lines[i+1]))
			out = append(out, Block{Kind: Row, Cells: splitRow(line), Header: header})
		default:
			out = append(out, Block{Kind: Paragraph, Text: unescapeLeading(line)})
		}
	}
	AssignSections(out)
	return out
}

// splitRow は表の行をセルに分ける。"\|" は区切りとみなさない。
func splitRow(line string) []string {
	line = strings.TrimSpace(line)
	line = strings.TrimPrefix(line, "|")
	if strings.HasSuffix(line, "|") && !strings.HasSuffix(line, `\|`) {
		line = line[:len(line)-1]
	}
	var cells []string
	var cur strings.Builder
	for i := 0; i < len(line); i++ {
		if line[i] == '\\' && i+1 < len(line) && line[i+1] == '|' {
			cur.WriteString(`\|`)
			i++
			continue
		}
		if line[i] == '|' {
			cells = append(cells, unescapeCell(strings.TrimSpace(cur.String())))
			cur.Reset()
			continue
		}
		cur.WriteByte(line[i])
	}
	cells = append(cells, unescapeCell(strings.TrimSpace(cur.String())))
	return cells
}
