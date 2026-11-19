package tests

import (
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"sync"

	"github.com/yito0000/repowiki/internal/graph"
)

// maxCaseLiteral は一つのケースのリテラルとして持つソースの長さの上限（バイト）。
const maxCaseLiteral = 400

var (
	srcMu    sync.Mutex
	srcCache = map[string][]byte{}
)

// fileSource はファイルの中身を返す。同じファイルは一度だけ読む。
func fileSource(fset *token.FileSet, f *ast.File) []byte {
	name := fset.Position(f.Pos()).Filename
	srcMu.Lock()
	defer srcMu.Unlock()
	if b, ok := srcCache[name]; ok {
		return b
	}
	b, err := os.ReadFile(name)
	if err != nil {
		return nil
	}
	srcCache[name] = b
	return b
}

// detectTable は、構造体のスライス、配列、マップのリテラルを range で回し、その本体で t.Run を呼ぶテスト関数を
// テーブル駆動テストとし、ケースの数と各ケースのソースを d に入れる。リテラルを変数に入れた場合は、同じ関数の中の代入だけを辿る。
// ヘルパー関数にケースを渡す書き方は、ここでは見つからないのでテーブル駆動にしない（ケースの数を推測しない）。
func detectTable(fset *token.FileSet, f *ast.File, info *types.Info, fd *ast.FuncDecl, d *graph.TestFuncData) {
	assigned := map[types.Object]*ast.CompositeLit{}
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			for i, lhs := range x.Lhs {
				id, ok := lhs.(*ast.Ident)
				if !ok || i >= len(x.Rhs) {
					continue
				}
				if lit, ok := x.Rhs[i].(*ast.CompositeLit); ok {
					if obj := objOf(info, id); obj != nil {
						assigned[obj] = lit
					}
				}
			}
		case *ast.ValueSpec:
			for i, id := range x.Names {
				if i >= len(x.Values) {
					continue
				}
				if lit, ok := x.Values[i].(*ast.CompositeLit); ok {
					if obj := objOf(info, id); obj != nil {
						assigned[obj] = lit
					}
				}
			}
		}
		return true
	})
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		rs, ok := n.(*ast.RangeStmt)
		if !ok || d.Table {
			return !d.Table
		}
		var lit *ast.CompositeLit
		switch x := ast.Unparen(rs.X).(type) {
		case *ast.CompositeLit:
			lit = x
		case *ast.Ident:
			lit = assigned[objOf(info, x)]
		}
		if lit == nil || !isTableLit(info, lit) || !callsRun(info, rs.Body) {
			return true
		}
		d.Table = true
		d.Cases = len(lit.Elts)
		for _, e := range lit.Elts {
			s := source(fset, f, e)
			if len(s) > maxCaseLiteral {
				s = s[:maxCaseLiteral] + "…"
			}
			d.CaseLiterals = append(d.CaseLiterals, s)
		}
		return false
	})
}

func objOf(info *types.Info, id *ast.Ident) types.Object {
	if obj := info.Defs[id]; obj != nil {
		return obj
	}
	return info.Uses[id]
}

// isTableLit は、リテラルが構造体（かそのポインタ）を要素に持つスライス、配列、マップかを返す。
func isTableLit(info *types.Info, lit *ast.CompositeLit) bool {
	t := info.TypeOf(lit)
	if t == nil {
		return false
	}
	var elem types.Type
	switch u := t.Underlying().(type) {
	case *types.Slice:
		elem = u.Elem()
	case *types.Array:
		elem = u.Elem()
	case *types.Map:
		elem = u.Elem()
	default:
		return false
	}
	if p, ok := elem.Underlying().(*types.Pointer); ok {
		elem = p.Elem()
	}
	_, isStruct := elem.Underlying().(*types.Struct)
	return isStruct
}

func callsRun(info *types.Info, body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok && isTestingCall(info, c, "Run") {
			found = true
		}
		return !found
	})
	return found
}
