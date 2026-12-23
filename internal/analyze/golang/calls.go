package golang

import (
	"fmt"
	"go/types"
	"sort"
	"strings"

	"golang.org/x/tools/go/callgraph"
	"golang.org/x/tools/go/callgraph/cha"
	"golang.org/x/tools/go/callgraph/vta"
	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/ssa/ssautil"

	"github.com/yito0000/repowiki/internal/graph"
)

// CallGraphMode は呼び出しグラフを作る段階。
type CallGraphMode string

const (
	CallGraphVTA CallGraphMode = "vta"
	CallGraphCHA CallGraphMode = "cha"
)

// VTAFunctionLimit は、VTA を使う SSA の関数の数の上限。超えたら CHA で止める。
// 関数 18,320 個で VTA は 0.24 秒だった。伸び方を延ばすと 200,000 個でも数十秒に収まる見込みで、
// その規模では読み込みのほうが長くかかる（コミット dab4aed の openspec/changes/archive/2026-11-18-add-architecture-design/design.md）。
const VTAFunctionLimit = 200000

// addCalls はモジュールの、テストを含まない版のパッケージを SSA に変換し、呼び出しの辺を入れる。
// 使った段階を返す。
// basePackages はリポジトリのパッケージのうち、テストを含まない版で、解析から外すディレクトリにないものを返す。
func (a *analyzer) basePackages(pkgs []*packages.Package) []*packages.Package {
	var roots []*packages.Package
	for _, p := range pkgs {
		if p.ForTest != "" || strings.HasSuffix(p.ID, ".test") || p.Types == nil || p.TypesInfo == nil {
			continue
		}
		if p.Dir != "" && a.ex.underExcluded(p.Dir) {
			continue
		}
		roots = append(roots, p)
	}
	return roots
}

func (a *analyzer) addCalls(pkgs []*packages.Package, mode CallGraphMode, warn func(string)) (used CallGraphMode, err error) {
	roots := a.basePackages(pkgs)
	if len(roots) == 0 {
		return mode, nil
	}
	defer func() {
		// SSA の構築は、型の情報が食い違うと panic する。呼び出しグラフを諦めて解析は続ける
		if r := recover(); r != nil {
			warn(fmt.Sprintf("call graph is skipped: building SSA failed: %v", r))
			used, err = mode, nil
		}
	}()

	prog, inRepo := a.buildProgram(roots)
	values := addHandlerCalls(prog, inRepo)

	cg := cha.CallGraph(prog)
	used = mode
	if mode == CallGraphVTA {
		funcs := ssautil.AllFunctions(prog)
		if len(funcs) > VTAFunctionLimit {
			warn(fmt.Sprintf("call graph: %d SSA functions exceed the VTA limit %d; using CHA", len(funcs), VTAFunctionLimit))
			used = CallGraphCHA
		} else {
			cg = vta.CallGraph(funcs, cg)
		}
	}

	type key struct{ from, to string }
	direct := map[key]bool{}
	seen := map[key]bool{}
	callgraph.GraphVisitEdges(cg, func(e *callgraph.Edge) error {
		if e.Site == nil || e.Caller == nil || e.Callee == nil {
			return nil
		}
		static := e.Site.Common().StaticCallee() != nil
		if !static && holdsTesting(e.Callee.Func) {
			return nil
		}
		if iface, ok := values[e.Site]; ok {
			a.recordImpl(iface, e.Callee.Func)
			return nil // ソースにない呼び出しなので、calls の辺にはしない
		}
		a.addImpl(e.Caller.Func, e.Callee.Func)
		from := a.funcID(e.Caller.Func, inRepo, true)
		to := a.funcID(e.Callee.Func, nil, false)
		if from == "" || to == "" || from == to {
			return nil
		}
		k := key{from, to}
		seen[k] = true
		if static {
			direct[k] = true
		}
		return nil
	})
	keys := make([]key, 0, len(seen))
	for k := range seen {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].from != keys[j].from {
			return keys[i].from < keys[j].from
		}
		return keys[i].to < keys[j].to
	})
	for _, k := range keys {
		a.g.AddEdge(graph.Edge{From: k.from, To: k.to, Kind: graph.EdgeCalls, Data: graph.CallsData{Candidate: !direct[k]}})
	}
	return used, nil
}

