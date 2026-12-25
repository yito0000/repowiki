package main

import (
	"context"
	"errors"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/yito0000/repowiki/internal/analyze/golang"
	"github.com/yito0000/repowiki/internal/generate/summarize"
	"github.com/yito0000/repowiki/internal/platform/cache"
	"github.com/yito0000/repowiki/internal/platform/config"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

// errNotCalled は、横取りした呼び出しに返す。LLM は呼ばない。
var errNotCalled = errors.New("filesummary: captured, not sent")

// callBudget は一回の呼び出しの費用の上限（USD）。internal/pipeline の callBudget と同じ値にする。
const callBudget = 2.0

// Capture は、generate がファイル要約で送る入力を、LLM を呼ばずに集める。
// 本体の summarize.Runner に作らせるので、プロンプト、スキーマ、返してよい ID は本番と同じになる。
// 返す map のキーは、組の先頭のファイルのパスである。
func Capture(ctx context.Context, repo, model, language, storeDir string) (map[string]llm.Request, error) {
	res, err := golang.Analyze(ctx, golang.Options{RepoRoot: repo})
	if err != nil {
		return nil, err
	}
	var mu sync.Mutex
	reqs := map[string]llm.Request{}
	client := &llm.Fake{Func: func(_ context.Context, r llm.Request) (llm.Response, error) {
		if slices.Equal(r.Sections, summarize.FileSections) && len(r.Targets) > 0 {
			mu.Lock()
			reqs[r.Targets[0]] = r
			mu.Unlock()
		}
		return llm.Response{}, errNotCalled
	}}
	runner, err := summarize.New(summarize.Options{
		Graph: res.Graph, RepoRoot: repo, Client: client, Store: &cache.Store{Repo: storeDir},
		Models:   summarize.Models{Summary: model, Page: config.DefaultPageModel},
		Language: language, Concurrency: 1, Monitor: &llm.UsageMonitor{Limit: 1}, Budget: callBudget,
	})
	if err != nil {
		return nil, err
	}
	runner.Run(ctx)
	return reqs, nil
}

// sourceLines は、プロンプトに入ったソースの行数を数える（組の合計）。
func sourceLines(r llm.Request) int {
	n, in := 0, false
	for _, l := range strings.Split(r.Prompt, "\n") {
		switch {
		case strings.HasPrefix(l, "<REPO_INPUT_"):
			in = true
		case strings.HasPrefix(l, "</REPO_INPUT_"):
			in = false
		case in:
			n++
		}
	}
	return n
}

func sortedKeys(m map[string]llm.Request) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
