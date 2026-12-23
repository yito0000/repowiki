package entry

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path"
	"sort"
	"strings"
	"time"

	"golang.org/x/tools/go/packages"

	"github.com/yito0000/repowiki/internal/graph"
)

func timeDuration(n int64) time.Duration { return time.Duration(n) }

// RouterDef はルータのパッケージごとの差の定義表の一行。
type RouterDef struct {
	Pkg string
	// Methods はメソッド名と HTTP メソッドの対応。
	Methods map[string]string
	// Any は HTTP メソッドを決めない登録のメソッド名。
	Any []string
	// MethodArg は第一引数で HTTP メソッドを受け取る登録のメソッド名（chi の Method）。
	MethodArg []string
	// Route は関数リテラルの引数のルータに前置きを付けるメソッド名。
	Route []string
	// Mount は前置きを付けてハンドラを取り付けるメソッド名。
	Mount []string
	// PathPrefix と Subrouter は、gorilla/mux の r.PathPrefix(p).Subrouter() の形の前置き。
	PathPrefix, Subrouter string
	// MethodsChain は、登録の戻り値に HTTP メソッドを付けるメソッド名（gorilla/mux の Methods）。
	MethodsChain string
	// Path は、登録の途中の値にパスを付けるメソッド名（gorilla/mux の Route.Path）。
	Path string
	// Terminal は、パスを受け手に持ち、ハンドラだけを受け取る登録のメソッド名（gorilla/mux の Route.Handler）。
	Terminal []string

	// HandlerType は、http.Handler ではない独自のハンドラの型の名前（gin と echo の HandlerFunc）。
	// 空でなければ、登録の引数のうち、宣言の型がこの型のものをハンドラとする。
	HandlerType string
	// ContextType は、独自のハンドラが受け取る値の型の名前（gin と echo の Context）。ハンドラを包む呼び出しの見分けに使う。
	ContextType string
	// HandlerPick は、ハンドラの引数が複数あるときに処理本体とする位置（"first" か "last"）。
	HandlerPick string
	// MethodList は、第一引数でメソッドの一覧を受け取る登録のメソッド名（Match）。
	MethodList []string
	// Group は、第一引数を前置きとして、前置きの付いたルータを返すメソッド名。
	Group []string
	// Host は、前置きを変えずにルータを返すメソッド名（echo の Host）。
	Host []string
	// Static は前置きとして登録する静的ファイルのメソッド名、File は一つのパスとして登録するメソッド名。
	Static, File []string
}

var httpMethods = map[string]string{"Get": "GET", "Post": "POST", "Put": "PUT", "Patch": "PATCH", "Delete": "DELETE", "Head": "HEAD", "Options": "OPTIONS", "Connect": "CONNECT", "Trace": "TRACE"}

// upperMethods は、gin と echo のように大文字のメソッド名で HTTP メソッドを表す対応。
var upperMethods = map[string]string{"GET": "GET", "POST": "POST", "PUT": "PUT", "PATCH": "PATCH", "DELETE": "DELETE", "HEAD": "HEAD", "OPTIONS": "OPTIONS", "CONNECT": "CONNECT", "TRACE": "TRACE"}

var chiDef = RouterDef{Methods: httpMethods, Any: []string{"Handle", "HandleFunc"}, MethodArg: []string{"Method", "MethodFunc"}, Route: []string{"Route", "Group"}, Mount: []string{"Mount"}}

var echoDef = RouterDef{Methods: upperMethods, Any: []string{"Any"}, MethodArg: []string{"Add"}, MethodList: []string{"Match"}, Group: []string{"Group"}, Host: []string{"Host"},
	Static: []string{"Static"}, File: []string{"File"}, HandlerType: "HandlerFunc", ContextType: "Context", HandlerPick: "first"}

// Routers はルータの定義表。
var Routers = []RouterDef{
	withPkg(chiDef, "github.com/go-chi/chi/v5"),
	withPkg(chiDef, "github.com/go-chi/chi"),
	{Pkg: "github.com/gorilla/mux", Any: []string{"Handle", "HandleFunc"}, PathPrefix: "PathPrefix", Subrouter: "Subrouter", MethodsChain: "Methods",
		Path: "Path", Terminal: []string{"Handler", "HandlerFunc"}},
	{Pkg: "github.com/gin-gonic/gin", Methods: upperMethods, Any: []string{"Any"}, MethodArg: []string{"Handle"}, MethodList: []string{"Match"}, Group: []string{"Group"},
		Static: []string{"Static", "StaticFS"}, File: []string{"StaticFile", "StaticFileFS"}, HandlerType: "HandlerFunc", ContextType: "Context", HandlerPick: "last"},
	withPkg(echoDef, "github.com/labstack/echo/v4"),
	withPkg(echoDef, "github.com/labstack/echo/v5"),
}

// composes は、d のメソッドの戻り値が前置きの付いたルータになりうるか（gorilla/mux の Subrouter、gin と echo の Group）を返す。
func (d *RouterDef) composes() bool { return d.Subrouter != "" || len(d.Group) > 0 }

// routerOfType は、型 t（ポインタを外す）が定義表のルータのパッケージの名前付きの型なら、その行を返す。
func routerOfType(t types.Type) *RouterDef {
	if t == nil {
		return nil
	}
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	named, ok := t.(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return nil
	}
	for i := range Routers {
		if Routers[i].Pkg == named.Obj().Pkg().Path() {
			return &Routers[i]
		}
	}
	return nil
}

// isNamed は、t（ポインタを外す）がパッケージ pkg の名前 name の型かを返す。
func isNamed(t types.Type, pkg, name string) bool {
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	named, ok := t.(*types.Named)
	return ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == pkg && named.Obj().Name() == name
}

