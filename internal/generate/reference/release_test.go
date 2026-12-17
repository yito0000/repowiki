package reference

import (
	"testing"

	"github.com/yito0000/repowiki/internal/graph"
)

func modGraph(mods map[string]string, tags map[string]string) *graph.Graph {
	g := graph.New()
	for p, dir := range mods {
		g.AddNode(graph.Node{ID: graph.ModuleID(p), Kind: graph.KindModule, Data: &graph.ModuleData{Path: p, Dir: dir}})
	}
	for name, commit := range tags {
		g.AddNode(graph.Node{ID: graph.TagID(name), Kind: graph.KindTag, Data: &graph.TagData{Name: name, Commit: commit}})
	}
	return g
}

func TestDecideSplit(t *testing.T) {
	two := map[string]string{"example.com/mod": ".", "example.com/mod/sub": "sub"}
	cases := []struct {
		name     string
		mods     map[string]string
		tags     map[string]string
		recorded bool
		want     Split
	}{
		{"モジュールが一つならリファレンスは一つになる", map[string]string{"example.com/mod": "."}, map[string]string{"v1.0.0": "a"}, false, Split{}},
		{"v1.2.0 と sub/v1.2.0 が同じコミットなら一つになる", two, map[string]string{"v1.2.0": "a", "sub/v1.2.0": "a"}, false, Split{}},
		{"v1.4.0 と sub/v0.3.0 が別々のコミットならモジュールごとに分かれる", two, map[string]string{"v1.4.0": "a", "sub/v0.3.0": "b"}, false, Split{ByModule: true}},
		{"タグがなければ一つにし判定できなかったことが記録される", two, nil, false, Split{Undetermined: true}},
		{"前回分けたなら条件を満たさなくても分ける", two, map[string]string{"v1.2.0": "a", "sub/v1.2.0": "a"}, true, Split{ByModule: true}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := DecideSplit(modGraph(c.mods, c.tags), c.recorded); got != c.want {
				t.Errorf("got %+v, want %+v", got, c.want)
			}
		})
	}
}
