package summarize

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/analyze/golang"
	"github.com/yito0000/repowiki/internal/cache"
	"github.com/yito0000/repowiki/internal/designdoc"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/llm"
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

func TestUseCasePrompt(t *testing.T) {
	g := shopGraph(t)
	opts := Options{Graph: g, Models: Models{Page: "opus"}, Language: "ja"}
	post := useCase(t, designdoc.UseCases(g, 5), "POST /orders")
	got, _, _, _ := UseCasePrompt(opts, Glossary{}, []designdoc.UseCase{post}, 5)
	got = strings.ReplaceAll(got, "\r\n", "\n")
	golden := filepath.Join("testdata", "usecase_prompt.golden")
	if *update {
		os.WriteFile(golden, []byte(got), 0o644)
	}
	want, _ := os.ReadFile(golden)
	if got != strings.ReplaceAll(string(want), "\r\n", "\n") {
		t.Errorf("prompt differs from golden (run go test -update):\n%s", got)
	}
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
}

func TestDescribeUseCases_Depth(t *testing.T) {
	g := shopGraph(t)
	repo := t.TempDir()
	fake := &recorder{}
	opts := Options{Graph: g, Client: fake, Store: &cache.Store{Root: filepath.Join(repo, ".repowiki")}, Models: Models{Page: "opus"}}
	ucs := []designdoc.UseCase{useCase(t, designdoc.UseCases(g, 5), "POST /orders")}
	if res := DescribeUseCases(context.Background(), opts, Glossary{}, ucs, 5); res.Calls != 1 {
		t.Fatalf("first = %+v", res)
	}
	if res := DescribeUseCases(context.Background(), opts, Glossary{}, ucs, 5); res.Calls != 0 {
		t.Errorf("second = %+v", res)
	}
	t.Run("sequence_max_depth を変えると説明が作り直される", func(t *testing.T) {
		if res := DescribeUseCases(context.Background(), opts, Glossary{}, ucs, 6); res.Calls != 1 {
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
	opts := Options{Graph: g, Client: outsideFake{}, Store: &cache.Store{Root: filepath.Join(repo, ".repowiki")}, Models: Models{Page: "opus"}}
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
	ucs := designdoc.UseCases(g, 5)
	defer func(l, b int) { useCaseGroupLimit, useCaseBudget = l, b }(useCaseGroupLimit, useCaseBudget)
	useCaseGroupLimit = 0
	t.Run("上限に収まれば起点のパッケージごとに一回にまとまる", func(t *testing.T) {
		useCaseBudget = UseCaseInputBudget
		if n := UseCaseCalls(opts, Glossary{}, ucs, 5); n != 2 {
			t.Errorf("calls = %d, want 2 (api and cmd/tool)", n)
		}
	})
	t.Run("まとめた入力が上限を超えると、パッケージの中が分けられる", func(t *testing.T) {
		useCaseBudget = 1300 // 一つなら収まり、二つでは超える
		groups := groupUseCases(opts, Glossary{}, ucs, 5)
		if len(groups) != 4 {
			t.Fatalf("groups = %d, want 4", len(groups))
		}
		for _, gr := range groups {
			if p, _, _, _ := UseCasePrompt(opts, Glossary{}, gr, 5); estimateTokens(p) > useCaseBudget {
				t.Errorf("%s: %d tokens exceed the budget", gr[0].Title, estimateTokens(p))
			}
		}
	})
	t.Run("二つ以上をまとめた組では、上限がどこにあってもソースを省かない", func(t *testing.T) {
		for useCaseBudget = 1300; useCaseBudget <= 3000; useCaseBudget += 5 {
			for _, gr := range groupUseCases(opts, Glossary{}, ucs, 5) {
				if p, _, _, _ := UseCasePrompt(opts, Glossary{}, gr, 5); len(gr) > 1 && strings.Contains(p, "source omitted") {
					t.Fatalf("budget %d: %d use cases from %s lose sources instead of being split", useCaseBudget, len(gr), gr[0].Title)
				}
			}
		}
	})
	t.Run("一つでも上限を超えるユースケースは、収まらない関数のソースを省く", func(t *testing.T) {
		useCaseBudget = 1000 // POST /orders は全体で約 1240
		p, _, _, _ := UseCasePrompt(opts, Glossary{}, []designdoc.UseCase{useCase(t, ucs, "POST /orders")}, 5)
		p = strings.ReplaceAll(p, "\r\n", "\n")
		if !strings.Contains(p, "Function id=example.com/shop/api#handler.create\n") {
			t.Errorf("the first function's source is omitted:\n%s", p)
		}
		if !strings.Contains(p, "(source omitted to fit the input limit)") || estimateTokens(p) > 1100 {
			t.Errorf("prompt (%d tokens) does not omit sources:\n%s", estimateTokens(p), p)
		}
	})
	t.Run("まとめた組の失敗は、起点のパッケージと数で示される", func(t *testing.T) {
		useCaseBudget = UseCaseInputBudget
		o := opts
		o.Client, o.Store = failFake{}, &cache.Store{Root: filepath.Join(t.TempDir(), ".repowiki")}
		res := DescribeUseCases(context.Background(), o, Glossary{}, ucs, 5)
		if len(res.Failed) != 2 || !strings.HasPrefix(res.Failed[0], "3 use cases of example.com/shop/api: ") {
			t.Errorf("failed = %v", res.Failed)
		}
	})
}