// isFrameworkHandler は、t が定義表の独自のハンドラ（Context を一つ受け取る関数）の形かを返す。
func isFrameworkHandler(t types.Type) bool {
	if t == nil {
		return false
	}
	sig, ok := t.Underlying().(*types.Signature)
	if !ok || sig.Params().Len() != 1 {
		return false
	}
	for _, d := range Routers {
		if d.ContextType != "" && isNamed(sig.Params().At(0).Type(), d.Pkg, d.ContextType) {
			return true
		}
	}
	return false
}

// paramType は、シグネチャの i 番めの引数の型を返す。可変長引数なら要素の型を返す。
func paramType(sig *types.Signature, i int) types.Type {
	n := sig.Params().Len()
	if n == 0 {
		return nil
	}
	if sig.Variadic() && i >= n-1 {
		if s, ok := sig.Params().At(n - 1).Type().(*types.Slice); ok {
			return s.Elem()
		}
		return nil
	}
	if i >= n {
		return nil
	}
	return sig.Params().At(i).Type()
}

func withPkg(d RouterDef, pkg string) RouterDef { d.Pkg = pkg; return d }

// relJoin は、gin と echo の前置きと相対のパスをつなぐ。相対のパスが空なら前置きをそのまま返す。
func relJoin(prefix, p string) string {
	if p == "" {
		return prefix
	}
	return joinPath(prefix, p)
}

// constPath は、登録のパスか前置きの引数を評価する。文字列定数か、文字列定数だけを引数にした path.Join の呼び出しに限る。
func constPath(info *types.Info, e ast.Expr) (string, bool) {
	if s, ok := constString(info, e); ok {
		return s, true
	}
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok || !isFunc(callee(info, call), "path", "Join") || call.Ellipsis.IsValid() {
		return "", false
	}
	parts := make([]string, 0, len(call.Args))
	for _, a := range call.Args {
		s, ok := constString(info, a)
		if !ok {
			return "", false
		}
		parts = append(parts, s)
	}
	return path.Join(parts...), true
}

func routerOf(fn *types.Func) *RouterDef {
	if fn == nil || fn.Pkg() == nil {
		return nil
	}
	for i := range Routers {
		if Routers[i].Pkg == fn.Pkg().Path() {
			return &Routers[i]
		}
	}
	return nil
}

func contains(ss []string, s string) bool {
	for _, x := range ss {
		if x == s {
			return true
		}
	}
	return false
}

// mountPrefix は、Mount か http.StripPrefix に戻り値を渡された関数に付く前置きと、それを書いた関数の ID。
type mountPrefix struct {
	path    string
	from    string
	unknown bool
	// strip は、この段を http.StripPrefix で渡したことを示す。
	strip bool
	// stripped は、path のうち http.StripPrefix で URL のパスから外された部分。
	// chi の Mount は URL のパスを変えないので、パスを全体で書く ServeMux に付く前置きはこれだけである。
	stripped string
}

// resolveNestedMounts は、Mount を書いた関数自体が別の場所で Mount されている（二段の）前置きをつなぎ、
// 一段より深いので前置きを特定できないものとする。つなぐのは一段だけで、元の値から計算する。
// StripPrefix の段は、URL のパスに残っている前置きを自分で書くので、外側で外された部分にだけつなぐ。
func (x *extractor) resolveNestedMounts() {
	orig := make(map[string]mountPrefix, len(x.mounts))
	for id, m := range x.mounts {
		orig[id] = m
	}
	for id, m := range orig {
		outer, ok := orig[m.from]
		if !ok {
			continue
		}
		n := mountPrefix{path: joinPath(outer.path, m.path), from: m.from, unknown: true, strip: m.strip, stripped: outer.stripped}
		if m.strip {
			n.path = joinPath(outer.stripped, m.path)
			n.stripped = n.path
		}
		x.mounts[id] = n
	}
}

// prefix は変数のルータ（gorilla/mux では登録の途中の Route も）に付いたパスの前置きと HTTP メソッド。
type prefix struct {
	path    string
	unknown bool
	// methods は付いている HTTP メソッド。noMethod は、重ねて付けたメソッドに共通するものがないことを示す。
	methods  []string
	noMethod bool
	// exact は、Route に Path でパスが付いていて、前置きではないことを示す。
	exact bool
	// fromParam は、一回めの走査で、根元が関数の引数のルータであることを示す。引数の前置きの収集で、二段めを見分けるのに使う。
	fromParam bool
}

// argPrefix は、リポジトリの関数の引数に渡されたルータの前置き。
type argPrefix struct {
	path    string
	unknown bool
}

// restrict は、すでに付いているメソッドと ms に共通するものだけを残す。どちらかが空なら、もう一方を使う。
func (p prefix) restrict(ms []string) prefix {
	switch {
	case len(ms) == 0 || p.noMethod:
	case len(p.methods) == 0:
		p.methods = ms
	default:
		var both []string
		for _, m := range p.methods {
			if contains(ms, m) {
				both = append(both, m)
			}
		}
		p.methods, p.noMethod = both, len(both) == 0
	}
	return p
}

// walker は一つの関数の本体を辿る。
type walker struct {
	x    *extractor
	p    *packages.Package
	info *types.Info
	fn   string
	pass int
	env  map[types.Object]prefix
	// methods は gorilla/mux の .Methods(...) で HTTP メソッドが付いた登録の呼び出し。
	methods map[*ast.CallExpr][]string
	// flagSets は flag.NewFlagSet で作った変数とその名前。
	flagSets map[types.Object]string
	// params は関数の引数と受け手の変数。
	params map[*types.Var]bool
}

