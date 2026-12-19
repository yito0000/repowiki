// Package reference は、使う人向けの機能別リファレンス（reference/ の下）のページを組み立てる。
// 束ねる対象は入口、設定のキー、公開 API の宣言で、束ねた結果は .repowiki/features.yaml に固定する。
package reference

import (
	"slices"
	"sort"
	"strings"

	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/graph/registry"
	"github.com/yito0000/repowiki/internal/platform/i18n"
	"github.com/yito0000/repowiki/internal/platform/workspace"
)

// Key は機能の一覧の YAML のキー。
const Key = "features"

// Header は features.yaml の先頭に書くコメントを返す。
func Header(lang i18n.Lang) string {
	return lang.T("# repowiki が入口、設定のキー、公開 API を束ねた機能。書き換えると次の生成の入力になる。\n" +
		"# slug はページの URL になるので、title だけを変えれば表示名だけが変わる。title は用語集としてほかのページの生成にも渡るので、変えるとそれらも作り直される。\n" +
		"# members にはパッケージの ID も書け、そのパッケージの公開された関数と型すべてを指す。excluded に書いたノードは check で報告しない。\n")
}

// Kinds は features.yaml の members に入れてよいノードの種類。
var Kinds = []graph.NodeKind{
	graph.KindCommand, graph.KindFlag, graph.KindEndpoint, graph.KindService, graph.KindConfigKey,
	graph.KindFunction, graph.KindType, graph.KindInterface, graph.KindPackage,
}

// entryKinds は入口と設定のキーの種類。
var entryKinds = []graph.NodeKind{graph.KindCommand, graph.KindFlag, graph.KindEndpoint, graph.KindService, graph.KindConfigKey}

// Load は features.yaml を読む。
func Load(repoRoot string) (*registry.Registry, error) {
	return registry.Load(repoRoot, workspace.Features, Key, Kinds...)
}

// Targets は束ねる対象のノード ID を ID の順に返す。
// 入口（CLI のコマンドとフラグ、HTTP のエンドポイント、gRPC のサービス）、設定のキー、公開 API の宣言からなる。
func Targets(g *graph.Graph) []string {
	var out []string
	for _, k := range entryKinds {
		for _, n := range g.NodesOfKind(k) {
			out = append(out, n.ID)
		}
	}
	for _, n := range g.Nodes() {
		if IsPublicAPI(g, n) {
			out = append(out, n.ID)
		}
	}
	sort.Strings(out)
	return out
}

// IsPublicAPI は、ノードが公開 API の宣言かを返す。
// main でも internal の配下でもないパッケージの、テストでも生成コードでもないファイルにある、公開された関数と型（インターフェースを含む）に限る。
// メソッドは型を通して使うので含めない。
func IsPublicAPI(g *graph.Graph, n graph.Node) bool {
	if n.Kind != graph.KindFunction && n.Kind != graph.KindType && n.Kind != graph.KindInterface {
		return false
	}
	dd, ok := graph.Data[*graph.DeclData](n)
	if !ok || !dd.Exported {
		return false
	}
	return isAPIPackage(g, dd.Package) && !isTestOrGenerated(g, n.Location.File)
}

func isAPIPackage(g *graph.Graph, id string) bool {
	p, ok := g.Node(id)
	if !ok {
		return false
	}
	pd, ok := graph.Data[*graph.PackageData](p)
	if !ok || pd.XTest || pd.Name == "main" {
		return false
	}
	return !slices.Contains(strings.Split(pd.ImportPath, "/"), "internal")
}

func isTestOrGenerated(g *graph.Graph, file string) bool {
	f, ok := g.Node(graph.FileID(file))
	if !ok {
		return strings.HasSuffix(file, "_test.go")
	}
	fd, _ := graph.Data[*graph.FileData](f)
	return fd != nil && (fd.Test || fd.Generated)
}

// Expand は機能の一覧の members と excluded のパッケージの ID を、そのパッケージの公開 API の宣言に展開した一覧を返す。
// 構造グラフにない members は落とし、members が一つも残らない機能は一覧から外す。
// そうした機能のページは根拠を持つブロックがなく見出しだけになり、目次にも載らないためである（features.yaml には残る。警告は呼び出し側が出す）。
func Expand(g *graph.Graph, r *registry.Registry) *registry.Registry {
	include := func(n graph.Node) bool { return IsPublicAPI(g, n) }
	out := &registry.Registry{Key: r.Key, Kinds: r.Kinds, Exists: r.Exists}
	for _, u := range r.Units {
		var members []string
		for _, id := range registry.ExpandPackages(g, u.Members, include) {
			if _, ok := g.Node(id); ok {
				members = append(members, id)
			}
		}
		if len(members) == 0 {
			continue
		}
		out.Units = append(out.Units, registry.Unit{Slug: u.Slug, Title: u.Title, Members: members})
	}
	out.Excluded = registry.ExpandPackages(g, r.Excluded, include)
	return out
}
