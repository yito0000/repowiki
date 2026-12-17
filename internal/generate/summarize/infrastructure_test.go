package summarize

import (
	"context"
	"path/filepath"
	"slices"
	"testing"

	"github.com/yito0000/repowiki/internal/analyze/infra"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/cache"
)

func TestDescribeInfrastructure(t *testing.T) {
	repo := t.TempDir()
	writeFile(t, filepath.Join(repo, "docker-compose.yml"), "services:\n  api:\n    depends_on: [db]\n  db:\n    image: postgres:17\n")
	g := graph.New()
	if err := infra.Analyze(repo, "", g, nil); err != nil {
		t.Fatal(err)
	}
	fake := &recorder{}
	opts := Options{Client: fake, Store: &cache.Store{Root: filepath.Join(repo, ".repowiki")}, Models: Models{Page: "opus"}}
	res := DescribeInfrastructure(context.Background(), opts, g)
	if res.Calls != 1 || len(res.Failed) != 0 {
		t.Fatalf("result = %+v", res)
	}
	checkPromptGolden(t, "infrastructure", fake.calls[0].Prompt)
	api := "docker-compose.yml#services.api"
	if b := res.Resources[api]; len(b) != 1 || !slices.Equal(b[0].Evidence, []string{api}) {
		t.Errorf("api blocks = %+v (the evidence must be the resource node)", b)
	}
	if !slices.Equal(fake.calls[0].Allowed, []string{api, "docker-compose.yml#services.db"}) {
		t.Errorf("allowed = %v", fake.calls[0].Allowed)
	}
	// 二回目はキャッシュから読む
	if res := DescribeInfrastructure(context.Background(), opts, g); res.Calls != 0 || len(res.Resources) != 2 {
		t.Errorf("second run = %+v", res)
	}
}
