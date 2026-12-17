package main

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/generate/reference"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/graph/registry"
)

func TestReferenceMoves(t *testing.T) {
	g := graph.New()
	g.AddNode(graph.Node{ID: graph.ModuleID("example.com/mod"), Kind: graph.KindModule, Data: &graph.ModuleData{Path: "example.com/mod", Dir: "."}})
	g.AddNode(graph.Node{ID: graph.ModuleID("example.com/mod/sub"), Kind: graph.KindModule, Data: &graph.ModuleData{Path: "example.com/mod/sub", Dir: "sub"}})
	g.AddNode(graph.Node{ID: "cli:sub", Kind: graph.KindCommand, Location: graph.Location{File: "sub/main.go"}})
	feats := &registry.Registry{Units: []registry.Unit{{Slug: "sub", Title: "Sub", Members: []string{"cli:sub"}}}}
	got := referenceMoves(g, feats, reference.Split{ByModule: true})
	if !slices.Equal(got, []string{"reference/sub.md -> reference/example.com/mod/sub/sub.md"}) {
		t.Errorf("moves = %v", got)
	}
	if got := referenceMoves(g, feats, reference.Split{}); got != nil {
		t.Errorf("not split: moves = %v", got)
	}
}

func TestGenerate_FeatureReference(t *testing.T) {
	fakeLLM(t, nil)
	repo, out := fixtureRepo(t)
	if code, _, stderr := runCLI("generate", repo, "--out", out); code != 0 {
		t.Fatal(stderr)
	}
	data, err := os.ReadFile(filepath.Join(repo, ".repowiki", "features.yaml"))
	if err != nil || !strings.Contains(string(data), "slug: everything") {
		t.Fatalf("features.yaml = %s, err = %v", data, err)
	}
	pages := snapshot(t, out)
	if _, ok := pages["reference/index.md"]; !ok {
		t.Fatalf("pages = %v", pageNames(pages))
	}
	if _, ok := pages["reference/everything.md"]; !ok {
		t.Errorf("pages = %v", pageNames(pages))
	}
	// 生成の直後の check では、どのページにも載っていない対象は報告されない
	if code, stdout, stderr := runCLI("check", repo, "--out", out); code != 0 || strings.Contains(stdout, "not on any page") {
		t.Errorf("check: exit %d\n%s%s", code, stdout, stderr)
	}
	// --no-llm では reference/ のページを作らない
	out2 := filepath.Join(repo, "wiki2")
	if code, _, stderr := runCLI("generate", repo, "--out", out2, "--no-llm"); code != 0 {
		t.Fatal(stderr)
	}
	for p := range snapshot(t, out2) {
		if strings.HasPrefix(p, "reference/") {
			t.Errorf("--no-llm wrote %s", p)
		}
	}
}

func pageNames(m map[string]string) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

func TestGenerate_DomainModel(t *testing.T) {
	fakeLLM(t, nil)
	repo, out := fixtureRepo(t)
	if code, _, stderr := runCLI("generate", repo, "--out", out); code != 0 {
		t.Fatal(stderr)
	}
	domainPath := filepath.Join(repo, ".repowiki", "domain.yaml")
	data, err := os.ReadFile(domainPath)
	if err != nil || !strings.Contains(string(data), "example.com/mod/core#Runner") {
		t.Fatalf("domain.yaml = %s, err = %v", data, err)
	}
	if page := snapshot(t, out)["design/domain-model.md"]; !strings.Contains(page, "classDiagram") || !strings.Contains(page, "### Runner") {
		t.Errorf("page:\n%s", page)
	}

	t.Run("members に関数の ID を書くと型ではないことが警告され、その ID は使われない", func(t *testing.T) {
		os.WriteFile(domainPath, []byte(strings.Replace(string(data), "members:\n", "members:\n      - example.com/mod#Hello\n", 1)), 0o644)
		code, _, stderr := runCLI("generate", repo, "--out", out)
		if code != 0 || !strings.Contains(stderr, "example.com/mod#Hello is not a type") {
			t.Errorf("exit %d, stderr = %s", code, stderr)
		}
		if strings.Contains(snapshot(t, out)["design/domain-model.md"], "### Hello") {
			t.Error("Hello is used as a domain type")
		}
	})
	t.Run("--frozen では domain.yaml が書き換えられない", func(t *testing.T) {
		os.WriteFile(domainPath, []byte("domain: []\nexcluded: []\n"), 0o644)
		if code, _, stderr := runCLI("generate", repo, "--out", out, "--frozen"); code != 0 {
			t.Fatal(stderr)
		}
		if got, _ := os.ReadFile(domainPath); string(got) != "domain: []\nexcluded: []\n" {
			t.Errorf("domain.yaml = %s", got)
		}
		if _, ok := snapshot(t, out)["design/domain-model.md"]; ok {
			t.Error("the page is written without domain types")
		}
	})
}

