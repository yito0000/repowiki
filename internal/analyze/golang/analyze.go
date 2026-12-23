// Package golang は Go のリポジトリを型情報付きで読み、構造グラフに変換する。
package golang

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"

	"github.com/yito0000/repowiki/internal/analyze/golang/entry"
	"github.com/yito0000/repowiki/internal/analyze/golang/tests"
	"github.com/yito0000/repowiki/internal/graph"
)

type Options struct {
	// RepoRoot は解析するリポジトリのルート。
	RepoRoot string
	// OutDir は --out の出力先。解析の対象から外す。空なら外さない。
	OutDir string
	// GOOS と GOARCH はビルド構成。空なら linux と amd64 にする。実行する人の環境変数は見ない。
	GOOS, GOARCH string
	// Warn は警告の出力先。nil なら捨てる。
	Warn func(string)
	// CallGraph は呼び出しグラフを作る段階。空なら VTA。
	CallGraph CallGraphMode
}

type Result struct {
	Graph *graph.Graph
	// GoVersion は解析に使った Go のツールチェーンの版（go env GOVERSION）。
	GoVersion string
	GOOS      string
	GOARCH    string
	// CallGraph は呼び出しグラフを作るのに実際に使った段階。
	CallGraph CallGraphMode
}

const (
	DefaultGOOS   = "linux"
	DefaultGOARCH = "amd64"
)

// Analyze はリポジトリを解析して構造グラフを返す。
func Analyze(ctx context.Context, opts Options) (*Result, error) {
	root, err := filepath.Abs(opts.RepoRoot)
	if err != nil {
		return nil, err
	}
	warn := opts.Warn
	if warn == nil {
		warn = func(string) {}
	}
	goos, goarch := opts.GOOS, opts.GOARCH
	if goos == "" {
		goos = DefaultGOOS
	}
	if goarch == "" {
		goarch = DefaultGOARCH
	}
	ex := excluder{root: root}
	if opts.OutDir != "" {
		if ex.out, err = filepath.Abs(opts.OutDir); err != nil {
			return nil, err
		}
	}

	mods, err := discoverModules(root, ex, warn)
	if err != nil {
		return nil, err
	}
	if len(mods) == 0 {
		return nil, fmt.Errorf("no go.mod found in %s", root)
	}
	for _, m := range mods {
		if err := checkGoLine(m.GoMod, m.File); err != nil {
			return nil, err
		}
	}

	env := toolchainEnv(os.Environ(), goos, goarch, goworkValue(root))
	goVersion, err := goEnvVersion(ctx, root, env)
	if err != nil {
		return nil, err
	}
	if err := checkGOROOT(os.Getenv("GOROOT"), goVersion); err != nil {
		return nil, err
	}
	for _, m := range mods {
		if err := checkToolchain(m.GoMod, m.File, goVersion); err != nil {
			return nil, err
		}
	}

	a := &analyzer{root: root, ex: ex, g: graph.New(), fset: token.NewFileSet(), seenFiles: map[string]bool{}, impls: map[string]map[string]bool{}}
	for _, m := range mods {
		if err := a.addModule(m); err != nil {
			return nil, err
		}
	}
	mode := opts.CallGraph
	if mode == "" {
		mode = CallGraphVTA
	}
	used := mode
	// 入口の検出は、すべてのモジュールのパッケージがグラフに入ってから行う（別のモジュールのパッケージを外部と見誤らないため）
	var extracts []entry.Input
	var testPkgs []*packages.Package
	for _, m := range mods {
		pkgs, err := load(ctx, m.Dir, env, a.fset)
		if err != nil {
			return nil, err
		}
		if err := checkLoaded(m.Dir, pkgs, ex); err != nil {
			return nil, err
		}
		if err := a.addPackages(m, pkgs); err != nil {
			return nil, err
		}
		u, err := a.addCalls(pkgs, mode, warn)
		if err != nil {
			return nil, err
		}
		deps, err := listDeps(ctx, m.Dir, env)
		if err != nil {
			warn(fmt.Sprintf("%v; registrations by imports and the doc comments of external declarations are skipped", err))
		}
		for _, p := range pkgs {
			if !strings.HasSuffix(p.ID, ".test") && (p.Dir == "" || !a.ex.underExcluded(p.Dir)) {
				testPkgs = append(testPkgs, p)
			}
		}
		extracts = append(extracts, entry.Input{Fset: a.fset, Pkgs: a.basePackages(pkgs), Graph: a.g, Deps: deps, GoVersion: goVersion, Rel: a.rel, Warn: warn})
		if u == CallGraphCHA {
			used = CallGraphCHA
		}
	}
	impls := a.implLists()
	for _, in := range extracts {
		in.Impls = impls
		entry.Extract(in)
	}
	// テストの構造は、本体の宣言とファイルのノードがそろってから取り出す
	tests.Extract(tests.Input{Fset: a.fset, Pkgs: testPkgs, Graph: a.g, Rel: a.rel, Root: a.root})
	a.addImportEdges()
	a.addTypeRefEdges()
	return &Result{Graph: a.g, GoVersion: goVersion, GOOS: goos, GOARCH: goarch, CallGraph: used}, nil
}

