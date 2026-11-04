package graph

import (
	"bytes"
	"testing"
)

func TestGraph_Outgoing(t *testing.T) {
	g := New()
	g.AddNode(Node{ID: "a", Kind: KindFunction, Name: "A"})
	g.AddNode(Node{ID: "b", Kind: KindFunction, Name: "B"})
	g.AddNode(Node{ID: "p", Kind: KindPackage, Name: "p"})
	g.AddEdge(Edge{From: "a", To: "b", Kind: EdgeCalls})
	g.AddEdge(Edge{From: "p", To: "a", Kind: EdgeContains})

	cases := []struct {
		name string
		from string
		kind EdgeKind
		want int
	}{
		{"calls from a", "a", EdgeCalls, 1},
		{"contains from a", "a", EdgeContains, 0},
		{"contains from p", "p", EdgeContains, 1},
		{"unknown node", "x", EdgeCalls, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := len(g.Outgoing(tc.from, tc.kind)); got != tc.want {
				t.Errorf("want %d, got %d", tc.want, got)
			}
		})
	}
}

func TestGraph_DuplicateNode(t *testing.T) {
	g := New()
	if err := g.AddNode(Node{ID: "a"}); err != nil {
		t.Fatal(err)
	}
	if err := g.AddNode(Node{ID: "a"}); err == nil {
		t.Fatal("want error for duplicate node")
	}
}

func TestGraph_EdgeIndex(t *testing.T) {
	g := New()
	g.AddEdge(Edge{From: "p", To: "c", Kind: EdgeContains})
	g.AddEdge(Edge{From: "p", To: "a", Kind: EdgeContains})
	g.AddEdge(Edge{From: "p", To: "a", Kind: EdgeContains}) // 重複は無視する
	g.AddEdge(Edge{From: "q", To: "a", Kind: EdgeImports})

	out := g.Outgoing("p", EdgeContains)
	if len(out) != 2 || out[0].To != "a" || out[1].To != "c" {
		t.Errorf("outgoing = %+v", out)
	}
	if in := g.Incoming("a", EdgeImports); len(in) != 1 || in[0].From != "q" {
		t.Errorf("incoming = %+v", in)
	}
}

func TestData_Typed(t *testing.T) {
	file := Node{ID: "gen.go", Kind: KindFile, Data: &FileData{Path: "gen.go", Generated: true}}
	fn := Node{ID: "p#Run", Kind: KindFunction, Data: &DeclData{Package: "p", Source: "func Run() {}"}}

	fd, ok := Data[*FileData](file)
	if !ok || !fd.Generated {
		t.Errorf("file data = %+v, %v", fd, ok)
	}
	if _, ok := Data[*FileData](fn); ok {
		t.Error("reading FileData from a function node must fail")
	}
	if _, ok := Data[*DeclData](Node{ID: "x"}); ok {
		t.Error("reading from a node without data must fail")
	}
}

func TestEdgeAttr(t *testing.T) {
	contains := Edge{From: "p", To: "f", Kind: EdgeContains}
	if contains.Data != nil {
		t.Error("contains edge must have no data")
	}
	if _, ok := EdgeAttr[ImplementsData](contains); ok {
		t.Error("reading ImplementsData from contains edge must fail")
	}
	impl := Edge{From: "p#T", To: "io#Reader", Kind: EdgeImplements, Data: ImplementsData{Explicit: true}}
	if d, ok := EdgeAttr[ImplementsData](impl); !ok || !d.Explicit {
		t.Errorf("implements data = %+v, %v", d, ok)
	}
}

func TestMarshal_OrderIndependent(t *testing.T) {
	build := func(reqs []Require, imports []string) []byte {
		g := New()
		g.AddNode(Node{ID: "mod:m", Kind: KindModule, Name: "m", Data: &ModuleData{Path: "m", Requires: reqs}})
		g.AddNode(Node{ID: "f.go", Kind: KindFile, Name: "f.go", Data: &FileData{Path: "f.go", Imports: imports}})
		var buf bytes.Buffer
		for _, n := range g.Nodes() {
			b, err := Marshal(n)
			if err != nil {
				t.Fatal(err)
			}
			buf.Write(b)
			buf.WriteByte('\n')
		}
		return buf.Bytes()
	}
	a := build([]Require{{Path: "b", Version: "v1"}, {Path: "a", Version: "v2"}}, []string{"os", "fmt"})
	b := build([]Require{{Path: "a", Version: "v2"}, {Path: "b", Version: "v1"}}, []string{"fmt", "os"})
	if !bytes.Equal(a, b) {
		t.Errorf("serialization differs:\n%s\n%s", a, b)
	}
}

func TestContentHash_ExcludesLocationAndChildren(t *testing.T) {
	pkg := &PackageData{ImportPath: "p", Name: "p"}
	a := Node{ID: "p", Kind: KindPackage, Location: Location{File: "p", StartLine: 1}, Data: pkg}
	b := Node{ID: "p", Kind: KindPackage, Location: Location{File: "p", StartLine: 9}, Data: pkg}
	if ContentHash(a) != ContentHash(b) {
		t.Error("location must not affect the hash")
	}
	f1 := Node{Data: &FileData{Path: "a.go", GoGenerate: []GoGenerate{{Command: "stringer -type=K", Line: 3}}}}
	f2 := Node{Data: &FileData{Path: "a.go", GoGenerate: []GoGenerate{{Command: "stringer -type=K", Line: 7}}}}
	if ContentHash(f1) != ContentHash(f2) {
		t.Error("line of go:generate must not affect the file hash")
	}
}

func TestIDs(t *testing.T) {
	cases := []struct {
		name, got, want string
	}{
		{"module", ModuleID("example.com/mod"), "mod:example.com/mod"},
		{"root package", PackageID("example.com/mod"), "example.com/mod"},
		{"decl with dotted path", DeclID("gopkg.in/yaml.v3", "Node"), "gopkg.in/yaml.v3#Node"},
		{"method", MethodID("example.com/mod/pkg", "Type", "Method"), "example.com/mod/pkg#Type.Method"},
		{"init 0", InitID("example.com/mod/pkg", 0), "example.com/mod/pkg#init.0"},
		{"init 2", InitID("example.com/mod/pkg", 2), "example.com/mod/pkg#init.2"},
		{"file slash", FileID("internal/graph/graph.go"), "internal/graph/graph.go"},
		{"file windows", FileID(`internal\graph\graph.go`), "internal/graph/graph.go"},
		{"file dot prefix", FileID("./go.mod"), "go.mod"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.got != tc.want {
				t.Errorf("got %q, want %q", tc.got, tc.want)
			}
		})
	}
	if ModuleID("example.com/mod") == PackageID("example.com/mod") {
		t.Error("module and root package IDs must not collide")
	}
}
