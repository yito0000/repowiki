package tests

import (
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"
	"sync"

	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/repofs"
)

// maxCaseLiteral は一つのケースのリテラルとして持つソースの長さの上限（バイト）。
const maxCaseLiteral = 400

var (
	srcMu    sync.Mutex
	srcCache = map[string][]byte{}
)

// fileSource はファイルの中身を返す。同じファイルは一度だけ読む。
// 実体がリポジトリのルート root の外にあるファイル（外を指すリンク）は読まず、nil を返す。
func fileSource(root string, fset *token.FileSet, f *ast.File) []byte {
	name := fset.Position(f.Pos()).Filename
	srcMu.Lock()
	defer srcMu.Unlock()
	if b, ok := srcCache[name]; ok {
		return b
	}
	rel, err := filepath.Rel(root, name)
	if err != nil {
		return nil
	}
	b, err := repofs.ReadFile(root, rel)
	if err != nil {
		return nil
	}
	srcCache[name] = b
	return b
}

// tableLit は、変数に入れたリテラルと、それが書かれたファイル。
type tableLit struct {
	lit  *ast.CompositeLit
	file *ast.File
}

// pkgTables は、テストファイルのパッケージの変数のうち、リテラルで初期化したものを集める。
// 標準ライブラリに多い、テーブルをパッケージの変数（var readTests = []readTest{...}）に置く書き方を辿るために使う。
func pkgTables(fset *token.FileSet, files []*ast.File, info *types.Info) map[types.Object]tableLit {
	m := map[types.Object]tableLit{}
	for _, f := range files {
		if !strings.HasSuffix(fset.Position(f.Pos()).Filename, "_test.go") {
			continue
		}
		for _, decl := range f.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.VAR {
				continue
			}
			for _, spec := range gd.Specs {
				vs := spec.(*ast.ValueSpec)
				for i, id := range vs.Names {
					if i >= len(vs.Values) {
						continue
					}
					if lit, ok := ast.Unparen(vs.Values[i]).(*ast.CompositeLit); ok {
						if obj := info.Defs[id]; obj != nil {
							m[obj] = tableLit{lit: lit, file: f}
						}
					}
				}
			}
		}
	}
	return m
}

// detectTable は、構造体のスライス、配列、マップのリテラルを range で回し、その本体で t.Run を呼ぶテスト関数を
// テーブル駆動テストとし、ケースの数と各ケースのソースを d に入れる。リテラルを変数に入れた場合は、同じ関数の中の代入と、
// テストファイルのパッケージの変数の初期値（pkgVars）を辿る。
// ヘルパー関数にケースを渡す書き方は、ここでは見つからないのでテーブル駆動にしない（ケースの数を推測しない）。
func detectTable(root string, fset *token.FileSet, f *ast.File, info *types.Info, fd *ast.FuncDecl, d *graph.TestFuncData, pkgVars map[types.Object]tableLit) {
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
		litFile := f
		switch x := ast.Unparen(rs.X).(type) {
		case *ast.CompositeLit:
			lit = x
		case *ast.Ident:
			obj := objOf(info, x)
			lit = assigned[obj]
			if pv, ok := pkgVars[obj]; lit == nil && ok {
				lit, litFile = pv.lit, pv.file
			}
		}
		if lit == nil || !isTableLit(info, lit) || !callsRun(info, rs.Body) {
			return true
		}
		d.Table = true
		d.Cases = len(lit.Elts)
		for _, e := range lit.Elts {
			s := source(root, fset, litFile, e)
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
