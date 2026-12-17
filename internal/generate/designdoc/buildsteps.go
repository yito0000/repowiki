package designdoc

import (
	"sort"
	"strconv"
	"strings"

	"github.com/yito0000/repowiki/internal/analyze/ci"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/output/render/mermaid"
)

// jobOutputs はジョブごとに、ステップが呼ぶビルドの設定の事実と、LLM の説明を書く。
func jobOutputs(p *Page, in BuildDeployInput, jobs []graph.Node) {
	g, l := in.Graph, in.Links
	p.heading(3, "ジョブが作るものと出す先")
	for _, j := range jobs {
		jd, _ := graph.Data[*graph.JobData](j)
		p.heading(4, code(jd.Key))
		for _, b := range in.Descriptions[j.ID] {
			if in.LLMBlock != nil {
				p.Blocks = append(p.Blocks, in.LLMBlock(p.Path, b))
			}
		}
		for _, s := range stepsOf(g, j.ID) {
			sd, _ := graph.Data[*graph.StepData](s)
			step := mdLink("ステップ "+strconv.Itoa(sd.Index+1), l.Source(p.Path, s.Location.File, s.Location.StartLine))
			invoked := map[graph.NodeKind]bool{}
			for _, e := range g.Outgoing(s.ID, graph.EdgeInvokes) {
				n, ok := g.Node(e.To)
				if !ok {
					continue
				}
				invoked[n.Kind] = true
				p.item(step+"："+buildNodeLabel(p, l, n), s.ID, n.ID)
			}
			for _, c := range ci.ParseCommands(sd.Run) {
				switch {
				case c.Tool == "make" && len(c.Unresolved) > 0:
					p.item(step+"："+code(c.Text)+" はターゲット "+codes(c.Unresolved)+" を変数で組み立てており、ターゲットを特定できない", s.ID)
				case c.Tool == "make" && !invoked[graph.KindMakeTarget]:
					p.item(step+"："+code(c.Text)+" の呼ぶ Makefile のターゲットを特定できない", s.ID)
				case c.Tool == "docker" && !invoked[graph.KindDockerStage]:
					p.item(step+"："+code(c.Text)+" のビルドする Dockerfile を特定できない", s.ID)
				}
			}
		}
	}
}

// buildNodeLabel はビルドの設定のノードを、定義へのリンク付きの短い説明にする。
func buildNodeLabel(p *Page, l Links, n graph.Node) string {
	link := func(text string) string { return mdLink(text, l.Source(p.Path, n.Location.File, n.Location.StartLine)) }
	switch d := n.Data.(type) {
	case *graph.MakeTargetData:
		return code(d.File) + " のターゲット " + link(code(d.Target))
	case *graph.DockerStageData:
		if d.Final {
			return code(d.File) + " の最終ステージ " + link(code(n.Name))
		}
		return code(d.File) + " のステージ " + link(code(n.Name))
	case *graph.ReleaseTargetData:
		return "GoReleaser の設定 " + link(code(d.File))
	}
	return code(n.ID)
}

// jobCallers は、ビルドの設定のノードを呼ぶステップのジョブの識別子を返す。
func jobCallers(g *graph.Graph, id string) string {
	var keys []string
	seen := map[string]bool{}
	for _, e := range g.Incoming(id, graph.EdgeInvokes) {
		s, ok := g.Node(e.From)
		if !ok {
			continue
		}
		sd, _ := graph.Data[*graph.StepData](s)
		j, ok := g.Node(sd.Job)
		if !ok || seen[j.ID] {
			continue
		}
		seen[j.ID] = true
		jd, _ := graph.Data[*graph.JobData](j)
		keys = append(keys, code(jd.Key))
	}
	return strings.Join(keys, "、")
}

