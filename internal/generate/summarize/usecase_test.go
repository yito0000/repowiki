package summarize

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/analyze/golang"
	"github.com/yito0000/repowiki/internal/generate/designdoc"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/cache"
	"github.com/yito0000/repowiki/internal/platform/i18n"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

func shopGraph(t *testing.T) *graph.Graph {
	t.Helper()
	res, err := golang.Analyze(context.Background(), golang.Options{RepoRoot: filepath.Join("..", "designdoc", "testdata", "usecase")})
	if err != nil {
		t.Fatal(err)
	}
	return res.Graph
}

func useCase(t *testing.T, ucs []designdoc.UseCase, title string) designdoc.UseCase {
	t.Helper()
	for _, u := range ucs {
		if u.Title == title {
			return u
		}
	}
	t.Fatalf("no use case %s", title)
	return designdoc.UseCase{}
}

// shopConcepts は、Order と memStore をドメインの型としたときに、流れの説明で触れさせる型と規則の候補。
func shopConcepts(g *graph.Graph, ucs []designdoc.UseCase) map[string]designdoc.UseCaseConcepts {
	types := []string{"example.com/shop/order#Order", "example.com/shop/store#memStore"}
	return designdoc.ConceptsOf(g, ucs, types, designdoc.RuleCandidates(g, types))
}

// flipFirst は、最初の項目の ViaCandidate だけを反転した写しを返す。
func flipFirst(refs []designdoc.ConceptRef) []designdoc.ConceptRef {
	out := slices.Clone(refs)
	out[0].ViaCandidate = !out[0].ViaCandidate
	return out
}

func TestUseCasePrompt(t *testing.T) {
	g := shopGraph(t)
	opts := Options{Graph: g, Models: Models{Page: "opus"}, Language: "ja"}
	ucs := designdoc.UseCases(g, 5, i18n.Ja)
	post := useCase(t, ucs, "POST /orders")
	got, _, allowed, key := UseCasePrompt(opts, Glossary{}, []designdoc.UseCase{post}, shopConcepts(g, ucs), 5)
	got = strings.ReplaceAll(got, "\r\n", "\n")
	checkPromptGolden(t, "usecase", got)
	t.Run("memStore と sqlStore への辺が候補として示される", func(t *testing.T) {
		for _, s := range []string{"memStore.Save (candidate", "sqlStore.Save (candidate"} {
			if !strings.Contains(got, s) {
				t.Errorf("%q is not in the prompt", s)
			}
		}
	})
	t.Run("説明の指示にどちらかを断定しないことが含まれる", func(t *testing.T) {
		if !strings.Contains(got, "never state which implementation is called") {
			t.Error("the instruction is missing")
		}
	})
	t.Run("登場する型と規則の候補が示され、候補の先にだけあるものは区別される", func(t *testing.T) {
		for _, s := range []string{
			"- type id=example.com/shop/order#Order synopsis=\"Order は一回の注文。\"\n",
			"- type id=example.com/shop/store#memStore synopsis=\"\" (only beyond a candidate call)\n",
			"Functions that may implement a business rule:\n- example.com/shop/order#Order.Validate\n",
		} {
			if !strings.Contains(got, s) {
				t.Errorf("%q is not in the prompt:\n%s", s, got)
			}
		}
	})
	t.Run("登場する型を根拠に使える", func(t *testing.T) {
		if !slices.Contains(allowed, "example.com/shop/order#Order") {
			t.Errorf("allowed = %v", allowed)
		}
	})
	t.Run("型か規則の候補が変わると、キャッシュキーの部品が変わる", func(t *testing.T) {
		full := shopConcepts(g, ucs)[post.ID]
		for name, c := range map[string]designdoc.UseCaseConcepts{
			"型が減る":          {Types: full.Types[1:], Rules: full.Rules},
			"規則が減る":         {Types: full.Types, Rules: full.Rules[1:]},
			"型が候補の先だけに変わる":  {Types: flipFirst(full.Types), Rules: full.Rules},
			"規則が候補の先だけに変わる": {Types: full.Types, Rules: flipFirst(full.Rules)},
		} {
			_, _, _, k := UseCasePrompt(opts, Glossary{}, []designdoc.UseCase{post}, map[string]designdoc.UseCaseConcepts{post.ID: c}, 5)
			if slices.Equal(k, key) {
				t.Errorf("%s: キーの部品が同じ", name)
			}
		}
	})
	t.Run("型の説明のコメントが変わると、キャッシュキーの部品が変わる", func(t *testing.T) {
		g2 := shopGraph(t)
		n, _ := g2.Node("example.com/shop/order#Order")
		dd, _ := graph.Data[*graph.DeclData](n)
		dd.Synopsis = "Order は注文の別の説明。"
		o := opts
		o.Graph = g2
		if _, _, _, k := UseCasePrompt(o, Glossary{}, []designdoc.UseCase{post}, shopConcepts(g, ucs), 5); slices.Equal(k, key) {
			t.Error("キーの部品が同じ")
		}
	})
	t.Run("型のないユースケースには一覧がない", func(t *testing.T) {
		p, _, _, _ := UseCasePrompt(opts, Glossary{}, []designdoc.UseCase{useCase(t, ucs, "GET /deep")}, shopConcepts(g, ucs), 5)
		if strings.Contains(p, "Domain types involved:") || strings.Contains(p, "Functions that may implement a business rule:") {
			t.Error(p)
		}
	})
}

