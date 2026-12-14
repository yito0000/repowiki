package golang

import (
	"bytes"
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/graph"
)

func analyzeFixture(t *testing.T, name string, opts Options) *Result {
	t.Helper()
	opts.RepoRoot = filepath.Join("testdata", name)
	res, err := Analyze(context.Background(), opts)
	if err != nil {
		t.Fatalf("Analyze(%s): %v", name, err)
	}
	return res
}

func TestToolchainEnv(t *testing.T) {
	base := []string{"PATH=/bin", "GOOS=darwin", "GOFLAGS=-mod=mod", "GOPROXY=https://proxy.golang.org", "GOMODCACHE=/cache", "gotoolchain=auto"}
	env := toolchainEnv(base, "linux", "amd64", "off")
	want := []string{"PATH=/bin", "GOMODCACHE=/cache", "GOTOOLCHAIN=local", "GOPROXY=off", "CGO_ENABLED=0", "GOFLAGS=", "GOWORK=off", "GOOS=linux", "GOARCH=amd64"}
	if !slices.Equal(env, want) {
		t.Errorf("env = %v\nwant %v", env, want)
	}
}

func TestAnalyze_MissingDependency(t *testing.T) {
	t.Setenv("GOFLAGS", "-mod=mod") // 実行する人の設定に左右されないことも確かめる
	_, err := Analyze(context.Background(), Options{RepoRoot: filepath.Join("testdata", "missingdep")})
	if !errors.Is(err, ErrMissingDependencies) {
		t.Fatalf("want ErrMissingDependencies, got %v", err)
	}
	if !strings.Contains(err.Error(), "go mod download") {
		t.Errorf("error must mention go mod download: %v", err)
	}
}

func TestAnalyze_NewerToolchain(t *testing.T) {
	_, err := Analyze(context.Background(), Options{RepoRoot: filepath.Join("testdata", "newtoolchain")})
	if err == nil || !strings.Contains(err.Error(), "go1.99") {
		t.Fatalf("want an error naming the required toolchain, got %v", err)
	}
}

func TestAnalyze_NewerGoLine(t *testing.T) {
	old := buildGoVersion
	buildGoVersion = "go1.27.0"
	defer func() { buildGoVersion = old }()

	_, err := Analyze(context.Background(), Options{RepoRoot: filepath.Join("testdata", "newgo")})
	if err == nil || !strings.Contains(err.Error(), "update repowiki") || !strings.Contains(err.Error(), "go1.28") {
		t.Fatalf("want an error asking to update repowiki, got %v", err)
	}
}

func TestDiscoverModules_GoWork(t *testing.T) {
	root, _ := filepath.Abs(filepath.Join("testdata", "work"))
	var warns []string
	mods, err := discoverModules(root, excluder{root: root}, func(s string) { warns = append(warns, s) })
	if err != nil {
		t.Fatal(err)
	}
	if len(mods) != 1 || mods[0].Path != "example.com/api" {
		t.Errorf("modules = %+v", mods)
	}
	if len(warns) != 1 || !strings.Contains(warns[0], "../shared") {
		t.Errorf("warnings = %v", warns)
	}
}

func TestDiscoverModules_NoGoWork(t *testing.T) {
	root, _ := filepath.Abs(filepath.Join("testdata", "multi"))
	mods, err := discoverModules(root, excluder{root: root}, func(string) {})
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, m := range mods {
		paths = append(paths, m.Path)
	}
	want := []string{"example.com/multi", "example.com/multi/tools"}
	if !slices.Equal(paths, want) {
		t.Errorf("modules = %v, want %v", paths, want)
	}
}

func TestAnalyze_Exclusions(t *testing.T) {
	res := analyzeFixture(t, "excl", Options{OutDir: filepath.Join("testdata", "excl", "out")})
	var pkgs []string
	for _, n := range res.Graph.NodesOfKind(graph.KindPackage) {
		pkgs = append(pkgs, n.ID)
	}
	if !slices.Equal(pkgs, []string{"example.com/excl/pkg"}) {
		t.Errorf("packages = %v", pkgs)
	}
	for _, n := range res.Graph.Nodes() {
		if strings.HasPrefix(n.Location.File, "out/") || strings.HasPrefix(n.Location.File, "docs/") || strings.HasPrefix(n.Location.File, ".repowiki/") {
			t.Errorf("excluded node in graph: %s", n.ID)
		}
	}

	root, _ := filepath.Abs(filepath.Join("testdata", "excl"))
	ex := excluder{root: root, out: filepath.Join(root, "out")}
	cases := map[string]bool{
		"out":       true,
		"out/sub":   true,
		"docs/wiki": true,
		".repowiki": true,
		"pkg":       false,
		"docs":      false,
	}
	for dir, want := range cases {
		if got := ex.underExcluded(filepath.Join(root, filepath.FromSlash(dir))); got != want {
			t.Errorf("underExcluded(%s) = %v, want %v", dir, got, want)
		}
	}
}

