// Package ci は CI の定義ファイルを読み、ワークフロー、ジョブ、ステップ、ジョブの依存、トリガーを構造グラフに入れる。
// グラフには CI の種類によらない形で入れ、CI の種類ごとの違いは定義ファイルを読む部分だけに閉じる。
package ci

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/repofs"
)

// GitHubActions は GitHub Actions を表す WorkflowData.System の値。
const GitHubActions = "github-actions"

// WorkflowsDir は GitHub Actions のワークフローを置くディレクトリ。
const WorkflowsDir = ".github/workflows"

// Analyze は repoRoot の CI の定義とビルドの設定（Makefile、Dockerfile、GoReleaser）を読み、g にノードと辺を足す。
// ステップからは、そのステップが呼ぶビルドの設定への辺を張る。
// 読めない定義ファイルは warn で知らせ、ほかのファイルの解析を続ける。
func Analyze(repoRoot string, g *graph.Graph, warn func(string)) error {
	if warn == nil {
		warn = func(string) {}
	}
	bf, err := analyzeBuild(repoRoot, g, warn)
	if err != nil {
		return err
	}
	if err := analyzeWorkflows(repoRoot, g, warn); err != nil {
		return err
	}
	bf.linkSteps(g)
	return nil
}

func analyzeWorkflows(repoRoot string, g *graph.Graph, warn func(string)) error {
	dir := filepath.Join(repoRoot, filepath.FromSlash(WorkflowsDir))
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var names []string
	for _, e := range entries {
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if !e.IsDir() && (ext == ".yml" || ext == ".yaml") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	for _, name := range names {
		rel := path.Join(WorkflowsDir, name)
		data, err := repofs.ReadFile(repoRoot, rel)
		if errors.Is(err, repofs.ErrOutside) {
			continue // 外を指すリンクは読まない。警告は cmd/repowiki がまとめて出す
		}
		if err != nil {
			return err
		}
		if err := addWorkflow(g, rel, data, warn); err != nil {
			warn(fmt.Sprintf("%s: %v; the workflow is skipped", rel, err))
		}
	}
	return nil
}

// workflow は一つの定義ファイルから作ったノードと辺。すべて作れたときだけグラフに入れる。
type workflow struct {
	nodes []graph.Node
	edges []graph.Edge
}

func addWorkflow(g *graph.Graph, rel string, data []byte, warn func(string)) error {
	w, err := parseGitHubActions(rel, data, warn)
	if err != nil {
		return err
	}
	for _, n := range w.nodes {
		if err := g.AddNode(n); err != nil {
			return err
		}
	}
	for _, e := range w.edges {
		g.AddEdge(e)
	}
	return nil
}

func parseGitHubActions(rel string, data []byte, warn func(string)) (*workflow, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("invalid YAML: %w", err)
	}
	if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, fmt.Errorf("top level must be a mapping")
	}
	root := doc.Content[0]
	wfID := graph.WorkflowID(rel)
	wd := &graph.WorkflowData{System: GitHubActions, Path: rel}
	if v := lookup(root, "name"); v != nil {
		wd.Name = v.Value
	}
	if v := lookup(root, "on"); v != nil {
		wd.Triggers = triggers(v)
	}
	lines := strings.Count(string(data), "\n")
	if len(data) > 0 && !strings.HasSuffix(string(data), "\n") {
		lines++
	}
	name := wd.Name
	if name == "" {
		name = path.Base(rel)
	}
	w := &workflow{}
	w.nodes = append(w.nodes, graph.Node{ID: wfID, Kind: graph.KindWorkflow, Name: name, Location: graph.Location{File: rel, StartLine: 1, EndLine: lines}, Data: wd})

	jobs := lookup(root, "jobs")
	if jobs == nil || jobs.Kind != yaml.MappingNode {
		return w, nil
	}
	keys := map[string]bool{}
	for i := 0; i+1 < len(jobs.Content); i += 2 {
		keys[jobs.Content[i].Value] = true
	}
	for i := 0; i+1 < len(jobs.Content); i += 2 {
		k, v := jobs.Content[i], jobs.Content[i+1]
		jobID := graph.JobID(rel, k.Value)
		jd := &graph.JobData{Workflow: wfID, Key: k.Value}
		if v.Kind == yaml.MappingNode {
			if n := lookup(v, "name"); n != nil {
				jd.Name = n.Value
			}
			if n := lookup(v, "runs-on"); n != nil {
				jd.RunsOn = scalarOrList(n)
			}
			if n := lookup(v, "environment"); n != nil {
				if n.Kind == yaml.MappingNode {
					if en := lookup(n, "name"); en != nil {
						jd.Environment = en.Value
					}
				} else {
					jd.Environment = n.Value
				}
			}
			if n := lookup(v, "uses"); n != nil {
				jd.Uses = n.Value
			}
			if n := lookup(v, "needs"); n != nil {
				jd.Needs = stringList(n)
			}
		}
		name := jd.Name
		if name == "" {
			name = k.Value
		}
		w.nodes = append(w.nodes, graph.Node{ID: jobID, Kind: graph.KindJob, Name: name, Location: graph.Location{File: rel, StartLine: k.Line, EndLine: endLine(v)}, Data: jd})
		w.edges = append(w.edges, graph.Edge{From: wfID, To: jobID, Kind: graph.EdgeContains})
		for _, need := range jd.Needs {
			if !keys[need] {
				warn(fmt.Sprintf("%s:%d: job %q needs unknown job %q", rel, k.Line, k.Value, need))
				continue
			}
			w.edges = append(w.edges, graph.Edge{From: jobID, To: graph.JobID(rel, need), Kind: graph.EdgeNeeds})
		}
		if v.Kind != yaml.MappingNode {
			continue
		}
		steps := lookup(v, "steps")
		if steps == nil || steps.Kind != yaml.SequenceNode {
			continue
		}
		for n, s := range steps.Content {
			sd := &graph.StepData{Job: jobID, Index: n}
			if s.Kind == yaml.MappingNode {
				if x := lookup(s, "name"); x != nil {
					sd.Name = x.Value
				}
				if x := lookup(s, "uses"); x != nil {
					sd.Uses, sd.Version = splitUses(x.Value)
				}
				if x := lookup(s, "run"); x != nil {
					sd.Run = strings.TrimRight(x.Value, "\n")
				}
				if x := lookup(s, "with"); x != nil && x.Kind == yaml.MappingNode {
					for i := 0; i+1 < len(x.Content); i += 2 {
						if v := x.Content[i+1]; v.Kind == yaml.ScalarNode {
							if sd.With == nil {
								sd.With = map[string]string{}
							}
							sd.With[x.Content[i].Value] = v.Value
						}
					}
				}
			}
			stepID := graph.StepID(rel, k.Value, n)
			w.nodes = append(w.nodes, graph.Node{ID: stepID, Kind: graph.KindStep, Name: stepName(sd), Location: graph.Location{File: rel, StartLine: s.Line, EndLine: endLine(s)}, Data: sd})
			w.edges = append(w.edges, graph.Edge{From: jobID, To: stepID, Kind: graph.EdgeContains})
		}
	}
	return w, nil
}

