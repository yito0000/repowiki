package designdoc

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/yito0000/repowiki/internal/analyze/golang"
	"github.com/yito0000/repowiki/internal/generate/block"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/graph/registry"
	"github.com/yito0000/repowiki/internal/platform/i18n"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

var (
	ucOnce  sync.Once
	ucGraph *graph.Graph
	ucErr   error
)

// usecaseGraph は testdata/usecase を一度だけ解析する。
func usecaseGraph(t *testing.T) *graph.Graph {
	t.Helper()
	ucOnce.Do(func() {
		var res *golang.Result
		res, ucErr = golang.Analyze(context.Background(), golang.Options{RepoRoot: filepath.Join("testdata", "usecase")})
		if res != nil {
			ucGraph = res.Graph
		}
	})
	if ucErr != nil {
		t.Fatal(ucErr)
	}
	return ucGraph
}

const (
	shopAPI   = "example.com/shop/api"
	shopOrder = "example.com/shop/order"
	shopStore = "example.com/shop/store"
)

func findUseCase(t *testing.T, ucs []UseCase, title string) UseCase {
	t.Helper()
	for _, u := range ucs {
		if u.Title == title {
			return u
		}
	}
	var titles []string
	for _, u := range ucs {
		titles = append(titles, u.Title)
	}
	t.Fatalf("no use case %q in %v", title, titles)
	return UseCase{}
}

func TestUseCases(t *testing.T) {
	g := usecaseGraph(t)
	ucs := UseCases(g, 5, i18n.Ja)
	t.Run("POST /orders のハンドラから OrderService.Create、Store.Save まで辿られる", func(t *testing.T) {
		u := findUseCase(t, ucs, "POST /orders")
		for _, f := range []string{shopAPI + "#handler.create", shopOrder + "#Service.Create", shopStore + "#sqlStore.Save", shopStore + "#memStore.Save"} {
			if !slices.Contains(u.Funcs, f) {
				t.Errorf("%s is not traced: %v", f, u.Funcs)
			}
		}
	})
	t.Run("8 段の呼び出しで 5 段めまでが辿られる", func(t *testing.T) {
		u := findUseCase(t, ucs, "GET /deep")
		if !slices.Contains(u.Funcs, "example.com/shop/deep#D4") || slices.Contains(u.Funcs, "example.com/shop/deep#D5") || !slices.Equal(u.Truncated, []string{"example.com/shop/deep#D4"}) {
			t.Errorf("funcs = %v, truncated = %v", u.Funcs, u.Truncated)
		}
	})
	t.Run("ほかの入口を持つ main は起点にならない", func(t *testing.T) {
		for _, u := range ucs {
			if u.Start == "example.com/shop/cmd/server#main" {
				t.Error("server main is a use case")
			}
		}
		findUseCase(t, ucs, "main（cmd/tool）")
	})
	t.Run("入口がなければユースケースがない", func(t *testing.T) {
		if got := UseCases(graph.New(), 5, i18n.Ja); len(got) != 0 {
			t.Errorf("use cases = %v", got)
		}
		if p := UseCasesPage(UseCasesInput{Graph: graph.New(), Links: nopLinks{}}); p != nil {
			t.Error("page must not be built")
		}
	})
}

func TestUseCasesPage_Golden(t *testing.T) {
	g := usecaseGraph(t)
	post := graph.EndpointID(shopAPI+"#Routes", "POST", "/orders")
	p := UseCasesPage(UseCasesInput{Graph: g, Links: nopLinks{}, Depth: 5,
		Descriptions: map[string][]llm.Block{post: {{Text: "注文を検証してから保存する。", Target: post, Evidence: []string{shopOrder + "#Service.Create"}}}},
		LLMBlock: func(from string, b llm.Block) block.Block {
			return block.Block{Kind: block.Paragraph, Text: b.Text, Basis: block.Judgment, Evidence: b.Evidence}
		}})
	got := block.Write(p.Blocks)
	golden := filepath.Join("testdata", "usecases.md")
	if *update {
		os.WriteFile(golden, []byte(got), 0o644)
	}
	want, _ := os.ReadFile(golden)
	if got != string(bytes.ReplaceAll(want, []byte("\r\n"), []byte("\n"))) {
		t.Errorf("differs from golden (run go test -update):\n%s", got)
	}
	section := func(title string) string {
		i := strings.Index(got, "## "+title+"\n")
		if i < 0 {
			t.Fatalf("no section %s", title)
		}
		rest := got[i+1:]
		if j := strings.Index(rest, "\n## "); j >= 0 {
			rest = rest[:j]
		}
		return rest
	}
	t.Run("Store の実装が二つあると二つの実装への呼び出しが点線で描かれる", func(t *testing.T) {
		s := section("POST /orders")
		if strings.Count(s, "-->>") < 2 || !strings.Contains(s, "store.memStore.Save") || !strings.Contains(s, "store.sqlStore.Save") {
			t.Error(s)
		}
	})
	t.Run("ExecContext への矢印が一つ描かれ、その先は描かれない", func(t *testing.T) {
		s := section("POST /orders")
		if strings.Count(s, ": ExecContext") != 1 {
			t.Error(s)
		}
	})
	t.Run("5 段めの関数に以下省略が添えられる", func(t *testing.T) {
		if s := section("GET /deep"); !strings.Contains(s, "Note over") || !strings.Contains(s, "以下省略") {
			t.Error(s)
		}
	})
	t.Run("--no-llm では説明がなくシーケンス図だけが載る", func(t *testing.T) {
		md := block.Write(UseCasesPage(UseCasesInput{Graph: g, Links: nopLinks{}, Depth: 5}).Blocks)
		if strings.Contains(md, "注文を検証してから") || !strings.Contains(md, "sequenceDiagram") {
			t.Error(md)
		}
	})
}

