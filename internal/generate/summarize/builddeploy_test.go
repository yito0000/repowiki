package summarize

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/yito0000/repowiki/internal/analyze/ci"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/cache"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

// jobDescriber は偽の LLM。ジョブごとに、ジョブと、返してよい根拠のうちビルドの設定のノードを根拠にした段落を返す。
type jobDescriber struct {
	mu    sync.Mutex
	calls []llm.Request
}

func (d *jobDescriber) Complete(_ context.Context, req llm.Request) (llm.Response, error) {
	d.mu.Lock()
	d.calls = append(d.calls, req)
	d.mu.Unlock()
	var blocks []llm.Block
	for _, target := range req.Targets {
		ev := []string{target}
		for _, id := range req.Allowed {
			if strings.HasPrefix(id, "release:") && strings.Contains(target, "#jobs.release") {
				ev = append(ev, id)
			}
		}
		blocks = append(blocks, llm.Block{Kind: llm.Paragraph, Section: req.Sections[0], Target: target, Text: "about " + target, Basis: llm.Judgment, Evidence: ev})
	}
	return llm.Response{Blocks: blocks, Cost: 0.01}, nil
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func ciGraph(t *testing.T, repo string) *graph.Graph {
	t.Helper()
	g := graph.New()
	if err := ci.Analyze(repo, g, nil); err != nil {
		t.Fatal(err)
	}
	return g
}

func TestDescribeBuildDeploy(t *testing.T) {
	repo := t.TempDir()
	writeFile(t, filepath.Join(repo, ".goreleaser.yaml"), "builds:\n  - goos: [linux]\nbrews:\n  - repository: {owner: o, name: tap}\n")
	writeFile(t, filepath.Join(repo, ".github", "workflows", "release.yml"), "on:\n  push:\n    tags: ['v*']\njobs:\n  release:\n    runs-on: ubuntu-latest\n    steps:\n      - run: goreleaser release --clean\n")
	writeFile(t, filepath.Join(repo, ".github", "workflows", "ci.yml"), "on: [push]\njobs:\n  test:\n    runs-on: ubuntu-latest\n    steps:\n      - run: go test ./...\n")
	fake := &jobDescriber{}
	opts := Options{Client: fake, Store: &cache.Store{Root: filepath.Join(repo, ".repowiki")}, Models: Models{Page: "opus"}, Common: []string{"v-test"}, Language: "ja"}

	res := DescribeBuildDeploy(context.Background(), opts, ciGraph(t, repo))
	if res.Calls != 2 || len(res.Failed) != 0 || res.Left != 0 {
		t.Fatalf("result = %+v", res)
	}
	job := graph.JobID(".github/workflows/release.yml", "release")
	blocks := res.Jobs[job]
	if len(blocks) != 1 || !slices.Equal(blocks[0].Evidence, []string{job, graph.ReleaseTargetID(".goreleaser.yaml")}) {
		t.Errorf("release job blocks = %+v", blocks)
	}
	for _, req := range fake.calls {
		if req.Model != "opus" || req.Stage != llm.StagePage {
			t.Errorf("request = %s %s", req.Model, req.Stage)
		}
		if slices.Contains(req.Targets, job) && !strings.Contains(req.Prompt, "goreleaser release --clean") {
			t.Errorf("the prompt must contain the run of the step:\n%s", req.Prompt)
		}
		if slices.Contains(req.Targets, job) {
			checkPromptGolden(t, "build-deploy", req.Prompt)
		}
	}

	// 二回目：キャッシュから読み、呼ばない
	if res := DescribeBuildDeploy(context.Background(), opts, ciGraph(t, repo)); res.Calls != 0 || len(res.Jobs) != 2 {
		t.Errorf("second run = %+v", res)
	}

	// ステップの run を変えると、そのワークフローだけを作り直す
	writeFile(t, filepath.Join(repo, ".github", "workflows", "ci.yml"), "on: [push]\njobs:\n  test:\n    runs-on: ubuntu-latest\n    steps:\n      - run: go test -race ./...\n")
	fake.calls = nil
	if res := DescribeBuildDeploy(context.Background(), opts, ciGraph(t, repo)); res.Calls != 1 {
		t.Errorf("after editing ci.yml: calls = %d", res.Calls)
	}
	if len(fake.calls) != 1 || !slices.Contains(fake.calls[0].Targets, graph.JobID(".github/workflows/ci.yml", "test")) {
		t.Errorf("only ci.yml must be described again: %+v", fake.calls)
	}
}

func TestDescribeBuildDeploy_Stopped(t *testing.T) {
	repo := t.TempDir()
	writeFile(t, filepath.Join(repo, ".github", "workflows", "ci.yml"), "on: [push]\njobs:\n  test:\n    runs-on: ubuntu-latest\n")
	mon := &llm.UsageMonitor{}
	mon.StopForCredits()
	fake := &jobDescriber{}
	opts := Options{Client: fake, Store: &cache.Store{Root: filepath.Join(repo, ".repowiki")}, Monitor: mon}
	res := DescribeBuildDeploy(context.Background(), opts, ciGraph(t, repo))
	if res.Left != 1 || res.Calls != 0 || len(fake.calls) != 0 {
		t.Errorf("result = %+v", res)
	}
}
