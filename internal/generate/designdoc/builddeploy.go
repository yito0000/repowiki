package designdoc

import (
	"strconv"
	"strings"

	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/output/render/block"
	"github.com/yito0000/repowiki/internal/output/render/mermaid"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

// BuildDeployPath は設計書「ビルドとデプロイ」のページのパス。
const BuildDeployPath = "design/build-deploy.md"

// BuildDeployInput はビルドとデプロイのページの入力。
type BuildDeployInput struct {
	Graph *graph.Graph
	Links Links
	// Descriptions はジョブのノード ID ごとの、ジョブが作るものと出す先の説明。nil なら（--no-llm）事実だけを書く。
	Descriptions map[string][]llm.Block
	// LLMBlock は LLM のブロックを、根拠のリンクを付けたページのブロックにする。
	LLMBlock func(from string, b llm.Block) block.Block
}

// BuildDeploy は CI のワークフローとビルドの設定からビルドとデプロイのページを組み立てる。
// ワークフローもビルドの設定も一つもなければ nil を返す。
func BuildDeploy(in BuildDeployInput) *Page {
	g, l := in.Graph, in.Links
	workflows := g.NodesOfKind(graph.KindWorkflow)
	makeTargets := g.NodesOfKind(graph.KindMakeTarget)
	stages := g.NodesOfKind(graph.KindDockerStage)
	releases := g.NodesOfKind(graph.KindReleaseTarget)
	if len(workflows)+len(makeTargets)+len(stages)+len(releases) == 0 {
		return nil
	}
	p := &Page{Path: BuildDeployPath}
	p.heading(1, "ビルドとデプロイ")
	var all []string
	for _, w := range workflows {
		all = append(all, w.ID)
	}
	if len(workflows) > 0 {
		p.para("CI の定義から取り出したワークフローごとに、動くきっかけ、ジョブ、ジョブの依存を示す。", all...)
	}
	var build []string
	for _, ns := range [][]graph.Node{makeTargets, stages, releases} {
		for _, n := range ns {
			build = append(build, n.ID)
		}
	}
	if len(build) > 0 {
		p.para("ビルドの手順の節に、Makefile のターゲット、Dockerfile のステージ、GoReleaser の設定を示す。", build...)
	}

	for _, w := range workflows {
		wd, _ := graph.Data[*graph.WorkflowData](w)
		p.heading(2, w.Name)
		p.para("定義："+mdLink(wd.Path, l.Source(p.Path, wd.Path, 0)), w.ID)

		p.heading(3, "トリガー")
		p.header("イベント", "絞り込み")
		for _, t := range wd.Triggers {
			p.row([]string{code(t.Event), triggerFilters(t)}, w.ID)
		}

		jobs := jobsOf(g, w.ID)
		p.heading(3, "ジョブ")
		p.header("ジョブ", "名前", "実行環境", "デプロイ先", "依存するジョブ")
		for _, j := range jobs {
			jd, _ := graph.Data[*graph.JobData](j)
			ev := []string{j.ID}
			var needs []string
			for _, e := range g.Outgoing(j.ID, graph.EdgeNeeds) {
				if n, ok := g.Node(e.To); ok {
					nd, _ := graph.Data[*graph.JobData](n)
					needs = append(needs, code(nd.Key))
					ev = append(ev, n.ID)
				}
			}
			runsOn := jd.RunsOn
			if jd.Uses != "" {
				runsOn = "再利用するワークフロー " + code(jd.Uses)
			} else if runsOn != "" {
				runsOn = code(runsOn)
			}
			env := ""
			if jd.Environment != "" {
				env = code(jd.Environment)
			}
			p.row([]string{mdLink(code(jd.Key), l.Source(p.Path, j.Location.File, j.Location.StartLine)), jd.Name, runsOn, env, strings.Join(needs, "、")}, ev...)
		}

		if len(jobs) > 0 {
			p.heading(3, "ジョブの依存")
			var nodes []mermaid.Node
			var edges []mermaid.Edge
			var ev []string
			for _, j := range jobs {
				jd, _ := graph.Data[*graph.JobData](j)
				nodes = append(nodes, mermaid.Node{ID: j.ID, Label: jd.Key})
				ev = append(ev, j.ID)
				for _, e := range g.Outgoing(j.ID, graph.EdgeNeeds) {
					// 実行の順に、依存されるジョブから依存するジョブへ矢印を描く
					edges = append(edges, mermaid.Edge{From: e.To, To: e.From})
				}
			}
			p.diagram(mermaid.FlowchartDiagram("LR", nodes, edges), ev...)
		}

		p.heading(3, "ステップ")
		p.header("ジョブ", "#", "ステップ", "内容")
		for _, j := range jobs {
			jd, _ := graph.Data[*graph.JobData](j)
			for _, s := range stepsOf(g, j.ID) {
				sd, _ := graph.Data[*graph.StepData](s)
				content := ""
				switch {
				case sd.Uses != "" && sd.Version != "":
					content = code(sd.Uses + "@" + sd.Version)
				case sd.Uses != "":
					content = code(sd.Uses)
				case sd.Run != "":
					first, _, _ := strings.Cut(sd.Run, "\n")
					content = code(first)
					if strings.Contains(sd.Run, "\n") {
						content += " ほか " + strconv.Itoa(strings.Count(sd.Run, "\n")) + " 行"
					}
				}
				p.row([]string{code(jd.Key), mdLink(strconv.Itoa(sd.Index+1), l.Source(p.Path, s.Location.File, s.Location.StartLine)), sd.Name, content}, s.ID)
			}
		}

		jobOutputs(p, in, jobs)
	}
	buildSteps(p, g, l, makeTargets, stages, releases)
	return p
}

func jobsOf(g *graph.Graph, wf string) []graph.Node {
	var out []graph.Node
	for _, e := range g.Outgoing(wf, graph.EdgeContains) {
		if n, ok := g.Node(e.To); ok && n.Kind == graph.KindJob {
			out = append(out, n)
		}
	}
	return out
}

// stepsOf はジョブのステップを定義の順に返す。
func stepsOf(g *graph.Graph, job string) []graph.Node {
	var out []graph.Node
	for _, e := range g.Outgoing(job, graph.EdgeContains) {
		if n, ok := g.Node(e.To); ok && n.Kind == graph.KindStep {
			out = append(out, n)
		}
	}
	idx := func(n graph.Node) int {
		d, _ := graph.Data[*graph.StepData](n)
		return d.Index
	}
	for i := 1; i < len(out); i++ {
		for k := i; k > 0 && idx(out[k]) < idx(out[k-1]); k-- {
			out[k], out[k-1] = out[k-1], out[k]
		}
	}
	return out
}

func triggerFilters(t graph.Trigger) string {
	var parts []string
	add := func(label string, v []string) {
		if len(v) > 0 {
			parts = append(parts, label+" "+codes(v))
		}
	}
	add("ブランチ", t.Branches)
	add("除くブランチ", t.BranchesIgnore)
	add("タグ", t.Tags)
	add("除くタグ", t.TagsIgnore)
	add("パス", t.Paths)
	add("除くパス", t.PathsIgnore)
	add("種類", t.Types)
	add("スケジュール", t.Schedules)
	return strings.Join(parts, "；")
}