func TestRuleCandidates(t *testing.T) {
	g := usecaseGraph(t)
	got := RuleCandidates(g, []string{shopOrder + "#Order"})
	t.Run("明細が空ならエラーを返す Order.Validate は候補に入る", func(t *testing.T) {
		if !slices.Contains(got, shopOrder+"#Order.Validate") {
			t.Errorf("candidates = %v", got)
		}
	})
	t.Run("フィールドを返すだけの Order.ID は候補に入らない", func(t *testing.T) {
		if slices.Contains(got, shopOrder+"#Order.ID") {
			t.Errorf("candidates = %v", got)
		}
	})
	t.Run("Order を引数に取り検証する Service.Create は候補に入る", func(t *testing.T) {
		if !slices.Contains(got, shopOrder+"#Service.Create") {
			t.Errorf("candidates = %v", got)
		}
	})
}

func TestBusinessLogic_Golden(t *testing.T) {
	g := usecaseGraph(t)
	validate := shopOrder + "#Order.Validate"
	in := BusinessLogicInput{Graph: g, Links: nopLinks{}, Depth: 5, DomainTypes: []string{shopOrder + "#Order"},
		Rules: map[string][]llm.Block{validate: {{Text: "明細のない注文は受け付けない。", Target: validate, Evidence: []string{validate}}}},
		LLMBlock: func(from string, b llm.Block) block.Block {
			return block.Block{Kind: block.Paragraph, Text: b.Text, Basis: block.Judgment, Evidence: b.Evidence}
		}}
	p := BusinessLogic(in)
	if p == nil {
		t.Fatal("page must be built")
	}
	got := block.Write(p.Blocks)
	golden := filepath.Join("testdata", "business-logic.md")
	if *update {
		os.WriteFile(golden, []byte(got), 0o644)
	}
	want, _ := os.ReadFile(golden)
	if got != string(bytes.ReplaceAll(want, []byte("\r\n"), []byte("\n"))) {
		t.Errorf("differs from golden (run go test -update):\n%s", got)
	}
	t.Run("POST /orders と PUT /orders/{id} から Order.Validate に到達すると二つのユースケースへのリンクが載る", func(t *testing.T) {
		if !strings.Contains(got, "[POST /orders](design/usecases.md#post-orders)") || !strings.Contains(got, "[PUT /orders/{id}](design/usecases.md#put-ordersid)") {
			t.Error(got)
		}
	})
	t.Run("候補の辺を経由した到達はそのことが示される", func(t *testing.T) {
		save := shopStore + "#sqlStore.Save"
		reach := ReachingUseCases(g, UseCases(g, 5, i18n.Ja), save)
		if len(reach) == 0 || !reach[0].ViaCandidate {
			t.Errorf("reach = %+v", reach)
		}
	})
	t.Run("domain.yaml にドメインの型がなければページが作られない", func(t *testing.T) {
		in2 := in
		in2.DomainTypes = DomainTypes(g, &registry.Registry{})
		if BusinessLogic(in2) != nil {
			t.Error("page is built")
		}
	})
	t.Run("--no-llm ではページが作られない", func(t *testing.T) {
		in2 := in
		in2.Rules = nil
		if BusinessLogic(in2) != nil {
			t.Error("page is built")
		}
	})
}

// TestUseCases_PackageLevelFlagSets は、FlagSet をパッケージ変数に置いた CLI でも、main から始まるユースケースが残ることを確かめる。
func TestUseCases_PackageLevelFlagSets(t *testing.T) {
	res, err := golang.Analyze(context.Background(), golang.Options{RepoRoot: filepath.Join("testdata", "flagvars")})
	if err != nil {
		t.Fatal(err)
	}
	var starts []string
	for _, u := range UseCases(res.Graph, 5, i18n.Ja) {
		starts = append(starts, u.Start)
	}
	if want := []string{"example.com/flagvars#main"}; !slices.Equal(starts, want) {
		t.Errorf("use cases start at %q, want %q", starts, want)
	}
}
