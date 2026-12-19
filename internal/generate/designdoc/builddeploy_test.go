package designdoc

import (
	"strings"

	"github.com/yito0000/repowiki/internal/generate/block"
	"github.com/yito0000/repowiki/internal/platform/llm"
	"testing"

	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/i18n"
)

type nopLinks struct{}

func (nopLinks) Page(from, to string) string               { return to }
func (nopLinks) Source(from, file string, line int) string { return file }
func (nopLinks) Lang() i18n.Lang                           { return i18n.Ja }

func TestBuildDeploy_NoCI(t *testing.T) {
	g := graph.New()
	g.AddNode(graph.Node{ID: "example.com/m", Kind: graph.KindPackage})
	if p := BuildDeploy(BuildDeployInput{Graph: g, Links: nopLinks{}}); p != nil {
		t.Errorf("page must not be built without workflows: %+v", p)
	}
}

func buildGraph() *graph.Graph {
	g := graph.New()
	wf := ".github/workflows/release.yml"
	addWorkflow(g, wf, []graph.Trigger{{Event: "push", Tags: []string{"v*"}}}, &graph.JobData{Key: "release"})
	step := addStep(g, wf, "release", 0, &graph.StepData{Run: "goreleaser release --clean"})
	g.AddNode(graph.Node{ID: "docker:Dockerfile#build", Kind: graph.KindDockerStage, Name: "build", Location: graph.Location{File: "Dockerfile", StartLine: 1},
		Data: &graph.DockerStageData{File: "Dockerfile", Name: "build", Base: "golang:1.25"}})
	g.AddNode(graph.Node{ID: "docker:Dockerfile#1", Kind: graph.KindDockerStage, Name: "1", Location: graph.Location{File: "Dockerfile", StartLine: 5},
		Data: &graph.DockerStageData{File: "Dockerfile", Index: 1, Base: "scratch", CopyFrom: []string{"build"}, Final: true, Artifacts: []string{"/app"}, Entrypoint: `["/app"]`}})
	g.AddNode(graph.Node{ID: graph.ReleaseTargetID(".goreleaser.yaml"), Kind: graph.KindReleaseTarget, Location: graph.Location{File: ".goreleaser.yaml"},
		Data: &graph.ReleaseTargetData{File: ".goreleaser.yaml", Tool: "goreleaser", GOOS: []string{"darwin", "linux"}, Destinations: []graph.ReleaseDestination{{Kind: "release", Target: "github:o/app"}}}})
	g.AddEdge(graph.Edge{From: step, To: graph.ReleaseTargetID(".goreleaser.yaml"), Kind: graph.EdgeInvokes})
	return g
}

func TestBuildDeploy_BuildSteps(t *testing.T) {
	p := BuildDeploy(BuildDeployInput{Graph: buildGraph(), Links: nopLinks{}})
	text := pageText(p)
	for _, want := range []string{
		"[`build`](Dockerfile) | `golang:1.25`",
		"[`1`](Dockerfile)（最終） | `scratch` | `build`",
		"最終イメージの成果物：`/app`",
		"対象の OS：`darwin`、`linux`",
		"配布先：リリース `github:o/app`",
		"呼ぶジョブ：`release`",
		"[ステップ 1](.github/workflows/release.yml)：GoReleaser の設定 [`.goreleaser.yaml`](.goreleaser.yaml)",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("page does not contain %q:\n%s", want, text)
		}
	}
}

func TestBuildDeploy_NoLLM(t *testing.T) {
	g := buildGraph()
	job := graph.JobID(".github/workflows/release.yml", "release")
	desc := map[string][]llm.Block{job: {{Kind: llm.Paragraph, Section: "produces", Target: job, Text: "GoReleaser で配る。", Basis: llm.Judgment, Evidence: []string{job}}}}
	toBlock := func(from string, b llm.Block) block.Block {
		return block.Block{Kind: block.Paragraph, Text: b.Text, Basis: block.Judgment, Evidence: b.Evidence}
	}
	with := BuildDeploy(BuildDeployInput{Graph: g, Links: nopLinks{}, Descriptions: desc, LLMBlock: toBlock})
	without := BuildDeploy(BuildDeployInput{Graph: g, Links: nopLinks{}, LLMBlock: toBlock})
	count := func(p *Page) int {
		n := 0
		for _, b := range p.Blocks {
			if b.Basis == block.Judgment {
				n++
			}
		}
		return n
	}
	if count(with) != 1 || count(without) != 0 {
		t.Errorf("judgment blocks = %d with descriptions, %d without", count(with), count(without))
	}
	if !strings.Contains(pageText(without), "GoReleaser の設定") {
		t.Error("the facts must stay without descriptions")
	}
}