func TestDescribeUseCases_Depth(t *testing.T) {
	g := shopGraph(t)
	repo := t.TempDir()
	fake := &recorder{}
	opts := Options{Graph: g, Client: fake, Store: &cache.Store{Repo: repo}, Models: Models{Page: "opus"}}
	ucs := []designdoc.UseCase{useCase(t, designdoc.UseCases(g, 5, i18n.Ja), "POST /orders")}
	if res := DescribeUseCases(context.Background(), opts, Glossary{}, ucs, nil, 5); res.Calls != 1 {
		t.Fatalf("first = %+v", res)
	}
	if res := DescribeUseCases(context.Background(), opts, Glossary{}, ucs, nil, 5); res.Calls != 0 {
		t.Errorf("second = %+v", res)
	}
	t.Run("sequence_max_depth を変えると説明が作り直される", func(t *testing.T) {
		if res := DescribeUseCases(context.Background(), opts, Glossary{}, ucs, nil, 6); res.Calls != 1 {
			t.Errorf("depth 6 = %+v", res)
		}
	})
}

// outsideFake は、候補の外の関数のブロックも返す。
type outsideFake struct{}

func (outsideFake) Complete(_ context.Context, req llm.Request) (llm.Response, error) {
	return llm.Response{Blocks: []llm.Block{
		{Section: "rule", Target: req.Targets[0], Text: "rule", Evidence: req.Targets[:1]},
		{Section: "rule", Target: "m/x#Outside", Text: "outside", Evidence: []string{"m/x#Outside"}},
	}}, nil
}

func TestSelectRules(t *testing.T) {
	g := shopGraph(t)
	repo := t.TempDir()
	opts := Options{Graph: g, Client: outsideFake{}, Store: &cache.Store{Repo: repo}, Models: Models{Page: "opus"}}
	cands := designdoc.RuleCandidates(g, []string{"example.com/shop/order#Order"})
	res := SelectRules(context.Background(), opts, Glossary{}, cands)
	t.Run("候補の外の関数が返ると捨てられる", func(t *testing.T) {
		if _, ok := res.Blocks["m/x#Outside"]; ok || len(res.Blocks) != 1 {
			t.Errorf("blocks = %+v", res.Blocks)
		}
	})
}

// failFake はどの呼び出しにも失敗を返す。
type failFake struct{}

func (failFake) Complete(context.Context, llm.Request) (llm.Response, error) {
	return llm.Response{}, errors.New("Prompt is too long")
}