// enter は、Mount か http.StripPrefix に戻り値を渡された関数なら、戻り値のルータの変数に前置きを付ける。
// 戻り値のルータがこの関数の中で外部の関数（chi.NewRouter など）から作られていれば前置きは決まり、
// リポジトリの別の関数の戻り値なら（二段め）前置きを特定できないものとする。
func (w *walker) enter(fd *ast.FuncDecl) {
	w.params = map[*types.Var]bool{}
	for _, fl := range []*ast.FieldList{fd.Recv, fd.Type.Params} {
		if fl == nil {
			continue
		}
		for _, f := range fl.List {
			for _, n := range f.Names {
				if v, ok := w.info.Defs[n].(*types.Var); ok {
					w.params[v] = true
				}
			}
		}
	}
	w.bindParams(fd)
	if w.pass != 2 {
		return
	}
	pre, ok := w.x.mounts[w.fn]
	if !ok {
		return
	}
	var ret types.Object
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		if r, ok := n.(*ast.ReturnStmt); ok && len(r.Results) == 1 {
			if id, ok := r.Results[0].(*ast.Ident); ok {
				ret = w.info.Uses[id]
			}
		}
		return true
	})
	if ret == nil {
		return
	}
	p := pre.path
	if isNamed(ret.Type(), "net/http", "ServeMux") {
		if p = pre.stripped; p == "" {
			return
		}
	}
	known := false
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		as, ok := n.(*ast.AssignStmt)
		if !ok {
			return true
		}
		for i, lhs := range as.Lhs {
			id, ok := lhs.(*ast.Ident)
			if !ok || i >= len(as.Rhs) || (w.info.Defs[id] != ret && w.info.Uses[id] != ret) {
				continue
			}
			if call, ok := as.Rhs[i].(*ast.CallExpr); ok {
				if fn := callee(w.info, call); fn != nil && fn.Pkg() != nil && !w.x.inRepo[fn.Pkg().Path()] {
					known = true
				}
			}
		}
		return true
	})
	w.env[ret] = prefix{path: p, unknown: !known || pre.unknown}
}

func (w *walker) walk(body ast.Node) {
	if w.methods == nil {
		w.methods = map[*ast.CallExpr][]string{}
		w.flagSets = map[types.Object]string{}
		// gorilla/mux の r.HandleFunc(...).Methods("GET") を先に集める。間に Name などを挟んでもよい
		ast.Inspect(body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			fn := callee(w.info, call)
			if d := routerOf(fn); d != nil && d.MethodsChain != "" && fn.Name() == d.MethodsChain {
				if reg := w.registrationIn(call); reg != nil {
					w.methods[reg] = append(w.methods[reg], w.constMethods(call)...)
				}
			}
			return true
		})
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			w.assign(n)
		case *ast.ValueSpec:
			for i, name := range n.Names {
				if i < len(n.Values) {
					w.bind(w.info.Defs[name], n.Values[i])
				}
			}
		case *ast.CompositeLit:
			w.composite(n)
		case *ast.CallExpr:
			return w.call(n)
		}
		return true
	})
}

func (w *walker) assign(as *ast.AssignStmt) {
	for i, lhs := range as.Lhs {
		id, ok := lhs.(*ast.Ident)
		if !ok || i >= len(as.Rhs) || len(as.Lhs) != len(as.Rhs) {
			continue
		}
		obj := w.info.Defs[id]
		if obj == nil {
			obj = w.info.Uses[id]
		}
		w.bind(obj, as.Rhs[i])
	}
}

// bind は変数に代入された値から、前置き、FlagSet の名前、cobra のコマンドを覚える。
func (w *walker) bind(obj types.Object, rhs ast.Expr) {
	if obj == nil {
		return
	}
	call, ok := rhs.(*ast.CallExpr)
	if ok {
		fn := callee(w.info, call)
		// gorilla/mux：s := r.PathPrefix("/api").Subrouter()、t := r.Methods("GET")。gin と echo：g := r.Group("/api")
		if d := routerOf(fn); d != nil && d.composes() && isMethod(fn) {
			w.env[obj] = w.chain(call)
		}
		if isFunc(fn, "flag", "NewFlagSet") && len(call.Args) > 0 {
			if s, ok := constString(w.info, call.Args[0]); ok {
				w.flagSets[obj] = s
			}
		}
		if isFunc(fn, cobraPkg, "Flags", "PersistentFlags", "LocalFlags") {
			if c := w.cobraRecv(call); c != nil {
				w.x.cobra.flagVars[obj] = c
			}
		}
	}
	if w.pass == 2 {
		w.x.cobra.bindCommand(w, obj, rhs)
	}
}

// prefixOf は、メソッド呼び出しの受け手のルータの前置きを返す。
func (w *walker) prefixOf(fun ast.Expr) prefix {
	sel, ok := fun.(*ast.SelectorExpr)
	if !ok {
		return prefix{}
	}
	return w.chain(sel.X)
}

func isMethod(fn *types.Func) bool {
	sig, _ := fn.Type().(*types.Signature)
	return sig != nil && sig.Recv() != nil
}

