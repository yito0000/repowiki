package designdoc

import (
	"sort"
	"strings"

	"github.com/yito0000/repowiki/internal/analyze/ci"
	"github.com/yito0000/repowiki/internal/generate/mermaid"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/i18n"
)

// jobOutputs はジョブごとに、ステップが呼ぶビルドの設定の事実と、LLM の説明を書く。
func jobOutputs(p *Page, in BuildDeployInput, jobs []graph.Node) {
	g, l := in.Graph, in.Links
	lang := l.Lang()
	p.heading(3, lang.T("ジョブが作るものと出す先"))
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
			step := mdLink(lang.F("ステップ %d", sd.Index+1), l.Source(p.Path, s.Location.File, s.Location.StartLine))
			invoked := map[graph.NodeKind]bool{}
			for _, e := range g.Outgoing(s.ID, graph.EdgeInvokes) {
				n, ok := g.Node(e.To)
				if !ok {
					continue
				}
				invoked[n.Kind] = true
				p.item(lang.F("%s：%s", step, buildNodeLabel(p, l, n)), s.ID, n.ID)
			}
			for _, c := range ci.ParseCommands(sd.Run) {
				switch {
				case c.Tool == "make" && len(c.Unresolved) > 0:
					p.item(lang.F("%s：%s はターゲット %s を変数で組み立てており、ターゲットを特定できない", step, code(c.Text), codes(lang, c.Unresolved)), s.ID)
				case c.Tool == "make" && !invoked[graph.KindMakeTarget]:
					p.item(lang.F("%s：%s の呼ぶ Makefile のターゲットを特定できない", step, code(c.Text)), s.ID)
				case c.Tool == "docker" && !invoked[graph.KindDockerStage]:
					p.item(lang.F("%s：%s のビルドする Dockerfile を特定できない", step, code(c.Text)), s.ID)
				}
			}
		}
	}
}

// buildNodeLabel はビルドの設定のノードを、定義へのリンク付きの短い説明にする。
func buildNodeLabel(p *Page, l Links, n graph.Node) string {
	lang := l.Lang()
	link := func(text string) string { return mdLink(text, l.Source(p.Path, n.Location.File, n.Location.StartLine)) }
	switch d := n.Data.(type) {
	case *graph.MakeTargetData:
		return lang.F("%s のターゲット %s", code(d.File), link(code(d.Target)))
	case *graph.DockerStageData:
		if d.Final {
			return lang.F("%s の最終ステージ %s", code(d.File), link(code(n.Name)))
		}
		return lang.F("%s のステージ %s", code(d.File), link(code(n.Name)))
	case *graph.ReleaseTargetData:
		return lang.F("GoReleaser の設定 %s", link(code(d.File)))
	}
	return code(n.ID)
}

// jobCallers は、ビルドの設定のノードを呼ぶステップのジョブの識別子を返す。
func jobCallers(lang i18n.Lang, g *graph.Graph, id string) string {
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
	return lang.Join(keys)
}

// buildSteps は Makefile、Dockerfile、GoReleaser の設定を事実として書く。
func buildSteps(p *Page, g *graph.Graph, l Links, makeTargets, stages, releases []graph.Node) {
	if len(makeTargets)+len(stages)+len(releases) == 0 {
		return
	}
	lang := l.Lang()
	p.heading(2, lang.T("ビルドの手順"))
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
		p.heading(3, lang.F("Makefile：%s", file))
		p.header(lang.T("ターゲット"), lang.T("前提"), lang.T("レシピ"), lang.T("呼ぶジョブ"))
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
				recipe = firstLine(lang, strings.Join(d.Recipe, "\n"))
			}
			p.row([]string{mdLink(code(d.Target), l.Source(p.Path, n.Location.File, n.Location.StartLine)), codes(lang, d.Prerequisites), recipe, jobCallers(lang, g, n.ID)}, n.ID)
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
		p.heading(3, lang.F("Dockerfile：%s", file))
		p.header(lang.T("ステージ"), lang.T("ベースイメージ"), lang.T("取り込むステージ"), lang.T("呼ぶジョブ"))
		var final []graph.Node
		for _, n := range stages {
			d, _ := graph.Data[*graph.DockerStageData](n)
			if d.File != file {
				continue
			}
			name := mdLink(code(n.Name), l.Source(p.Path, n.Location.File, n.Location.StartLine))
			if d.Final {
				name = lang.F("%s（最終）", name)
				final = append(final, n)
			}
			p.row([]string{name, code(d.Base), codes(lang, d.CopyFrom), jobCallers(lang, g, n.ID)}, n.ID)
		}
		for _, n := range final {
			d, _ := graph.Data[*graph.DockerStageData](n)
			if len(d.Artifacts) > 0 {
				p.item(lang.F("最終イメージの成果物：%s", codes(lang, d.Artifacts)), n.ID)
			}
			if d.Entrypoint != "" {
				p.item(lang.F("%s：%s", "ENTRYPOINT", code(d.Entrypoint)), n.ID)
			}
			if d.Cmd != "" {
				p.item(lang.F("%s：%s", "CMD", code(d.Cmd)), n.ID)
			}
			if len(d.Expose) > 0 {
				p.item(lang.F("%s：%s", "EXPOSE", codes(lang, d.Expose)), n.ID)
			}
		}
	}

	for _, n := range releases {
		d, _ := graph.Data[*graph.ReleaseTargetData](n)
		p.heading(3, lang.F("GoReleaser：%s", d.File))
		p.para(lang.F("定義：%s", mdLink(d.File, l.Source(p.Path, d.File, 0))), n.ID)
		if c := jobCallers(lang, g, n.ID); c != "" {
			p.item(lang.F("呼ぶジョブ：%s", c), n.ID)
		}
		if len(d.GOOS) > 0 {
			p.item(lang.F("対象の OS：%s", codes(lang, d.GOOS)), n.ID)
		}
		if len(d.GOARCH) > 0 {
			p.item(lang.F("対象のアーキテクチャ：%s", codes(lang, d.GOARCH)), n.ID)
		}
		if len(d.Binaries) > 0 {
			p.item(lang.F("ビルドするもの：%s", codes(lang, d.Binaries)), n.ID)
		}
		if len(d.Formats) > 0 {
			p.item(lang.F("成果物の形式：%s", codes(lang, d.Formats)), n.ID)
		}
		for _, dst := range d.Destinations {
			p.item(lang.F("配布先：%s", destinationLabel(lang, dst)), n.ID)
		}
	}
}

// destinationLabel は配布先を表示名にする。
func destinationLabel(lang i18n.Lang, d graph.ReleaseDestination) string {
	names := map[string]string{
		"release": lang.T("リリース"), "brew": "Homebrew", "docker": lang.T("コンテナイメージ"), "scoop": "Scoop",
		"nfpm": lang.T("Linux のパッケージ"), "blob": lang.T("オブジェクトストレージ"), "snapcraft": "Snapcraft",
		"publisher": lang.T("独自の公開先"), "upload": lang.T("HTTP のアップロード"), "artifactorie": "Artifactory",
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
