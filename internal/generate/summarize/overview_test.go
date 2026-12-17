package summarize

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/graph/registry"
	"github.com/yito0000/repowiki/internal/platform/cache"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

// overviewGraph は、CLI のコマンドを持つ main のパッケージと、公開 API を持つライブラリのパッケージからなるグラフを作る。
func overviewGraph(t *testing.T) *graph.Graph {
	t.Helper()
	g := graph.New()
	for _, n := range []graph.Node{
		{ID: "mod:example.com/r", Kind: graph.KindModule, Name: "example.com/r", Data: &graph.ModuleData{Path: "example.com/r", Dir: "."}},
		{ID: "example.com/r/cmd/app", Kind: graph.KindPackage, Name: "main", Data: &graph.PackageData{ImportPath: "example.com/r/cmd/app", Name: "main", Module: "example.com/r", Dir: "cmd/app"}},
		{ID: "cli:app", Kind: graph.KindCommand, Name: "app"},
		{ID: "example.com/r/lib", Kind: graph.KindPackage, Name: "lib", Data: &graph.PackageData{ImportPath: "example.com/r/lib", Name: "lib", Module: "example.com/r", Dir: "lib"}},
		{ID: "lib/lib.go", Kind: graph.KindFile, Name: "lib.go", Data: &graph.FileData{Path: "lib/lib.go"}},
		{ID: "example.com/r/lib#Run", Kind: graph.KindFunction, Name: "Run", Location: graph.Location{File: "lib/lib.go", StartLine: 3},
			Data: &graph.DeclData{Package: "example.com/r/lib", Exported: true, Signature: "func Run()", Source: "func Run() {}"}},
	} {
		if err := g.AddNode(n); err != nil {
			t.Fatal(err)
		}
	}
	return g
}

func overviewInput() OverviewInput {
	return OverviewInput{
		Modules:    map[string][]llm.Block{"mod:example.com/r": {{Kind: llm.Paragraph, Section: "overview", Text: "A tool and a library.", Basis: llm.Judgment, Evidence: []string{"mod:example.com/r"}}}},
		ModuleKeys: map[string]string{"mod:example.com/r": "k-module"},
		Features:   []registry.Unit{{Slug: "run", Title: "Run"}},
		Pages: []OverviewPage{
			{Path: "design/architecture.md", Title: "アーキテクチャ設計", Lead: "import の関係を示す。", Key: "k-arch"},
			{Path: "design/database.md", Title: "DB 設計", Lead: "テーブルを示す。", Key: "k-db"},
		},
	}
}

// entrypointWriter は、入口の節に、コマンドとライブラリのそれぞれを根拠にしたブロックを返す偽の LLM。
type entrypointWriter struct{ calls []llm.Request }

func (w *entrypointWriter) Complete(_ context.Context, req llm.Request) (llm.Response, error) {
	w.calls = append(w.calls, req)
	return llm.Response{Blocks: []llm.Block{
		{Kind: llm.Paragraph, Section: "purpose", Text: "purpose", Basis: llm.Judgment, Evidence: []string{"mod:example.com/r"}},
		{Kind: llm.Paragraph, Section: "entrypoints", Text: "Run the app command.", Basis: llm.Judgment, Evidence: []string{"cli:app"}},
		{Kind: llm.Paragraph, Section: "entrypoints", Text: "Import the lib package.", Basis: llm.Judgment, Evidence: []string{"example.com/r/lib"}},
	}, Cost: 0.01}, nil
}

func TestDescribeOverview_CommandAndLibrary(t *testing.T) {
	repo := t.TempDir()
	g := overviewGraph(t)
	fake := &entrypointWriter{}
	opts := Options{Graph: g, Client: fake, Store: &cache.Store{Root: filepath.Join(repo, ".repowiki")}, Models: Models{Page: "opus"}, Language: "en"}
	res := DescribeOverview(context.Background(), opts, overviewInput())
	if res.Calls != 1 || len(res.Failed) != 0 {
		t.Fatalf("result = %+v", res)
	}
	req := fake.calls[0]
	checkPromptGolden(t, "overview", req.Prompt)
	if req.Stage != llm.StagePage || req.Model != "opus" || !slices.Equal(req.Sections, OverviewSections) {
		t.Errorf("request = stage %v, model %q, sections %v", req.Stage, req.Model, req.Sections)
	}
	for _, id := range []string{"cli:app", "example.com/r/cmd/app", "example.com/r/lib", "mod:example.com/r"} {
		if !slices.Contains(req.Allowed, id) {
			t.Errorf("allowed = %v, want %s", req.Allowed, id)
		}
	}
	for _, want := range []string{"id=cli:app", "id=example.com/r/lib", "Run (run)", "DB 設計: テーブルを示す。"} {
		if !strings.Contains(req.Prompt, want) {
			t.Errorf("the prompt must contain %q:\n%s", want, req.Prompt)
		}
	}
	// コマンドとライブラリの入口が、それぞれのノードを根拠に書かれる
	var cmd, lib bool
	for _, b := range res.Blocks {
		if b.Section == "entrypoints" && slices.Contains(b.Evidence, "cli:app") {
			cmd = true
		}
		if b.Section == "entrypoints" && slices.Contains(b.Evidence, "example.com/r/lib") {
			lib = true
		}
	}
	if !cmd || !lib {
		t.Errorf("blocks = %+v", res.Blocks)
	}
}

func TestDescribeOverview_Cache(t *testing.T) {
	repo := t.TempDir()
	g := overviewGraph(t)
	fake := &entrypointWriter{}
	opts := Options{Graph: g, Client: fake, Store: &cache.Store{Root: filepath.Join(repo, ".repowiki")}, Models: Models{Page: "opus"}, Language: "en"}
	DescribeOverview(context.Background(), opts, overviewInput())

	// どのキーも変わらなければ作り直さない
	if res := DescribeOverview(context.Background(), opts, overviewInput()); res.Calls != 0 || len(res.Blocks) != 3 {
		t.Errorf("unchanged keys must reuse the cache: %+v", res)
	}
	// DB 設計のページのキーが変わると作り直す
	in := overviewInput()
	in.Pages[1].Key = "k-db-2"
	if res := DescribeOverview(context.Background(), opts, in); res.Calls != 1 {
		t.Errorf("a new database design key must regenerate the overview: %+v", res)
	}
	// モジュール要約のキーと機能の一覧も、キーに入る
	in = overviewInput()
	in.ModuleKeys["mod:example.com/r"] = "k-module-2"
	if OverviewKey(opts, in) == OverviewKey(opts, overviewInput()) {
		t.Error("the module summary key must be part of the key")
	}
	in = overviewInput()
	in.Features[0].Title = "Running"
	if OverviewKey(opts, in) == OverviewKey(opts, overviewInput()) {
		t.Error("the feature list must be part of the key")
	}
}

func TestPageKey(t *testing.T) {
	if PageKey() != "" || PageKey("", "") != "" {
		t.Error("a page without LLM calls has no key")
	}
	if PageKey("a", "b") != PageKey("b", "a") {
		t.Error("the order of the keys must not matter")
	}
}