// holdsTesting は、fn が testing の型（*testing.T や testing.TB など）をフィールドに持つ構造体のメソッドかを返す。
// その型の値はテストの中でしか作れないので、テストを含まない版の解析では、インターフェースを通した呼び出しの候補と、メソッド値の実装の候補から外す。
func holdsTesting(fn *ssa.Function) bool {
	if o := fn.Origin(); o != nil {
		fn = o
	}
	m, ok := fn.Object().(*types.Func)
	if !ok {
		return false
	}
	recv := m.Type().(*types.Signature).Recv()
	if recv == nil {
		return false
	}
	st, ok := types.Unalias(derefType(recv.Type())).Underlying().(*types.Struct)
	if !ok {
		return false
	}
	for f := range st.Fields() {
		if n, ok := types.Unalias(derefType(f.Type())).(*types.Named); ok && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == "testing" {
			return true
		}
	}
	return false
}

// addImpl は、caller がインターフェースのメソッドのメソッド値（h.PostItem）のラッパーなら、
// その呼び出し先を、インターフェースのメソッドの実装の候補として覚える。
func (a *analyzer) addImpl(caller, callee *ssa.Function) {
	if !strings.HasPrefix(caller.Synthetic, "bound method wrapper") {
		return
	}
	m, ok := caller.Object().(*types.Func)
	if !ok {
		return
	}
	recv := m.Type().(*types.Signature).Recv()
	if recv == nil || !types.IsInterface(recv.Type()) {
		return
	}
	a.recordImpl(methodID(m), callee)
}

// recordImpl は、callee を、インターフェースのメソッド iface の実装の候補として覚える。
func (a *analyzer) recordImpl(iface string, callee *ssa.Function) {
	impl := ""
	// 値レシーバのメソッドから作られたポインタ用のラッパーも、元のメソッドとして数える
	if o, ok := callee.Object().(*types.Func); ok {
		impl = methodID(o)
	}
	if iface == "" || impl == "" {
		return
	}
	if a.impls[iface] == nil {
		a.impls[iface] = map[string]bool{}
	}
	a.impls[iface][impl] = true
}

// handlerCall は addHandlerCalls が足す呼び出し。ssa の命令は、属する関数を外から設定できないので、Parent だけを差し替える。
// ssa.Call ではなく ssa.Go を使うのは、VTA が ssa.Call の結果の型を見て、設定がないと panic するためである。
type handlerCall struct {
	*ssa.Go
	fn *ssa.Function
}

func (c *handlerCall) Parent() *ssa.Function { return c.fn }

// addHandlerCalls は、リポジトリのインターフェース型の値を、ServeHTTP を持つ別のインターフェース型（http.Handler）に変換する箇所に、
// その値の ServeHTTP の呼び出しを足し、足した呼び出しからインターフェースのメソッドの ID への対応を返す。
// mux.Handle("/", h) のように値のまま登録すると、ServeHTTP を呼ぶのは net/http の中になり、
// メソッド値のラッパー（addImpl）もできないので、呼び出しグラフから実装の候補を求められないためである。
func addHandlerCalls(prog *ssa.Program, inRepo map[string]bool) map[ssa.CallInstruction]string {
	out := map[ssa.CallInstruction]string{}
	for fn := range ssautil.AllFunctions(prog) {
		pkg := fn.Pkg
		if o := fn.Origin(); o != nil {
			pkg = o.Pkg // ジェネリックな関数を実体化したものは Pkg を持たない
		}
		if pkg == nil || !inRepo[pkg.Pkg.Path()] {
			continue
		}
		var values []ssa.Value
		for _, b := range fn.Blocks {
			for _, instr := range b.Instrs {
				switch i := instr.(type) {
				case *ssa.ChangeInterface, *ssa.ChangeType: // メソッドの集合が http.Handler と同じ型からの変換は ChangeType になる
					if t := i.(ssa.Value).Type(); types.IsInterface(t) && serveHTTP(t) != nil {
						values = append(values, *i.Operands(nil)[0])
					}
				}
			}
		}
		for _, v := range values {
			named, ok := types.Unalias(v.Type()).(*types.Named)
			if !ok || named.Obj().Pkg() == nil {
				continue
			}
			// inRepo は解析中のモジュールだけなので、ここでは絞らない。リポジトリの外のインターフェースは entry が候補を使わない
			m := serveHTTP(named)
			if m == nil {
				continue
			}
			call := &handlerCall{Go: &ssa.Go{Call: ssa.CallCommon{Value: v, Method: m}}, fn: fn}
			fn.Blocks[0].Instrs = append(fn.Blocks[0].Instrs, call)
			out[call] = graph.MethodID(named.Obj().Pkg().Path(), named.Origin().Obj().Name(), m.Name())
		}
	}
	return out
}

