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
	ifaces := repoInterfaces(in, inRepo)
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
				if i.implementedBy(tn.Type()) {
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

// iface はリポジトリのインターフェース。
type iface struct {
	id string
	// variants は、同じ宣言を別々の types.Package として読んだものすべて。
	variants []*types.Interface
}

// implementedBy は、t か *t が、読んだ版のどれかを実装するかを返す。
func (i *iface) implementedBy(t types.Type) bool {
	ptr := types.NewPointer(t)
	for _, v := range i.variants {
		if types.Implements(t, v) || types.Implements(ptr, v) {
			return true
		}
	}
	return false
}

// repoInterfaces はリポジトリのインターフェース（テストファイルのものは除く）を返す。
//
// go/packages は、同じパッケージをテストを含む版と含まない版に分けて読み、モジュールごとにも読み直す。
// 版が違うと同じ宣言の型も別の型になり、メソッドの引数や結果にその型があると types.Implements が偽になる。
// 代替実装から見える版と比べられるように、すべての版を集める。
// テスト対象を import するパッケージの版（p [q.test]）は in.Pkgs に入らないので、import も辿る。
func repoInterfaces(in Input, inRepo map[string]bool) []*iface {
	g := in.Graph
	var queue []*types.Package
	seen := map[*types.Package]bool{}
	push := func(p *types.Package) {
		if p != nil && !seen[p] {
			seen[p] = true
			queue = append(queue, p)
		}
	}
	for _, p := range in.Pkgs {
		push(p.Types)
	}
	var ifaces []*iface
	byID := map[string]*iface{}
	for i := 0; i < len(queue); i++ {
		p := queue[i]
		for _, imp := range p.Imports() {
			push(imp)
		}
		if !inRepo[strings.TrimSuffix(p.Path(), "_test")] {
			continue
		}
		scope := p.Scope()
		for _, name := range scope.Names() {
			tn, ok := scope.Lookup(name).(*types.TypeName)
			if !ok {
				continue
			}
			it, ok := tn.Type().Underlying().(*types.Interface)
			if !ok || it.NumMethods() == 0 {
				continue
			}
			id := graph.DeclID(p.Path(), tn.Name())
			n, ok := g.Node(id)
			if !ok || isTestFile(g, n.Location.File) {
				continue
			}
			f := byID[id]
			if f == nil {
				f = &iface{id: id}
				byID[id] = f
				ifaces = append(ifaces, f)
			}
			f.variants = append(f.variants, it)
		}
	}
	return ifaces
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
