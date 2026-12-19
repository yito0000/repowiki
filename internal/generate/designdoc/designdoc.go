// Package designdoc は構造グラフから設計書のページ（design/ の下）を組み立てる。
// ページはブロックの列として返し、根拠の検査と書き出しは render に任せる。
package designdoc

import (
	"strings"

	"github.com/yito0000/repowiki/internal/generate/block"
	"github.com/yito0000/repowiki/internal/generate/mermaid"
	"github.com/yito0000/repowiki/internal/platform/i18n"
)

// Page は組み立てたページ。Path は出力先からのスラッシュ区切りのパス。
type Page struct {
	Path   string
	Blocks []block.Block
}

// Links はページからほかのページとソースへの相対リンクを作り、固定の文言の言語を渡す。render が実装を渡す。
type Links interface {
	// Page は from のページから to のページへの相対リンクを返す。
	Page(from, to string) string
	// Source は from のページから、リポジトリのルートからのパス file への相対リンクを返す。
	Source(from, file string, line int) string
	// Lang は固定の文言の言語を返す。
	Lang() i18n.Lang
}

func (p *Page) heading(level int, text string) {
	p.Blocks = append(p.Blocks, block.Block{Kind: block.Heading, Level: level, Text: text})
}

func (p *Page) header(cells ...string) {
	p.Blocks = append(p.Blocks, block.Block{Kind: block.Row, Header: true, Cells: cells})
}

func (p *Page) fact(b block.Block, evidence ...string) {
	b.Basis = block.Fact
	b.Evidence = evidence
	p.Blocks = append(p.Blocks, b)
}

func (p *Page) para(text string, evidence ...string) {
	p.fact(block.Block{Kind: block.Paragraph, Text: text}, evidence...)
}

func (p *Page) row(cells []string, evidence ...string) {
	p.fact(block.Block{Kind: block.Row, Cells: cells}, evidence...)
}

func (p *Page) item(text string, evidence ...string) {
	p.fact(block.Block{Kind: block.Item, Text: text}, evidence...)
}

// diagram は図のブロックを足す。根拠は図に描いたノードの ID。図の値は補助データとしてブロックに持たせる。
func (p *Page) diagram(d mermaid.Diagram, evidence ...string) {
	p.fact(block.Block{Kind: block.Code, Lang: "mermaid", Text: d.Source(), Diagram: &d}, evidence...)
}

func code(s string) string {
	if strings.Contains(s, "`") {
		return "`` " + s + " ``"
	}
	return "`" + s + "`"
}

func codes(lang i18n.Lang, ss []string) string {
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = code(s)
	}
	return lang.Join(out)
}

func mdLink(text, target string) string {
	if strings.Count(text, "[") != strings.Count(text, "]") {
		text = strings.NewReplacer("[", `\[`, "]", `\]`).Replace(text)
	}
	return "[" + text + "](" + target + ")"
}