// stepName はステップの表示名を返す。name がなければ uses か run の一行めにする。
func stepName(sd *graph.StepData) string {
	switch {
	case sd.Name != "":
		return sd.Name
	case sd.Uses != "":
		return sd.Uses
	default:
		first, _, _ := strings.Cut(sd.Run, "\n")
		return first
	}
}

// splitUses は "actions/setup-go@v5" をアクションと版に分ける。docker:// とローカルのアクションは版を持たない。
func splitUses(s string) (string, string) {
	if strings.HasPrefix(s, "docker://") || strings.HasPrefix(s, "./") {
		return s, ""
	}
	if i := strings.LastIndex(s, "@"); i > 0 {
		return s[:i], s[i+1:]
	}
	return s, ""
}

// triggers は on の値をイベントの一覧にする。on は文字列、文字列の列、マッピングのいずれでもよい。
func triggers(on *yaml.Node) []graph.Trigger {
	switch on.Kind {
	case yaml.ScalarNode:
		return []graph.Trigger{{Event: on.Value}}
	case yaml.SequenceNode:
		var out []graph.Trigger
		for _, c := range on.Content {
			out = append(out, graph.Trigger{Event: c.Value})
		}
		return out
	case yaml.MappingNode:
		var out []graph.Trigger
		for i := 0; i+1 < len(on.Content); i += 2 {
			t := graph.Trigger{Event: on.Content[i].Value}
			v := on.Content[i+1]
			switch {
			case t.Event == "schedule" && v.Kind == yaml.SequenceNode:
				for _, c := range v.Content {
					if cron := lookup(c, "cron"); cron != nil {
						t.Schedules = append(t.Schedules, cron.Value)
					}
				}
			case v.Kind == yaml.MappingNode:
				for _, f := range []struct {
					key string
					dst *[]string
				}{
					{"branches", &t.Branches}, {"branches-ignore", &t.BranchesIgnore},
					{"tags", &t.Tags}, {"tags-ignore", &t.TagsIgnore},
					{"paths", &t.Paths}, {"paths-ignore", &t.PathsIgnore},
					{"types", &t.Types},
				} {
					if n := lookup(v, f.key); n != nil {
						*f.dst = stringList(n)
					}
				}
			}
			out = append(out, t)
		}
		return out
	}
	return nil
}

func lookup(m *yaml.Node, key string) *yaml.Node {
	if m == nil || m.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

func stringList(n *yaml.Node) []string {
	switch n.Kind {
	case yaml.ScalarNode:
		if n.Value == "" {
			return nil
		}
		return []string{n.Value}
	case yaml.SequenceNode:
		var out []string
		for _, c := range n.Content {
			if c.Kind == yaml.ScalarNode {
				out = append(out, c.Value)
			}
		}
		return out
	}
	return nil
}

func scalarOrList(n *yaml.Node) string {
	return strings.Join(stringList(n), ", ")
}

// endLine はノードが占める最後の行を返す。
func endLine(n *yaml.Node) int {
	last := n.Line
	var walk func(*yaml.Node)
	walk = func(x *yaml.Node) {
		end := x.Line
		if x.Kind == yaml.ScalarNode && (x.Style&(yaml.LiteralStyle|yaml.FoldedStyle)) != 0 {
			end += strings.Count(strings.TrimRight(x.Value, "\n"), "\n") + 1
		}
		last = max(last, end)
		for _, c := range x.Content {
			walk(c)
		}
	}
	walk(n)
	return last
}