func coverageRepo(t *testing.T, pass bool) string {
	t.Helper()
	repo := t.TempDir()
	want := "1"
	if !pass {
		want = "2"
	}
	files := map[string]string{
		"go.mod":            "module example.com/cov\n\ngo 1.22\n",
		"calc/calc.go":      "package calc\n\n// One は 1 を返す。\nfunc One() int { return 1 }\n\n// Two は 2 を返す。\nfunc Two() int { return 2 }\n",
		"calc/calc_test.go": "package calc\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestOne(t *testing.T) {\n\tos.WriteFile(\"ran.txt\", nil, 0o644)\n\tif One() != " + want + " {\n\t\tt.Fatal(\"bad\")\n\t}\n}\n",
	}
	for rel, body := range files {
		p := filepath.Join(repo, filepath.FromSlash(rel))
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(body), 0o644)
	}
	return repo
}

func TestGenerate_WithCoverage(t *testing.T) {
	host := []string{"--goos", runtime.GOOS, "--goarch", runtime.GOARCH}
	t.Run("--with-coverage を指定しないと解析対象のテストが実行されず、カバレッジの数値がどのページにも現れない", func(t *testing.T) {
		repo := coverageRepo(t, true)
		out := filepath.Join(repo, "wiki")
		if code, _, stderr := runCLI(append([]string{"generate", repo, "--out", out, "--no-llm"}, host...)...); code != 0 {
			t.Fatal(stderr)
		}
		if _, err := os.Stat(filepath.Join(repo, "calc", "ran.txt")); err == nil {
			t.Error("the tests ran")
		}
		for p, md := range snapshot(t, out) {
			if strings.Contains(md, "カバレッジ") {
				t.Errorf("%s shows coverage", p)
			}
		}
	})
	t.Run("指定すると文単位のカバレッジが載り、条件網羅や分岐網羅の数値は出ない", func(t *testing.T) {
		repo := coverageRepo(t, true)
		out := filepath.Join(repo, "wiki")
		if code, _, stderr := runCLI(append([]string{"generate", repo, "--out", out, "--no-llm", "--with-coverage"}, host...)...); code != 0 {
			t.Fatal(stderr)
		}
		pages := snapshot(t, out)
		if !strings.Contains(pages["design/testing.md"], "50.0%") || !strings.Contains(pages["modules/example.com/cov/pkg/calc/index.md"], "文単位のカバレッジは 50.0%") {
			t.Errorf("testing.md:\n%s", pages["design/testing.md"])
		}
		// 表の列は文単位のカバレッジだけで、条件網羅や分岐網羅の列はない
		if !strings.Contains(pages["design/testing.md"], "| パッケージ | カバレッジ | 文 |") {
			t.Error(pages["design/testing.md"])
		}
	})
	t.Run("解析対象のテストの一つが失敗すると警告が出てカバレッジの数値が載らず、ほかのページは生成される", func(t *testing.T) {
		repo := coverageRepo(t, false)
		out := filepath.Join(repo, "wiki")
		code, _, stderr := runCLI(append([]string{"generate", repo, "--out", out, "--no-llm", "--with-coverage"}, host...)...)
		if code != 0 || !strings.Contains(stderr, "--with-coverage: the coverage is not shown") {
			t.Fatalf("exit %d, stderr = %s", code, stderr)
		}
		pages := snapshot(t, out)
		if _, ok := pages["design/testing.md"]; !ok || strings.Contains(pages["design/testing.md"], "## カバレッジ") {
			t.Errorf("testing.md:\n%s", pages["design/testing.md"])
		}
	})
}
