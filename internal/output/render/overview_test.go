package render

import (
	"slices"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/generate/block"
	"github.com/yito0000/repowiki/internal/generate/reference"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

// moduleGraph はモジュールだけのグラフを作る。mods はモジュールパスからディレクトリへの対応。
func moduleGraph(t *testing.T, mods ...*graph.ModuleData) *graph.Graph {
	t.Helper()
	g := graph.New()
	for _, md := range mods {
		if err := g.AddNode(graph.Node{ID: graph.ModuleID(md.Path), Kind: graph.KindModule, Name: md.Path,
			Location: graph.Location{File: strings.TrimPrefix(md.Dir+"/go.mod", "./"), StartLine: 1}, Data: md}); err != nil {
			t.Fatal(err)
		}
	}
	return g
}

func overviewText(t *testing.T, s *Site, pages []PageInfo) string {
	t.Helper()
	if s.RepoRoot == "" {
		s.RepoRoot, s.OutDir = "/repo", "/repo/wiki"
	}
	s.Language = "ja"
	l := s.linker()
	p := s.overviewPage(l, pages)
	blocks := s.finalize(p.blocks)
	block.AssignSections(blocks)
	return block.Write(blocks)
}

func TestOverview_NoDatabaseLink(t *testing.T) {
	g := moduleGraph(t, &graph.ModuleData{Path: "example.com/r", Dir: "."})
	files, err := (&Site{Facts: Facts{Graph: g, RepoRoot: "/repo"}, Options: Options{OutDir: "/repo/wiki", Language: "ja"}}).Build()
	if err != nil {
		t.Fatal(err)
	}
	idx := string(files[IndexPagePath])
	if idx == "" {
		t.Fatal("index.md must be written")
	}
	if strings.Contains(idx, "design/database.md") || strings.Contains(idx, "DB 設計") {
		t.Errorf("a repository without tables must not link the database design:\n%s", idx)
	}
}

func TestOverview_SingleModuleHasNoDiagram(t *testing.T) {
	g := moduleGraph(t, &graph.ModuleData{Path: "example.com/r", Dir: "."})
	got := overviewText(t, &Site{Facts: Facts{Graph: g}}, nil)
	if strings.Contains(got, "```mermaid") || strings.Contains(got, "モジュール間の依存") {
		t.Errorf("one module must not have a dependency diagram:\n%s", got)
	}
}

func TestOverview_ReplaceArrow(t *testing.T) {
	g := moduleGraph(t,
		&graph.ModuleData{Path: "example.com/r", Dir: "."},
		&graph.ModuleData{Path: "example.com/r/tools", Dir: "tools",
			Requires: []graph.Require{{Path: "example.com/r", Version: "v0.0.0"}},
			Replaces: []graph.Replace{{OldPath: "example.com/r", NewPath: "../"}}},
	)
	got := overviewText(t, &Site{Facts: Facts{Graph: g}}, nil)
	// 図の中の名前は ID の順に振るので、ルート（dir:.）が n0、tools が n1
	if !strings.Contains(got, "n0[\".\"]") || !strings.Contains(got, "n1[\"tools\"]") || !strings.Contains(got, "n1 --> n0") {
		t.Errorf("an arrow from tools to the root module must be drawn:\n%s", got)
	}
	if strings.Contains(got, "n0 --> n1") {
		t.Errorf("the root does not depend on tools:\n%s", got)
	}

	// require のパスがリポジトリのモジュールでなくても、replace がリポジトリ内のディレクトリを指せば矢印を描く
	g2 := moduleGraph(t,
		&graph.ModuleData{Path: "example.com/r", Dir: "."},
		&graph.ModuleData{Path: "example.com/r/tools", Dir: "tools",
			Requires: []graph.Require{{Path: "example.com/old", Version: "v0.0.0"}},
			Replaces: []graph.Replace{{OldPath: "example.com/old", NewPath: ".."}}},
	)
	if got := overviewText(t, &Site{Facts: Facts{Graph: g2}}, nil); !strings.Contains(got, "n1 --> n0") {
		t.Errorf("a replace into the repository must be drawn:\n%s", got)
	}
}

func TestOverview_SplitReference(t *testing.T) {
	g := moduleGraph(t, &graph.ModuleData{Path: "example.com/a", Dir: "a"}, &graph.ModuleData{Path: "example.com/b", Dir: "b"})
	pages := []PageInfo{
		{Path: reference.IndexPath, Title: "機能別リファレンス", Evidence: []string{"mod:example.com/a"}},
		{Path: "reference/example.com/a/index.md", Title: "機能別リファレンス：example.com/a", Evidence: []string{"mod:example.com/a"}},
		{Path: "reference/example.com/a/run.md", Title: "Run", Evidence: []string{"mod:example.com/a"}},
		{Path: "reference/example.com/b/index.md", Title: "機能別リファレンス：example.com/b", Evidence: []string{"mod:example.com/b"}},
	}
	got := overviewText(t, &Site{Facts: Facts{Graph: g}, Options: Options{ReferenceSplit: reference.Split{ByModule: true}}}, pages)
	for _, want := range []string{
		"[example.com/a のリファレンス](reference/example.com/a/index.md)",
		"[example.com/b のリファレンス](reference/example.com/b/index.md)",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "run.md") {
		t.Errorf("feature pages are reached from the reference, not from the overview:\n%s", got)
	}
}

func TestOverview_UndeterminedSplit(t *testing.T) {
	g := moduleGraph(t, &graph.ModuleData{Path: "example.com/a", Dir: "a"}, &graph.ModuleData{Path: "example.com/b", Dir: "b"})
	got := overviewText(t, &Site{Facts: Facts{Graph: g}, Options: Options{ReferenceSplit: reference.Split{Undetermined: true}}}, nil)
	if !strings.Contains(got, "git のタグがないため") || !strings.Contains(got, "git fetch --tags") {
		t.Errorf("the overview must say that the split could not be decided without tags:\n%s", got)
	}
}

func TestOverview_TableOfContentsOrder(t *testing.T) {
	g := moduleGraph(t, &graph.ModuleData{Path: "example.com/r", Dir: "."})
	ev := []string{"mod:example.com/r"}
	pages := []PageInfo{
		{Path: "design/architecture.md", Title: "アーキテクチャ設計", Evidence: ev},
		{Path: "design/database.md", Title: "DB 設計", Evidence: ev},
		{Path: "design/database/users.md", Title: "users", Evidence: ev},
		{Path: reference.IndexPath, Title: "機能別リファレンス", Evidence: ev},
	}
	got := overviewText(t, &Site{Facts: Facts{Graph: g}}, pages)
	ref := strings.Index(got, "](reference/index.md)")
	arch := strings.Index(got, "](design/architecture.md)")
	db := strings.Index(got, "](design/database.md)")
	mod := strings.Index(got, "](modules/example.com/r/index.md)")
	if ref < 0 || arch < 0 || db < 0 || mod < 0 || !(ref < arch && arch < db && db < mod) {
		t.Errorf("the table of contents must list the reference, the design documents, and the modules in this order:\n%s", got)
	}
	if strings.Contains(got, "design/database/users.md") {
		t.Errorf("table pages must not be in the table of contents:\n%s", got)
	}
}

// TestOverview_DesignDocumentsInReadingOrder は、設計書が、渡した順でもパスの順でもなく、全体から細部への順に並ぶことを確かめる。
func TestOverview_DesignDocumentsInReadingOrder(t *testing.T) {
	g := moduleGraph(t, &graph.ModuleData{Path: "example.com/r", Dir: "."})
	order := []string{"usage-flows", "usecases", "api", "architecture", "domain-model", "business-logic", "database", "infrastructure", "build-deploy", "release", "testing", "another", "zzz"}
	var pages []PageInfo
	for _, name := range order {
		pages = append(pages, PageInfo{Path: "design/" + name + ".md", Title: name, Evidence: []string{"mod:example.com/r"}})
	}
	slices.SortFunc(pages, func(a, b PageInfo) int { return strings.Compare(a.Path, b.Path) })
	got := overviewText(t, &Site{Facts: Facts{Graph: g}}, pages)
	last := strings.Index(got, "### 設計書")
	if last < 0 || !strings.Contains(got, "読む順に並べている。") {
		t.Fatalf("the design documents must be introduced as a reading order:\n%s", got)
	}
	for _, name := range order {
		i := strings.Index(got, "](design/"+name+".md)")
		if i < last {
			t.Errorf("%s is missing or out of the reading order:\n%s", name, got)
		}
		last = i
	}

	// 設計書が一つもなければ、並べ方の説明だけを残さない
	if got := overviewText(t, &Site{Facts: Facts{Graph: g}}, nil); strings.Contains(got, "設計書") {
		t.Errorf("without design documents there must be no section for them:\n%s", got)
	}
}

// TestOverview_ModulesAreTheLastSection は、モジュールの表が目次になく、ページの最後の「詳細」にあることを確かめる。
func TestOverview_ModulesAreTheLastSection(t *testing.T) {
	g := moduleGraph(t,
		&graph.ModuleData{Path: "example.com/a", Dir: "a", Requires: []graph.Require{{Path: "example.com/b"}}},
		&graph.ModuleData{Path: "example.com/b", Dir: "b"})
	pages := []PageInfo{{Path: "design/architecture.md", Title: "アーキテクチャ設計", Evidence: []string{"mod:example.com/a"}}}
	got := overviewText(t, &Site{Facts: Facts{Graph: g}}, pages)
	var heads []string
	for _, line := range strings.Split(got, "\n") {
		if strings.HasPrefix(line, "## ") {
			heads = append(heads, line)
		}
	}
	if want := []string{"## 目次", "## モジュール間の依存", "## 詳細"}; !slices.Equal(heads, want) {
		t.Errorf("sections = %v, want %v", heads, want)
	}
	before, details, _ := strings.Cut(got, "## 詳細")
	if link := "](modules/example.com/a/index.md)"; strings.Contains(before, link) || !strings.Contains(details, link) {
		t.Errorf("the module pages must be linked only from the last section:\n%s", got)
	}
	if !strings.Contains(details, "全体を知るために読む必要はない。") {
		t.Errorf("the last section must say when to read the module pages:\n%s", got)
	}
}

// TestOverview_Stages は、処理の流れの概要が入口と目次の間にあり、説明のある段階だけを、実際にあるページへのリンクと一緒に載せることを確かめる。
func TestOverview_Stages(t *testing.T) {
	g := moduleGraph(t, &graph.ModuleData{Path: "example.com/r", Dir: "."})
	ev := []string{"mod:example.com/r"}
	j := func(section, text string) llm.Block {
		return llm.Block{Kind: llm.Paragraph, Section: section, Text: text, Basis: llm.Judgment, Evidence: ev}
	}
	pages := []PageInfo{
		{Path: "design/api.md", Title: "API 仕様", Evidence: ev},
		{Path: "design/business-logic.md", Title: "ビジネスロジック", Evidence: ev},
		{Path: "design/usage-flows.md", Title: "利用の流れ", Evidence: ev},
	}
	site := func(blocks ...llm.Block) *Site {
		return &Site{Facts: Facts{Graph: g}, LLM: &LLMOutput{Overview: blocks}}
	}
	// 応答の順によらず、起きる順に並べる。データベースのページはないので、記録の段階はリンクを持たない
	got := overviewText(t, site(j("records", "注文を残す。"), j("operation", "注文を保存する。"), j("entrypoints", "サーバ。"), j("purpose", "店。")), pages)
	const links = "- 詳しくは [利用の流れ](design/usage-flows.md)、[ビジネスロジック](design/business-logic.md) を参照する。"
	last := -1
	for _, want := range []string{"## 目的", "## 入口", "## 処理の流れの概要", "### 本体の処理", "注文を保存する。", links, "### データの記録", "注文を残す。", "## 目次"} {
		i := strings.Index(got, want)
		if i < last || i < 0 {
			t.Errorf("%q is missing or out of order:\n%s", want, got)
		}
		last = i
	}
	if strings.Contains(got, "認証") || strings.Count(got, "詳しくは") != 1 {
		t.Errorf("a stage without a description, and a link to a page that was not written, must be left out:\n%s", got)
	}

	if got := overviewText(t, site(j("purpose", "店。")), pages); strings.Contains(got, "処理の流れの概要") {
		t.Errorf("without any stage the section must be left out:\n%s", got)
	}
}
