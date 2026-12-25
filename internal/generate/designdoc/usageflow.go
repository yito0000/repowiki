package designdoc

import (
	"sort"
	"strconv"
	"strings"

	"github.com/yito0000/repowiki/internal/generate/block"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

// UsageFlowsPath は設計書「利用の流れ」のページのパス。
const UsageFlowsPath = "design/usage-flows.md"

// UsageFlow は、利用者が一つの用を済ませるために複数の入口を使う順。LLM が書く。
type UsageFlow struct {
	Title   string `json:"title"`
	Purpose string `json:"purpose"`
	// Clues は順を示すテスト関数か文書の節のノード ID。空なら、入口の説明から推測した順である。
	Clues []string    `json:"clues"`
	Steps []UsageStep `json:"steps"`
}

// UsageStep は流れの一段。Entry は UsageEntry の ID。
type UsageStep struct {
	Entry string `json:"entry"`
	Text  string `json:"text"`
}

// UsageEntry は、利用の流れに使える入口。
type UsageEntry struct {
	ID, Title string
	// InUseCases は、ユースケースのページに節があることを示す。
	InUseCases bool
}

// UsageEntries は、利用の流れに使える入口を題の順に返す。ucs のほかに、処理する関数が決まらないためにユースケースにならないエンドポイントも含める。
// 呼ぶ側の順を知るのに、処理の中身が分かる必要はないからである。
func UsageEntries(g *graph.Graph, ucs []UseCase) []UsageEntry {
	var out []UsageEntry
	seen := map[string]bool{}
	for _, u := range ucs {
		seen[u.ID] = true
		out = append(out, UsageEntry{ID: u.ID, Title: u.Title, InUseCases: true})
	}
	for _, n := range g.NodesOfKind(graph.KindEndpoint) {
		d, _ := graph.Data[*graph.EndpointData](n)
		if d == nil || d.ViaImport || seen[n.ID] {
			continue
		}
		out = append(out, UsageEntry{ID: n.ID, Title: d.Method + " " + d.Path})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Title < out[j].Title })
	return out
}

// UsageFlowsInput は利用の流れのページの入力。
type UsageFlowsInput struct {
	Graph *graph.Graph
	Links Links
	Depth int
	// Flows は LLM が書いた流れ。空ならページを作らない。
	Flows    []UsageFlow
	LLMBlock func(from string, b llm.Block) block.Block
}

// UsageFlowsPage は利用の流れのページを組み立てる。流れが一つもなければ nil を返す。
func UsageFlowsPage(in UsageFlowsInput) *Page {
	if len(in.Flows) == 0 {
		return nil
	}
	g := in.Graph
	lang := in.Links.Lang()
	entries := map[string]UsageEntry{}
	ucs := UseCases(g, in.Depth, lang)
	for _, e := range UsageEntries(g, ucs) {
		entries[e.ID] = e
	}
	anchors := map[string]string{} // ユースケースの ID ごとの、節のアンカー
	for _, u := range ucs {
		anchors[u.ID] = u.Anchor
	}
	stepsOf := func(f UsageFlow) []string {
		var ids []string
		for _, s := range f.Steps {
			ids = append(ids, s.Entry)
		}
		return ids
	}
	var all []string
	for _, f := range in.Flows {
		all = append(all, stepsOf(f)...)
	}
	p := &Page{Path: UsageFlowsPath}
	p.heading(1, lang.T("利用の流れ"))
	p.para(lang.T("利用者が一つの用を済ませるまでに、どの入口をどの順に使うかの代表的な例。テスト、文書、入口の説明から LLM が推測したもので、この順に使われることを静的解析で確かめてはいない。"), all...)
	for _, f := range in.Flows {
		steps := stepsOf(f)
		p.heading(2, f.Title)
		ev := f.Clues
		if len(ev) == 0 {
			ev = steps
		}
		p.Blocks = append(p.Blocks, in.LLMBlock(p.Path, llm.Block{Kind: llm.Paragraph, Text: f.Purpose, Basis: llm.Judgment, Evidence: ev}))
		if len(f.Clues) == 0 {
			p.para(lang.T("この順は、テストや文書ではなく、入口の説明から推測した。"), steps...)
		}
		p.header(lang.T("順番"), lang.T("入口"), lang.T("すること"))
		for i, s := range f.Steps {
			p.Blocks = append(p.Blocks, block.Block{Kind: block.Row, Basis: block.Judgment, Evidence: []string{s.Entry},
				Cells: []string{strconv.Itoa(i + 1), p.usageEntryCell(in, entries[s.Entry], anchors[s.Entry]), strings.Join(strings.Fields(s.Text), " ")}})
		}
	}
	return p
}

// usageEntryCell は入口の欄。詳しく書いたページと、入口を登録か定義しているソースへのリンクを並べる。anchor は、ユースケースのページの節のアンカー。
func (p *Page) usageEntryCell(in UsageFlowsInput, e UsageEntry, anchor string) string {
	lang := in.Links.Lang()
	page := in.Links.Page(p.Path, APIPath)
	if e.InUseCases {
		page = in.Links.Page(p.Path, UseCasesPath) + "#" + anchor
	}
	n, _ := in.Graph.Node(e.ID)
	return lang.F("%s（%s）", mdLink(e.Title, page), mdLink(lang.T("ソース"), in.Links.Source(p.Path, n.Location.File, n.Location.StartLine)))
}
