package tests_test

import (
	"context"
	"path/filepath"
	"slices"
	"sync"
	"testing"

	"github.com/yito0000/repowiki/internal/analyze/golang"
	"github.com/yito0000/repowiki/internal/graph"
)

var (
	once sync.Once
	fixG *graph.Graph
	fixE error
)

func fixture(t *testing.T) *graph.Graph {
	t.Helper()
	once.Do(func() {
		res, err := golang.Analyze(context.Background(), golang.Options{RepoRoot: filepath.Join("testdata", "repo")})
		fixE = err
		if res != nil {
			fixG = res.Graph
		}
	})
	if fixE != nil {
		t.Fatal(fixE)
	}
	return fixG
}

const calc = "example.com/tt/calc"

func testFunc(t *testing.T, g *graph.Graph, pkg, name string) (graph.Node, *graph.TestFuncData) {
	t.Helper()
	n, ok := g.Node(graph.TestFuncID(pkg, name))
	d, _ := graph.Data[*graph.TestFuncData](n)
	if !ok || d == nil {
		t.Fatalf("no test func %s", name)
	}
	return n, d
}

func TestTestFuncs(t *testing.T) {
	g := fixture(t)
	t.Run("TestRun が Run を呼ぶと種類 Test の TestRun のノードと Run への辺がある", func(t *testing.T) {
		n, d := testFunc(t, g, calc, "TestRun")
		if d.Kind != graph.TestKindTest || len(g.Outgoing(n.ID, graph.EdgeTests)) != 1 || g.Outgoing(n.ID, graph.EdgeTests)[0].To != calc+"#Run" {
			t.Errorf("data = %+v, edges = %v", d, g.Outgoing(n.ID, graph.EdgeTests))
		}
	})
	t.Run("Benchmark、Fuzz、Example の関数がそれぞれの種類のノードになる", func(t *testing.T) {
		for name, kind := range map[string]string{"BenchmarkRun": graph.TestKindBenchmark, "FuzzParse": graph.TestKindFuzz} {
			if _, d := testFunc(t, g, calc, name); d.Kind != kind {
				t.Errorf("%s kind = %s", name, d.Kind)
			}
		}
		if _, d := testFunc(t, g, calc+"_test", "ExampleRun"); d.Kind != graph.TestKindExample {
			t.Errorf("ExampleRun kind = %s", d.Kind)
		}
		if _, ok := g.Node(graph.TestFuncID(calc, "Testify")); ok {
			t.Error("Testify is not a test")
		}
	})
	t.Run("t.Parallel を呼ぶテスト関数がその属性を持つ", func(t *testing.T) {
		if _, d := testFunc(t, g, calc, "TestRun"); !d.Parallel {
			t.Error("not parallel")
		}
		if _, d := testFunc(t, g, calc, "TestParse"); d.Parallel {
			t.Error("TestParse is parallel")
		}
	})
	t.Run("testdata/golden.txt を開くテスト関数がそのファイルの参照を属性に持つ", func(t *testing.T) {
		if _, d := testFunc(t, g, calc, "TestGolden"); !slices.Equal(d.Testdata, []string{"testdata/golden.txt", "testdata/other.txt"}) {
			t.Errorf("testdata = %v", d.Testdata)
		}
	})
	t.Run("//go:build integration のファイルがビルドタグ integration の属性を持つ", func(t *testing.T) {
		n, _ := g.Node("calc/store_integration_test.go")
		fd, _ := graph.Data[*graph.FileData](n)
		if fd == nil || fd.BuildConstraint != "integration" || !fd.Test {
			t.Errorf("file = %+v", fd)
		}
	})
}

