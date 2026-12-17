// Package vcs は解析時のクローンにある git のタグを構造グラフに入れる。
// ブランチはクローンのしかたで変わるので入れない。git の呼び出しは internal/platform/vcs に任せる。
package vcs

import (
	"context"
	"errors"

	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/vcs"
)

// Result はタグの解析の結果。
type Result struct {
	// Repository は解析対象が git のリポジトリの中にあることを示す。
	Repository bool
	// Tags は足したタグのノードの数。0 ならクローンにタグがなかった。
	Tags int
}

// NoTags は、git のリポジトリなのにタグが一つもなかったことを示す。浅いクローンで起きる。
func (r Result) NoTags() bool { return r.Repository && r.Tags == 0 }

// Analyze は repoRoot のタグを g に足す。git のリポジトリでなければ warn で知らせ、何も足さない。
func Analyze(ctx context.Context, repoRoot string, g *graph.Graph, warn func(string)) (Result, error) {
	if warn == nil {
		warn = func(string) {}
	}
	tags, err := vcs.Tags(ctx, repoRoot)
	if errors.Is(err, vcs.ErrNotRepository) {
		warn(repoRoot + " is not a git repository; git tags are not read")
		return Result{}, nil
	}
	if err != nil {
		return Result{}, err
	}
	res := Result{Repository: true}
	for _, t := range tags {
		if err := g.AddNode(graph.Node{ID: graph.TagID(t.Name), Kind: graph.KindTag, Name: t.Name, Data: &graph.TagData{Name: t.Name, Commit: t.Commit}}); err != nil {
			return res, err
		}
		res.Tags++
	}
	return res, nil
}
