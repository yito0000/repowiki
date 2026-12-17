package designdoc

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/analyze/infra"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/output/render/block"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

func infraGraph(t *testing.T, root string) *graph.Graph {
	t.Helper()
	g := graph.New()
	if err := infra.Analyze(root, "", g, nil); err != nil {
		t.Fatal(err)
	}
	return g
}

func infraRepo(t *testing.T, files map[string]string) *graph.Graph {
	t.Helper()
	root := t.TempDir()
	for rel, content := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(content), 0o644)
	}
	return infraGraph(t, root)
}

func infraPage(t *testing.T, g *graph.Graph, desc map[string][]llm.Block) string {
	t.Helper()
	p := Infrastructure(InfrastructureInput{Graph: g, Links: nopLinks{}, Descriptions: desc})
	if p == nil {
		t.Fatal("page must be built")
	}
	return block.Write(p.Blocks)
}

func TestInfrastructure_NoResources(t *testing.T) {
	if p := Infrastructure(InfrastructureInput{Graph: graph.New(), Links: nopLinks{}}); p != nil {
		t.Errorf("page = %+v", p)
	}
}

func TestInfrastructure_Golden(t *testing.T) {
	got := infraPage(t, infraGraph(t, filepath.Join("..", "..", "analyze", "infra", "testdata", "terraform")), nil)
	golden := filepath.Join("testdata", "infrastructure.md")
	if *update {
		os.WriteFile(golden, []byte(got), 0o644)
	}
	want, _ := os.ReadFile(golden)
	if got != string(bytes.ReplaceAll(want, []byte("\r\n"), []byte("\n"))) {
		t.Errorf("differs from golden (run go test -update):\n%s", got)
	}
	if !strings.Contains(got, "実環境の状態") {
		t.Error("the note must be at the top")
	}
	// prod にだけ WAF がある：環境ごとに図が分かれ、WAF は prod の図にだけある
	dev := got[strings.Index(got, "### dev"):strings.Index(got, "### prod")]
	prod := got[strings.Index(got, "### prod"):strings.Index(got, "## 環境ごとの違い")]
	if strings.Contains(dev, "aws_wafv2_web_acl.main") || !strings.Contains(prod, "aws_wafv2_web_acl.main") {
		t.Errorf("WAF must be only in the prod diagram:\ndev:\n%s\nprod:\n%s", dev, prod)
	}
	// Registry のモジュールは図に含まれないものに載る
	if !strings.Contains(got, "外部のモジュール [`module.vpc`](infra/main.tf)（`terraform-aws-modules/vpc/aws` `5.0.0`）は展開しておらず") {
		t.Errorf("the external module must be listed:\n%s", got)
	}
	// --no-llm：説明の列はない
	if strings.Contains(got, "| 説明 |") {
		t.Error("the description column must not be written without the LLM")
	}
}

func TestInfrastructure_Nesting(t *testing.T) {
	got := infraPage(t, infraGraph(t, filepath.Join("..", "..", "analyze", "infra", "testdata", "terraform")), nil)
	prod := got[strings.Index(got, "### prod"):strings.Index(got, "## 環境ごとの違い")]
	vpc := strings.Index(prod, `["aws_vpc.main"]`)
	subnet := strings.Index(prod, `["aws_subnet.a"]`)
	app := strings.Index(prod, `["aws_instance.app（複数）"]`)
	ends := strings.Count(prod[app:], "    end\n")
	if vpc < 0 || subnet < vpc || app < subnet || ends < 1 {
		t.Errorf("the instance must be in the subnet frame in the VPC frame:\n%s", prod)
	}
	if !strings.Contains(prod, "subgraph g0") || !strings.Contains(prod, "      n") {
		t.Errorf("frames and nodes must follow the ID order:\n%s", prod)
	}
}

func TestInfrastructure_CountOnly(t *testing.T) {
	g := infraRepo(t, map[string]string{
		"infra/main.tf":          "variable \"n\" {\n  default = 1\n}\nresource \"aws_instance\" \"app\" {\n  count = var.n\n}\n",
		"infra/envs/dev.tfvars":  "n = 1\n",
		"infra/envs/prod.tfvars": "n = 3\n",
	})
	got := infraPage(t, g, nil)
	if strings.Count(got, "```mermaid") != 1 || strings.Contains(got, "### dev") {
		t.Errorf("one diagram must be written when only the count differs:\n%s", got)
	}
	if !strings.Contains(got, "| `aws_instance.app` | `count` |  | `1` | `3` |") {
		t.Errorf("the difference must be in the table:\n%s", got)
	}
}

func TestInfrastructure_Descriptions(t *testing.T) {
	g := infraGraph(t, filepath.Join("..", "..", "analyze", "infra", "testdata", "compose"))
	api := "docker-compose.yml#services.api"
	got := infraPage(t, g, map[string][]llm.Block{api: {{Kind: llm.Paragraph, Target: api, Text: "API のサーバ。", Basis: llm.Judgment, Evidence: []string{api}}}})
	if !strings.Contains(got, "| 説明 |") || !strings.Contains(got, "API のサーバ。 |") {
		t.Errorf("the description must be in the table:\n%s", got)
	}
}
