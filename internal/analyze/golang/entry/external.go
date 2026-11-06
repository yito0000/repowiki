package entry

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/tools/go/packages"

	"github.com/yito0000/repowiki/internal/graph"
)

// transitiveRegistrars は、推移的な import に含まれていれば DefaultServeMux への登録を確かめるパッケージ。
var transitiveRegistrars = []string{"net/http/pprof", "expvar"}

// parseDep は外部パッケージのソースを、コメント付きで構文解析する。
func (x *extractor) parseDep(path string) []*ast.File {
	d := x.in.Deps[path]
	if d == nil || d.Dir == "" {
		return nil
	}
	fset := token.NewFileSet()
	var out []*ast.File
	for _, name := range d.GoFiles {
		f, err := parser.ParseFile(fset, filepath.Join(d.Dir, name), nil, parser.ParseComments|parser.SkipObjectResolution)
		if err == nil {
			out = append(out, f)
		}
	}
	return out
}

// importRegistrations は、直接 import した外部パッケージと、推移的に import された net/http/pprof と expvar の init による
// DefaultServeMux への登録を、import による登録のエンドポイントにする。
func (x *extractor) importRegistrations(pkgs []*packages.Package) {
	if x.in.Deps == nil {
		return
	}
	// リポジトリのパッケージから、幅優先で import を辿る
	parent := map[string]string{}
	var queue []string
	for _, p := range pkgs {
		parent[p.PkgPath] = ""
		queue = append(queue, p.PkgPath)
	}
	direct := map[string]bool{}
	for _, p := range pkgs {
		for imp := range p.Imports {
			if !x.inRepo[imp] {
				direct[imp] = true
			}
		}
	}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		d := x.in.Deps[cur]
		if d == nil {
			continue
		}
		imps := append([]string(nil), d.Imports...)
		sort.Strings(imps)
		for _, imp := range imps {
			if _, seen := parent[imp]; !seen {
				parent[imp] = cur
				queue = append(queue, imp)
			}
		}
	}
	chain := func(target string) []string {
		var out []string
		for p := target; p != ""; p = parent[p] {
			out = append([]string{p}, out...)
		}
		return out
	}
	targets := map[string]bool{}
	for p := range direct {
		targets[p] = true
	}
	for _, p := range transitiveRegistrars {
		if _, ok := parent[p]; ok {
			targets[p] = true
		}
	}
	var list []string
	for p := range targets {
		list = append(list, p)
	}
	sort.Strings(list)
	exposure := x.exposure()
	for _, pkg := range list {
		for _, f := range x.parseDep(pkg) {
			local := ""
			for _, imp := range f.Imports {
				if p, _ := strconv.Unquote(imp.Path.Value); p == "net/http" {
					local = "http"
					if imp.Name != nil {
						local = imp.Name.Name
					}
				}
			}
			if local == "" {
				continue
			}
			for _, d := range f.Decls {
				fd, ok := d.(*ast.FuncDecl)
				if !ok || fd.Recv != nil || fd.Name.Name != "init" || fd.Body == nil {
					continue
				}
				ast.Inspect(fd.Body, func(n ast.Node) bool {
					call, ok := n.(*ast.CallExpr)
					if !ok || len(call.Args) != 2 {
						return true
					}
					sel, ok := call.Fun.(*ast.SelectorExpr)
					if !ok || (sel.Sel.Name != "Handle" && sel.Sel.Name != "HandleFunc") {
						return true
					}
					if id, ok := sel.X.(*ast.Ident); !ok || id.Name != local {
						return true
					}
					pattern, ok := literalPattern(call.Args[0])
					if !ok {
						return true
					}
					method := "ANY"
					if m, rest, ok := strings.Cut(pattern, " "); ok {
						method, pattern = strings.ToUpper(m), strings.TrimSpace(rest)
					}
					registrar := pkg + "#init"
					id := graph.EndpointID(registrar, method, pattern)
					d := &graph.EndpointData{Method: method, Path: pattern, Registrar: registrar, Router: "net/http", ViaImport: true, Source: pkg, ImportChain: chain(pkg), Exposure: exposure}
					x.add(graph.Node{ID: id, Kind: graph.KindEndpoint, Name: method + " " + pattern, Data: d})
					if h, ok := call.Args[1].(*ast.Ident); ok {
						x.g.AddEdge(graph.Edge{From: id, To: graph.DeclID(pkg, h.Name), Kind: graph.EdgeHandles})
					}
					return true
				})
			}
		}
	}
}