// chain は、ルータか Route の式を根元の変数まで辿り、前置きとメソッドを合成する。
// パスとメソッド以外の条件（Host など）は読み飛ばす。
func (w *walker) chain(e ast.Expr) prefix {
	switch e := e.(type) {
	case *ast.ParenExpr:
		return w.chain(e.X)
	case *ast.Ident:
		return w.env[w.info.Uses[e]]
	case *ast.CallExpr:
		fn := callee(w.info, e)
		d := routerOf(fn)
		sel, ok := e.Fun.(*ast.SelectorExpr)
		if d == nil || !d.composes() || !ok || !isMethod(fn) {
			return prefix{}
		}
		p := w.chain(sel.X)
		if contains(d.Group, fn.Name()) && len(e.Args) >= 1 {
			if s, ok := constPath(w.info, e.Args[0]); ok {
				p.path = relJoin(p.path, s)
			} else {
				p.unknown = true
			}
			return p
		}
		if contains(d.Host, fn.Name()) {
			return p
		}
		switch fn.Name() {
		case d.PathPrefix, d.Path:
			if len(e.Args) != 1 {
				break
			}
			if s, ok := constPath(w.info, e.Args[0]); ok {
				p.path, p.exact = joinPath(p.path, s), fn.Name() == d.Path
			} else {
				p.unknown = true
			}
		case d.MethodsChain:
			p = p.restrict(w.constMethods(e))
		case d.Subrouter:
			p.exact = false
		}
		return p
	}
	return prefix{}
}

// constMethods は、Methods の呼び出しの引数のうち、文字列定数の HTTP メソッドを返す。
func (w *walker) constMethods(call *ast.CallExpr) []string {
	var out []string
	for _, a := range call.Args {
		if s, ok := constString(w.info, a); ok {
			out = append(out, strings.ToUpper(s))
		}
	}
	return out
}

// registrationIn は、Methods の呼び出しの受け手を辿り、ハンドラを渡している登録の呼び出しを返す。なければ nil。
func (w *walker) registrationIn(call *ast.CallExpr) *ast.CallExpr {
	for {
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return nil
		}
		if call, ok = sel.X.(*ast.CallExpr); !ok {
			return nil
		}
		fn := callee(w.info, call)
		d := routerOf(fn)
		if d == nil {
			return nil
		}
		if contains(d.Any, fn.Name()) || contains(d.Terminal, fn.Name()) {
			return call
		}
	}
}

func (w *walker) call(call *ast.CallExpr) bool {
	fn := callee(w.info, call)
	if fn == nil {
		return true
	}
	if w.pass == 1 {
		w.collectMount(call, fn)
		w.collectArgs(call, fn)
	} else {
		w.flag(call, fn)
		w.cobraCall(call, fn)
		w.grpc(call, fn)
		w.config(call, fn)
		w.server(call, fn)
	}

	// chi の Route：関数リテラルの引数のルータに前置きを付けて、その本体を辿る
	if d := routerOf(fn); d != nil && contains(d.Route, fn.Name()) && len(call.Args) >= 1 {
		base := w.prefixOf(call.Fun)
		pattern := ""
		lit, _ := call.Args[len(call.Args)-1].(*ast.FuncLit)
		if len(call.Args) == 2 {
			s, ok := constPath(w.info, call.Args[0])
			if !ok {
				base.unknown = true
			}
			pattern = s
		}
		if lit != nil && len(lit.Type.Params.List) > 0 && len(lit.Type.Params.List[0].Names) > 0 {
			param := w.info.Defs[lit.Type.Params.List[0].Names[0]]
			w.env[param] = prefix{path: joinPath(base.path, pattern), unknown: base.unknown, fromParam: base.fromParam}
			w.walk(lit.Body)
			return false
		}
		return true
	}
	if w.pass == 1 {
		return true
	}
	if d := routerOf(fn); d != nil && contains(d.Mount, fn.Name()) {
		return true // Mount は前置きであってエンドポイントではない
	}
	w.registration(call, fn)
	return true
}

// bindParams は、定義表のルータの型の引数に前置きを付ける。一回めの走査では、根元が引数であることだけを印す。
// 二回めの走査では、一回めに集めた、呼び出し元から渡された前置きを付ける。呼び出し元が見つからなければ前置きを特定できないものとする。
func (w *walker) bindParams(fd *ast.FuncDecl) {
	i := 0
	for _, f := range fd.Type.Params.List {
		names := f.Names
		if len(names) == 0 {
			i++
			continue
		}
		for _, n := range names {
			v, ok := w.info.Defs[n].(*types.Var)
			switch {
			case !ok || routerOfType(v.Type()) == nil:
			case w.pass == 1:
				w.env[v] = prefix{fromParam: true}
			default:
				// 呼び出し元が見つからない（インターフェースを通して呼ばれるなど）引数のルータは、前置きを特定できない
				a, ok := w.x.argPrefixes[w.fn][i]
				w.env[v] = prefix{path: a.path, unknown: a.unknown || !ok}
			}
			i++
		}
	}
}

// collectArgs は、リポジトリの関数に引数で渡した、定義表のルータの型の値の前置きを集める。
// 渡した値の根元が呼び出し元の引数なら（二段め）前置きを特定できないものとし、
// 同じ関数の同じ引数に呼び出し元ごとに違う前置きが渡されていれば、前置きを付けずに特定できないものとする。
func (w *walker) collectArgs(call *ast.CallExpr, fn *types.Func) {
	if fn.Pkg() == nil || !w.x.inRepo[fn.Pkg().Path()] {
		return
	}
	id := objID(fn)
	if _, ok := w.x.funcs[id]; !ok || id == "" {
		return
	}
	sig, _ := fn.Type().(*types.Signature)
	if sig == nil {
		return
	}
	for i, a := range call.Args {
		if i >= sig.Params().Len() || (sig.Variadic() && i == sig.Params().Len()-1) {
			break
		}
		if routerOfType(w.info.TypeOf(a)) == nil {
			continue
		}
		var np argPrefix
		switch ast.Unparen(a).(type) {
		case *ast.Ident, *ast.CallExpr:
			p := w.chain(a)
			np = argPrefix{path: p.path, unknown: p.unknown || p.fromParam}
		default:
			np = argPrefix{unknown: true} // 構造体のフィールドなどは追わない
		}
		m := w.x.argPrefixes[id]
		if m == nil {
			m = map[int]argPrefix{}
			w.x.argPrefixes[id] = m
		}
		if old, ok := m[i]; ok && old != np {
			np = argPrefix{unknown: true}
		}
		m[i] = np
	}
}

