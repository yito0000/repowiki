package entry

import (
	"go/ast"
	"go/types"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"github.com/yito0000/repowiki/internal/graph"
)

const (
	cobraPkg = "github.com/spf13/cobra"
	pflagPkg = "github.com/spf13/pflag"
)

// flagArgs は flag と pflag のフラグ定義の関数名から、型と引数の位置を決める。位置が -1 の項目は持たない。
type flagArgs struct {
	typ                         string
	name, shorthand, def, usage int
}

func parseFlagFunc(fname string, allowP bool) (flagArgs, bool) {
	switch fname {
	case "Func", "BoolFunc":
		return flagArgs{typ: "func", name: 0, shorthand: -1, def: -1, usage: 1}, true
	case "Var":
		return flagArgs{typ: "value", name: 1, shorthand: -1, def: -1, usage: 2}, true
	case "TextVar":
		return flagArgs{typ: "text", name: 1, shorthand: -1, def: -1, usage: 3}, true
	}
	base := fname
	p := false
	if allowP && strings.HasSuffix(base, "P") && len(base) > 1 {
		base, p = strings.TrimSuffix(base, "P"), true
	}
	isVar := strings.HasSuffix(base, "Var")
	base = strings.TrimSuffix(base, "Var")
	if base == "" || !unicode.IsUpper(rune(base[0])) {
		return flagArgs{}, false
	}
	switch base {
	case "String", "Int", "Bool", "Duration", "Float64", "Float32", "Int64", "Int32", "Int8", "Int16", "Uint", "Uint64", "Uint32", "Uint16", "Uint8",
		"StringSlice", "StringArray", "IntSlice", "BoolSlice", "StringToString", "Count", "IP", "IPSlice", "BytesHex", "BytesBase64", "DurationSlice":
	default:
		return flagArgs{}, false
	}
	a := flagArgs{typ: strings.ToLower(base[:1]) + base[1:], shorthand: -1}
	i := 0
	if isVar {
		i++
	}
	a.name = i
	i++
	if p {
		a.shorthand = i
		i++
	}
	if base == "Count" {
		a.def = -1
	} else {
		a.def = i
		i++
	}
	a.usage = i
	return a, true
}

func (w *walker) flagData(call *ast.CallExpr, a flagArgs) (graph.FlagData, bool) {
	arg := func(i int) (string, bool) {
		if i < 0 || i >= len(call.Args) {
			return "", false
		}
		return constText(w.info, call.Args[i])
	}
	name, ok := arg(a.name)
	if !ok {
		return graph.FlagData{}, false
	}
	d := graph.FlagData{Name: name, Type: a.typ}
	d.Shorthand, _ = arg(a.shorthand)
	d.Default, _ = arg(a.def)
	d.Usage, _ = arg(a.usage)
	if a.typ == "string" && d.Default == "" {
		d.Default = ""
	}
	return d, true
}

// flag は flag パッケージのフラグ定義と、FlagSet によるサブコマンドを検出する。
func (w *walker) flag(call *ast.CallExpr, fn *types.Func) {
	if fn.Pkg() == nil || fn.Pkg().Path() != "flag" {
		return
	}
	root := binaryName(w.p)
	if fn.Name() == "Parse" && isMethod(fn) {
		// フラグを一つも定義しないサブコマンドもあるので、引数を解釈する時点でもコマンドを作る。
		// NewFlagSet の時点で作ると、ライブラリに渡すだけの FlagSet までサブコマンドになる。
		// 名前が空かバイナリと同じ FlagSet は、サブコマンドではなくバイナリ自身のものとみなす
		if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
			if name := w.flagSets[w.identObj(sel.X)]; name != "" && name != root {
				w.x.ensureCommand(root+" "+name, "flag", "", w.x.loc(call.Pos()))
			}
		}
		return
	}
	a, ok := parseFlagFunc(fn.Name(), false)
	if !ok {
		return
	}
	cmd := root
	if sig, _ := fn.Type().(*types.Signature); sig != nil && sig.Recv() != nil {
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return
		}
		if id, ok := sel.X.(*ast.Ident); ok {
			if name, ok := w.flagSets[w.info.Uses[id]]; ok && name != root {
				cmd = root + " " + name
			}
		}
	}
	d, ok := w.flagData(call, a)
	if !ok {
		return
	}
	w.x.addFlag(cmd, "flag", d, w.x.loc(call.Pos()))
}