// serveHTTP は、t の ServeHTTP のメソッドを返す。なければ nil。
func serveHTTP(t types.Type) *types.Func {
	m, _, _ := types.LookupFieldOrMethod(t, false, nil, "ServeHTTP")
	f, _ := m.(*types.Func)
	return f
}

// methodID は、名前付きの型のメソッドの構造グラフの ID を返す。決まらなければ空。
func methodID(m *types.Func) string {
	m = m.Origin()
	sig, _ := m.Type().(*types.Signature)
	if sig == nil || sig.Recv() == nil || m.Pkg() == nil {
		return ""
	}
	t := sig.Recv().Type()
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	named, ok := t.(*types.Named)
	if !ok {
		return ""
	}
	return graph.MethodID(m.Pkg().Path(), named.Obj().Name(), m.Name())
}

// implLists は、集めた実装の候補を ID の順に並べて返す。
func (a *analyzer) implLists() map[string][]string {
	out := map[string][]string{}
	for m, set := range a.impls {
		for id := range set {
			out[m] = append(out[m], id)
		}
		sort.Strings(out[m])
	}
	return out
}

// buildProgram は roots を SSA に変換したプログラムと、リポジトリのパッケージのパスの集合を返す。
// 依存のパッケージは型の情報だけから作り、roots はソースから作る。roots は PkgPath の順に並べ替える。
func (a *analyzer) buildProgram(roots []*packages.Package) (*ssa.Program, map[string]bool) {
	prog := ssa.NewProgram(a.fset, ssa.InstantiateGenerics)
	created := map[*types.Package]bool{}
	var createDeps func(tp *types.Package)
	createDeps = func(tp *types.Package) {
		if created[tp] {
			return
		}
		created[tp] = true
		for _, imp := range tp.Imports() {
			createDeps(imp)
		}
		if prog.ImportedPackage(tp.Path()) == nil {
			prog.CreatePackage(tp, nil, nil, true)
		}
	}
	inRepo := map[string]bool{}
	for _, p := range roots {
		inRepo[p.PkgPath] = true
	}
	// 依存を先に作り、リポジトリのパッケージはソースから作る
	for _, p := range roots {
		for _, imp := range p.Types.Imports() {
			if !inRepo[imp.Path()] {
				createDeps(imp)
			}
		}
	}
	sort.Slice(roots, func(i, j int) bool { return roots[i].PkgPath < roots[j].PkgPath })
	for _, p := range roots {
		created[p.Types] = true
		prog.CreatePackage(p.Types, p.Syntax, p.TypesInfo, true)
	}
	prog.Build()
	return prog, inRepo
}

// funcID は SSA の関数を構造グラフの ID にする。無名関数は、それを囲む関数にまとめる。
// inRepo が nil でなければ、リポジトリのパッケージの関数だけを返し、ノードがなければ空にする。
func (a *analyzer) funcID(fn *ssa.Function, inRepo map[string]bool, mustExist bool) string {
	for fn != nil && fn.Parent() != nil {
		fn = fn.Parent()
	}
	if fn == nil {
		return ""
	}
	// 型の情報だけから作った依存の関数も Synthetic を持つ。呼ばれる側（inRepo が nil）に限って、宣言を持つ関数は外部の関数として残す
	if fn.Synthetic != "" && fn.Origin() == nil && (inRepo != nil || fn.Pkg == nil || !strings.HasPrefix(fn.Synthetic, "from type information")) {
		return ""
	}
	if o := fn.Origin(); o != nil {
		fn = o
	}
	obj, ok := fn.Object().(*types.Func)
	if !ok || obj.Pkg() == nil {
		return ""
	}
	pkg := obj.Pkg().Path()
	if inRepo != nil && !inRepo[pkg] {
		return ""
	}
	var id string
	if sig, ok := obj.Type().(*types.Signature); ok && sig.Recv() != nil {
		t := sig.Recv().Type()
		if p, ok := t.(*types.Pointer); ok {
			t = p.Elem()
		}
		named, ok := t.(*types.Named)
		if !ok {
			return "" // インターフェースのメソッドそのもの
		}
		id = graph.MethodID(pkg, named.Obj().Name(), obj.Name())
	} else {
		if obj.Name() == "init" {
			return "" // init は番号で区別するので、名前からは決まらない
		}
		id = graph.DeclID(pkg, obj.Name())
	}
	if mustExist {
		if _, ok := a.g.Node(id); !ok {
			return ""
		}
	}
	return id
}