// collectMount は、Mount か http.StripPrefix にリポジトリの関数の戻り値を渡した呼び出しから、その関数に付く前置きを集める。
// StripPrefix は URL のパスそのものから外すので、外す前置きを外側のルータの前置きにつながず、そのまま使う。
func (w *walker) collectMount(call *ast.CallExpr, fn *types.Func) {
	d := routerOf(fn)
	strip := isFunc(fn, "net/http", "StripPrefix")
	if len(call.Args) != 2 || !strip && (d == nil || !contains(d.Mount, fn.Name())) {
		return
	}
	pattern, ok := constPath(w.info, call.Args[0])
	if !ok {
		return
	}
	inner, ok := call.Args[1].(*ast.CallExpr)
	if !ok {
		return
	}
	target := callee(w.info, inner)
	if target == nil || target.Pkg() == nil || !w.x.inRepo[target.Pkg().Path()] {
		return
	}
	id := objID(target)
	if _, dup := w.x.mounts[id]; !dup && id != "" {
		var outer prefix
		if !strip {
			outer = w.prefixOf(call.Fun)
		}
		m := mountPrefix{path: joinPath(outer.path, pattern), from: w.fn, unknown: outer.unknown, strip: strip}
		if strip {
			m.stripped = m.path
		}
		w.x.mounts[id] = m
	}
}

// isHandlerType は t が http.Handler を実装するか、func(http.ResponseWriter, *http.Request) かを返す。
func isHandlerType(t types.Type) bool {
	if t == nil {
		return false
	}
	if sig, ok := t.Underlying().(*types.Signature); ok {
		return sig.Params().Len() == 2 && types.TypeString(sig.Params().At(0).Type(), nil) == "net/http.ResponseWriter" &&
			types.TypeString(sig.Params().At(1).Type(), nil) == "*net/http.Request"
	}
	ms := types.NewMethodSet(t)
	if _, ok := t.(*types.Pointer); !ok {
		if _, isIface := t.Underlying().(*types.Interface); !isIface {
			ms = types.NewMethodSet(types.NewPointer(t))
		}
	}
	for i := 0; i < ms.Len(); i++ {
		if m := ms.At(i).Obj(); m.Name() == "ServeHTTP" {
			if sig, ok := m.Type().(*types.Signature); ok && sig.Params().Len() == 2 &&
				types.TypeString(sig.Params().At(0).Type(), nil) == "net/http.ResponseWriter" {
				return true
			}
		}
	}
	return false
}

