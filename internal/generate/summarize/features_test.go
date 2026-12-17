package summarize

import (
	"context"
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/graph/registry"
	"github.com/yito0000/repowiki/internal/platform/cache"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

// groupFake は束ねの呼び出しで、渡された対象をすべて slug の機能に入れ、既存の機能の title を書き換えようとする。
type groupFake struct {
	slug   string
	prompt []string
}

func (f *groupFake) Complete(_ context.Context, req llm.Request) (llm.Response, error) {
	f.prompt = append(f.prompt, req.Prompt)
	var s struct {
		Properties struct {
			Features struct {
				Items struct {
					Properties struct {
						Members struct {
							Items struct {
								Enum []string `json:"enum"`
							} `json:"items"`
						} `json:"members"`
					} `json:"properties"`
				} `json:"items"`
			} `json:"features"`
		} `json:"properties"`
	}
	json.Unmarshal(req.Schema, &s)
	raw, _ := json.Marshal(map[string]any{"features": []map[string]any{{"slug": f.slug, "title": "書き換えた題", "members": s.Properties.Features.Items.Properties.Members.Items.Enum}}})
	return llm.Response{Raw: raw}, nil
}

func featureGraph() *graph.Graph {
	g := graph.New()
	g.AddNode(graph.Node{ID: "cli:tool", Kind: graph.KindCommand, Data: &graph.CommandData{Path: "tool"}})
	g.AddNode(graph.Node{ID: "cli:tool --out", Kind: graph.KindFlag, Data: &graph.FlagData{Command: "cli:tool", Name: "out", Type: "string", Default: "wiki"}})
	g.AddNode(graph.Node{ID: "cli:tool --verbose", Kind: graph.KindFlag, Data: &graph.FlagData{Command: "cli:tool", Name: "verbose", Type: "bool"}})
	g.AddNode(graph.Node{ID: "cli:other", Kind: graph.KindCommand, Data: &graph.CommandData{Path: "other"}})
	return g
}

func TestGroupFeatures(t *testing.T) {
	g := featureGraph()
	reg := &registry.Registry{Units: []registry.Unit{{Slug: "generate", Title: "生成", Members: []string{"cli:tool", "cli:tool --out"}}}}
	fake := &groupFake{slug: "generate"}
	opts := Options{Graph: g, Client: fake}
	unassigned := reg.Unassigned([]string{"cli:other", "cli:tool", "cli:tool --out", "cli:tool --verbose"})
	if err := GroupFeatures(context.Background(), opts, reg, unassigned, nil, nil); err != nil {
		t.Fatal(err)
	}
	t.Run("二回目は一覧にないノードだけが渡される", func(t *testing.T) {
		p := fake.prompt[0]
		items := p[strings.Index(p, "New items:"):]
		if strings.Contains(items, "id=cli:tool path") || !strings.Contains(items, "id=cli:tool --verbose") || !strings.Contains(items, "id=cli:other") {
			t.Errorf("new items:\n%s", items)
		}
	})
	t.Run("既存の機能の slug と title は書き換えられない", func(t *testing.T) {
		if len(reg.Units) != 1 || reg.Units[0].Title != "生成" || !slices.Contains(reg.Units[0].Members, "cli:tool --verbose") {
			t.Errorf("units = %+v", reg.Units)
		}
	})
}

func TestFeatureKey(t *testing.T) {
	g := featureGraph()
	repo := t.TempDir()
	fake := &recorder{}
	opts := Options{Graph: g, Client: fake, Store: &cache.Store{Root: filepath.Join(repo, ".repowiki")}, Models: Models{Page: "opus"}}
	units := []registry.Unit{{Slug: "generate", Title: "生成", Members: []string{"cli:tool", "cli:tool --out"}}, {Slug: "other", Title: "その他", Members: []string{"cli:other"}}}
	inputs := func(us []registry.Unit) []FeatureInput {
		var out []FeatureInput
		for _, u := range us {
			out = append(out, FeatureInput{Unit: u, Members: u.Members})
		}
		return out
	}
	gl := NewGlossary(units, nil)
	if res := DescribeFeatures(context.Background(), opts, gl, inputs(units), nil); res.Calls != 2 || len(res.Failed) != 0 {
		t.Fatalf("first run = %+v", res)
	}
	t.Run("一つの機能に属するフラグを変えるとその機能のページだけが作り直される", func(t *testing.T) {
		g2 := featureGraph()
		n, _ := g2.Node("cli:tool --out")
		n.Data.(*graph.FlagData).Default = "docs"
		opts2 := opts
		opts2.Graph = g2
		fake.calls = nil
		res := DescribeFeatures(context.Background(), opts2, gl, inputs(units), nil)
		if res.Calls != 1 || !strings.Contains(fake.calls[0].Prompt, `Feature "生成"`) {
			t.Errorf("calls = %d", res.Calls)
		}
	})
	t.Run("機能の表示名を変えると用語集を使う呼び出しがすべて作り直される", func(t *testing.T) {
		renamed := slices.Clone(units)
		renamed[0].Title = "Wiki の生成"
		gl2 := NewGlossary(renamed, nil)
		if res := DescribeFeatures(context.Background(), opts, gl2, inputs(renamed), nil); res.Calls != 2 {
			t.Errorf("features: calls = %d", res.Calls)
		}
		comps := []registry.Unit{{Slug: "core", Title: "Core", Members: []string{"m/core"}}}
		DescribeComponents(context.Background(), opts, comps, nil, gl)
		before := len(fake.calls)
		DescribeComponents(context.Background(), opts, comps, nil, gl2)
		if len(fake.calls) != before+1 {
			t.Error("components were not described again")
		}
	})
	t.Run("用語集の機能名がプロンプトに含まれる", func(t *testing.T) {
		if !strings.Contains(fake.calls[0].Prompt, `feature "その他"`) {
			t.Error(fake.calls[0].Prompt)
		}
	})
}