func TestGroupUseCases_Budget(t *testing.T) {
	g := shopGraph(t)
	opts := Options{Graph: g, Models: Models{Page: "opus"}}
	ucs := designdoc.UseCases(g, 5, i18n.Ja)
	defer func(l, b int) { useCaseGroupLimit, useCaseBudget = l, b }(useCaseGroupLimit, useCaseBudget)
	useCaseGroupLimit = 0
	t.Run("上限に収まれば起点のパッケージごとに一回にまとまる", func(t *testing.T) {
		useCaseBudget = UseCaseInputBudget
		if n := UseCaseCalls(opts, Glossary{}, ucs, nil, 5); n != 2 {
			t.Errorf("calls = %d, want 2 (api and cmd/tool)", n)
		}
	})
	t.Run("まとめた入力が上限を超えると、パッケージの中が分けられる", func(t *testing.T) {
		useCaseBudget = 1600 // 一つなら収まり、二つでは超える
		groups := groupUseCases(opts, Glossary{}, ucs, nil, 5)
		if len(groups) != 4 {
			t.Fatalf("groups = %d, want 4", len(groups))
		}
		for _, gr := range groups {
			if p, _, _, _ := UseCasePrompt(opts, Glossary{}, gr, nil, 5); estimateTokens(p) > useCaseBudget {
				t.Errorf("%s: %d tokens exceed the budget", gr[0].Title, estimateTokens(p))
			}
		}
	})
	t.Run("二つ以上をまとめた組では、上限がどこにあってもソースを省かない", func(t *testing.T) {
		for useCaseBudget = 1600; useCaseBudget <= 3300; useCaseBudget += 5 {
			for _, gr := range groupUseCases(opts, Glossary{}, ucs, nil, 5) {
				if p, _, _, _ := UseCasePrompt(opts, Glossary{}, gr, nil, 5); len(gr) > 1 && strings.Contains(p, "source omitted") {
					t.Fatalf("budget %d: %d use cases from %s lose sources instead of being split", useCaseBudget, len(gr), gr[0].Title)
				}
			}
		}
	})
	t.Run("上限の判定に、型と規則の候補の一覧の分も入る", func(t *testing.T) {
		useCaseBudget = UseCaseInputBudget
		groups := groupUseCases(opts, Glossary{}, ucs, nil, 5)
		p, _, _, _ := useCasePrompt(opts, Glossary{}, groups[0], nil, 5, 0)
		useCaseBudget = estimateTokens(p) // 一覧がなければ、ちょうど収まる
		if n := UseCaseCalls(opts, Glossary{}, ucs, nil, 5); n != 2 {
			t.Fatalf("前提：一覧がなければ 2 回のはず: %d", n)
		}
		if n := UseCaseCalls(opts, Glossary{}, ucs, shopConcepts(g, ucs), 5); n != 3 {
			t.Errorf("calls = %d, want 3", n)
		}
	})
	t.Run("一つでも上限を超えるユースケースは、収まらない関数のソースを省く", func(t *testing.T) {
		useCaseBudget = 1300 // POST /orders は全体で約 1540
		p, _, _, _ := UseCasePrompt(opts, Glossary{}, []designdoc.UseCase{useCase(t, ucs, "POST /orders")}, nil, 5)
		p = strings.ReplaceAll(p, "\r\n", "\n")
		if !strings.Contains(p, "Function id=example.com/shop/api#handler.create\n") {
			t.Errorf("the first function's source is omitted:\n%s", p)
		}
		if !strings.Contains(p, "(source omitted to fit the input limit)") || estimateTokens(p) > 1400 {
			t.Errorf("prompt (%d tokens) does not omit sources:\n%s", estimateTokens(p), p)
		}
	})
	t.Run("まとめた組の失敗は、起点のパッケージと数で示される", func(t *testing.T) {
		useCaseBudget = UseCaseInputBudget
		o := opts
		o.Client, o.Store = failFake{}, &cache.Store{Repo: t.TempDir()}
		res := DescribeUseCases(context.Background(), o, Glossary{}, ucs, nil, 5)
		if len(res.Failed) != 2 || !strings.HasPrefix(res.Failed[0], "3 use cases of example.com/shop/api: ") {
			t.Errorf("failed = %v", res.Failed)
		}
	})
}
