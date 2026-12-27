package summarize

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/cache"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

// BuildDeploySections はジョブの説明の節。
var BuildDeploySections = []string{"produces"}

// BuildDeployResult はジョブの説明の結果。
type BuildDeployResult struct {
	// Keys はこの結果を作った呼び出しのキャッシュキー。プロダクト概要のキーの材料にする。
	Keys []string
	// Jobs はジョブのノード ID ごとの説明のブロック。
	Jobs map[string][]llm.Block
	Cost float64
	// Calls は claude を起動した回数（失敗した起動も数える）。Left は利用上限で止まって呼ばなかったワークフローの数。
	Calls, Left int
	// Failed は失敗したワークフローの説明。
	Failed []string
}

// DescribeBuildDeploy は、ワークフローごとに一回の呼び出しで、ジョブが何を作りどこへ出すかを書かせる。結果はキャッシュする。
// キャッシュキーは、共通の部品に、ワークフロー、ジョブ、ステップ、ステップが呼ぶビルドの設定のノードの内容ハッシュを加えて作る。
func DescribeBuildDeploy(ctx context.Context, opts Options, g *graph.Graph) BuildDeployResult {
	res := BuildDeployResult{Jobs: map[string][]llm.Block{}}
	r := &Runner{opts: opts}
	for _, w := range g.NodesOfKind(graph.KindWorkflow) {
		prompt, targets, allowed, keyParts := buildDeployPrompt(r, g, w)
		if len(targets) == 0 {
			continue
		}
		key := cache.Key(keyParts...)
		res.Keys = append(res.Keys, key)
		if e, ok, err := opts.Store.Get(key); err == nil && ok {
			splitJobs(res.Jobs, e.Blocks)
			continue
		}
		if opts.Monitor.Stopped() {
			res.Left++
			continue
		}
		req := llm.Request{Stage: llm.StagePage, Model: opts.Models.Page, Prompt: prompt, Sections: BuildDeploySections, Targets: targets, Allowed: allowed, Budget: opts.Budget}
		resp, err := opts.Client.Complete(ctx, req)
		res.Calls += 1 + resp.Retries
		res.Cost += resp.Cost
		if err != nil {
			if opts.Monitor.Stopped() && (errors.Is(err, llm.ErrRateLimited) || errors.Is(err, llm.ErrCreditsRequired)) {
				res.Left++
				continue
			}
			res.Failed = append(res.Failed, fmt.Sprintf("build and deploy of %s: %v", w.ID, err))
			continue
		}
		if err := opts.Store.Put(key, cache.Entry{Blocks: resp.Blocks, Cost: resp.Cost}); err != nil {
			res.Failed = append(res.Failed, fmt.Sprintf("build and deploy of %s: %v", w.ID, err))
		}
		splitJobs(res.Jobs, resp.Blocks)
	}
	return res
}

func splitJobs(out map[string][]llm.Block, blocks []llm.Block) {
	for _, b := range blocks {
		if b.Target != "" {
			out[b.Target] = append(out[b.Target], b)
		}
	}
}

// buildDeployPrompt は一つのワークフローのプロンプト、ジョブの target、返してよい根拠、キャッシュキーの部品を組み立てる。
func buildDeployPrompt(r *Runner, g *graph.Graph, w graph.Node) (string, []string, []string, []string) {
	var sb strings.Builder
	sb.WriteString(r.header("Describe, for each job of the CI workflow below, what the job builds or checks and where it ships the result (registries, release pages, environments). "+
		"Base the description only on the steps, the Makefile targets, the Dockerfile stages, and the release configuration given below; when a job only checks the code, say so. "+
		"Write the blocks of each job with `target` set to the given target of that job, and list the job, its steps, and the build configuration nodes you rely on in `evidence`.", BuildDeploySections))
	keyParts := []string{KindBuildDeploy, templateVersion(KindBuildDeploy), r.opts.Models.Page}
	keyParts = append(keyParts, r.opts.Common...)
	allowed := []string{w.ID}
	keyParts = append(keyParts, w.ID, graph.ContentHash(w))
	wd, _ := graph.Data[*graph.WorkflowData](w)
	var wf strings.Builder
	fmt.Fprintf(&wf, "name: %s\n", w.Name)
	for _, t := range wd.Triggers {
		fmt.Fprintf(&wf, "trigger: %s branches=%v tags=%v types=%v\n", t.Event, t.Branches, t.Tags, t.Types)
	}
	fmt.Fprintf(&sb, "\nWorkflow id=%s\n", w.ID)
	sb.WriteString(repoInput("workflow=\""+w.ID+"\"", wf.String()))

	var targets []string
	seenBuild := map[string]bool{}
	var buildNodes []graph.Node
	for _, e := range g.Outgoing(w.ID, graph.EdgeContains) {
		j, ok := g.Node(e.To)
		if !ok || j.Kind != graph.KindJob {
			continue
		}
		jd, _ := graph.Data[*graph.JobData](j)
		targets = append(targets, j.ID)
		allowed = append(allowed, j.ID)
		keyParts = append(keyParts, j.ID, graph.ContentHash(j))
		var jb strings.Builder
		fmt.Fprintf(&jb, "key: %s\nname: %s\nruns-on: %s\nenvironment: %s\nuses: %s\nneeds: %s\n", jd.Key, jd.Name, jd.RunsOn, jd.Environment, jd.Uses, strings.Join(jd.Needs, ", "))
		for _, se := range g.Outgoing(j.ID, graph.EdgeContains) {
			s, ok := g.Node(se.To)
			if !ok || s.Kind != graph.KindStep {
				continue
			}
			sd, _ := graph.Data[*graph.StepData](s)
			allowed = append(allowed, s.ID)
			keyParts = append(keyParts, s.ID, graph.ContentHash(s))
			fmt.Fprintf(&jb, "step id=%s name=%q", s.ID, sd.Name)
			if sd.Uses != "" {
				fmt.Fprintf(&jb, " uses=%s@%s", sd.Uses, sd.Version)
			}
			for _, k := range sortedKeys(sd.With) {
				fmt.Fprintf(&jb, " with.%s=%q", k, sd.With[k])
			}
			if sd.Run != "" {
				fmt.Fprintf(&jb, " run=%q", sd.Run)
			}
			for _, ie := range g.Outgoing(s.ID, graph.EdgeInvokes) {
				fmt.Fprintf(&jb, " invokes=%s", ie.To)
				if n, ok := g.Node(ie.To); ok && !seenBuild[n.ID] {
					seenBuild[n.ID] = true
					buildNodes = append(buildNodes, n)
					// Makefile のターゲットは前提のターゲットも渡す
					for _, ne := range g.Outgoing(n.ID, graph.EdgeNeeds) {
						if m, ok := g.Node(ne.To); ok && !seenBuild[m.ID] {
							seenBuild[m.ID] = true
							buildNodes = append(buildNodes, m)
						}
					}
				}
			}
			jb.WriteString("\n")
		}
		fmt.Fprintf(&sb, "\nJob (target=%s)\n", j.ID)
		sb.WriteString(repoInput("job=\""+j.ID+"\"", jb.String()))
	}
	for _, n := range buildNodes {
		allowed = append(allowed, n.ID)
		keyParts = append(keyParts, n.ID, graph.ContentHash(n))
		b, _ := graph.Marshal(n)
		fmt.Fprintf(&sb, "\nBuild configuration id=%s kind=%s\n", n.ID, n.Kind)
		sb.WriteString(repoInput("build=\""+n.ID+"\"", string(b)))
	}
	return sb.String(), targets, allowed, keyParts
}

func sortedKeys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
