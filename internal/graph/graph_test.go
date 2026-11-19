package graph

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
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

func TestMarshal_CIOrderIndependent(t *testing.T) {
	build := func(triggers []Trigger, needs []string) []byte {
		g := New()
		g.AddNode(Node{ID: WorkflowID(".github/workflows/ci.yml"), Kind: KindWorkflow, Data: &WorkflowData{System: "github-actions", Path: ".github/workflows/ci.yml", Triggers: triggers}})
		g.AddNode(Node{ID: JobID(".github/workflows/ci.yml", "release"), Kind: KindJob, Data: &JobData{Key: "release", Needs: needs}})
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
	push := Trigger{Event: "push", Branches: []string{"main", "!tmp"}}
	pr := Trigger{Event: "pull_request"}
	a := build([]Trigger{push, pr}, []string{"test", "lint"})
	b := build([]Trigger{pr, push}, []string{"lint", "test"})
	if !bytes.Equal(a, b) {
		t.Errorf("serialization differs:\n%s\n%s", a, b)
	}
	if !bytes.Contains(a, []byte(`"branches":["main","!tmp"]`)) {
		t.Errorf("patterns must keep the written order: %s", a)
	}
	if got := StepID(".github/workflows/ci.yml", "test", 2); got != ".github/workflows/ci.yml#jobs.test.steps.2" {
		t.Errorf("step id = %q", got)
	}
}

func TestMarshal_EntryNodes(t *testing.T) {
	nodes := []Node{
		{ID: EndpointID("m/api#NewRouter", "GET", "/orders/{id}"), Kind: KindEndpoint, Data: &EndpointData{Method: "GET", Path: "/orders/{id}", Registrar: "m/api#NewRouter"}},
		{ID: FlagID("repowiki generate", "out"), Kind: KindFlag, Data: &FlagData{Command: CommandID("repowiki generate"), Name: "out", Type: "string"}},
		{ID: StructConfigID("m/config#Config", "server.port"), Kind: KindConfigKey, Data: &ConfigKeyData{Source: ConfigStruct, Key: "server.port", Type: "int"}},
		{ID: "net/http#FileServer", Kind: KindExternal, Data: &ExternalData{Package: "net/http", Name: "FileServer", Version: "go1.27.0"}},
	}
	want := []string{
		`{"id":"http:m/api#NewRouter GET /orders/{id}","kind":"endpoint","name":"","location":{},"data":{"method":"GET","path":"/orders/{id}","registrar":"m/api#NewRouter"}}`,
		`{"id":"cli:repowiki generate --out","kind":"flag","name":"","location":{},"data":{"command":"cli:repowiki generate","name":"out","type":"string"}}`,
		`{"id":"config:m/config#Config server.port","kind":"config-key","name":"","location":{},"data":{"source":"struct","key":"server.port","type":"int"}}`,
		`{"id":"net/http#FileServer","kind":"external","name":"","location":{},"data":{"package":"net/http","name":"FileServer","version":"go1.27.0"}}`,
	}
	for i, n := range nodes {
		b, err := Marshal(n)
		if err != nil || string(b) != want[i] {
			t.Errorf("got %s, want %s (%v)", b, want[i], err)
		}
	}
}

func TestContentHash_Tag(t *testing.T) {
	a := Node{ID: TagID("v1.2.0"), Kind: KindTag, Data: &TagData{Name: "v1.2.0", Commit: "aaa"}}
	moved := Node{ID: TagID("v1.2.0"), Kind: KindTag, Data: &TagData{Name: "v1.2.0", Commit: "bbb"}}
	renamed := Node{ID: TagID("v1.2.1"), Kind: KindTag, Data: &TagData{Name: "v1.2.1", Commit: "aaa"}}
	if ContentHash(a) == ContentHash(moved) {
		t.Error("moving the tag to another commit must change the hash")
	}
	if ContentHash(a) != ContentHash(renamed) {
		t.Error("the hash must depend only on the commit")
	}
}

func TestDocSectionID(t *testing.T) {
	if got := DocSectionID(`docs\testing.md`, []string{"テスト方針", "境界値"}); got != "docs/testing.md#テスト方針/境界値" {
		t.Errorf("id = %q", got)
	}
	if got := DocSectionID("README.md", []string{"repowiki"}); got != "README.md#repowiki" {
		t.Errorf("id = %q", got)
	}
}

func TestMarshal_BuildNodes(t *testing.T) {
	n := Node{ID: ReleaseTargetID(".goreleaser.yaml"), Kind: KindReleaseTarget, Data: &ReleaseTargetData{
		File: ".goreleaser.yaml", Tool: "goreleaser", GOOS: []string{"windows", "linux"},
		Destinations: []ReleaseDestination{{Kind: "release"}, {Kind: "brew", Target: "o/tap"}},
	}}
	g := New()
	if err := g.AddNode(n); err != nil {
		t.Fatal(err)
	}
	got, _ := g.Node(n.ID)
	b, err := Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"id":"release:.goreleaser.yaml","kind":"release-target","name":"","location":{},"data":{"file":".goreleaser.yaml","tool":"goreleaser","goos":["linux","windows"],"destinations":[{"kind":"brew","target":"o/tap"},{"kind":"release"}]}}`
	if string(b) != want {
		t.Errorf("marshal:\n%s\nwant:\n%s", b, want)
	}
	for id, wantID := range map[string]string{
		MakeTargetID("sub/Makefile", "build"): "make:sub/Makefile#build",
		DockerStageID("Dockerfile", "build"):  "docker:Dockerfile#build",
		TagID("v2.0.0"):                       "git:tag/v2.0.0",
	} {
		if id != wantID {
			t.Errorf("id = %q, want %q", id, wantID)
		}
	}
}

func TestTableID_Sources(t *testing.T) {
	a, b := TableID("services/a/migrations", "public", "users"), TableID("services/b/migrations", "public", "users")
	if a == b || a != "db:services/a/migrations#public.users" {
		t.Errorf("ids = %q, %q", a, b)
	}
	if got := ColumnID("db/migrations", "public", "orders", "customer_id"); got != "db:db/migrations#public.orders.customer_id" {
		t.Errorf("column id = %q", got)
	}
}

func TestMarshal_ColumnOrder(t *testing.T) {
	g := New()
	table := TableID("db/migrations", "public", "orders")
	for i, name := range []string{"id", "status", "customer_id"} {
		g.AddNode(Node{ID: ColumnID("db/migrations", "public", "orders", name), Kind: KindColumn, Name: name, Data: &ColumnData{Table: table, Name: name, Position: i, Type: "text"}})
	}
	var got []string
	for _, n := range g.NodesOfKind(KindColumn) {
		b, _ := Marshal(n)
		var back struct {
			Data ColumnData `json:"data"`
		}
		if err := json.Unmarshal(b, &back); err != nil {
			t.Fatal(err)
		}
		got = append(got, back.Data.Name+"@"+strconv.Itoa(back.Data.Position))
	}
	// ID の順に並んでも、定義の順は属性に残る
	if strings.Join(got, ",") != "customer_id@2,id@0,status@1" {
		t.Errorf("columns = %v", got)
	}
}

func TestMarshal_EnvValuesOrder(t *testing.T) {
	g := New()
	id := TerraformID("infra", "aws_instance.app")
	g.AddNode(Node{ID: id, Kind: KindInfraResource, Data: &InfraResourceData{System: InfraTerraform, Kind: "aws_instance", Name: "app",
		EnvValues: []EnvValue{{Env: "prod", Attr: "count", Value: "3"}, {Env: "dev", Attr: "instance_type", Value: "t3.micro"}, {Env: "dev", Attr: "count", Value: "1"}}}})
	n, _ := g.Node(id)
	b, _ := Marshal(n)
	want := `"envValues":[{"env":"dev","attr":"count","value":"1"},{"env":"dev","attr":"instance_type","value":"t3.micro"},{"env":"prod","attr":"count","value":"3"}]`
	if !strings.Contains(string(b), want) {
		t.Errorf("marshal = %s", b)
	}
	if id != "infra#aws_instance.app" || KubernetesID("deploy/app.yaml", "Deployment", "api") != "deploy/app.yaml#Deployment/api" {
		t.Errorf("ids = %s", id)
	}
}