func goEnvVersion(ctx context.Context, dir string, env []string) (string, error) {
	cmd := exec.CommandContext(ctx, "go", "env", "GOVERSION")
	cmd.Dir = dir
	cmd.Env = env
	out, err := cmd.Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return "", fmt.Errorf("go env GOVERSION: %s", strings.TrimSpace(string(ee.Stderr)))
		}
		return "", fmt.Errorf("go env GOVERSION: %w (the Go toolchain is required)", err)
	}
	return strings.TrimSpace(string(out)), nil
}

const loadMode = packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles |
	packages.NeedImports | packages.NeedTypes | packages.NeedTypesInfo | packages.NeedSyntax | packages.NeedModule |
	packages.NeedForTest

func load(ctx context.Context, dir string, env []string, fset *token.FileSet) ([]*packages.Package, error) {
	cfg := &packages.Config{Context: ctx, Mode: loadMode, Dir: dir, Env: env, Tests: true, Fset: fset}
	pkgs, err := packages.Load(cfg, "./...")
	if err != nil {
		if isMissingDependency(err.Error()) {
			return nil, fmt.Errorf("%w\n%v", ErrMissingDependencies, err)
		}
		return nil, err
	}
	var errs []string
	packages.Visit(pkgs, nil, func(p *packages.Package) {
		for _, e := range p.Errors {
			if ignorableError(e.Msg) {
				continue
			}
			errs = append(errs, e.Error())
		}
	})
	if len(errs) > 0 {
		sort.Strings(errs)
		msg := strings.Join(dedup(errs), "\n")
		if isMissingDependency(msg) {
			return nil, fmt.Errorf("%w\n%s", ErrMissingDependencies, msg)
		}
		return nil, fmt.Errorf("loading packages in %s:\n%s", dir, msg)
	}
	return pkgs, nil
}

// ignorableError はビルド構成によってファイルがないだけのパッケージのエラーを見分ける。
func ignorableError(msg string) bool {
	return strings.Contains(msg, "build constraints exclude all Go files") ||
		strings.Contains(msg, "no non-test Go files")
}

func dedup(s []string) []string {
	var out []string
	for i, v := range s {
		if i == 0 || v != s[i-1] {
			out = append(out, v)
		}
	}
	return out
}

type analyzer struct {
	root string
	// impls は、インターフェースのメソッドの ID ごとの、メソッド値か、http.Handler に変換した値を通して呼ばれうる実装の ID（addImpl、addHandlerCalls）。
	impls     map[string]map[string]bool
	ex        excluder
	g         *graph.Graph
	fset      *token.FileSet
	seenFiles map[string]bool
	// imports は解析したパッケージの、テストを含まない版の import の一覧。
	imports map[string][]string
	// refs はファイルから、別のパッケージの宣言の ID への参照。宣言のノードがそろってから辺にする。
	refs map[string][]string
	// typeRefs は型から型への参照の辺の候補。宣言のノードがそろってから、リポジトリ内の型への辺だけを張る。
	typeRefs []graph.Edge
}

func (a *analyzer) rel(path string) string {
	r, err := filepath.Rel(a.root, path)
	if err != nil {
		return graph.FileID(path)
	}
	return graph.FileID(r)
}

func (a *analyzer) add(n graph.Node) error {
	return a.g.AddNode(n)
}

func (a *analyzer) addModule(m moduleInfo) error {
	d := &graph.ModuleData{Path: m.Path, Dir: m.RelDir}
	if m.File.Go != nil {
		d.GoVersion = m.File.Go.Version
	}
	if m.File.Toolchain != nil {
		d.Toolchain = m.File.Toolchain.Name
	}
	for _, r := range m.File.Require {
		d.Requires = append(d.Requires, graph.Require{Path: r.Mod.Path, Version: r.Mod.Version, Indirect: r.Indirect})
	}
	for _, r := range m.File.Replace {
		d.Replaces = append(d.Replaces, graph.Replace{OldPath: r.Old.Path, OldVersion: r.Old.Version, NewPath: r.New.Path, NewVersion: r.New.Version})
	}
	return a.add(graph.Node{
		ID: graph.ModuleID(m.Path), Kind: graph.KindModule, Name: m.Path,
		Location: graph.Location{File: a.rel(m.GoMod), StartLine: 1},
		Data:     d,
	})
}

