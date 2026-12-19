package testdesign

import (
	"fmt"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/yito0000/repowiki/internal/generate/block"
	"github.com/yito0000/repowiki/internal/graph"
)

// PagePath は設計書「テスト設計」のページのパス。
const PagePath = "design/testing.md"

// policyHeading は、テストの方針を書いた節の見出しに当たる言葉。英語は単語として現れるときだけ当てる。
// 「test-design」「go test」のように、別の語の一部やコマンドの名前として現れるものは当てない。
var policyHeading = regexp.MustCompile(`(?i)テスト(方針|戦略|の方針|の書き方|について)|(^|[^a-z0-9-])(testing|tests|tdd|test (strategy|policy|plan|guidelines?)|coverage)([^a-z0-9-]|$)|^\s*test\s*$|カバレッジ`)

// PageInput はテスト設計のページの入力。
type PageInput struct {
	Graph *graph.Graph
	Links Links
	// Coverage はパッケージの ID ごとのカバレッジ。nil なら載せない。
	Coverage map[string]Coverage
}

// Page はテスト設計のページを組み立てる。テスト関数が一つもなければ nil を返す。
func Page(in PageInput) []block.Block {
	g := in.Graph
	funcs := g.NodesOfKind(graph.KindTestFunc)
	if len(funcs) == 0 {
		return nil
	}
	lang := in.Links.Lang()
	var out []block.Block
	add := func(b block.Block) { out = append(out, b) }
	heading := func(level int, text string) { add(block.Block{Kind: block.Heading, Level: level, Text: text}) }
	heading(1, lang.T("テスト設計"))
	add(fact(block.Block{Kind: block.Paragraph, Text: lang.T("テストの構造は、テストファイルを実行せずに構文と型の情報から取り出した事実である。方針は、リポジトリの文書に書かれている場合だけ、その節を出典にして載せる。")}, ids(funcs)...))

	heading(2, lang.T("テストの種類"))
	add(block.Block{Kind: block.Row, Header: true, Cells: []string{lang.T("種類"), lang.T("数")}})
	byKind := map[string][]graph.Node{}
	var table, parallel []graph.Node
	cases := 0
	for _, n := range funcs {
		d, _ := graph.Data[*graph.TestFuncData](n)
		byKind[d.Kind] = append(byKind[d.Kind], n)
		if d.Table {
			table = append(table, n)
			cases += d.Cases
		}
		if d.Parallel {
			parallel = append(parallel, n)
		}
	}
	for _, k := range kindOrder {
		if ns := byKind[k]; len(ns) > 0 {
			add(fact(block.Block{Kind: block.Row, Cells: []string{k, strconv.Itoa(len(ns))}}, ids(ns)...))
		}
	}
	if len(table) > 0 {
		add(fact(block.Block{Kind: block.Paragraph, Text: lang.F("テーブル駆動テストは %d あり、ケースは合わせて %d。", len(table), cases)}, ids(table)...))
	}
	if len(parallel) > 0 {
		add(fact(block.Block{Kind: block.Paragraph, Text: lang.F("t.Parallel を呼ぶテスト関数は %d。", len(parallel))}, ids(parallel)...))
	}

	// 統合テストの分離：ビルドタグを持つテストファイル
	byTag := map[string][]graph.Node{}
	for _, f := range g.NodesOfKind(graph.KindFile) {
		fd, ok := graph.Data[*graph.FileData](f)
		if !ok || !fd.Test || fd.BuildConstraint == "" {
			continue
		}
		byTag[fd.BuildConstraint] = append(byTag[fd.BuildConstraint], f)
	}
	if len(byTag) > 0 {
		heading(2, lang.T("ビルドタグで分けたテスト"))
		var tags []string
		for t := range byTag {
			tags = append(tags, t)
		}
		sort.Strings(tags)
		for _, t := range tags {
			var files []string
			for _, f := range byTag[t] {
				files = append(files, mdLink(code(path.Base(f.ID)), in.Links.Source(PagePath, f.ID, 0)))
			}
			add(fact(block.Block{Kind: block.Item, Text: lang.F("ビルドタグ %s で分けたテストファイル：%s。既定の go test では動かない。", code(t), lang.Join(files))}, ids(byTag[t])...))
		}
	}

	var fakes []graph.Node
	for _, n := range g.NodesOfKind(graph.KindType) {
		if d, ok := graph.Data[*graph.DeclData](n); ok && d.TestDouble {
			fakes = append(fakes, n)
		}
	}
	if len(fakes) > 0 {
		heading(2, lang.T("テスト用の代替実装"))
		for _, f := range fakes {
			add(fakeItem(g, in.Links, PagePath, f))
		}
	}

	var golden []graph.Node
	for _, n := range funcs {
		if d, _ := graph.Data[*graph.TestFuncData](n); len(d.Testdata) > 0 {
			golden = append(golden, n)
		}
	}
	if len(golden) > 0 {
		heading(2, "testdata")
		for _, n := range golden {
			d, _ := graph.Data[*graph.TestFuncData](n)
			add(fact(block.Block{Kind: block.Item, Text: lang.F("%s は %s を読む。", mdLink(code(n.Name), in.Links.Source(PagePath, n.Location.File, n.Location.StartLine)), codes(lang, d.Testdata))}, n.ID))
		}
	}

	if len(in.Coverage) > 0 {
		heading(2, lang.T("カバレッジ"))
		add(fact(block.Block{Kind: block.Paragraph, Text: lang.T("--with-coverage で go test -coverprofile を実行して測った文単位のカバレッジ。条件網羅や分岐網羅は測っていない。")}, ids(funcs)...))
		add(block.Block{Kind: block.Row, Header: true, Cells: []string{lang.T("パッケージ"), lang.T("カバレッジ"), lang.Plural("文")}})
		var pkgs []string
		for p := range in.Coverage {
			pkgs = append(pkgs, p)
		}
		sort.Strings(pkgs)
		for _, p := range pkgs {
			if _, ok := g.Node(p); !ok {
				continue
			}
			c := in.Coverage[p]
			add(fact(block.Block{Kind: block.Row, Cells: []string{code(p), fmt.Sprintf("%.1f%%", c.Percent()), fmt.Sprintf("%d / %d", c.Covered, c.Statements)}}, p))
		}
	}

	// 方針：README、CONTRIBUTING、docs/ の、テストに触れる見出しの節
	var policy []graph.Node
	for _, n := range g.NodesOfKind(graph.KindDocSection) {
		d, ok := graph.Data[*graph.DocSectionData](n)
		if !ok || !isPolicyDoc(d.File) || !policyHeading.MatchString(d.Heading()) || strings.TrimSpace(d.Body) == "" {
			continue
		}
		policy = append(policy, n)
	}
	if len(policy) > 0 {
		heading(2, lang.T("文書に書かれた方針"))
		for _, n := range policy {
			d, _ := graph.Data[*graph.DocSectionData](n)
			text := firstSentence(d.Body) + " " + lang.T("出典：") + mdLink(lang.F("%s の「%s」", d.File, d.Heading()), in.Links.Source(PagePath, d.File, n.Location.StartLine))
			add(block.Block{Kind: block.Item, Text: block.Normalize(text), Basis: block.Doc, Evidence: []string{n.ID}})
		}
	}
	return out
}

func isPolicyDoc(file string) bool {
	base := strings.ToLower(path.Base(file))
	return strings.HasPrefix(base, "readme") || strings.HasPrefix(base, "contributing") || strings.HasPrefix(file, "docs/")
}

// firstSentence は本文の最初の段落の最初の文（長ければ 200 文字まで）を返す。コードブロックと見出しの記号は飛ばす。
func firstSentence(body string) string {
	inCode := false
	for _, line := range strings.Split(body, "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			inCode = !inCode
			continue
		}
		if inCode || t == "" || strings.HasPrefix(t, "|") {
			continue
		}
		t = strings.TrimLeft(t, "-*> ")
		for _, end := range []string{"。", ". "} {
			if i := strings.Index(t, end); i >= 0 {
				t = t[:i+len(strings.TrimSpace(end))]
				break
			}
		}
		if r := []rune(t); len(r) > 200 {
			t = string(r[:200]) + "…"
		}
		return t
	}
	return ""
}
