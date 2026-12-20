package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/platform/llm"
)

// walkthroughRepo は、二つの入口を順に使う手順の書かれた README を describedRepo に足す。
func walkthroughRepo(t *testing.T) string {
	t.Helper()
	repo := describedRepo(t)
	writeFiles(t, repo, map[string]string{"README.md": "# Shop\n\n## Walkthrough\n\n```bash\ncurl localhost:8080/orders\ncurl localhost:8080/orders/1\n```\n"})
	return repo
}

// TestGenerate_UsageFlows は、利用の流れのページが、順を示した文書、入口の説明のページ、入口を登録したソースにつながり、
// check と html が通り、何も変えなければ聞き直さないことを確かめる。
func TestGenerate_UsageFlows(t *testing.T) {
	calls := fakeLLM(t, nil)
	repo := walkthroughRepo(t)
	out, site := filepath.Join(repo, "wiki"), filepath.Join(repo, "site")
	run := func(args ...string) {
		t.Helper()
		if code, stdout, stderr := runCLI(args...); code != 0 {
			t.Fatalf("%v: exit %d: %s%s", args, code, stdout, stderr)
		}
	}
	run("generate", repo, "--out", out)
	page := snapshot(t, out)["design/usage-flows.md"]
	for _, want := range []string{
		"## Everyday use\n\nSomeone gets it done. Evidence: [`Walkthrough`](../../README.md#L3)\n\n| Step | Entry point | What the user does |",
		"| 1 | [ANY /orders](usecases.md#any-orders) ([source](../../main.go#L10)) | Start here. |",
		"| 2 | [GET /orders/{id}](usecases.md#get-ordersid) ([source](../../main.go#L11)) | Go on. |",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %q:\n%s", want, page)
		}
	}
	if strings.Contains(page, "was inferred from the descriptions") {
		t.Errorf("an order shown by a document must not be called inferred from the descriptions:\n%s", page)
	}

	run("check", repo, "--out", out)
	run("html", repo, "--out", out, "--dest", site)
	html := snapshot(t, site)["design/usage-flows.html"]
	if i := strings.Index(html, "Start here."); i < 0 || !strings.Contains(html[strings.LastIndex(html[:i], "<tr"):i], "basis-judgment") {
		t.Errorf("a step must be marked as the judgment of the LLM:\n%s", html)
	}

	calls.Store(0)
	run("generate", repo, "--out", out)
	if calls.Load() != 0 {
		t.Errorf("an unchanged repository made %d calls", calls.Load())
	}
}

// TestRun_LLMUsageLimitAtUsageFlows は、利用の流れで利用上限に当たると、その一回が残りに数えられ、ページを書かずに終わることを確かめる。
func TestRun_LLMUsageLimitAtUsageFlows(t *testing.T) {
	fakeLLM(t, func(mon *llm.UsageMonitor, r llm.Request) (llm.Response, error) {
		if strings.Contains(string(r.Schema), `"flows"`) {
			mon.Observe(llm.RateLimit{Utilization: 0.6, HasUtilization: true, ResetsAt: mustTime(t)})
			return llm.Response{}, llm.ErrCreditsRequired // 待たずに止まる
		}
		return llm.Response{}, nil
	})
	repo := describedRepo(t)
	out := filepath.Join(repo, "wiki")
	code, _, stderr := runCLI("generate", repo, "--out", out, "--concurrency", "1")
	if code != 3 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	// 残りは、利用の流れ、テストのケースの判断、エンドポイントの入出力、プロダクト概要
	for _, want := range []string{"the usage flows", "4 calls are left", "The pages were not written"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr lacks %q: %s", want, stderr)
		}
	}
	if _, err := os.Stat(filepath.Join(out, "index.md")); err == nil {
		t.Error("the pages must not be written")
	}
}
