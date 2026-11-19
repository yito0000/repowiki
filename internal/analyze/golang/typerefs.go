package golang

import (
	"go/ast"
	"go/types"

	"github.com/yito0000/repowiki/internal/graph"
)

// collectTypeRefs は、ファイルで定義した型のフィールドと埋め込み、メソッドの引数と戻り値から、
// 参照する名前付きの型への type-ref の辺を集める。宣言のノードがそろってから、リポジトリ内の型への辺だけを張る。
func (a *analyzer) collectTypeRefs(f srcFile) {
	if f.info == nil {
		return
	}
	add := func(from string, t types.Type, via, name string) {
		for _, to := range namedTypesIn(t) {
			if to != from {
				a.typeRefs = append(a.typeRefs, graph.Edge{From: from, To: to, Kind: graph.EdgeTypeRef, Data: graph.TypeRefData{Via: via, Name: name}})
			}
		}
	}
	for _, decl := range f.ast.Decls {
		switch d := decl.(type) {
		case *ast.GenDecl:
			for _, s := range d.Specs {
				ts, ok := s.(*ast.TypeSpec)
				if !ok {
					continue
				}
				obj, ok := f.info.Defs[ts.Name].(*types.TypeName)
				if !ok {
					continue
				}
				from := objectID(obj)
				st, ok := obj.Type().Underlying().(*types.Struct)
				if !ok {
					continue
				}
				for i := 0; i < st.NumFields(); i++ {
					fl := st.Field(i)
					via := graph.TypeRefField
					if fl.Embedded() {
						via = graph.TypeRefEmbed
					}
					add(from, fl.Type(), via, fl.Name())
				}
			}
		case *ast.FuncDecl:
			if d.Recv == nil {
				continue
			}
			fn, ok := f.info.Defs[d.Name].(*types.Func)
			if !ok {
				continue
			}
			sig := fn.Type().(*types.Signature)
			recv := namedOf(derefType(sig.Recv().Type()))
			if recv == nil {
				continue
			}
			from := objectID(recv.Obj())
			for _, tup := range []*types.Tuple{sig.Params(), sig.Results()} {
				for i := 0; i < tup.Len(); i++ {
					add(from, tup.At(i).Type(), graph.TypeRefSignature, fn.Name())
				}
			}
		}
	}
}

func derefType(t types.Type) types.Type {
	if p, ok := t.(*types.Pointer); ok {
		return p.Elem()
	}
	return t
}

// namedTypesIn は、型の式に現れる名前付きの型の ID を返す。ポインタ、スライス、配列、マップ、チャネルの要素と、型引数を辿る。
// 関数の型の引数と戻り値は辿らない。
func namedTypesIn(t types.Type) []string {
	var out []string
	seen := map[types.Type]bool{}
	var walk func(types.Type)
	walk = func(t types.Type) {
		if t == nil || seen[t] {
			return
		}
		seen[t] = true
		switch tt := types.Unalias(t).(type) {
		case *types.Named:
			if tt.Obj().Pkg() != nil {
				out = append(out, objectID(tt.Origin().Obj()))
			}
			for i := 0; i < tt.TypeArgs().Len(); i++ {
				walk(tt.TypeArgs().At(i))
			}
		case *types.Pointer:
			walk(tt.Elem())
		case *types.Slice:
			walk(tt.Elem())
		case *types.Array:
			walk(tt.Elem())
		case *types.Map:
			walk(tt.Key())
			walk(tt.Elem())
		case *types.Chan:
			walk(tt.Elem())
		}
	}
	walk(t)
	return out
}

// addTypeRefEdges は集めた type-ref の辺のうち、両端がリポジトリ内の型のノードであるものを張る。
func (a *analyzer) addTypeRefEdges() {
	for _, e := range a.typeRefs {
		from, ok1 := a.g.Node(e.From)
		to, ok2 := a.g.Node(e.To)
		if !ok1 || !ok2 || !isTypeKind(from.Kind) || !isTypeKind(to.Kind) {
			continue
		}
		a.g.AddEdge(e)
	}
}

func isTypeKind(k graph.NodeKind) bool { return k == graph.KindType || k == graph.KindInterface }