// pkgUnit はテストを含まない版と含む版をまとめた、一つのパッケージの読み取り結果。
type pkgUnit struct {
	path  string
	base  *packages.Package // テストを含まない版（外部テストパッケージでは nil）
	test  *packages.Package // テストを含む版
	xtest bool
}

func (a *analyzer) addPackages(m moduleInfo, pkgs []*packages.Package) error {
	units := map[string]*pkgUnit{}
	for _, p := range pkgs {
		if strings.HasSuffix(p.ID, ".test") {
			continue // go test が作る main パッケージ
		}
		if p.Dir != "" && a.ex.underExcluded(p.Dir) {
			continue
		}
		u := units[p.PkgPath]
		if u == nil {
			u = &pkgUnit{path: p.PkgPath}
			units[p.PkgPath] = u
		}
		switch {
		case p.ForTest == "":
			u.base = p
		case p.PkgPath == p.ForTest:
			u.test = p
		default:
			u.test = p
			u.xtest = true
		}
	}
	paths := make([]string, 0, len(units))
	for p := range units {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		if err := a.addPackage(m, units[p]); err != nil {
			return err
		}
	}
	return nil
}

// srcFile は宣言を取り込む一つのファイル。
type srcFile struct {
	path string
	id   string
	ast  *ast.File
	info *types.Info
	test bool
}

func (a *analyzer) addPackage(m moduleInfo, u *pkgUnit) error {
	primary := u.base
	if primary == nil {
		primary = u.test
	}
	if primary == nil {
		return nil
	}
	pkgID := graph.PackageID(u.path)
	dir := primary.Dir
	if dir == "" {
		dir = m.Dir
	}

	// テストを含まない版からは全ファイル、テストを含む版からは _test.go のファイルだけを取り込む
	var files []srcFile
	collect := func(p *packages.Package, testOnly bool) {
		if p == nil {
			return
		}
		for i, f := range p.Syntax {
			if i >= len(p.CompiledGoFiles) {
				break
			}
			path := p.CompiledGoFiles[i]
			isTest := strings.HasSuffix(path, "_test.go")
			if testOnly && !isTest {
				continue
			}
			files = append(files, srcFile{path: path, id: a.rel(path), ast: f, info: p.TypesInfo, test: isTest})
		}
	}
	collect(u.base, false)
	collect(u.test, u.base != nil || !u.xtest)
	sort.Slice(files, func(i, j int) bool { return files[i].id < files[j].id })

	pd := &graph.PackageData{ImportPath: u.path, Name: primary.Name, Module: m.Path, Dir: a.rel(dir), XTest: u.xtest}
	for _, f := range files {
		if !f.test && f.ast.Doc != nil {
			pd.Doc = strings.TrimSpace(f.ast.Doc.Text())
			break
		}
	}
	if err := a.add(graph.Node{ID: pkgID, Kind: graph.KindPackage, Name: primary.Name, Location: graph.Location{File: pd.Dir}, Data: pd}); err != nil {
		return err
	}
	a.g.AddEdge(graph.Edge{From: graph.ModuleID(m.Path), To: pkgID, Kind: graph.EdgeContains})

	if u.base != nil {
		if a.imports == nil {
			a.imports = map[string][]string{}
		}
		for imp := range u.base.Imports {
			a.imports[pkgID] = append(a.imports[pkgID], imp)
		}
	}

	initN := 0
	for _, f := range files {
		if a.seenFiles[f.id] {
			continue
		}
		a.seenFiles[f.id] = true
		tf := a.lineCount(f)
		fd := fileData(a.fset, f.ast, f.id, f.test)
		if err := a.add(graph.Node{
			ID: f.id, Kind: graph.KindFile, Name: filepath.Base(f.path),
			Location: graph.Location{File: f.id, StartLine: 1, EndLine: tf},
			Data:     fd,
		}); err != nil {
			return err
		}
		a.g.AddEdge(graph.Edge{From: pkgID, To: f.id, Kind: graph.EdgeContains})
		if err := a.addDecls(u.path, f, &initN); err != nil {
			return err
		}
		if !f.test {
			a.collectRefs(u.path, f)
			a.collectTypeRefs(f)
		}
	}

	// ビルド構成やビルドタグ、cgo で読まれなかったファイル
	var ignored []string
	for _, p := range []*packages.Package{u.base, u.test} {
		if p != nil {
			ignored = append(ignored, p.IgnoredFiles...)
		}
	}
	sort.Strings(ignored)
	for _, path := range ignored {
		if !strings.HasSuffix(path, ".go") {
			continue
		}
		id := a.rel(path)
		if a.seenFiles[id] {
			continue
		}
		a.seenFiles[id] = true
		fd := excludedFileData(token.NewFileSet(), path, id, strings.HasSuffix(path, "_test.go"))
		if err := a.add(graph.Node{ID: id, Kind: graph.KindFile, Name: filepath.Base(path), Location: graph.Location{File: id}, Data: fd}); err != nil {
			return err
		}
		a.g.AddEdge(graph.Edge{From: pkgID, To: id, Kind: graph.EdgeContains})
	}
	return nil
}