func (x *extractor) ensureCommand(path, framework, short string, loc graph.Location) string {
	id := graph.CommandID(path)
	if _, ok := x.g.Node(id); !ok {
		x.add(graph.Node{ID: id, Kind: graph.KindCommand, Name: path, Location: loc, Data: &graph.CommandData{Path: path, Framework: framework, Short: short}})
	}
	if i := strings.LastIndex(path, " "); i > 0 {
		parent := x.ensureCommand(path[:i], framework, "", loc)
		x.g.AddEdge(graph.Edge{From: parent, To: id, Kind: graph.EdgeContains})
	}
	return id
}

func (x *extractor) addFlag(cmdPath, framework string, d graph.FlagData, loc graph.Location) {
	cmd := x.ensureCommand(cmdPath, framework, "", loc)
	d.Command = cmd
	id := graph.FlagID(cmdPath, d.Name)
	x.add(graph.Node{ID: id, Kind: graph.KindFlag, Name: "--" + d.Name, Location: loc, Data: &d})
	x.g.AddEdge(graph.Edge{From: cmd, To: id, Kind: graph.EdgeContains})
}

// cobraState は cobra のコマンドの木を、関数をまたいで集める。
type cobraState struct {
	cmds     map[types.Object]*cobraCmd
	flagVars map[types.Object]types.Object // f := cmd.Flags() の f からコマンドの変数
	children []cobraEdge
	flags    []cobraFlag
}

type cobraCmd struct {
	use, short string
	loc        graph.Location
}

type cobraEdge struct{ parent, child types.Object }

type cobraFlag struct {
	cmd  types.Object
	data graph.FlagData
	loc  graph.Location
}

func newCobraState() *cobraState {
	return &cobraState{cmds: map[types.Object]*cobraCmd{}, flagVars: map[types.Object]types.Object{}}
}

func isCobraCommand(t types.Type) bool {
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	return t != nil && types.TypeString(t, nil) == cobraPkg+".Command"
}

// bindCommand は &cobra.Command{Use: ...} を代入した変数を覚える。
func (s *cobraState) bindCommand(w *walker, obj types.Object, rhs ast.Expr) {
	if u, ok := rhs.(*ast.UnaryExpr); ok {
		rhs = u.X
	}
	lit, ok := rhs.(*ast.CompositeLit)
	if !ok || !isCobraCommand(w.info.TypeOf(lit)) {
		return
	}
	c := &cobraCmd{loc: w.x.loc(lit.Pos())}
	for _, el := range lit.Elts {
		kv, ok := el.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		k, _ := kv.Key.(*ast.Ident)
		if k == nil {
			continue
		}
		v, _ := constString(w.info, kv.Value)
		switch k.Name {
		case "Use":
			c.use = v
		case "Short":
			c.short = v
		}
	}
	if c.use != "" {
		s.cmds[obj] = c
	}
}

func (w *walker) identObj(e ast.Expr) types.Object {
	if id, ok := e.(*ast.Ident); ok {
		return w.info.Uses[id]
	}
	return nil
}

// cobraRecv は cmd.Flags() の呼び出しの cmd の変数を返す。
func (w *walker) cobraRecv(call *ast.CallExpr) types.Object {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	return w.identObj(sel.X)
}

