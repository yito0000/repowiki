// Package tests は読み込み済みのテストを含むパッケージから、テストの構造（テスト関数、テスト関数が呼ぶ本体の関数、
// t.Parallel、testdata の参照、テーブル駆動テスト、テスト用の代替実装）を取り出し、構造グラフに入れる。テストは実行しない。
// ビルドタグで分けたテストファイルは、ファイルのノードの BuildConstraint に入っている。
package tests

import (
	"go/ast"
	"go/token"
	"go/types"
	"path"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/packages"

	"github.com/yito0000/repowiki/internal/graph"
)

// Input は取り出しの入力。
type Input struct {
	Fset *token.FileSet
	// Pkgs はリポジトリのパッケージの、テストを含む版とテストを含まない版の両方。
	Pkgs  []*packages.Package
	Graph *graph.Graph
	// Rel は絶対パスをリポジトリのルートからの相対パスにする。
	Rel func(string) string
	// Root はリポジトリのルートの絶対パス。テストのソースは、実体がこの中にあるときだけ読む。
	Root string
}

// Extract はテストの構造を構造グラフに入れる。
func Extract(in Input) {
	inRepo := map[string]bool{}
	for _, p := range in.Pkgs {
		inRepo[strings.TrimSuffix(p.PkgPath, "_test")] = true
	}
	for _, p := range in.Pkgs {
		if p.ForTest == "" || p.TypesInfo == nil {
			continue
		}
		tables := pkgTables(in.Fset, p.Syntax, p.TypesInfo)
		for _, f := range p.Syntax {
			name := in.Fset.Position(f.Pos()).Filename
			if !strings.HasSuffix(name, "_test.go") {
				continue
			}
			for _, d := range f.Decls {
				fd, ok := d.(*ast.FuncDecl)
				if !ok || fd.Recv != nil || fd.Body == nil {
					continue
				}
				kind := testKind(fd.Name.Name)
				if kind == "" {
					continue
				}
				addTestFunc(in, p, f, fd, kind, inRepo, tables)
			}
		}
	}
	markFakes(in, inRepo)
}

// testKind はテスト関数の名前から種類を返す。Test などの後が小文字で始まる名前（Testing など）はテスト関数ではない。
func testKind(name string) string {
	for _, k := range []string{graph.TestKindTest, graph.TestKindBenchmark, graph.TestKindFuzz, graph.TestKindExample} {
		rest, ok := strings.CutPrefix(name, k)
		if !ok {
			continue
		}
		if rest == "" || rest[0] == '_' {
			return k
		}
		if r, _ := utf8.DecodeRuneInString(rest); !unicode.IsLower(r) {
			return k
		}
	}
	return ""
}

func addTestFunc(in Input, p *packages.Package, f *ast.File, fd *ast.FuncDecl, kind string, inRepo map[string]bool, tables map[types.Object]tableLit) {
	g := in.Graph
	pkgPath := p.PkgPath
	file := in.Rel(in.Fset.Position(f.Pos()).Filename)
	start, end := in.Fset.Position(fd.Pos()).Line, in.Fset.Position(fd.End()).Line
	d := &graph.TestFuncData{Package: pkgPath, Decl: graph.DeclID(pkgPath, fd.Name.Name), Kind: kind, Source: source(in.Root, in.Fset, f, fd)}
	targets := map[string]bool{}
	testdata := map[string]bool{}
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CallExpr:
			if isTestingCall(p.TypesInfo, x, "Parallel") {
				d.Parallel = true
			}
			if id := calleeID(p.TypesInfo, x, inRepo); id != "" {
				if tn, ok := g.Node(id); ok && !isTestFile(g, tn.Location.File) {
					targets[id] = true
				}
			}
			if s := joinedTestdata(x); s != "" {
				testdata[s] = true
			}
		case *ast.BasicLit:
			if x.Kind == token.STRING {
				if s, err := strconv.Unquote(x.Value); err == nil && strings.HasPrefix(s, "testdata/") {
					testdata[path.Clean(s)] = true
				}
			}
		}
		return true
	})
	for s := range testdata {
		d.Testdata = append(d.Testdata, s)
	}
	detectTable(in.Root, in.Fset, f, p.TypesInfo, fd, d, tables)
	id := graph.TestFuncID(pkgPath, fd.Name.Name)
	if err := g.AddNode(graph.Node{ID: id, Kind: graph.KindTestFunc, Name: fd.Name.Name, Location: graph.Location{File: file, StartLine: start, EndLine: end}, Data: d}); err != nil {
		return
	}
	ids := make([]string, 0, len(targets))
	for t := range targets {
		ids = append(ids, t)
	}
	sort.Strings(ids)
	for _, t := range ids {
		g.AddEdge(graph.Edge{From: id, To: t, Kind: graph.EdgeTests})
	}
}

func isTestFile(g *graph.Graph, file string) bool {
	f, ok := g.Node(graph.FileID(file))
	if !ok {
		return strings.HasSuffix(file, "_test.go")
	}
	fd, _ := graph.Data[*graph.FileData](f)
	return fd != nil && fd.Test
}

// calleeID は呼び出し先が、リポジトリ内のパッケージの関数かメソッドなら、その ID を返す。
func calleeID(info *types.Info, call *ast.CallExpr, inRepo map[string]bool) string {
	var obj types.Object
	switch fn := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		obj = info.Uses[fn]
	case *ast.SelectorExpr:
		if s, ok := info.Selections[fn]; ok {
			obj = s.Obj()
		} else {
			obj = info.Uses[fn.Sel]
		}
	}
	f, ok := obj.(*types.Func)
	if !ok || f.Pkg() == nil || !inRepo[strings.TrimSuffix(f.Pkg().Path(), "_test")] {
		return ""
	}
	sig, _ := f.Type().(*types.Signature)
	if sig != nil && sig.Recv() != nil {
		t := sig.Recv().Type()
		if ptr, ok := t.(*types.Pointer); ok {
			t = ptr.Elem()
		}
		named, ok := t.(*types.Named)
		if !ok {
			return ""
		}
		return graph.MethodID(f.Pkg().Path(), named.Obj().Name(), f.Name())
	}
	return graph.DeclID(f.Pkg().Path(), f.Name())
}

// isTestingCall は、testing の T、B、F の名前が name のメソッドの呼び出しかを返す。
func isTestingCall(info *types.Info, call *ast.CallExpr, name string) bool {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != name {
		return false
	}
	s, ok := info.Selections[sel]
	if !ok {
		return false
	}
	f, ok := s.Obj().(*types.Func)
	return ok && f.Pkg() != nil && f.Pkg().Path() == "testing"
}

// joinedTestdata は filepath.Join("testdata", "x") のような呼び出しから、文字列の引数をつないだパスを返す。
func joinedTestdata(call *ast.CallExpr) string {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Join" || len(call.Args) < 2 {
		return ""
	}
	var parts []string
	for _, a := range call.Args {
		lit, ok := a.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return ""
		}
		s, err := strconv.Unquote(lit.Value)
		if err != nil {
			return ""
		}
		parts = append(parts, s)
	}
	if parts[0] != "testdata" {
		return ""
	}
	return path.Join(parts...)
}

func source(root string, fset *token.FileSet, f *ast.File, n ast.Node) string {
	tf := fset.File(f.Pos())
	if tf == nil {
		return ""
	}
	start, end := tf.Offset(n.Pos()), tf.Offset(n.End())
	src := fileSource(root, fset, f)
	if src == nil || end > len(src) {
		return ""
	}
	return string(src[start:end])
}