func TestTable(t *testing.T) {
	g := fixture(t)
	t.Run("四つの要素を持つ構造体のスライスを range で回し t.Run を呼ぶとケースの数 4 になる", func(t *testing.T) {
		if _, d := testFunc(t, g, calc, "TestParse"); !d.Table || d.Cases != 4 || d.CaseLiterals[0] != `{"", 0}` {
			t.Errorf("data = %+v", d)
		}
	})
	t.Run("マップのリテラルでも要素の数がケースの数になる", func(t *testing.T) {
		if _, d := testFunc(t, g, calc, "TestMap"); !d.Table || d.Cases != 2 {
			t.Errorf("data = %+v", d)
		}
	})
	t.Run("テストファイルのパッケージの変数に置いたテーブルも辿る", func(t *testing.T) {
		if _, d := testFunc(t, g, calc, "TestPkgVar"); !d.Table || d.Cases != 3 || d.CaseLiterals[0] != `{"x", 1}` {
			t.Errorf("data = %+v", d)
		}
	})
	t.Run("ヘルパー関数にケースを渡す書き方ではケースの数が空になる", func(t *testing.T) {
		if _, d := testFunc(t, g, calc, "TestHelper"); d.Table || d.Cases != 0 {
			t.Errorf("data = %+v", d)
		}
	})
}

func TestFakes(t *testing.T) {
	g := fixture(t)
	double := func(id string) bool {
		n, _ := g.Node(id)
		dd, _ := graph.Data[*graph.DeclData](n)
		return dd != nil && dd.TestDouble
	}
	implements := func(id string) bool {
		for _, e := range g.Outgoing(id, graph.EdgeImplements) {
			if e.To == calc+"#Store" {
				return true
			}
		}
		return false
	}
	t.Run("service_test.go の fakeStore が代替実装の属性を持ち Store への implements の辺がある", func(t *testing.T) {
		if !double(calc+"#fakeStore") || !implements(calc+"#fakeStore") {
			t.Error("fakeStore is not marked")
		}
	})
	t.Run("mockgen の生成コードの型が代替実装の属性を持つ", func(t *testing.T) {
		if !double(calc+"#MockStore") || !implements(calc+"#MockStore") {
			t.Error("MockStore is not marked")
		}
	})
	t.Run("本体の型は代替実装にならない", func(t *testing.T) {
		if double(calc + "#Store") {
			t.Error("Store is marked")
		}
	})
}

func TestFakes_ParamTypesInRepo(t *testing.T) {
	g := fixture(t)
	const shop = "example.com/tt/shop"
	for _, c := range []struct{ name, fake, iface string }{
		{"同じパッケージの型を引数に取る代替実装", shop + "#fakeStore", shop + "#Store"},
		{"外部テストパッケージの代替実装", shop + "_test#extStore", shop + "#Store"},
		{"テスト対象を import する別のパッケージのインターフェースの代替実装", shop + "_test#fakeCarrier", "example.com/tt/ship#Carrier"},
		{"別のパッケージのインターフェースの代替実装", "example.com/tt/cart#fakeStore", shop + "#Store"},
		{"別のモジュールのインターフェースの代替実装", "example.com/sub#fakeStore", shop + "#Store"},
	} {
		t.Run(c.name+"に属性と implements の辺が一つ付く", func(t *testing.T) {
			n, _ := g.Node(c.fake)
			dd, _ := graph.Data[*graph.DeclData](n)
			if dd == nil || !dd.TestDouble {
				t.Errorf("%s is not marked: %+v", c.fake, dd)
			}
			if es := g.Outgoing(c.fake, graph.EdgeImplements); len(es) != 1 || es[0].To != c.iface {
				t.Errorf("edges = %v, want one to %s", es, c.iface)
			}
		})
	}
	t.Run("引数の型が違う型は代替実装にならない", func(t *testing.T) {
		n, ok := g.Node(shop + "#otherStore")
		dd, _ := graph.Data[*graph.DeclData](n)
		if !ok || dd == nil || dd.TestDouble || len(g.Outgoing(n.ID, graph.EdgeImplements)) != 0 {
			t.Errorf("otherStore = %+v", dd)
		}
	})
}
