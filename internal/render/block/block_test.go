package block

import (
	"strings"
	"testing"
)

func TestMarkdown_Normalize(t *testing.T) {
	cases := []struct {
		name  string
		block Block
		want  string
	}{
		{"paragraph newline", Block{Kind: Paragraph, Text: "a\nb\r\nc"}, "a b c"},
		{"paragraph heading-like", Block{Kind: Paragraph, Text: "# not a heading"}, `\# not a heading`},
		{"paragraph list-like", Block{Kind: Paragraph, Text: "- not an item"}, `\- not an item`},
		{"paragraph ordered-like", Block{Kind: Paragraph, Text: "1. first"}, `\1. first`},
		{"paragraph table-like", Block{Kind: Paragraph, Text: "| x"}, `\| x`},
		{"paragraph quote-like", Block{Kind: Paragraph, Text: "> q"}, `\> q`},
		{"paragraph plain number", Block{Kind: Paragraph, Text: "1.5 times"}, "1.5 times"},
		{"item", Block{Kind: Item, Text: "# x\ny"}, `- \# x y`},
		{"heading", Block{Kind: Heading, Level: 2, Text: "依存\n一覧"}, "## 依存 一覧"},
		{"row escape", Block{Kind: Row, Cells: []string{"a|b", "line1\nline2"}}, `| a\|b | line1 line2 |`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.block.Markdown(); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestWriteParse_RoundTrip(t *testing.T) {
	blocks := []Block{
		{Kind: Heading, Level: 1, Text: "example.com/mod/pkg"},
		{Kind: Paragraph, Text: "モジュール: [example.com/mod](../index.md)"},
		{Kind: Paragraph, Text: "# looks like a heading\nwith newline"},
		{Kind: Heading, Level: 2, Text: "依存先のパッケージ"},
		{Kind: Row, Header: true, Cells: []string{"パッケージ", "種別"}},
		{Kind: Row, Cells: []string{"`fmt`", "標準ライブラリ"}},
		{Kind: Row, Cells: []string{"a|b", "x\ny"}},
		{Kind: Row, Header: true, Cells: []string{"second", "table"}},
		{Kind: Row, Cells: []string{"1", "2"}},
		{Kind: Heading, Level: 2, Text: "除外されたファイル"},
		{Kind: Item, Text: "[native.go](../../native.go) — cgo"},
		{Kind: Item, Text: "- dash"},
		{Kind: Heading, Level: 3, Text: "図"},
		{Kind: Code, Lang: "mermaid", Text: "flowchart LR\n  a --> b"},
		{Kind: Paragraph, Text: "after"},
	}
	AssignSections(blocks)
	md := Write(blocks)
	got := Parse(md)
	if len(got) != len(blocks) {
		t.Fatalf("got %d blocks, want %d\n%s", len(got), len(blocks), md)
	}
	for i := range blocks {
		if got[i].Markdown() != blocks[i].Markdown() || got[i].Kind != blocks[i].Kind ||
			got[i].Header != blocks[i].Header || got[i].Section != blocks[i].Section {
			t.Errorf("block %d: got %+v (%q), want %+v (%q)", i, got[i], got[i].Markdown(), blocks[i], blocks[i].Markdown())
		}
		if got[i].Hash() != blocks[i].Hash() {
			t.Errorf("block %d hash differs", i)
		}
	}
	if blocks[13].Section != "example.com/mod/pkg/除外されたファイル/図" {
		t.Errorf("section = %q", blocks[13].Section)
	}
	if !strings.Contains(md, "| パッケージ | 種別 |\n| --- | --- |\n| `fmt` |") {
		t.Errorf("table not written as expected:\n%s", md)
	}
}
