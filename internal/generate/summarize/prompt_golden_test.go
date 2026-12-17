package summarize

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/generate/designdoc"
	"github.com/yito0000/repowiki/internal/graph/registry"
	"github.com/yito0000/repowiki/internal/platform/cache"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

// promptGolden は種類 kind のプロンプトの golden のパス。
func promptGolden(kind string) string {
	return filepath.Join("testdata", "prompts", kind+".golden")
}

// readGolden は golden を改行を LF にそろえて読む。
func readGolden(path string) (string, error) {
	b, err := os.ReadFile(path)
	return strings.ReplaceAll(string(b), "\r\n", "\n"), err
}

// TestPrompt_SummaryStages はパッケージ要約とモジュール要約のプロンプトを固定する。
// どちらも下流の要約を入力にするので、偽の LLM で一通り生成し、受け取ったプロンプトを比べる。
func TestPrompt_SummaryStages(t *testing.T) {
	repo := filepath.Join("testdata", "repo")
	rec := &recorder{}
	opts := options(repo, analyze(t, repo), rec)
	opts.Store = &cache.Store{Root: t.TempDir()}
	opts.Concurrency = 1
	run(t, opts)
	found := map[string]string{}
	for _, c := range rec.calls {
		switch {
		case strings.Contains(c.Prompt, "Summarize the package below:") && strings.Contains(c.Prompt, "(id=example.com/sum/internal/core)"):
			found["package"] = c.Prompt
		case strings.Contains(c.Prompt, "Summarize the Go module below:"):
			found["module"] = c.Prompt
		}
	}
	for _, kind := range []string{"package", "module"} {
		p, ok := found[kind]
		if !ok {
			t.Fatalf("no %s prompt was sent", kind)
		}
		checkPromptGolden(t, kind, p)
	}
}

// TestPrompt_Feature は機能別リファレンスのプロンプトを固定する。
func TestPrompt_Feature(t *testing.T) {
	opts := Options{Graph: featureGraph(), Models: Models{Page: "opus"}, Language: "en"}
	units := []registry.Unit{{Slug: "generate", Title: "Generate", Members: []string{"cli:tool", "cli:tool --out"}}}
	prompt, _, _ := FeaturePrompt(opts, NewGlossary(units, nil), FeatureInput{Unit: units[0], Members: units[0].Members}, nil)
	checkPromptGolden(t, "feature", prompt)
}

// TestPrompt_Components はコンポーネントの説明のプロンプトを固定する。
func TestPrompt_Components(t *testing.T) {
	fake := &recorder{}
	opts := Options{Client: fake, Store: &cache.Store{Root: t.TempDir()}, Models: Models{Page: "opus"}, Language: "en"}
	units := []registry.Unit{{Slug: "core", Title: "Core", Members: []string{"example.com/m/core"}}, {Slug: "cli", Title: "CLI", Members: []string{"example.com/m/cmd/app"}}}
	summaries := map[string][]llm.Block{
		"example.com/m/core":    {{Kind: llm.Paragraph, Section: "purpose", Text: "Runs the jobs.", Basis: llm.Judgment, Evidence: []string{"example.com/m/core"}}},
		"example.com/m/cmd/app": {{Kind: llm.Paragraph, Section: "purpose", Text: "Parses the flags.", Basis: llm.Judgment, Evidence: []string{"example.com/m/cmd/app"}}},
	}
	if _, _, err := DescribeComponents(context.Background(), opts, units, summaries, NewGlossary(nil, units)); err != nil {
		t.Fatal(err)
	}
	if len(fake.calls) != 1 {
		t.Fatalf("calls = %d", len(fake.calls))
	}
	checkPromptGolden(t, "components", fake.calls[0].Prompt)
}

// TestPrompt_Rules はビジネスルールの選択のプロンプトを固定する。
func TestPrompt_Rules(t *testing.T) {
	g := shopGraph(t)
	fake := &recorder{}
	opts := Options{Graph: g, Client: fake, Store: &cache.Store{Root: t.TempDir()}, Models: Models{Page: "opus"}, Language: "en"}
	SelectRules(context.Background(), opts, Glossary{}, designdoc.RuleCandidates(g, []string{"example.com/shop/order#Order"}))
	if len(fake.calls) == 0 {
		t.Fatal("no rules prompt was sent")
	}
	checkPromptGolden(t, "rules", fake.calls[0].Prompt)
}

// checkPromptGolden は種類 kind のプロンプトを golden と比べる。-update のときは golden を書き直す。
// golden が変わったら templates.go の版も変える必要があり、それは TestTemplateVersions が確かめる。
func checkPromptGolden(t *testing.T, kind, prompt string) {
	t.Helper()
	got := strings.ReplaceAll(prompt, "\r\n", "\n")
	path := promptGolden(kind)
	if *update {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := readGolden(path)
	if err != nil {
		t.Fatalf("%s: %v (run go test -update)", path, err)
	}
	if got != want {
		t.Errorf("the %s prompt differs from %s (run go test -update):\n%s", kind, path, got)
	}
}
