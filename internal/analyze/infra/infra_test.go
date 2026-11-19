package infra

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/graph"
)

func analyze(t *testing.T, root string) (*graph.Graph, []string) {
	t.Helper()
	g := graph.New()
	var warns []string
	if err := Analyze(root, "", g, func(s string) { warns = append(warns, s) }); err != nil {
		t.Fatal(err)
	}
	return g, warns
}

func infraData(t *testing.T, g *graph.Graph, id string) *graph.InfraResourceData {
	t.Helper()
	n, ok := g.Node(id)
	if !ok {
		t.Fatalf("no node %s", id)
	}
	d, _ := graph.Data[*graph.InfraResourceData](n)
	return d
}

func refs(g *graph.Graph, id string, kind graph.EdgeKind) []string {
	var out []string
	for _, e := range g.Outgoing(id, kind) {
		out = append(out, e.To)
	}
	return out
}

func TestTerraform_References(t *testing.T) {
	g, warns := analyze(t, filepath.Join("testdata", "terraform"))
	if len(warns) != 0 {
		t.Errorf("warnings = %v", warns)
	}
	if got := refs(g, "infra#aws_subnet.a", graph.EdgeInfraRef); !reflect.DeepEqual(got, []string{"infra#aws_vpc.main"}) {
		t.Errorf("subnet refs = %v", got)
	}
	if got := refs(g, "infra#aws_instance.app", graph.EdgeInfraRef); !reflect.DeepEqual(got, []string{"infra#aws_subnet.a", "infra#data.aws_ami.ubuntu"}) {
		t.Errorf("instance refs = %v", got)
	}
	if d := infraData(t, g, "infra#aws_vpc.main"); d.Attributes["cidr_block"] != "10.0.0.0/16" || d.Kind != "aws_vpc" {
		t.Errorf("vpc = %+v", d)
	}
	if d := infraData(t, g, "infra#data.aws_ami.ubuntu"); !d.Data {
		t.Error("a data source must be marked")
	}
	// ローカルのモジュールは展開する
	if _, ok := g.Node("infra/modules/net#aws_security_group.web"); !ok {
		t.Error("the local module must be expanded")
	}
	if _, ok := g.Node("infra#module.net"); ok {
		t.Error("a local module must not be a call node")
	}
}

func TestTerraform_MoveFile(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "infra")
	os.MkdirAll(dir, 0o755)
	src, _ := os.ReadFile(filepath.Join("testdata", "terraform", "infra", "network.tf"))
	os.WriteFile(filepath.Join(dir, "main.tf"), src, 0o644)
	g, _ := analyze(t, root)
	n, ok := g.Node("infra#aws_vpc.main")
	if !ok || n.Location.File != "infra/main.tf" {
		t.Errorf("node = %+v (the ID must not depend on the file)", n)
	}
}

func TestTerraform_ExternalModule(t *testing.T) {
	g, _ := analyze(t, filepath.Join("testdata", "terraform"))
	n, ok := g.Node("infra#module.vpc")
	if !ok || n.Kind != graph.KindInfraModuleCall {
		t.Fatalf("module call = %+v", n)
	}
	if d, _ := graph.Data[*graph.InfraModuleCallData](n); d.Source != "terraform-aws-modules/vpc/aws" || d.Version != "5.0.0" {
		t.Errorf("call = %+v", d)
	}
	for _, n := range g.Nodes() {
		if strings.HasPrefix(n.ID, "infra#module.vpc.") {
			t.Errorf("the external module must not be expanded: %s", n.ID)
		}
	}
}

func TestTerraform_Environments(t *testing.T) {
	g, _ := analyze(t, filepath.Join("testdata", "terraform"))
	app := infraData(t, g, "infra#aws_instance.app")
	want := []graph.EnvValue{
		{Env: "dev", Attr: "count", Value: "1"}, {Env: "dev", Attr: "instance_type", Value: "t3.micro"},
		{Env: "prod", Attr: "count", Value: "3"}, {Env: "prod", Attr: "instance_type", Value: "m5.large"},
	}
	if !reflect.DeepEqual(app.EnvValues, want) {
		t.Errorf("env values = %+v", app.EnvValues)
	}
	if !app.Multiple || app.Undetermined {
		t.Errorf("instance = %+v", app)
	}
	waf := infraData(t, g, "infra#aws_wafv2_web_acl.main")
	if !reflect.DeepEqual(waf.Presence, []graph.EnvPresence{{Env: "dev", Present: false}, {Env: "prod", Present: true}}) {
		t.Errorf("waf presence = %+v", waf.Presence)
	}
}

func TestKubernetes(t *testing.T) {
	g, warns := analyze(t, filepath.Join("testdata", "k8s"))
	if len(warns) != 0 {
		t.Errorf("warnings = %v", warns)
	}
	svc, dep, ing := "base/app.yaml#Service/api", "base/app.yaml#Deployment/api", "base/app.yaml#Ingress/web"
	if got := refs(g, svc, graph.EdgeSelects); !reflect.DeepEqual(got, []string{dep}) {
		t.Errorf("service selects %v", got)
	}
	if got := refs(g, ing, graph.EdgeInfraRef); !reflect.DeepEqual(got, []string{svc}) {
		t.Errorf("ingress refs %v", got)
	}
	d := infraData(t, g, dep)
	if d.Attributes["replicas"] != "2" || d.Attributes["image"] != "ghcr.io/example/api:1.0" {
		t.Errorf("deployment = %+v", d)
	}
	if !reflect.DeepEqual(d.EnvValues, []graph.EnvValue{{Env: "prod", Attr: "replicas", Value: "5"}}) {
		t.Errorf("overlay values = %+v", d.EnvValues)
	}
	if _, ok := g.Node("overlays/prod/replicas.yaml#Deployment/api"); ok {
		t.Error("a patch must not be a resource")
	}
}

func TestCompose(t *testing.T) {
	g, _ := analyze(t, filepath.Join("testdata", "compose"))
	if got := refs(g, "docker-compose.yml#services.api", graph.EdgeInfraRef); !reflect.DeepEqual(got, []string{"docker-compose.yml#services.db"}) {
		t.Errorf("api depends on %v", got)
	}
	if d := infraData(t, g, "docker-compose.yml#services.db"); d.Attributes["image"] != "postgres:17" {
		t.Errorf("db = %+v", d)
	}
}

func TestHelm(t *testing.T) {
	g, _ := analyze(t, filepath.Join("testdata", "helm"))
	d := infraData(t, g, "charts/app#Chart")
	if !d.NotRendered || d.Attributes["values.replicaCount"] != "2" || d.Attributes["values.image.repository"] != "ghcr.io/example/app" {
		t.Errorf("chart = %+v", d)
	}
	want := []graph.HelmTemplate{{File: "charts/app/templates/deployment.yaml", Kind: "Deployment", Name: `{{ include "app.fullname" . }}`}}
	if !reflect.DeepEqual(d.Templates, want) {
		t.Errorf("templates = %+v", d.Templates)
	}
	for _, n := range g.Nodes() {
		if n.ID != "charts/app#Chart" {
			t.Errorf("the template must not be read as a manifest: %s", n.ID)
		}
	}
}
