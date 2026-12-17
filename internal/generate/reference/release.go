package reference

import (
	"sort"
	"strings"

	"golang.org/x/mod/semver"

	"github.com/yito0000/repowiki/internal/graph"
)

// Split はリファレンスの分け方の判定。
type Split struct {
	// ByModule はモジュールごとにリファレンスを分けることを示す。
	ByModule bool
	// Undetermined は、モジュールが複数あるのにタグが一つもなく、分け方を判定できなかったことを示す。
	Undetermined bool
}

// DecideSplit はタグからリリースの単位を判定する。recorded は前回分けたことの記録で、真なら条件によらず分ける。
// モジュールが一つか、タグを持つモジュールの最新のタグがすべて同じバージョンで同じコミットに付いていれば一つにする。
// タグが一つもなければ一つにし、Undetermined を立てる。
func DecideSplit(g *graph.Graph, recorded bool) Split {
	mods := g.NodesOfKind(graph.KindModule)
	if recorded && len(mods) > 1 {
		return Split{ByModule: true}
	}
	if len(mods) <= 1 {
		return Split{}
	}
	tags := g.NodesOfKind(graph.KindTag)
	if len(tags) == 0 {
		return Split{Undetermined: true}
	}
	type latest struct{ version, commit string }
	var found []latest
	for _, m := range mods {
		md, _ := graph.Data[*graph.ModuleData](m)
		if md == nil {
			continue
		}
		prefix := ""
		if md.Dir != "." && md.Dir != "" {
			prefix = md.Dir + "/"
		}
		var best latest
		for _, t := range tags {
			td, _ := graph.Data[*graph.TagData](t)
			if td == nil || !strings.HasPrefix(td.Name, prefix) {
				continue
			}
			v := strings.TrimPrefix(td.Name, prefix)
			if strings.Contains(v, "/") || !semver.IsValid(v) {
				continue
			}
			if best.version == "" || semver.Compare(v, best.version) > 0 {
				best = latest{v, td.Commit}
			}
		}
		if best.version != "" {
			found = append(found, best)
		}
	}
	if len(found) == 0 {
		return Split{Undetermined: true}
	}
	for _, f := range found[1:] {
		if f != found[0] {
			return Split{ByModule: true}
		}
	}
	return Split{}
}

// ModuleOf はノードが属するモジュールのパスを返す。宣言とパッケージは属するパッケージのモジュール、
// それ以外はソースの位置をもっとも深く含むモジュールのディレクトリで決める。
func ModuleOf(g *graph.Graph, n graph.Node) string {
	switch d := n.Data.(type) {
	case *graph.DeclData:
		if p, ok := g.Node(d.Package); ok {
			if pd, ok := graph.Data[*graph.PackageData](p); ok {
				return pd.Module
			}
		}
	case *graph.PackageData:
		return d.Module
	}
	best, bestLen := "", -1
	for _, m := range g.NodesOfKind(graph.KindModule) {
		md, _ := graph.Data[*graph.ModuleData](m)
		if md == nil {
			continue
		}
		dir := md.Dir
		if dir == "." || dir == "" {
			if bestLen < 0 {
				best, bestLen = md.Path, 0
			}
			continue
		}
		if strings.HasPrefix(n.Location.File, dir+"/") && len(dir) > bestLen {
			best, bestLen = md.Path, len(dir)
		}
	}
	return best
}

// moduleOfUnit は、機能の members がもっとも多く属するモジュールのパスを返す。同数ならパスの順で先のもの。
func moduleOfUnit(g *graph.Graph, members []string) string {
	count := map[string]int{}
	for _, id := range members {
		if n, ok := g.Node(id); ok {
			count[ModuleOf(g, n)]++
		}
	}
	var mods []string
	for m := range count {
		mods = append(mods, m)
	}
	sort.Strings(mods)
	best := ""
	for _, m := range mods {
		if best == "" || count[m] > count[best] {
			best = m
		}
	}
	return best
}
