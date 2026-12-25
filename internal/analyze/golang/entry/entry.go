// Package entry は、型情報と構文木から入口（HTTP、CLI、gRPC）と設定のキーを検出し、
// リポジトリが参照する外部パッケージの宣言とあわせて構造グラフに入れる。
//
// ルータやフレームワークごとの差は定義表に閉じ込める。前置き、ハンドラの分岐、init の登録は
// いずれも一段だけ辿り、決まらなかったことは属性で示す。
package entry

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"path"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/yito0000/repowiki/internal/graph"
)

// Dep は go list -deps で読んだ一つのパッケージ。
type Dep struct {
	ImportPath string
	Dir        string
	GoFiles    []string
	Imports    []string
	Standard   bool
	ModulePath string
	Version    string
}

// Input は検出の入力。
type Input struct {
	Fset *token.FileSet
	// Pkgs はリポジトリのパッケージの、テストを含まない版。
	Pkgs  []*packages.Package
	Graph *graph.Graph
	// Deps は go list -deps の結果。nil なら import による登録と外部の宣言の doc コメントは取り出さない。
	Deps map[string]*Dep
	// Impls は、インターフェースのメソッドの ID ごとの、メソッド値か、http.Handler に変換した値を通して呼ばれうる実装の ID。ID の順に並ぶ。
	Impls map[string][]string
	// GoVersion は標準ライブラリの宣言の版にする Go の版。
	GoVersion string
	// Rel は絶対パスをリポジトリのルートからの相対パスにする。
	Rel  func(string) string
	Warn func(string)
}

// extractor は一つのモジュールの検出の状態。
type extractor struct {
	in     Input
	g      *graph.Graph
	inRepo map[string]bool
	funcs  map[string]funcDecl // 関数の ID からその宣言
	// mounts は、Mount に戻り値を渡された関数の ID と、その前置き。
	mounts map[string]mountPrefix
	// argPrefixes は、ルータを引数に受け取る関数の ID と引数の位置ごとの、呼び出し元から渡された前置き。
	argPrefixes map[string]map[int]argPrefix
	// servers は DefaultServeMux の公開の判定に使う、サーバに渡したハンドラの分類。
	servers []string
	// dynamic はパッケージごとの、静的に特定できない設定のキーの数。
	dynamic    map[string]int
	cobra      *cobraState
	cfgStructs map[*types.TypeName]bool
}

type funcDecl struct {
	decl *ast.FuncDecl
	info *types.Info
	pkg  *packages.Package
}

// Extract は入口と設定のキーと外部の宣言を検出してグラフに入れる。
func Extract(in Input) {
	if in.Warn == nil {
		in.Warn = func(string) {}
	}
	x := &extractor{in: in, g: in.Graph, inRepo: map[string]bool{}, funcs: map[string]funcDecl{}, mounts: map[string]mountPrefix{}, argPrefixes: map[string]map[int]argPrefix{}, dynamic: map[string]int{}, cobra: newCobraState(), cfgStructs: map[*types.TypeName]bool{}}
	pkgs := append([]*packages.Package(nil), in.Pkgs...)
	sort.Slice(pkgs, func(i, j int) bool { return pkgs[i].PkgPath < pkgs[j].PkgPath })
	for _, p := range pkgs {
		x.inRepo[p.PkgPath] = true
	}
	for _, n := range in.Graph.NodesOfKind(graph.KindPackage) {
		x.inRepo[n.ID] = true
	}
	for _, p := range pkgs {
		x.eachFunc(p, func(id string, fd *ast.FuncDecl) { x.funcs[id] = funcDecl{fd, p.TypesInfo, p} })
	}
	// 一回めで Mount の前置きを集め、二回めでエンドポイントを作る
	for _, pass := range []int{1, 2} {
		for _, p := range pkgs {
			x.eachFunc(p, func(id string, fd *ast.FuncDecl) {
				w := &walker{x: x, p: p, info: p.TypesInfo, fn: id, pass: pass, env: map[types.Object]prefix{}}
				w.enter(fd)
				w.walk(fd.Body)
			})
			if pass == 2 {
				x.packageLevel(p)
			}
		}
		if pass == 1 {
			x.resolveNestedMounts()
		}
	}
	x.cobra.flush(x)
	x.importRegistrations(pkgs)
	x.configStructs()
	for pkg, n := range x.dynamic {
		if node, ok := x.g.Node(pkg); ok {
			if pd, ok := graph.Data[*graph.PackageData](node); ok {
				pd.DynamicConfigKeys += n
			}
		}
	}
	x.externals(pkgs)
}