// lineCount はファイルの行数を返す。
func (a *analyzer) lineCount(f srcFile) int {
	if tf := a.fset.File(f.ast.Pos()); tf != nil {
		return tf.LineCount()
	}
	return 0
}

func (a *analyzer) addDecls(pkgPath string, f srcFile, initN *int) error {
	fset := a.fset
	loc := func(n ast.Node) graph.Location {
		return graph.Location{File: f.id, StartLine: fset.Position(n.Pos()).Line, EndLine: fset.Position(n.End()).Line}
	}
	for _, decl := range f.ast.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			name := d.Name.Name
			data := &graph.DeclData{
				Package:   pkgPath,
				Exported:  ast.IsExported(name),
				Signature: funcSignature(fset, d),
				Synopsis:  synopsis(d.Doc),
				Source:    declSource(fset, f.ast, d, d.Doc),
			}
			var n graph.Node
			if recv := receiverName(d); recv != "" {
				data.Receiver = recv
				data.Exported = data.Exported && ast.IsExported(recv)
				n = graph.Node{ID: graph.MethodID(pkgPath, recv, name), Kind: graph.KindMethod, Name: recv + "." + name}
			} else if name == "init" {
				n = graph.Node{ID: graph.InitID(pkgPath, *initN), Kind: graph.KindFunction, Name: "init"}
				*initN++
			} else if name == "_" {
				continue
			} else {
				n = graph.Node{ID: graph.DeclID(pkgPath, name), Kind: graph.KindFunction, Name: name}
			}
			n.Location = loc(d)
			n.Data = data
			if err := a.add(n); err != nil {
				return err
			}
			a.g.AddEdge(graph.Edge{From: f.id, To: n.ID, Kind: graph.EdgeContains})
		case *ast.GenDecl:
			switch d.Tok {
			case token.TYPE:
				for _, s := range d.Specs {
					ts := s.(*ast.TypeSpec)
					if ts.Name.Name == "_" {
						continue
					}
					node, docGroup := typeSpecDecl(d, ts)
					kind := graph.KindType
					if _, ok := ts.Type.(*ast.InterfaceType); ok {
						kind = graph.KindInterface
					}
					n := graph.Node{
						ID: graph.DeclID(pkgPath, ts.Name.Name), Kind: kind, Name: ts.Name.Name,
						Location: loc(ts),
						Data: &graph.DeclData{
							Package:   pkgPath,
							Exported:  ast.IsExported(ts.Name.Name),
							Signature: typeSignature(fset, ts),
							Synopsis:  synopsis(docGroup),
							Source:    declSource(fset, f.ast, node, docGroup),
						},
					}
					if err := a.add(n); err != nil {
						return err
					}
					a.g.AddEdge(graph.Edge{From: f.id, To: n.ID, Kind: graph.EdgeContains})
				}
			case token.VAR, token.CONST:
				for _, s := range d.Specs {
					a.blankImplements(f, s.(*ast.ValueSpec))
				}
			}
		}
	}
	return nil
}

// blankImplements は `var _ I = (*T)(nil)` を T から I への implements の辺に変換する。
// ブランク識別子の宣言はノードにしない。
func (a *analyzer) blankImplements(f srcFile, vs *ast.ValueSpec) {
	if vs.Type == nil || f.info == nil {
		return
	}
	iface := namedOf(f.info.TypeOf(vs.Type))
	if iface == nil || !types.IsInterface(iface) {
		return
	}
	for i, name := range vs.Names {
		if name.Name != "_" || i >= len(vs.Values) {
			continue
		}
		t := f.info.TypeOf(vs.Values[i])
		if p, ok := t.(*types.Pointer); ok {
			t = p.Elem()
		}
		impl := namedOf(t)
		if impl == nil {
			continue
		}
		a.g.AddEdge(graph.Edge{
			From: objectID(impl.Obj()), To: objectID(iface.Obj()), Kind: graph.EdgeImplements,
			Data: graph.ImplementsData{Explicit: true},
		})
	}
}