func TestAnalyze_Simple(t *testing.T) {
	res := analyzeFixture(t, "simple", Options{})
	g := res.Graph
	const core = "example.com/simple/internal/core"
	const app = "example.com/simple/cmd/app"

	mustNode := func(id string, kind graph.NodeKind) graph.Node {
		t.Helper()
		n, ok := g.Node(id)
		if !ok {
			t.Fatalf("missing node %s", id)
		}
		if n.Kind != kind {
			t.Errorf("%s kind = %s, want %s", id, n.Kind, kind)
		}
		return n
	}
	mustNode("mod:example.com/simple", graph.KindModule)
	mustNode(app, graph.KindPackage)
	mustNode(core, graph.KindPackage)
	mustNode("internal/core/a.go", graph.KindFile)
	mustNode(core+"#Runner", graph.KindType)
	mustNode(core+"#Doer", graph.KindInterface)
	mustNode(core+"#Runner.Run", graph.KindMethod)
	mustNode(core+"#Kind.String", graph.KindMethod)
	mustNode(core+"#helper", graph.KindFunction)
	run := mustNode(core+"#Runner.Run", graph.KindMethod)
	if run.Location.File != "internal/core/a.go" || run.Location.StartLine == 0 {
		t.Errorf("Run location = %+v", run.Location)
	}

	// contains: モジュール→パッケージ→ファイル→宣言
	if !hasEdge(g, "mod:example.com/simple", core, graph.EdgeContains) ||
		!hasEdge(g, core, "internal/core/a.go", graph.EdgeContains) ||
		!hasEdge(g, "internal/core/a.go", core+"#Runner", graph.EdgeContains) {
		t.Error("missing contains edges")
	}
	// imports
	if !hasEdge(g, app, core, graph.EdgeImports) {
		t.Error("missing imports edge from cmd/app to internal/core")
	}
	if len(g.Outgoing(core, graph.EdgeImports)) != 0 {
		t.Error("imports edges to packages outside the repository must not exist")
	}

	// init の番号はファイル名の順、ファイル内の出現順
	for i, file := range []string{"internal/core/a.go", "internal/core/a.go", "internal/core/b.go"} {
		n := mustNode(graph.InitID(core, i), graph.KindFunction)
		if n.Location.File != file {
			t.Errorf("init.%d in %s, want %s", i, n.Location.File, file)
		}
	}

	// ビルド構成の固定：foo_linux.go だけが読まれ、foo_windows.go と native.go は除外のノードになる
	open := mustNode(core+"#Open", graph.KindFunction)
	if open.Location.File != "internal/core/foo_linux.go" {
		t.Errorf("Open in %s", open.Location.File)
	}
	win, _ := graph.Data[*graph.FileData](mustNode("internal/core/foo_windows.go", graph.KindFile))
	if win.Excluded != graph.ExcludedBuildConstraints {
		t.Errorf("foo_windows.go excluded = %q", win.Excluded)
	}
	if len(g.Outgoing("internal/core/foo_windows.go", graph.EdgeContains)) != 0 {
		t.Error("excluded file must not contain declarations")
	}
	native, _ := graph.Data[*graph.FileData](mustNode("internal/core/native.go", graph.KindFile))
	if native.Excluded != graph.ExcludedCgo {
		t.Errorf("native.go excluded = %q", native.Excluded)
	}

	// 生成コード
	gen, _ := graph.Data[*graph.FileData](mustNode("internal/core/kind_string.go", graph.KindFile))
	if !gen.Generated || gen.Generator != "stringer" {
		t.Errorf("kind_string.go data = %+v", gen)
	}
	a, _ := graph.Data[*graph.FileData](mustNode("internal/core/a.go", graph.KindFile))
	if len(a.GoGenerate) != 1 || a.GoGenerate[0].Command != "stringer -type=Kind" {
		t.Errorf("a.go go:generate = %+v", a.GoGenerate)
	}

	// テスト：内部テストの宣言は一度だけ、外部テストパッケージは別のパッケージ
	mustNode(core+"#testHelper", graph.KindFunction)
	mustNode(core+"#TestRun", graph.KindFunction)
	xt := mustNode(core+"_test", graph.KindPackage)
	if d, _ := graph.Data[*graph.PackageData](xt); !d.XTest {
		t.Error("core_test must be marked as an external test package")
	}
	mustNode(core+"_test#TestExternal", graph.KindFunction)
	pd, _ := graph.Data[*graph.PackageData](mustNode(core, graph.KindPackage))
	if pd.Doc != "Package core does the work." {
		t.Errorf("package doc = %q", pd.Doc)
	}

	// ブランク識別子
	for _, n := range g.Nodes() {
		if strings.HasSuffix(n.ID, "#_") {
			t.Errorf("blank declaration became a node: %s", n.ID)
		}
	}
	for _, to := range []string{core + "#Doer", "io#Reader"} {
		var found bool
		for _, e := range g.Outgoing(core+"#Runner", graph.EdgeImplements) {
			if e.To == to {
				d, ok := graph.EdgeAttr[graph.ImplementsData](e)
				found = ok && d.Explicit
			}
		}
		if !found {
			t.Errorf("missing explicit implements edge Runner -> %s", to)
		}
	}
}