// buildSteps は Makefile、Dockerfile、GoReleaser の設定を事実として書く。
func buildSteps(p *Page, g *graph.Graph, l Links, makeTargets, stages, releases []graph.Node) {
	if len(makeTargets)+len(stages)+len(releases) == 0 {
		return
	}
	p.heading(2, "ビルドの手順")
	// ステージは ID ではなく Dockerfile の中の順に並べる
	stages = append([]graph.Node(nil), stages...)
	sort.SliceStable(stages, func(i, j int) bool {
		a, _ := graph.Data[*graph.DockerStageData](stages[i])
		b, _ := graph.Data[*graph.DockerStageData](stages[j])
		if a.File != b.File {
			return a.File < b.File
		}
		return a.Index < b.Index
	})

	for _, file := range filesOf(makeTargets) {
		p.heading(3, "Makefile："+file)
		p.header("ターゲット", "前提", "レシピ", "呼ぶジョブ")
		var nodes []mermaid.Node
		var edges []mermaid.Edge
		var ev []string
		for _, n := range makeTargets {
			d, _ := graph.Data[*graph.MakeTargetData](n)
			if d.File != file {
				continue
			}
			recipe := ""
			if len(d.Recipe) > 0 {
				all := strings.Join(d.Recipe, "\n")
				first, _, _ := strings.Cut(all, "\n")
				recipe = code(first)
				if more := strings.Count(all, "\n"); more > 0 {
					recipe += " ほか " + strconv.Itoa(more) + " 行"
				}
			}
			p.row([]string{mdLink(code(d.Target), l.Source(p.Path, n.Location.File, n.Location.StartLine)), codes(d.Prerequisites), recipe, jobCallers(g, n.ID)}, n.ID)
			nodes = append(nodes, mermaid.Node{ID: n.ID, Label: d.Target})
			ev = append(ev, n.ID)
			for _, e := range g.Outgoing(n.ID, graph.EdgeNeeds) {
				// 作られる順に、前提から依存するターゲットへ矢印を描く
				edges = append(edges, mermaid.Edge{From: e.To, To: e.From})
			}
		}
		if len(edges) > 0 {
			p.diagram(mermaid.FlowchartDiagram("LR", nodes, edges), ev...)
		}
	}

	for _, file := range filesOf(stages) {
		p.heading(3, "Dockerfile："+file)
		p.header("ステージ", "ベースイメージ", "取り込むステージ", "呼ぶジョブ")
		var final []graph.Node
		for _, n := range stages {
			d, _ := graph.Data[*graph.DockerStageData](n)
			if d.File != file {
				continue
			}
			name := mdLink(code(n.Name), l.Source(p.Path, n.Location.File, n.Location.StartLine))
			if d.Final {
				name += "（最終）"
				final = append(final, n)
			}
			p.row([]string{name, code(d.Base), codes(d.CopyFrom), jobCallers(g, n.ID)}, n.ID)
		}
		for _, n := range final {
			d, _ := graph.Data[*graph.DockerStageData](n)
			if len(d.Artifacts) > 0 {
				p.item("最終イメージの成果物："+codes(d.Artifacts), n.ID)
			}
			if d.Entrypoint != "" {
				p.item("ENTRYPOINT："+code(d.Entrypoint), n.ID)
			}
			if d.Cmd != "" {
				p.item("CMD："+code(d.Cmd), n.ID)
			}
			if len(d.Expose) > 0 {
				p.item("EXPOSE："+codes(d.Expose), n.ID)
			}
		}
	}

	for _, n := range releases {
		d, _ := graph.Data[*graph.ReleaseTargetData](n)
		p.heading(3, "GoReleaser："+d.File)
		p.para("定義："+mdLink(d.File, l.Source(p.Path, d.File, 0)), n.ID)
		if c := jobCallers(g, n.ID); c != "" {
			p.item("呼ぶジョブ："+c, n.ID)
		}
		if len(d.GOOS) > 0 {
			p.item("対象の OS："+codes(d.GOOS), n.ID)
		}
		if len(d.GOARCH) > 0 {
			p.item("対象のアーキテクチャ："+codes(d.GOARCH), n.ID)
		}
		if len(d.Binaries) > 0 {
			p.item("ビルドするもの："+codes(d.Binaries), n.ID)
		}
		if len(d.Formats) > 0 {
			p.item("成果物の形式："+codes(d.Formats), n.ID)
		}
		for _, dst := range d.Destinations {
			p.item("配布先："+DestinationLabel(dst), n.ID)
		}
	}
}

// DestinationLabel は配布先を表示名にする。
func DestinationLabel(d graph.ReleaseDestination) string {
	names := map[string]string{
		"release": "リリース", "brew": "Homebrew", "docker": "コンテナイメージ", "scoop": "Scoop",
		"nfpm": "Linux のパッケージ", "blob": "オブジェクトストレージ", "snapcraft": "Snapcraft",
		"publisher": "独自の公開先", "upload": "HTTP のアップロード", "artifactorie": "Artifactory",
	}
	label := names[d.Kind]
	if label == "" {
		label = d.Kind
	}
	if d.Target != "" {
		label += " " + code(d.Target)
	}
	return label
}

// filesOf はノードの定義ファイルを、出てくる順に重ねずに返す。
func filesOf(ns []graph.Node) []string {
	var out []string
	seen := map[string]bool{}
	for _, n := range ns {
		if !seen[n.Location.File] {
			seen[n.Location.File] = true
			out = append(out, n.Location.File)
		}
	}
	return out
}