func namedOf(t types.Type) *types.Named {
	if t == nil {
		return nil
	}
	if a, ok := t.(*types.Alias); ok {
		t = types.Unalias(a)
	}
	n, _ := t.(*types.Named)
	return n
}

func objectID(obj types.Object) string {
	if obj.Pkg() == nil {
		return graph.DeclID("builtin", obj.Name())
	}
	return graph.DeclID(obj.Pkg().Path(), obj.Name())
}

// addImportEdges は解析したパッケージ同士の imports の辺を足す。
// リポジトリの外のパッケージはノードを作らないので、辺も張らない（import の一覧はファイルの属性に残す）。
// collectRefs はファイルが使う、別のパッケージのパッケージレベルの宣言とメソッドの ID を集める。
func (a *analyzer) collectRefs(pkgPath string, f srcFile) {
	if f.info == nil {
		return
	}
	seen := map[string]bool{}
	ast.Inspect(f.ast, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok {
			return true
		}
		obj := f.info.Uses[id]
		if obj == nil || obj.Pkg() == nil || obj.Pkg().Path() == pkgPath {
			return true
		}
		var ref string
		switch o := obj.(type) {
		case *types.Func:
			if sig, ok := o.Type().(*types.Signature); ok && sig.Recv() != nil {
				t := sig.Recv().Type()
				if p, ok := t.(*types.Pointer); ok {
					t = p.Elem()
				}
				if named, ok := t.(*types.Named); ok {
					ref = graph.MethodID(obj.Pkg().Path(), named.Obj().Name(), o.Name())
				}
			} else {
				ref = graph.DeclID(obj.Pkg().Path(), o.Name())
			}
		case *types.TypeName:
			if obj.Parent() == obj.Pkg().Scope() {
				ref = graph.DeclID(obj.Pkg().Path(), o.Name())
			}
		}
		if ref != "" && !seen[ref] {
			seen[ref] = true
			if a.refs == nil {
				a.refs = map[string][]string{}
			}
			a.refs[f.id] = append(a.refs[f.id], ref)
		}
		return true
	})
}

func (a *analyzer) addImportEdges() {
	for from, refs := range a.refs {
		for _, to := range refs {
			if _, ok := a.g.Node(to); ok {
				a.g.AddEdge(graph.Edge{From: from, To: to, Kind: graph.EdgeReferences})
			}
		}
	}
	for from, imps := range a.imports {
		for _, to := range imps {
			if n, ok := a.g.Node(to); ok && n.Kind == graph.KindPackage {
				a.g.AddEdge(graph.Edge{From: from, To: to, Kind: graph.EdgeImports})
			}
		}
	}
}

// checkLoaded は、Go のファイルがあるモジュールでパッケージが一つも読み込めなかった場合をエラーにする。
// Go のツールチェーンがコンパイラを起動できないとき（Windows のスマート アプリ コントロールなど）、
// go/packages はエラーを返さずにパッケージを返さないことがあり、そのまま進むと空に近いページを書いてしまう。
func checkLoaded(dir string, pkgs []*packages.Package, ex excluder) error {
	for _, p := range pkgs {
		if len(p.GoFiles) > 0 || len(p.CompiledGoFiles) > 0 {
			return nil
		}
	}
	if !hasGoFiles(dir, ex) {
		return nil
	}
	return fmt.Errorf("no packages were loaded from %s although it has Go files; check that the Go toolchain can build here (for example, that `go build ./...` succeeds)", dir)
}

// hasGoFiles は、モジュールのディレクトリに、パッケージになりうる Go のファイルがあるかを返す。
// 入れ子のモジュール、testdata、vendor、"." と "_" で始まるディレクトリ、解析から外すディレクトリは見ない。
func hasGoFiles(dir string, ex excluder) bool {
	found := false
	filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || found {
			return filepath.SkipDir
		}
		if d.IsDir() {
			name := d.Name()
			if path != dir {
				if name == "testdata" || name == "vendor" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || ex.underExcluded(path) {
					return filepath.SkipDir
				}
				if _, err := os.Stat(filepath.Join(path, "go.mod")); err == nil {
					return filepath.SkipDir
				}
			}
			return nil
		}
		if strings.HasSuffix(d.Name(), ".go") {
			found = true
			return filepath.SkipAll
		}
		return nil
	})
	return found
}