func TestAnalyze_GOOSOverride(t *testing.T) {
	t.Setenv("GOOS", "darwin") // 環境変数では既定を変えない
	res := analyzeFixture(t, "simple", Options{})
	if res.GOOS != "linux" {
		t.Errorf("GOOS = %s", res.GOOS)
	}
	res = analyzeFixture(t, "simple", Options{GOOS: "windows"})
	open, _ := res.Graph.Node("example.com/simple/internal/core#Open")
	if open.Location.File != "internal/core/foo_windows.go" {
		t.Errorf("with GOOS=windows Open is in %s", open.Location.File)
	}
}

func hasEdge(g *graph.Graph, from, to string, kind graph.EdgeKind) bool {
	for _, e := range g.Outgoing(from, kind) {
		if e.To == to {
			return true
		}
	}
	return false
}

func TestDeclHash_Stable(t *testing.T) {
	base := "package p\n\n// Run runs.\nfunc Run() {\n\tx := 1\n\t_ = x\n}\n"
	shifted := "package p\n\n\n\n// Run runs.\nfunc Run() {\n\tx := 1\n\t_ = x\n}\n"
	reindented := "package p\n\n// Run runs.\nfunc Run() {\n        x := 1\n  _ = x\n}\n"
	changed := "package p\n\n// Run runs.\nfunc Run() {\n\tx := 2\n\t_ = x\n}\n"
	h := func(src string) string {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, "p.go", src, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		fd := f.Decls[0].(*ast.FuncDecl)
		return graph.ContentHash(graph.Node{Data: &graph.DeclData{Source: declSource(fset, f, fd, fd.Doc)}})
	}
	if h(base) != h(shifted) {
		t.Error("adding lines above the declaration must not change the hash")
	}
	if h(base) != h(reindented) {
		t.Error("changing indentation must not change the hash")
	}
	if h(base) == h(changed) {
		t.Error("changing the body must change the hash")
	}
	fset := token.NewFileSet()
	f, _ := parser.ParseFile(fset, "p.go", base, parser.ParseComments)
	fd := f.Decls[0].(*ast.FuncDecl)
	if src := declSource(fset, f, fd, fd.Doc); !strings.HasPrefix(src, "// Run runs.\n") {
		t.Errorf("source must include the doc comment: %q", src)
	}
}

func TestPackageHash_IgnoresDeclarations(t *testing.T) {
	g1 := analyzeFixture(t, "simple", Options{}).Graph
	g2 := analyzeFixture(t, "simple", Options{GOOS: "windows"}).Graph
	const core = "example.com/simple/internal/core"
	p1, _ := g1.Node(core)
	p2, _ := g2.Node(core)
	if graph.ContentHash(p1) != graph.ContentHash(p2) {
		t.Error("package hash must not depend on its declarations")
	}
	m1, _ := g1.Node("mod:example.com/simple")
	m2, _ := g2.Node("mod:example.com/simple")
	if graph.ContentHash(m1) != graph.ContentHash(m2) {
		t.Error("module hash must not depend on its packages")
	}
	o1, _ := g1.Node(core + "#Open")
	o2, _ := g2.Node(core + "#Open")
	if graph.ContentHash(o1) == graph.ContentHash(o2) {
		t.Error("different declarations must have different hashes")
	}
}

