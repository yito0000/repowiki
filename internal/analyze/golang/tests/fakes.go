package tests

import (
	"go/types"
	"strings"

	"github.com/yito0000/repowiki/internal/graph"
)

// mockGenerators は、生成コードの先頭行から読んだツール名のうち、テスト用のモックを作るもの。
var mockGenerators = []string{"mockgen", "mockery", "moq", "counterfeiter", "minimock", "pegomock"}

// markFakes は、テストファイルで定義されて本体のインターフェースを実装する型と、生成されたモックの型に、
// 代替実装の属性を付け、実装するインターフェースへの implements の辺を張る。
func markFakes(in Input, inRepo map[string]bool) {
	g := in.Graph
	// リポジトリのインターフェース（テストファイルのものは除く）
	type iface struct {
		id string
		t  *types.Interface
	}
	var ifaces []iface
	seen := map[string]bool{}
	for _, p := range in.Pkgs {
		if p.Types == nil {
			continue
		}
		scope := p.Types.Scope()
		for _, name := range scope.Names() {
			tn, ok := scope.Lookup(name).(*types.TypeName)
			if !ok {
				continue
			}
			it, ok := tn.Type().Underlying().(*types.Interface)
			if !ok || it.NumMethods() == 0 {
				continue
			}
			id := graph.DeclID(tn.Pkg().Path(), tn.Name())
			n, ok := g.Node(id)
			if !ok || seen[id] || isTestFile(g, n.Location.File) {
				continue
			}
			seen[id] = true
			ifaces = append(ifaces, iface{id, it})
		}
	}
	done := map[string]bool{}
	for _, p := range in.Pkgs {
		if p.Types == nil {
			continue
		}
		scope := p.Types.Scope()
		for _, name := range scope.Names() {
			tn, ok := scope.Lookup(name).(*types.TypeName)
			if !ok {
				continue
			}
			if _, isIface := tn.Type().Underlying().(*types.Interface); isIface {
				continue
			}
			id := graph.DeclID(tn.Pkg().Path(), tn.Name())
			n, ok := g.Node(id)
			if !ok || done[id] || !(isTestFile(g, n.Location.File) || isMockFile(g, n.Location.File)) {
				continue
			}
			done[id] = true
			dd, ok := graph.Data[*graph.DeclData](n)
			if !ok {
				continue
			}
			var implemented []string
			for _, i := range ifaces {
				if types.Implements(tn.Type(), i.t) || types.Implements(types.NewPointer(tn.Type()), i.t) {
					implemented = append(implemented, i.id)
				}
			}
			if len(implemented) == 0 && !isMockFile(g, n.Location.File) {
				continue
			}
			dd.TestDouble = true
			for _, to := range implemented {
				g.AddEdge(graph.Edge{From: id, To: to, Kind: graph.EdgeImplements})
			}
		}
	}
}

func isMockFile(g *graph.Graph, file string) bool {
	f, ok := g.Node(graph.FileID(file))
	if !ok {
		return false
	}
	fd, _ := graph.Data[*graph.FileData](f)
	if fd == nil || !fd.Generated {
		return false
	}
	gen := strings.ToLower(fd.Generator)
	for _, m := range mockGenerators {
		if strings.Contains(gen, m) {
			return true
		}
	}
	return false
}
