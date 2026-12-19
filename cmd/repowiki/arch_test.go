package main

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/yito0000/repowiki/internal/platform/llm"
)

// groupCalls は、束ねの呼び出しに渡されたパッケージを記録する偽の LLM を差し込む。
func groupCalls(t *testing.T) *[][]string {
	t.Helper()
	var mu sync.Mutex
	var calls [][]string
	fakeLLM(t, func(_ *llm.UsageMonitor, r llm.Request) (llm.Response, error) {
		if len(r.Schema) > 0 && strings.Contains(string(r.Schema), `"components"`) {
			var ids []string
			for _, line := range strings.Split(r.Prompt, "\n") {
				if id, ok := strings.CutPrefix(line, "Package id="); ok {
					ids = append(ids, id)
				}
			}
			mu.Lock()
			calls = append(calls, ids)
			mu.Unlock()
		}
		return llm.Response{}, nil
	})
	return &calls
}

func TestGenerate_CallgraphFlag(t *testing.T) {
	code, _, stderr := runCLI("generate", ".", "--out", "wiki", "--callgraph=rta")
	if code != 2 || !strings.Contains(stderr, "vta, cha") {
		t.Errorf("exit %d: %s", code, stderr)
	}
}

func TestGenerate_NoLLMArchitecture(t *testing.T) {
	repo, out := fixtureRepo(t)
	code, stdout, stderr := runCLI("generate", repo, "--out", out, "--no-llm", "--callgraph=cha")
	if code != 0 || !strings.Contains(stdout, "CHA") {
		t.Fatalf("exit %d: %s %s", code, stdout, stderr)
	}
	page := snapshot(t, out)["design/architecture.md"]
	if !strings.Contains(page, "## Dependencies between packages") || !strings.Contains(page, "## Imports") || strings.Contains(page, "## Components") {
		t.Errorf("page:\n%s", page)
	}
	if _, err := os.Stat(filepath.Join(repo, ".repowiki", "components.yaml")); !os.IsNotExist(err) {
		t.Error("components.yaml must not be written with --no-llm")
	}
}

func TestGenerate_Components(t *testing.T) {
	calls := groupCalls(t)
	repo, out := fixtureRepo(t)
	if code, _, stderr := runCLI("generate", repo, "--out", out); code != 0 {
		t.Fatal(stderr)
	}
	compPath := filepath.Join(repo, ".repowiki", "components.yaml")
	data, err := os.ReadFile(compPath)
	if err != nil || !strings.Contains(string(data), "slug: all") || len(*calls) != 1 || len((*calls)[0]) != 3 {
		t.Fatalf("components.yaml = %s, calls = %v, err = %v", data, *calls, err)
	}

	// パッケージを一つ足すと、新しいパッケージだけが渡される
	os.MkdirAll(filepath.Join(repo, "extra"), 0o755)
	os.WriteFile(filepath.Join(repo, "extra", "extra.go"), []byte("// Package extra is extra.\npackage extra\n"), 0o644)
	if code, _, stderr := runCLI("generate", repo, "--out", out); code != 0 {
		t.Fatal(stderr)
	}
	if len(*calls) != 2 || strings.Join((*calls)[1], ",") != "example.com/mod/extra" {
		t.Errorf("calls = %v", *calls)
	}

	// 利用者が title を書き換えると、ページの表示名が変わる
	data, _ = os.ReadFile(compPath)
	os.WriteFile(compPath, []byte(strings.Replace(string(data), "title: All", "title: すべて", 1)), 0o644)
	if code, _, stderr := runCLI("generate", repo, "--out", out); code != 0 {
		t.Fatal(stderr)
	}
	if page := snapshot(t, out)["design/architecture.md"]; !strings.Contains(page, "### すべて") {
		t.Errorf("page:\n%s", page)
	}
	if len(*calls) != 2 {
		t.Errorf("no grouping is needed: %v", *calls)
	}
}

func TestGenerate_Frozen(t *testing.T) {
	calls := groupCalls(t)
	repo, out := fixtureRepo(t)
	os.MkdirAll(filepath.Join(repo, ".repowiki"), 0o755)
	comp := "components:\n  - slug: core\n    title: Core\n    members:\n      - example.com/mod/core\nexcluded: []\n"
	compPath := filepath.Join(repo, ".repowiki", "components.yaml")
	os.WriteFile(compPath, []byte(comp), 0o644)
	code, _, stderr := runCLI("generate", repo, "--out", out, "--frozen")
	if code != 0 || !strings.Contains(stderr, "listed as unsorted") {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	if data, _ := os.ReadFile(compPath); string(data) != comp || len(*calls) != 0 {
		t.Errorf("components.yaml changed or grouping called: %s %v", data, *calls)
	}
	if page := snapshot(t, out)["design/architecture.md"]; !strings.Contains(page, "### Unsorted") {
		t.Errorf("page:\n%s", page)
	}
	if _, err := os.Stat(filepath.Join(repo, ".repowiki", "pages.yaml")); !os.IsNotExist(err) {
		t.Error("pages.yaml must not be written with --frozen")
	}
}

func TestGenerate_ReservedSlug(t *testing.T) {
	fakeLLM(t, nil)
	repo, out := fixtureRepo(t)
	os.MkdirAll(filepath.Join(repo, ".repowiki"), 0o755)
	os.WriteFile(filepath.Join(repo, ".repowiki", "components.yaml"), []byte("components:\n  - slug: index\n    title: x\n    members: []\n"), 0o644)
	code, _, stderr := runCLI("generate", repo, "--out", out)
	if code != 2 || !strings.Contains(stderr, "reserved") || !strings.Contains(stderr, "components.yaml") {
		t.Errorf("exit %d: %s", code, stderr)
	}
}