// eachFunc はパッケージのトップレベルの関数を、ファイル名の順に、構造グラフと同じ ID で渡す。
func (x *extractor) eachFunc(p *packages.Package, fn func(id string, fd *ast.FuncDecl)) {
	type file struct {
		name string
		f    *ast.File
	}
	var files []file
	for i, f := range p.Syntax {
		if i < len(p.CompiledGoFiles) {
			files = append(files, file{p.CompiledGoFiles[i], f})
		}
	}
	sort.Slice(files, func(i, j int) bool { return x.in.Rel(files[i].name) < x.in.Rel(files[j].name) })
	initN := 0
	for _, f := range files {
		for _, d := range f.f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok {
				continue
			}
			var id string
			switch {
			case fd.Recv != nil && len(fd.Recv.List) > 0:
				id = graph.MethodID(p.PkgPath, recvName(fd.Recv.List[0].Type), fd.Name.Name)
			case fd.Name.Name == "init":
				id = graph.InitID(p.PkgPath, initN)
				initN++
			case fd.Name.Name == "_":
				continue
			default:
				id = graph.DeclID(p.PkgPath, fd.Name.Name)
			}
			if fd.Body != nil {
				fn(id, fd)
			}
		}
	}
}

func recvName(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.StarExpr:
		return recvName(t.X)
	case *ast.IndexExpr:
		return recvName(t.X)
	case *ast.IndexListExpr:
		return recvName(t.X)
	case *ast.Ident:
		return t.Name
	}
	return ""
}

// objID は関数か型の構造グラフの ID を返す。インターフェースのメソッドなど、ID が決まらなければ空。
func objID(obj types.Object) string {
	if obj == nil || obj.Pkg() == nil {
		return ""
	}
	switch o := obj.(type) {
	case *types.Func:
		o = o.Origin()
		sig, _ := o.Type().(*types.Signature)
		if sig != nil && sig.Recv() != nil {
			t := sig.Recv().Type()
			if p, ok := t.(*types.Pointer); ok {
				t = p.Elem()
			}
			named, ok := t.(*types.Named)
			if !ok {
				return ""
			}
			return graph.MethodID(o.Pkg().Path(), named.Obj().Name(), o.Name())
		}
		if o.Parent() != o.Pkg().Scope() {
			return ""
		}
		return graph.DeclID(o.Pkg().Path(), o.Name())
	case *types.TypeName:
		if o.Parent() != o.Pkg().Scope() {
			return ""
		}
		return graph.DeclID(o.Pkg().Path(), o.Name())
	}
	return ""
}

func callee(info *types.Info, call *ast.CallExpr) *types.Func {
	fn, _ := typeutil.Callee(info, call).(*types.Func)
	return fn
}

// isFunc は fn がパッケージ pkg の名前 name の関数かメソッドかを返す。
func isFunc(fn *types.Func, pkg string, names ...string) bool {
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != pkg {
		return false
	}
	for _, n := range names {
		if fn.Name() == n {
			return true
		}
	}
	return false
}

func constString(info *types.Info, e ast.Expr) (string, bool) {
	tv, ok := info.Types[e]
	if !ok || tv.Value == nil || tv.Value.Kind() != constant.String {
		return "", false
	}
	return constant.StringVal(tv.Value), true
}

func constInt(info *types.Info, e ast.Expr) (int64, bool) {
	tv, ok := info.Types[e]
	if !ok || tv.Value == nil || tv.Value.Kind() != constant.Int {
		return 0, false
	}
	return constant.Int64Val(tv.Value)
}

// constText は定数の値を文字列にする。定数でなければ ok は false。
func constText(info *types.Info, e ast.Expr) (string, bool) {
	tv, ok := info.Types[e]
	if !ok || tv.Value == nil {
		return "", false
	}
	if tv.Value.Kind() == constant.String {
		return constant.StringVal(tv.Value), true
	}
	if named, ok := tv.Type.(*types.Named); ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == "time" && named.Obj().Name() == "Duration" {
		if n, ok := constant.Int64Val(tv.Value); ok {
			return durationString(n), true
		}
	}
	return tv.Value.ExactString(), true
}

func durationString(ns int64) string {
	return fmt.Sprint(timeDuration(ns))
}

func (x *extractor) loc(pos token.Pos) graph.Location {
	p := x.in.Fset.Position(pos)
	return graph.Location{File: x.in.Rel(p.Filename), StartLine: p.Line, EndLine: p.Line}
}

// add はノードを足す。同じ ID がすでにあれば足さずに false を返す。
func (x *extractor) add(n graph.Node) bool {
	return x.g.AddNode(n) == nil
}

func joinPath(prefix, p string) string {
	if prefix == "" {
		return p
	}
	if p == "" || p == "/" {
		return strings.TrimSuffix(prefix, "/") + "/"
	}
	return strings.TrimSuffix(prefix, "/") + "/" + strings.TrimPrefix(p, "/")
}

func binaryName(p *packages.Package) string {
	if p.Name == "main" {
		return path.Base(p.PkgPath)
	}
	return p.Name
}
