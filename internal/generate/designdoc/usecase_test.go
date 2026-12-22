package designdoc

import (
	"bytes"
	"context"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/yito0000/repowiki/internal/analyze/golang"
	"github.com/yito0000/repowiki/internal/generate/block"
	"github.com/yito0000/repowiki/internal/generate/mermaid"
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
	section := func(md, title string) string {
		i := strings.Index(md, "## "+title+"\n")
		if i < 0 {
			t.Fatalf("no section %s", title)
		}
		rest := md[i+1:]
		if j := strings.Index(rest, "\n## "); j >= 0 {
			rest = rest[:j]
		}
		return rest
	}
	t.Run("参加者はパッケージで、パッケージをまたぐ呼び出しだけが描かれる", func(t *testing.T) {
		// Validate は同じパッケージ、errors.New、ExecContext、http.Error は外部なので描かれない。Store の二つの実装への Save は一つの点線にまとまる
		parts, lines := seqOf(section(got, "POST /orders"))
		wantParts := []string{"POST /orders", "api", "order", "store"}
		wantLines := []string{"POST /orders ->> api: create", "api ->> order: Create", "order -->> store: Save"}
		if !slices.Equal(parts, wantParts) || !slices.Equal(lines, wantLines) {
			t.Errorf("participants = %q, want %q\nlines = %q, want %q", parts, wantParts, lines, wantLines)
		}
	})
	t.Run("パッケージ main はディレクトリの名前で描かれる", func(t *testing.T) {
		parts, lines := seqOf(section(got, "main（cmd/tool）"))
		wantParts := []string{"main（cmd/tool）", "cmd/tool", "deep"}
		wantLines := []string{"main（cmd/tool） ->> cmd/tool: main", "cmd/tool ->> deep: D7"}
		if !slices.Equal(parts, wantParts) || !slices.Equal(lines, wantLines) {
			t.Errorf("participants = %q, want %q\nlines = %q, want %q", parts, wantParts, lines, wantLines)
		}
	})
	t.Run("5 段めの関数の先が同じパッケージの中の呼び出しだけなら、以下省略は添えられない", func(t *testing.T) {
		_, lines := seqOf(section(got, "GET /deep"))
		want := []string{"GET /deep ->> api: deep", "api ->> deep: D1"}
		if !slices.Equal(lines, want) {
			t.Errorf("lines = %q, want %q", lines, want)
		}
	})
	t.Run("深さ 3 で止まる Validate と sqlStore.Save の先は外部の呼び出しだけなので、以下省略は添えられない", func(t *testing.T) {
		md := block.Write(UseCasesPage(UseCasesInput{Graph: g, Links: nopLinks{}, Depth: 3}).Blocks)
		_, lines := seqOf(section(md, "POST /orders"))
		want := []string{"POST /orders ->> api: create", "api ->> order: Create", "order -->> store: Save"}
		if !slices.Equal(lines, want) {
			t.Errorf("lines = %q, want %q", lines, want)
		}
	})
	t.Run("深さ 1 では起点のハンドラの以下省略が api に添えられる", func(t *testing.T) {
		md := block.Write(UseCasesPage(UseCasesInput{Graph: g, Links: nopLinks{}, Depth: 1}).Blocks)
		_, lines := seqOf(section(md, "GET /deep"))
		want := []string{"GET /deep ->> api: deep", "Note over api: 以下省略"}
		if !slices.Equal(lines, want) {
			t.Errorf("lines = %q, want %q", lines, want)
		}
	})
	t.Run("--no-llm では説明がなくシーケンス図だけが載る", func(t *testing.T) {
		md := block.Write(UseCasesPage(UseCasesInput{Graph: g, Links: nopLinks{}, Depth: 5}).Blocks)
		if strings.Contains(md, "注文を検証してから") || !strings.Contains(md, "sequenceDiagram") {
			t.Error(md)
		}
	})
}

var (
	seqParticipant = regexp.MustCompile(`^\s*participant (\w+) as (.*)$`)
	seqArrow       = regexp.MustCompile(`^\s*(\w+)(-{1,2}>>)(\w+): (.*)$`)
	seqNote        = regexp.MustCompile(`^\s*Note over (\w+): (.*)$`)
)