// literalPattern は、文字列のリテラルか、変数とリテラルの連結（net/http/pprof の prefix+"/debug/pprof/"）から、
// リテラルの部分をパターンとして返す。連結の変数の部分（メソッドの有無）は辿らない。
func literalPattern(e ast.Expr) (string, bool) {
	if be, ok := e.(*ast.BinaryExpr); ok && be.Op == token.ADD {
		e = be.Y
	}
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	s, err := strconv.Unquote(lit.Value)
	return s, err == nil
}

// externals は、リポジトリのコードが参照している外部パッケージの宣言だけをノードにする。
func (x *extractor) externals(pkgs []*packages.Package) {
	objs := map[string]types.Object{}
	for _, p := range pkgs {
		for _, obj := range p.TypesInfo.Uses {
			if obj == nil || obj.Pkg() == nil || x.inRepo[obj.Pkg().Path()] || obj.Pkg().Path() == "unsafe" {
				continue
			}
			switch obj.(type) {
			case *types.Func, *types.TypeName:
			default:
				continue
			}
			if id := objID(obj); id != "" {
				if _, ok := objs[id]; !ok {
					objs[id] = obj
				}
			}
		}
	}
	ids := make([]string, 0, len(objs))
	byPkg := map[string]bool{}
	for id, obj := range objs {
		ids = append(ids, id)
		byPkg[obj.Pkg().Path()] = true
	}
	sort.Strings(ids)
	docs := map[string]map[string]string{}
	for pkg := range byPkg {
		docs[pkg] = declDocs(x.parseDep(pkg))
	}
	for _, id := range ids {
		obj := objs[id]
		pkg := obj.Pkg().Path()
		name := strings.TrimPrefix(id, pkg+"#")
		d := &graph.ExternalData{Package: pkg, Name: name, Doc: docs[pkg][name]}
		d.Signature = types.ObjectString(obj, func(p *types.Package) string { return p.Name() })
		if dep := x.in.Deps[pkg]; dep != nil && !dep.Standard {
			d.Version = dep.Version
		} else if dep != nil || !strings.Contains(strings.Split(pkg, "/")[0], ".") {
			d.Version, d.Standard = x.in.GoVersion, true
		}
		x.add(graph.Node{ID: id, Kind: graph.KindExternal, Name: name, Data: d})
	}
}

// declDocs はパッケージの宣言の doc コメントを、名前（メソッドは "型.名前"）ごとに返す。
func declDocs(files []*ast.File) map[string]string {
	out := map[string]string{}
	for _, f := range files {
		for _, d := range f.Decls {
			switch dd := d.(type) {
			case *ast.FuncDecl:
				name := dd.Name.Name
				if dd.Recv != nil && len(dd.Recv.List) > 0 {
					name = recvName(dd.Recv.List[0].Type) + "." + name
				}
				if dd.Doc != nil {
					out[name] = strings.TrimSpace(dd.Doc.Text())
				}
			case *ast.GenDecl:
				if dd.Tok != token.TYPE {
					continue
				}
				for _, s := range dd.Specs {
					ts := s.(*ast.TypeSpec)
					doc := ts.Doc
					if doc == nil && len(dd.Specs) == 1 {
						doc = dd.Doc
					}
					if doc != nil {
						out[ts.Name.Name] = strings.TrimSpace(doc.Text())
					}
				}
			}
		}
	}
	return out
}