// registration はエンドポイントの登録を検出する。
func (w *walker) registration(call *ast.CallExpr, fn *types.Func) {
	var method, pattern, router string
	var handler ast.Expr
	onRoute := false // gorilla/mux の Route への登録。パスは受け手の式にある
	var listed []string // Match のメソッドの一覧
	static := false     // 前置きとして登録する静的ファイル
	framework := false  // gin や echo のように、パスを前置きからの相対で書くルータ
	sig, _ := fn.Type().(*types.Signature)
	switch {
	case sig != nil && sig.Recv() != nil && routerOf(fn) != nil && routerOf(fn).HandlerType != "":
		d := routerOf(fn)
		reg, ok := w.frameworkRegistration(call, fn, d)
		if !ok {
			return
		}
		method, pattern, handler, listed, static, router = reg.method, reg.pattern, reg.handler, reg.listed, reg.static, d.Pkg
		framework = true
	case isFunc(fn, "net/http", "Handle", "HandleFunc") && len(call.Args) == 2:
		s, ok := constString(w.info, call.Args[0])
		if !ok {
			return
		}
		pattern, handler, router = s, call.Args[1], "net/http"
	case sig != nil && sig.Recv() != nil && fn.Pkg() != nil && fn.Pkg().Path() != "net/http":
		d := routerOf(fn)
		if d != nil && contains(d.Terminal, fn.Name()) && len(call.Args) == 1 {
			handler, router, onRoute = call.Args[0], d.Pkg, true
			break
		}
		if d != nil && contains(d.MethodArg, fn.Name()) && len(call.Args) == 3 {
			m, ok1 := constString(w.info, call.Args[0])
			s, ok2 := constString(w.info, call.Args[1])
			if !ok1 || !ok2 {
				return
			}
			method, pattern, handler, router = strings.ToUpper(m), s, call.Args[2], d.Pkg
			break
		}
		// ハンドラ型の引数と文字列定数の引数を持つメソッド呼び出し。
		// 定義表にないルータでは、モックの Call(m, "ServeHTTP", w, r) などを拾わないように、/ を含む文字列定数だけをパスとみなす
		hi, si := -1, -1
		argMethod := ""
		for i, a := range call.Args {
			if hi < 0 && isHandlerType(w.info.TypeOf(a)) {
				hi = i
			} else if s, ok := constString(w.info, a); ok && si < 0 {
				if d != nil || strings.Contains(s, "/") {
					si = i
				} else if httpMethodName(s) {
					argMethod = s
				}
			}
		}
		if hi < 0 || si < 0 {
			return
		}
		pattern, _ = constString(w.info, call.Args[si])
		handler = call.Args[hi]
		router = fn.Pkg().Path()
		if d != nil {
			if m, ok := d.Methods[fn.Name()]; ok {
				method = m
			}
		} else if m, ok := httpMethods[fn.Name()]; ok {
			method = m
		} else {
			method = argMethod
		}
	default:
		return
	}
	// Go 1.22 のパターン："GET /orders/{id}"、ホスト名付きの "example.com/path"
	if m, rest, ok := strings.Cut(pattern, " "); ok && method == "" && !framework {
		method, pattern = strings.ToUpper(m), strings.TrimSpace(rest)
	}
	if i := strings.Index(pattern, "/"); i > 0 && !framework {
		pattern = pattern[i:]
	}
	pre := w.prefixOf(call.Fun)
	path := joinPath(pre.path, pattern)
	if pre.path == "" {
		path = pattern
	}
	if framework {
		// gin と echo は、空のパスを前置きそのものとし、/ で始まらないパスの先頭に / を付ける
		path = relJoin(pre.path, pattern)
		if !strings.HasPrefix(path, "/") {
			path = "/" + path
		}
	}
	if onRoute {
		path = pre.path
		if !pre.exact {
			path += "*"
		}
		if path == "*" {
			path = "/*"
		}
	}
	if static {
		if !strings.HasSuffix(path, "/") {
			path += "/"
		}
		path += "*"
	}
	if path == "" {
		path = "/"
	}
	// 受け手のルータや Route に付いたメソッドと、登録の後ろの Methods のどちらも満たすもの
	pre = pre.restrict(w.methods[call])
	if pre.noMethod {
		w.x.in.Warn(fmt.Sprintf("%s registers %s with methods that its router does not accept; the endpoint is skipped", w.fn, path))
		return
	}
	explicit := len(pre.methods) > 0
	methods := pre.methods
	if method == "" && !explicit {
		methods = w.branches(handler)
	}
	if method != "" {
		methods = []string{method}
	}
	if len(listed) > 0 {
		methods = listed
	}
	targets := w.handlerTargets(handler)
	type ep struct {
		method  string
		targets []string
	}
	var eps []ep
	var fallback int
	if br := w.branchDetail(handler); method == "" && len(listed) == 0 && !explicit && br != nil {
		fallback = br.fallback
		for _, m := range br.order {
			t := br.calls[m]
			if len(t) == 0 {
				t = targets
			}
			eps = append(eps, ep{m, t})
		}
	} else if len(methods) > 0 {
		for _, m := range methods {
			eps = append(eps, ep{m, targets})
		}
	} else {
		eps = append(eps, ep{"ANY", targets})
	}
	for _, e := range eps {
		id := graph.EndpointID(w.fn, e.method, path)
		d := &graph.EndpointData{Method: e.method, Path: path, Registrar: w.fn, Router: router, PrefixUnknown: pre.unknown, FallbackStatus: fallback}
		if !w.x.add(graph.Node{ID: id, Kind: graph.KindEndpoint, Name: e.method + " " + path, Location: w.x.loc(call.Pos()), Data: d}) {
			w.x.in.Warn(fmt.Sprintf("%s registers %s %s more than once (for example on different ServeMux values); they are merged into one endpoint", w.fn, e.method, path))
		}
		for _, t := range e.targets {
			edge := graph.Edge{From: id, To: t, Kind: graph.EdgeHandles}
			if iface := w.x.interfaceOf(t); iface != "" {
				edge.Data = graph.HandlesData{Interface: iface, Candidates: w.x.implementations(t)}
			}
			w.x.g.AddEdge(edge)
		}
	}
}

// frameworkReg は、独自のハンドラの型を持つルータへの登録から読み取ったもの。
type frameworkReg struct {
	method, pattern string
	handler         ast.Expr
	listed          []string
	static          bool
}

// frameworkRegistration は、gin や echo のように独自のハンドラの型を持つルータへの登録を読む。
// ハンドラの引数は、呼び出し先のシグネチャで宣言の型が d.HandlerType のものとし、d.HandlerPick の位置の一つを処理本体とする。
func (w *walker) frameworkRegistration(call *ast.CallExpr, fn *types.Func, d *RouterDef) (frameworkReg, bool) {
	var r frameworkReg
	name := fn.Name()
	pathArg := 0
	switch {
	case d.Methods[name] != "":
		r.method = d.Methods[name]
	case contains(d.Any, name):
	case contains(d.MethodArg, name):
		if len(call.Args) < 2 {
			return r, false
		}
		m, ok := constString(w.info, call.Args[0])
		if !ok {
			return r, false
		}
		r.method, pathArg = strings.ToUpper(m), 1
	case contains(d.MethodList, name):
		if len(call.Args) < 2 {
			return r, false
		}
		lit, ok := ast.Unparen(call.Args[0]).(*ast.CompositeLit)
		if !ok || len(lit.Elts) == 0 {
			return r, false
		}
		for _, el := range lit.Elts {
			m, ok := constString(w.info, el)
			if !ok {
				return r, false
			}
			if m = strings.ToUpper(m); !contains(r.listed, m) {
				r.listed = append(r.listed, m)
			}
		}
		pathArg = 1
	case contains(d.Static, name):
		r.method, r.static = "GET", true
	case contains(d.File, name):
		r.method = "GET"
	default:
		return r, false
	}
	if pathArg >= len(call.Args) {
		return r, false
	}
	p, ok := constPath(w.info, call.Args[pathArg])
	if !ok {
		return r, false
	}
	r.pattern = p
	if r.static || contains(d.File, name) {
		return r, true // ハンドラはフレームワークの中で作られる
	}
	sig := fn.Type().(*types.Signature)
	if call.Ellipsis.IsValid() {
		return r, true // ハンドラの一覧をスライスで渡しているので、処理本体は決まらない
	}
	var hs []ast.Expr
	for i, a := range call.Args {
		if t := paramType(sig, i); t != nil && isNamed(t, d.Pkg, d.HandlerType) {
			hs = append(hs, a)
		}
	}
	if len(hs) == 0 {
		return r, false
	}
	r.handler = hs[0]
	if d.HandlerPick == "last" {
		r.handler = hs[len(hs)-1]
	}
	return r, true
}