// seqOf は Mermaid のシーケンス図から、参加者の名前と、矢印と注記の行を図の順に取り出す。行の両端は別名ではなく参加者の名前で書く。
func seqOf(md string) (parts, lines []string) {
	name := map[string]string{}
	for _, l := range strings.Split(md, "\n") {
		if m := seqParticipant.FindStringSubmatch(l); m != nil {
			name[m[1]] = m[2]
			parts = append(parts, m[2])
		} else if m := seqArrow.FindStringSubmatch(l); m != nil {
			lines = append(lines, name[m[1]]+" "+m[2]+" "+name[m[3]]+": "+m[4])
		} else if m := seqNote.FindStringSubmatch(l); m != nil {
			lines = append(lines, "Note over "+name[m[1]]+": "+m[2])
		}
	}
	return parts, lines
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

// TestUseCasesPage_RootPackage は、ルートのパッケージの参加者がパッケージ名で描かれることと、
// 呼び出しが同じパッケージの中と外部の関数だけなら、入口からの矢印だけが残ることを確かめる。
func TestUseCasesPage_RootPackage(t *testing.T) {
	res, err := golang.Analyze(context.Background(), golang.Options{RepoRoot: filepath.Join("testdata", "flagvars")})
	if err != nil {
		t.Fatal(err)
	}
	parts, lines := seqOf(block.Write(UseCasesPage(UseCasesInput{Graph: res.Graph, Links: nopLinks{}, Depth: 5}).Blocks))
	wantParts := []string{"flagvars", "main"}
	wantLines := []string{"flagvars ->> main: main"}
	if !slices.Equal(parts, wantParts) || !slices.Equal(lines, wantLines) {
		t.Errorf("participants = %q, want %q\nlines = %q, want %q", parts, wantParts, lines, wantLines)
	}
}

// TestUseCasesPage_OneNotePerPackage は、同じパッケージの二つの関数がどちらも深さの上限にあるとき、
// 「以下省略」がそのパッケージに一つだけ添えられることと、残る矢印が既に図にあれば添えられないことを確かめる。
func TestUseCasesPage_OneNotePerPackage(t *testing.T) {
	res, err := golang.Analyze(context.Background(), golang.Options{RepoRoot: filepath.Join("testdata", "notes")})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		title string
		depth int
		want  []string
	}{
		{"main（cmd/pair）", 2, []string{"main（cmd/pair） ->> cmd/pair: main", "cmd/pair ->> step: A", "Note over step: 以下省略", "cmd/pair ->> step: B"}},
		// 深さ 3 で止まる C の先の leaf.L への矢印は、後で辿る D から描かれる
		{"main（cmd/dup）", 3, []string{"main（cmd/dup） ->> cmd/dup: main", "cmd/dup ->> step: A", "cmd/dup ->> step: D", "step ->> leaf: L"}},
	} {
		md := block.Write(UseCasesPage(UseCasesInput{Graph: res.Graph, Links: nopLinks{}, Depth: c.depth}).Blocks)
		_, sec, _ := strings.Cut(md, "## "+c.title+"\n")
		sec, _, _ = strings.Cut(sec, "\n## ")
		if _, lines := seqOf(sec); !slices.Equal(lines, c.want) {
			t.Errorf("%s: lines = %q, want %q", c.title, lines, c.want)
		}
	}
}

// TestUseCasesPage_ParticipantPages は、パッケージの参加者にパッケージのページが付き、入口の参加者には付かないことを確かめる。
// 参加者のパッケージは図の根拠に入らないので、HTML の図でノードからページへ移るには、このページが要る。
func TestUseCasesPage_ParticipantPages(t *testing.T) {
	g := usecaseGraph(t)
	p := UseCasesPage(UseCasesInput{Graph: g, Links: nopLinks{}, Depth: 5,
		PackagePage: func(id string) string { return "modules/" + id + "/index.md" }})
	var d *mermaid.Diagram
	for i, b := range p.Blocks {
		if b.Kind == block.Heading && b.Text == "POST /orders" {
			d = p.Blocks[i+1].Diagram
		}
	}
	if d == nil {
		t.Fatal("no diagram for POST /orders")
	}
	pages := map[string]string{}
	for _, n := range d.Nodes {
		pages[n.Label] = n.Page
	}
	want := map[string]string{
		"POST /orders": "",
		"api":          "modules/" + shopAPI + "/index.md",
		"order":        "modules/" + shopOrder + "/index.md",
		"store":        "modules/" + shopStore + "/index.md",
	}
	if !maps.Equal(pages, want) {
		t.Errorf("pages = %v, want %v", pages, want)
	}
}