// TestAnalyze_Self はこのリポジトリ自身を二回解析し、直列化と内容ハッシュが一致することを確かめる。
func TestAnalyze_Self(t *testing.T) {
	if testing.Short() {
		t.Skip("analyzes the whole repository")
	}
	dump := func() []byte {
		res, err := Analyze(context.Background(), Options{RepoRoot: filepath.Join("..", "..", "..")})
		if err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		for _, n := range res.Graph.Nodes() {
			b, err := graph.Marshal(n)
			if err != nil {
				t.Fatal(err)
			}
			buf.Write(b)
			buf.WriteString(" " + graph.ContentHash(n) + "\n")
		}
		return buf.Bytes()
	}
	a, b := dump(), dump()
	if !bytes.Equal(a, b) {
		t.Error("two analyses of the same repository differ")
	}
	if !bytes.Contains(a, []byte(`"id":"github.com/yito0000/repowiki/internal/graph#Graph"`)) {
		t.Error("self analysis must contain internal/graph#Graph")
	}
	if bytes.Contains(a, []byte(`"file":"internal/analyze/golang/testdata`)) {
		t.Error("testdata must not be analyzed")
	}
}

func TestAnalyze_References(t *testing.T) {
	res := analyzeFixture(t, "simple", Options{})
	var got []string
	for _, e := range res.Graph.Outgoing("cmd/app/main.go", graph.EdgeReferences) {
		got = append(got, e.To)
	}
	want := []string{"example.com/simple/internal/core#Runner", "example.com/simple/internal/core#Runner.Run"}
	if !slices.Equal(got, want) {
		t.Errorf("references = %v, want %v", got, want)
	}
}

func callEdges(g *graph.Graph, from string) map[string]bool {
	out := map[string]bool{}
	for _, e := range g.Outgoing(from, graph.EdgeCalls) {
		d, _ := graph.EdgeAttr[graph.CallsData](e)
		out[e.To] = d.Candidate
	}
	return out
}

func TestAnalyze_Calls(t *testing.T) {
	res := analyzeFixture(t, "simple", Options{})
	if c, ok := callEdges(res.Graph, "example.com/simple/cmd/app#main")["example.com/simple/internal/core#Runner.Run"]; !ok || c {
		t.Errorf("main → Runner.Run must be a direct call: %v", callEdges(res.Graph, "example.com/simple/cmd/app#main"))
	}
	if res.CallGraph != CallGraphVTA {
		t.Errorf("mode = %s", res.CallGraph)
	}
}

func TestAnalyze_CallsCandidates(t *testing.T) {
	for _, mode := range []CallGraphMode{CallGraphVTA, CallGraphCHA} {
		t.Run(string(mode), func(t *testing.T) {
			res := analyzeFixture(t, "calls", Options{CallGraph: mode})
			got := callEdges(res.Graph, "example.com/calls#Run")
			want := map[string]bool{
				"example.com/calls#memStore.Save": true,
				"example.com/calls#sqlStore.Save": true,
				"example.com/calls#helper":        false, // 無名関数の中の呼び出しも、囲む関数にまとめる
			}
			for to, cand := range want {
				if c, ok := got[to]; !ok || c != cand {
					t.Errorf("Run → %s: got %v (present %v), want candidate=%v; all %v", to, c, ok, cand, got)
				}
			}
			if _, ok := got["example.com/calls#testStore.Save"]; ok {
				t.Errorf("Run → testStore.Save must not be a candidate: %v", got)
			}
			// 直接の呼び出しは残す
			if c, ok := callEdges(res.Graph, "example.com/calls#RunTest")["example.com/calls#testStore.Save"]; !ok || c {
				t.Errorf("RunTest → testStore.Save must be a direct call: %v", callEdges(res.Graph, "example.com/calls#RunTest"))
			}
			if res.CallGraph != mode {
				t.Errorf("mode = %s", res.CallGraph)
			}
		})
	}
}