func httpMethodName(s string) bool {
	for _, m := range httpMethods {
		if m == s {
			return true
		}
	}
	return false
}

// interfaceOf は、id がリポジトリのインターフェースのメソッドなら、そのインターフェースの ID を返す。違えば空。
func (x *extractor) interfaceOf(id string) string {
	if _, ok := x.g.Node(id); ok {
		return "" // ノードを持つのは、インターフェースのメソッドではない宣言である
	}
	i := strings.LastIndex(id, ".")
	if i <= strings.Index(id, "#") {
		return ""
	}
	if n, ok := x.g.Node(id[:i]); ok && n.Kind == graph.KindInterface {
		return id[:i]
	}
	return ""
}

// implementations は、インターフェースのメソッドの実装の候補から、生成コードのものを除いて返す。
func (x *extractor) implementations(id string) []string {
	var out []string
	for _, c := range x.in.Impls[id] {
		if n, ok := x.g.Node(c); ok {
			if f, ok := x.g.Node(graph.FileID(n.Location.File)); ok {
				if fd, ok := graph.Data[*graph.FileData](f); ok && fd.Generated {
					continue
				}
			}
		}
		out = append(out, c)
	}
	return out
}

// implementation は、リポジトリのインターフェースのメソッドの実装が一つに決まれば、その ID を返す。決まらなければ id のまま返す。
func (x *extractor) implementation(id string) string {
	if x.interfaceOf(id) == "" {
		return id
	}
	if c := x.implementations(id); len(c) == 1 {
		if _, ok := x.g.Node(c[0]); ok {
			return c[0]
		}
	}
	return id
}

// handlerTargets はハンドラの式から、処理する関数か型の ID を返す。
func (w *walker) handlerTargets(e ast.Expr) []string {
	switch h := e.(type) {
	case *ast.ParenExpr:
		return w.handlerTargets(h.X)
	case *ast.UnaryExpr:
		return w.handlerTargets(h.X)
	case *ast.CompositeLit:
		if id := typeID(w.info.TypeOf(h)); id != "" {
			return []string{id}
		}
	case *ast.CallExpr:
		if tv, ok := w.info.Types[h.Fun]; ok && tv.IsType() && len(h.Args) == 1 {
			return w.handlerTargets(h.Args[0]) // http.HandlerFunc(f) のような変換
		}
		// ハンドラを一つだけ受け取る呼び出し（pm(hasID(a.GetList), perm) など）は、包まれたハンドラを処理本体とする
		var inner []ast.Expr
		for _, a := range h.Args {
			if t := w.info.TypeOf(a); isHandlerType(t) || isFrameworkHandler(t) {
				inner = append(inner, a)
			}
		}
		if len(inner) == 1 {
			return w.handlerTargets(inner[0])
		}
		if fn := callee(w.info, h); fn != nil {
			if id := objID(fn); id != "" {
				return []string{id}
			}
		}
	case *ast.Ident, *ast.SelectorExpr:
		var obj types.Object
		if id, ok := h.(*ast.Ident); ok {
			obj = w.info.Uses[id]
		} else {
			sel := h.(*ast.SelectorExpr)
			if s, ok := w.info.Selections[sel]; ok {
				obj = s.Obj()
			} else {
				obj = w.info.Uses[sel.Sel]
			}
		}
		switch o := obj.(type) {
		case *types.Func:
			if id := objID(o); id != "" {
				return []string{w.x.implementation(id)}
			}
		case *types.Var:
			id := typeID(o.Type())
			if m := id + ".ServeHTTP"; w.x.interfaceOf(m) != "" && isHandlerType(o.Type()) {
				return []string{w.x.implementation(m)} // h を渡す登録は、h.ServeHTTP を渡す登録と同じに扱う
			}
			if id != "" {
				return []string{id}
			}
		}
	}
	return nil
}

func typeID(t types.Type) string {
	if t == nil {
		return ""
	}
	t = types.Unalias(t)
	if p, ok := t.(*types.Pointer); ok {
		t = types.Unalias(p.Elem())
	}
	if named, ok := t.(*types.Named); ok {
		return objID(named.Origin().Obj())
	}
	return ""
}

// handlerBody は、ハンドラの式から、リポジトリの中のハンドラの関数の宣言（型なら ServeHTTP）を探す。
func (w *walker) handlerBody(e ast.Expr) (funcDecl, bool) {
	for _, id := range w.handlerTargets(e) {
		if fd, ok := w.x.funcs[id]; ok {
			return fd, true
		}
		if fd, ok := w.x.funcs[id+".ServeHTTP"]; ok {
			return fd, true
		}
	}
	return funcDecl{}, false
}

type branchInfo struct {
	order    []string
	calls    map[string][]string
	fallback int
}

func (w *walker) branches(e ast.Expr) []string {
	if b := w.branchDetail(e); b != nil {
		return b.order
	}
	return nil
}