func (w *walker) cobraCall(call *ast.CallExpr, fn *types.Func) {
	if fn.Pkg() == nil {
		return
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return
	}
	switch fn.Pkg().Path() {
	case cobraPkg:
		if fn.Name() == "AddCommand" {
			parent := w.identObj(sel.X)
			for _, a := range call.Args {
				if child := w.identObj(a); parent != nil && child != nil {
					w.x.cobra.children = append(w.x.cobra.children, cobraEdge{parent, child})
				}
			}
		}
	case pflagPkg:
		a, ok := parseFlagFunc(fn.Name(), true)
		if !ok {
			return
		}
		var cmd types.Object
		if inner, ok := sel.X.(*ast.CallExpr); ok {
			if ifn := callee(w.info, inner); isFunc(ifn, cobraPkg, "Flags", "PersistentFlags", "LocalFlags") {
				cmd = w.cobraRecv(inner)
			}
		} else if v := w.identObj(sel.X); v != nil {
			cmd = w.x.cobra.flagVars[v]
		}
		if cmd == nil {
			return
		}
		if d, ok := w.flagData(call, a); ok {
			w.x.cobra.flags = append(w.x.cobra.flags, cobraFlag{cmd, d, w.x.loc(call.Pos())})
		}
	}
}

// flush は集めた cobra のコマンドの木を、ルートからの名前の列で構造グラフに入れる。
func (s *cobraState) flush(x *extractor) {
	parent := map[types.Object]types.Object{}
	for _, e := range s.children {
		if _, ok := parent[e.child]; !ok {
			parent[e.child] = e.parent
		}
	}
	pathOf := func(obj types.Object) string {
		var names []string
		seen := map[types.Object]bool{}
		for o := obj; o != nil && !seen[o]; o = parent[o] {
			seen[o] = true
			c := s.cmds[o]
			if c == nil {
				return ""
			}
			names = append([]string{strings.Fields(c.use)[0]}, names...)
		}
		return strings.Join(names, " ")
	}
	var objs []types.Object
	for o := range s.cmds {
		objs = append(objs, o)
	}
	sort.Slice(objs, func(i, j int) bool { return pathOf(objs[i]) < pathOf(objs[j]) })
	for _, o := range objs {
		if p := pathOf(o); p != "" {
			x.ensureCommand(p, "cobra", s.cmds[o].short, s.cmds[o].loc)
			if n, ok := x.g.Node(graph.CommandID(p)); ok {
				if d, ok := graph.Data[*graph.CommandData](n); ok && d.Short == "" {
					d.Short = s.cmds[o].short
				}
			}
		}
	}
	for _, f := range s.flags {
		if p := pathOf(f.cmd); p != "" {
			x.addFlag(p, "cobra", f.data, f.loc)
		}
	}
}

var registerRe = regexp.MustCompile(`^Register(\w+?)(Handler)?Server$`)

// grpc は生成コードの Register<サービス名>Server の呼び出しを検出する。
// grpc-gateway の Register<サービス名>HandlerServer(ctx, mux, server) も、
// 同じサービスを HTTP で公開する登録として、第 3 引数を実装に読む。
func (w *walker) grpc(call *ast.CallExpr, fn *types.Func) {
	m := registerRe.FindStringSubmatch(fn.Name())
	if m == nil || len(call.Args) < 2 || fn.Pkg() == nil {
		return
	}
	if sig, _ := fn.Type().(*types.Signature); sig == nil || sig.Recv() != nil {
		return
	}
	name, srv := m[1]+m[2], call.Args[1]
	if m[2] != "" && len(call.Args) == 3 {
		name, srv = m[1], call.Args[2]
	}
	id := graph.ServiceID(fn.Pkg().Path(), name)
	w.x.add(graph.Node{ID: id, Kind: graph.KindService, Name: name, Location: w.x.loc(call.Pos()), Data: &graph.ServiceData{Name: name, Register: objID(fn)}})
	t := w.info.TypeOf(srv)
	if t == nil {
		return
	}
	if _, isIface := t.Underlying().(*types.Interface); isIface {
		return
	}
	if impl := typeID(t); impl != "" {
		w.x.g.AddEdge(graph.Edge{From: id, To: impl, Kind: graph.EdgeServes})
	}
}
