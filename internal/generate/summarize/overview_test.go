package summarize

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/graph/registry"
	"github.com/yito0000/repowiki/internal/platform/cache"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

// overviewGraph は、CLI のコマンドを持つ main のパッケージ、公開 API を持つライブラリのパッケージ、
// 認証を掛けてエンドポイントを登録するパッケージ、テーブルからなるグラフを作る。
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
		{ID: "example.com/r/api", Kind: graph.KindPackage, Name: "api", Data: &graph.PackageData{ImportPath: "example.com/r/api", Name: "api", Module: "example.com/r", Dir: "api"}},
		{ID: "example.com/r/auth", Kind: graph.KindPackage, Name: "auth", Data: &graph.PackageData{ImportPath: "example.com/r/auth", Name: "auth", Module: "example.com/r", Dir: "auth"}},
		{ID: "example.com/r/api#routes", Kind: graph.KindFunction, Name: "routes", Data: &graph.DeclData{Package: "example.com/r/api", Source: "func routes(r chi.Router) {\n\tr.Use(auth.Session)\n\tr.Post(\"/orders\", create)\n}"}},
		{ID: "example.com/r/api#create", Kind: graph.KindFunction, Name: "create", Data: &graph.DeclData{Package: "example.com/r/api", Source: "func create() {}"}},
		{ID: "example.com/r/cmd/app#main", Kind: graph.KindFunction, Name: "main", Data: &graph.DeclData{Package: "example.com/r/cmd/app", Source: "func main() {\n\tserve(audit.Log(handler()))\n}"}},
		{ID: "example.com/r/cmd/app#handler", Kind: graph.KindFunction, Name: "handler", Data: &graph.DeclData{Package: "example.com/r/cmd/app", Source: "func handler() http.Handler {\n\tr := chi.NewRouter()\n\troutes(r)\n\treturn r\n}"}},
		{ID: "example.com/r/audit", Kind: graph.KindPackage, Name: "audit", Data: &graph.PackageData{ImportPath: "example.com/r/audit", Name: "audit", Module: "example.com/r", Dir: "audit"}},
		{ID: "http:POST /orders", Kind: graph.KindEndpoint, Name: "POST /orders", Data: &graph.EndpointData{Method: "POST", Path: "/orders", Registrar: "example.com/r/api#routes"}},
		{ID: "db:orders", Kind: graph.KindTable, Name: "orders", Data: &graph.TableData{Schema: "public", Name: "orders"}},
		{ID: "db:audit", Kind: graph.KindTable, Name: "audit", Data: &graph.TableData{Schema: "public", Name: "audit", Comment: "who did what"}},
	} {
		if err := g.AddNode(n); err != nil {
			t.Fatal(err)
		}
	}
	g.AddEdge(graph.Edge{From: "example.com/r/api", To: "example.com/r/auth", Kind: graph.EdgeImports})
	g.AddEdge(graph.Edge{From: "example.com/r/auth", To: "example.com/r/lib", Kind: graph.EdgeImports})
	g.AddEdge(graph.Edge{From: "example.com/r/cmd/app", To: "example.com/r/audit", Kind: graph.EdgeImports})
	g.AddEdge(graph.Edge{From: "example.com/r/cmd/app#main", To: "example.com/r/cmd/app#handler", Kind: graph.EdgeCalls})
	g.AddEdge(graph.Edge{From: "example.com/r/cmd/app#handler", To: "example.com/r/api#routes", Kind: graph.EdgeCalls})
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
		Packages: map[string][]llm.Block{
			"example.com/r/api": {
				{Section: "overview", Text: "It serves the orders.", Evidence: []string{"example.com/r/api#create"}},
				{Section: "usage", Text: "Call routes once.", Evidence: []string{"example.com/r/api#routes"}},
			},
			"example.com/r/auth":  {{Section: "overview", Text: "It checks the session cookie.", Evidence: []string{"example.com/r/auth"}}},
			"example.com/r/audit": {{Section: "overview", Text: "It logs each request.", Evidence: []string{"example.com/r/audit"}}},
			"example.com/r/lib":   {{Section: "overview", Text: "It runs things.", Evidence: []string{"example.com/r/lib"}}},
		},
		Tables: map[string][]llm.Block{"db:orders": {
			{Target: "db:orders", Text: "One row per order.", Evidence: []string{"db:orders"}},
			{Target: "db:orders#id", Text: "The number of the order.", Evidence: []string{"db:orders"}},
		}},
		UseCases: map[string][]llm.Block{"http:POST /orders": {{Section: "flow", Text: "It stores the order.", Evidence: []string{"example.com/r/api#create"}}}},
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
	opts := Options{Graph: g, Client: fake, Store: &cache.Store{Repo: repo}, Models: Models{Page: "opus"}, Language: "en"}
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
	opts := Options{Graph: g, Client: fake, Store: &cache.Store{Repo: repo}, Models: Models{Page: "opus"}, Language: "en"}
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
	// 処理の流れの概要の入力は、どれか一つが欠けても、変わっても作り直す
	for name, change := range map[string]func(*OverviewInput){
		"a use case that was not described": func(in *OverviewInput) { in.UseCases = nil },
		"another package overview":          func(in *OverviewInput) { in.Packages["example.com/r/auth"][0].Text = "It checks a token." },
		"another table description":         func(in *OverviewInput) { in.Tables["db:orders"][0].Text = "One row per cart." },
	} {
		in = overviewInput()
		change(&in)
		if OverviewKey(opts, in) == OverviewKey(opts, overviewInput()) {
			t.Errorf("%s must change the key", name)
		}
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

// TestOverviewMaterial は、一つのリクエストに起きることを書く入力に、入口を登録する関数のソースからユースケースの流れまでが決めた順に入ることを確かめる。
// 登録する関数の呼び出し元は、近いものから順に、その後に入る。
func TestOverviewMaterial(t *testing.T) {
	g := overviewGraph(t)
	text, allowed := overviewMaterial(g, overviewInput())
	last := -1
	for _, want := range []string{"r.Use(auth.Session)", "chi.NewRouter()", "audit.Log(handler())", "It serves the orders.", "It logs each request.", "It checks the session cookie.", "public.audit: who did what", "public.orders: One row per order.", "It stores the order."} {
		i := strings.Index(text, want)
		if i < last || i < 0 {
			t.Errorf("%q is missing or out of order:\n%s", want, text)
		}
		last = i
	}
	// 概要でない節、直接は import していないパッケージ、列の説明は載せない
	for _, not := range []string{"Call routes once.", "It runs things.", "The number of the order."} {
		if strings.Contains(text, not) {
			t.Errorf("%q must not be in the input:\n%s", not, text)
		}
	}
	for _, id := range []string{"example.com/r/api#routes", "example.com/r/api", "example.com/r/auth", "db:orders", "http:POST /orders", "example.com/r/api#create"} {
		if !slices.Contains(allowed, id) {
			t.Errorf("%s must be allowed as evidence: %v", id, allowed)
		}
	}

	t.Run("上限を超えるときは、後ろのユースケースの流れから省く", func(t *testing.T) {
		defer func(b int) { overviewMaterialBudget = b }(overviewMaterialBudget)
		overviewMaterialBudget = estimateTokens(text) - 1
		got, allowed := overviewMaterial(g, overviewInput())
		if strings.Contains(got, "It stores the order.") || !strings.Contains(got, "One row per order.") || !strings.Contains(got, "(1 more items like these were omitted") {
			t.Errorf("the use case must be omitted first:\n%s", got)
		}
		if slices.Contains(allowed, "http:POST /orders") {
			t.Errorf("an omitted item must not be allowed as evidence: %v", allowed)
		}
	})

	t.Run("gRPC のサービスを登録する関数も入る", func(t *testing.T) {
		for _, n := range []graph.Node{
			{ID: "grpc:Stock", Kind: graph.KindService, Name: "Stock", Data: &graph.ServiceData{Name: "Stock", Register: "pb#RegisterStockServer"}},
			{ID: "example.com/r/rpc#serve", Kind: graph.KindFunction, Name: "serve", Data: &graph.DeclData{Package: "example.com/r/rpc", Source: "func serve() { grpc.NewServer(grpc.UnaryInterceptor(authn)) }"}},
		} {
			if err := g.AddNode(n); err != nil {
				t.Fatal(err)
			}
		}
		g.AddEdge(graph.Edge{From: "example.com/r/rpc#serve", To: "pb#RegisterStockServer", Kind: graph.EdgeCalls})
		if got, _ := overviewMaterial(g, overviewInput()); !strings.Contains(got, "grpc.UnaryInterceptor(authn)") {
			t.Errorf("the function that registers the gRPC service is missing:\n%s", got)
		}
	})
}