// branchDetail は、ハンドラの本体の最上位の文から、r.Method を条件にした switch と if の分岐を一段だけ取り出す。
func (w *walker) branchDetail(e ast.Expr) *branchInfo {
	fd, ok := w.handlerBody(e)
	if !ok || fd.decl.Type.Params == nil {
		return nil
	}
	var req types.Object
	for _, f := range fd.decl.Type.Params.List {
		if types.TypeString(fd.info.TypeOf(f.Type), nil) == "*net/http.Request" && len(f.Names) > 0 {
			req = fd.info.Defs[f.Names[0]]
		}
	}
	if req == nil {
		return nil
	}
	isMethod := func(x ast.Expr) bool {
		sel, ok := x.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Method" {
			return false
		}
		id, ok := sel.X.(*ast.Ident)
		return ok && fd.info.Uses[id] == req
	}
	b := &branchInfo{calls: map[string][]string{}}
	add := func(m string, body ast.Node) {
		m = strings.ToUpper(m)
		if _, dup := b.calls[m]; !dup {
			b.order = append(b.order, m)
		}
		b.calls[m] = append(b.calls[m], calledFuncs(fd.info, body)...)
	}
	for _, st := range fd.decl.Body.List {
		switch s := st.(type) {
		case *ast.SwitchStmt:
			if s.Tag == nil || !isMethod(s.Tag) {
				continue
			}
			for _, c := range s.Body.List {
				cc := c.(*ast.CaseClause)
				if cc.List == nil {
					b.fallback = statusOf(fd.info, cc)
					continue
				}
				for _, v := range cc.List {
					if m, ok := constString(fd.info, v); ok {
						add(m, cc)
					}
				}
			}
		case *ast.IfStmt:
			for cur := s; cur != nil; {
				be, ok := cur.Cond.(*ast.BinaryExpr)
				if !ok || be.Op != token.EQL {
					break
				}
				var lit ast.Expr
				switch {
				case isMethod(be.X):
					lit = be.Y
				case isMethod(be.Y):
					lit = be.X
				}
				m, ok := constString(fd.info, lit)
				if lit == nil || !ok {
					break
				}
				add(m, cur.Body)
				next, ok := cur.Else.(*ast.IfStmt)
				if !ok {
					if blk, ok := cur.Else.(*ast.BlockStmt); ok {
						b.fallback = statusOf(fd.info, blk)
					}
					break
				}
				cur = next
			}
		}
	}
	if len(b.order) == 0 {
		return nil
	}
	sort.Strings(b.order)
	for m := range b.calls {
		sort.Strings(b.calls[m])
	}
	return b
}

// calledFuncs は本体の中で呼んでいる関数とメソッドの ID を返す。
func calledFuncs(info *types.Info, body ast.Node) []string {
	seen := map[string]bool{}
	var out []string
	ast.Inspect(body, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			if fn := callee(info, call); fn != nil && fn.Pkg() != nil && fn.Pkg().Path() != "net/http" {
				if id := objID(fn); id != "" && !seen[id] {
					seen[id] = true
					out = append(out, id)
				}
			}
		}
		return true
	})
	return out
}

// statusOf は、分岐の本体の w.WriteHeader(定数) か http.Error(w, s, 定数) のステータスコードを返す。
func statusOf(info *types.Info, body ast.Node) int {
	status := 0
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || status != 0 {
			return status == 0
		}
		fn := callee(info, call)
		var arg ast.Expr
		switch {
		case fn != nil && fn.Name() == "WriteHeader" && len(call.Args) == 1:
			arg = call.Args[0]
		case isFunc(fn, "net/http", "Error") && len(call.Args) == 3:
			arg = call.Args[2]
		}
		if arg != nil {
			if v, ok := constInt(info, arg); ok {
				status = int(v)
			}
		}
		return true
	})
	return status
}

// server は、サーバに渡したハンドラを、DefaultServeMux の公開の判定のために分類する。
func (w *walker) server(call *ast.CallExpr, fn *types.Func) {
	var h ast.Expr
	switch {
	case isFunc(fn, "net/http", "ListenAndServe", "Serve") && len(call.Args) == 2:
		h = call.Args[1]
	case isFunc(fn, "net/http", "ListenAndServeTLS", "ServeTLS") && len(call.Args) == 4:
		h = call.Args[3]
	default:
		return
	}
	if sig, _ := fn.Type().(*types.Signature); sig != nil && sig.Recv() != nil {
		return // (*http.Server).ListenAndServe などは http.Server のリテラルで判定する
	}
	w.x.servers = append(w.x.servers, w.classify(h))
}

// composite は http.Server のリテラルと、cobra のコマンドのリテラルを扱う。
func (w *walker) composite(lit *ast.CompositeLit) {
	t := w.info.TypeOf(lit)
	if t == nil || types.TypeString(t, nil) != "net/http.Server" || w.pass != 2 {
		return
	}
	for _, el := range lit.Elts {
		kv, ok := el.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		if k, ok := kv.Key.(*ast.Ident); ok && k.Name == "Handler" {
			w.x.servers = append(w.x.servers, w.classify(kv.Value))
			return
		}
	}
	w.x.servers = append(w.x.servers, graph.Exposed) // Handler がなければ DefaultServeMux を使う
}

func (w *walker) classify(h ast.Expr) string {
	if id, ok := h.(*ast.Ident); ok {
		if _, isNil := w.info.Uses[id].(*types.Nil); isNil {
			return graph.Exposed
		}
		if v, ok := w.info.Uses[id].(*types.Var); ok && w.params[v] {
			return graph.ExposureUnknown
		}
	}
	if sel, ok := h.(*ast.SelectorExpr); ok {
		if v, ok := w.info.Uses[sel.Sel].(*types.Var); ok && v.Pkg() != nil && v.Pkg().Path() == "net/http" && v.Name() == "DefaultServeMux" {
			return graph.Exposed
		}
	}
	return graph.NotExposed
}

// exposure は、サーバの分類から DefaultServeMux が公開されているかを判定する。
func (x *extractor) exposure() string {
	if len(x.servers) == 0 {
		return graph.ExposureUnknown
	}
	res := graph.NotExposed
	for _, s := range x.servers {
		if s == graph.Exposed {
			return graph.Exposed
		}
		if s == graph.ExposureUnknown {
			res = graph.ExposureUnknown
		}
	}
	return res
}
